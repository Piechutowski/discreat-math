package pdffile

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/Piechutowski/discreat-math/solutions/internal/pdfobject"
	"github.com/Piechutowski/volt/assert"
)

const (
	sectionCountMax    = 64
	subsectionCountMax = 1 << 16
	entryCountMax      = 1 << 23
	startxrefWindow    = 4096
)

var (
	errStartxref     = errors.New("brak poprawnego wpisu startxref w pliku PDF")
	errXrefTable     = errors.New("tablica odsyłaczy PDF jest nieprawidłowa")
	errXrefStream    = errors.New("strumień odsyłaczy PDF jest nieprawidłowy")
	errEncrypted     = errors.New("plik PDF jest zaszyfrowany")
	errIndirect      = errors.New("obiekt pośredni PDF jest nieprawidłowy")
	errObjectStream  = errors.New("strumień obiektów PDF jest nieprawidłowy")
	errNumberMissing = errors.New("numer obiektu PDF nie zgadza się z tablicą odsyłaczy")
)

type Document struct {
	Objects     map[uint32]pdfobject.Object
	Generations map[uint32]uint16
	Trailer     pdfobject.Dictionary
}

type entryKind uint8

const (
	entryFree entryKind = iota
	entryOffset
	entryCompressed
)

type entry struct {
	kind       entryKind
	position   int
	index      int
	generation uint16
}

func Read(data []byte) (Document, error) {
	start, err := startxrefFind(data)
	if err != nil {
		return Document{}, err
	}
	entries, trailer, err := xrefRead(data, start)
	if err != nil {
		return Document{}, err
	}
	if _, ok := trailer.Get("Encrypt"); ok {
		return Document{}, errEncrypted
	}
	objects, generations, err := objectsLoad(data, entries)
	if err != nil {
		return Document{}, err
	}
	assert.That(len(objects) == len(generations), "every object has a generation")
	return Document{Objects: objects, Generations: generations, Trailer: trailer}, nil
}

func startxrefFind(data []byte) (int, error) {
	window := data[max(len(data)-startxrefWindow, 0):]
	position := bytes.LastIndex(window, []byte("startxref"))
	if position < 0 {
		return 0, errStartxref
	}
	offset := len(data) - len(window) + position + len("startxref")
	value, _, err := pdfobject.Parse(data, offset)
	if err != nil {
		return 0, errStartxref
	}
	start, ok := value.(pdfobject.Integer)
	if !ok || start < 0 || int64(start) >= int64(len(data)) {
		return 0, errStartxref
	}
	return int(start), nil
}

func xrefRead(data []byte, start int) (map[uint32]entry, pdfobject.Dictionary, error) {
	entries := map[uint32]entry{}
	trailer := pdfobject.Dictionary{}
	visited := map[int]bool{}
	offset := start
	for section := 0; section < sectionCountMax; section++ {
		if visited[offset] {
			break
		}
		visited[offset] = true
		sectionEntries, sectionTrailer, err := xrefSectionRead(data, offset)
		if err != nil {
			return nil, pdfobject.Dictionary{}, fmt.Errorf("odsyłacze od bajtu %d: %w", offset, err)
		}
		if hybrid, ok := integerGet(sectionTrailer, "XRefStm"); ok {
			hybridEntries, _, err := xrefStreamRead(data, hybrid)
			if err != nil {
				return nil, pdfobject.Dictionary{}, err
			}
			sectionEntries = entriesMerge(sectionEntries, hybridEntries)
		}
		entries = entriesMerge(entries, sectionEntries)
		trailer = trailerMerge(trailer, sectionTrailer)
		previous, ok := integerGet(sectionTrailer, "Prev")
		if !ok {
			break
		}
		offset = previous
	}
	if _, ok := trailer.Get("Root"); !ok {
		return nil, pdfobject.Dictionary{}, errXrefTable
	}
	return entries, trailer, nil
}

func entriesMerge(newer map[uint32]entry, older map[uint32]entry) map[uint32]entry {
	merged := make(map[uint32]entry, len(newer)+len(older))
	maps.Copy(merged, older)
	for number, value := range newer {
		if previous, ok := older[number]; ok && value.kind == entryFree && previous.kind != entryFree {
			continue
		}
		merged[number] = value
	}
	assert.That(len(merged) >= len(newer), "merging keeps every newer entry")
	return merged
}

func trailerMerge(newer pdfobject.Dictionary, older pdfobject.Dictionary) pdfobject.Dictionary {
	merged := newer
	for _, key := range older.Keys() {
		if _, ok := merged.Get(key); ok {
			continue
		}
		value, _ := older.Get(key)
		merged = merged.With(key, value)
	}
	assert.That(merged.Len() >= newer.Len(), "merging keeps every newer key")
	return merged
}

func integerGet(dictionary pdfobject.Dictionary, key string) (int, bool) {
	value, ok := dictionary.Get(key)
	if !ok {
		return 0, false
	}
	integer, ok := value.(pdfobject.Integer)
	if !ok || integer < 0 || integer > 1<<40 {
		return 0, false
	}
	return int(integer), true
}

func xrefSectionRead(data []byte, offset int) (map[uint32]entry, pdfobject.Dictionary, error) {
	offset = pdfobject.Skip(data, offset)
	if bytes.HasPrefix(data[offset:], []byte("xref")) {
		return xrefTableRead(data, offset+len("xref"))
	}
	return xrefStreamRead(data, offset)
}

func xrefTableRead(data []byte, offset int) (map[uint32]entry, pdfobject.Dictionary, error) {
	entries := map[uint32]entry{}
	for subsection := 0; subsection < subsectionCountMax; subsection++ {
		value, end, err := pdfobject.Parse(data, offset)
		if err != nil {
			return nil, pdfobject.Dictionary{}, err
		}
		if value == pdfobject.Keyword("trailer") {
			trailerValue, _, err := pdfobject.Parse(data, end)
			trailer, ok := trailerValue.(pdfobject.Dictionary)
			if err != nil || !ok {
				return nil, pdfobject.Dictionary{}, errXrefTable
			}
			return entries, trailer, nil
		}
		first, ok := value.(pdfobject.Integer)
		countValue, countEnd, err := pdfobject.Parse(data, end)
		count, countOk := countValue.(pdfobject.Integer)
		if !ok || err != nil || !countOk || first < 0 || count < 0 || count > entryCountMax {
			return nil, pdfobject.Dictionary{}, errXrefTable
		}
		subsectionEntries, subsectionEnd, err := xrefSubsectionRead(data, countEnd, uint32(first), int(count))
		if err != nil {
			return nil, pdfobject.Dictionary{}, err
		}
		entries = entriesMerge(entries, subsectionEntries)
		offset = subsectionEnd
	}
	return nil, pdfobject.Dictionary{}, errXrefTable
}

func xrefSubsectionRead(data []byte, offset int, first uint32, count int) (map[uint32]entry, int, error) {
	assert.That(count >= 0, "a count is not negative")
	entries := make(map[uint32]entry, count)
	for index := range count {
		values := [3]pdfobject.Object{}
		for part := range values {
			value, end, err := pdfobject.Parse(data, offset)
			if err != nil {
				return nil, offset, errXrefTable
			}
			values[part] = value
			offset = end
		}
		position, positionOk := values[0].(pdfobject.Integer)
		generation, generationOk := values[1].(pdfobject.Integer)
		kind, kindOk := values[2].(pdfobject.Keyword)
		if !positionOk || !generationOk || !kindOk || generation < 0 || generation > 65535 || position < 0 {
			return nil, offset, errXrefTable
		}
		value := entry{kind: entryFree, generation: uint16(generation)}
		if kind == "n" {
			value = entry{kind: entryOffset, position: int(position), generation: uint16(generation)}
		}
		entries[first+uint32(index)] = value
	}
	assert.That(len(entries) <= count, "a subsection has at most count entries")
	return entries, offset, nil
}

func xrefStreamRead(data []byte, offset int) (map[uint32]entry, pdfobject.Dictionary, error) {
	_, _, object, _, err := indirectParse(data, offset, nil)
	if err != nil {
		return nil, pdfobject.Dictionary{}, err
	}
	stream, ok := object.(pdfobject.Stream)
	if !ok {
		return nil, pdfobject.Dictionary{}, errXrefStream
	}
	decoded, err := StreamDecode(stream)
	if err != nil {
		return nil, pdfobject.Dictionary{}, err
	}
	widths, ranges, err := xrefStreamLayout(stream.Dictionary)
	if err != nil {
		return nil, pdfobject.Dictionary{}, err
	}
	entries, err := xrefStreamEntries(decoded, widths, ranges)
	if err != nil {
		return nil, pdfobject.Dictionary{}, err
	}
	return entries, stream.Dictionary, nil
}

func xrefStreamLayout(dictionary pdfobject.Dictionary) ([3]int, [][2]int, error) {
	widths := [3]int{}
	value, _ := dictionary.Get("W")
	array, ok := value.(pdfobject.Array)
	if !ok || len(array) != 3 {
		return widths, nil, errXrefStream
	}
	for index, item := range array {
		width, ok := item.(pdfobject.Integer)
		if !ok || width < 0 || width > 8 {
			return widths, nil, errXrefStream
		}
		widths[index] = int(width)
	}
	size, _ := integerGet(dictionary, "Size")
	ranges := [][2]int{{0, size}}
	indexValue, ok := dictionary.Get("Index")
	if !ok {
		return widths, ranges, nil
	}
	indexArray, ok := indexValue.(pdfobject.Array)
	if !ok || len(indexArray)%2 != 0 || len(indexArray) > 2*subsectionCountMax {
		return widths, nil, errXrefStream
	}
	ranges = ranges[:0]
	for index := 0; index < len(indexArray); index += 2 {
		first, firstOk := indexArray[index].(pdfobject.Integer)
		count, countOk := indexArray[index+1].(pdfobject.Integer)
		if !firstOk || !countOk || first < 0 || count < 0 || count > entryCountMax {
			return widths, nil, errXrefStream
		}
		ranges = append(ranges, [2]int{int(first), int(count)})
	}
	return widths, ranges, nil
}

func xrefStreamEntries(decoded []byte, widths [3]int, ranges [][2]int) (map[uint32]entry, error) {
	rowBytes := widths[0] + widths[1] + widths[2]
	if rowBytes == 0 {
		return nil, errXrefStream
	}
	entries := map[uint32]entry{}
	row := 0
	for _, numbers := range ranges {
		for index := range numbers[1] {
			if (row+1)*rowBytes > len(decoded) {
				return nil, errXrefStream
			}
			fields := [3]int{1, 0, 0}
			position := row * rowBytes
			for field, width := range widths {
				if width > 0 {
					fields[field] = bigEndian(decoded[position : position+width])
				}
				position += width
			}
			entries[uint32(numbers[0]+index)] = streamEntry(fields)
			row++
		}
	}
	return entries, nil
}

func streamEntry(fields [3]int) entry {
	switch fields[0] {
	case 1:
		return entry{kind: entryOffset, position: fields[1], generation: uint16(min(fields[2], 65535))}
	case 2:
		return entry{kind: entryCompressed, position: fields[1], index: fields[2]}
	}
	return entry{kind: entryFree}
}

func bigEndian(data []byte) int {
	assert.That(len(data) <= 8, "a field has at most eight bytes")
	value := 0
	for _, character := range data {
		value = value<<8 | int(character)
	}
	return value
}

func objectsLoad(data []byte, entries map[uint32]entry) (map[uint32]pdfobject.Object, map[uint32]uint16, error) {
	objects := map[uint32]pdfobject.Object{}
	generations := map[uint32]uint16{}
	containers := map[uint32]pdfobject.Stream{}
	for _, number := range slices.Sorted(maps.Keys(entries)) {
		value := entries[number]
		if value.kind != entryOffset || number == 0 {
			continue
		}
		parsedNumber, generation, object, _, err := indirectParse(data, value.position, entries)
		if err != nil {
			return nil, nil, fmt.Errorf("obiekt %d: %w", number, err)
		}
		if parsedNumber != number {
			return nil, nil, fmt.Errorf("obiekt %d: %w", number, errNumberMissing)
		}
		if stream, ok := object.(pdfobject.Stream); ok && streamTypeIs(stream, "ObjStm") {
			containers[number] = stream
			continue
		}
		if stream, ok := object.(pdfobject.Stream); ok && streamTypeIs(stream, "XRef") {
			continue
		}
		objects[number] = object
		generations[number] = generation
	}
	compressed, err := compressedLoad(entries, containers)
	if err != nil {
		return nil, nil, err
	}
	for number, object := range compressed {
		objects[number] = object
		generations[number] = 0
	}
	return objects, generations, nil
}

func streamTypeIs(stream pdfobject.Stream, kind string) bool {
	value, ok := stream.Dictionary.Get("Type")
	return ok && value == pdfobject.Name(kind)
}

func compressedLoad(
	entries map[uint32]entry, containers map[uint32]pdfobject.Stream,
) (map[uint32]pdfobject.Object, error) {
	objects := map[uint32]pdfobject.Object{}
	decodedContainers := map[uint32]containerDecoded{}
	for _, number := range slices.Sorted(maps.Keys(entries)) {
		value := entries[number]
		if value.kind != entryCompressed {
			continue
		}
		container, ok := decodedContainers[uint32(value.position)]
		if !ok {
			stream, found := containers[uint32(value.position)]
			if !found {
				return nil, fmt.Errorf("obiekt %d: %w", number, errObjectStream)
			}
			decoded, err := containerDecode(stream)
			if err != nil {
				return nil, fmt.Errorf("strumień obiektów %d: %w", value.position, err)
			}
			decodedContainers[uint32(value.position)] = decoded
			container = decoded
		}
		object, err := container.object(number, value.index)
		if err != nil {
			return nil, fmt.Errorf("obiekt %d: %w", number, err)
		}
		objects[number] = object
	}
	return objects, nil
}

type containerDecoded struct {
	data    []byte
	numbers []uint32
	offsets []int
}

func containerDecode(stream pdfobject.Stream) (containerDecoded, error) {
	data, err := StreamDecode(stream)
	if err != nil {
		return containerDecoded{}, err
	}
	count, countOk := integerGet(stream.Dictionary, "N")
	first, firstOk := integerGet(stream.Dictionary, "First")
	if !countOk || !firstOk || first > len(data) || count > entryCountMax {
		return containerDecoded{}, errObjectStream
	}
	decoded := containerDecoded{data: data}
	offset := 0
	for range count {
		numberValue, numberEnd, numberErr := pdfobject.Parse(data[:first], offset)
		positionValue, positionEnd, positionErr := pdfobject.Parse(data[:first], numberEnd)
		number, numberOk := numberValue.(pdfobject.Integer)
		position, positionOk := positionValue.(pdfobject.Integer)
		if numberErr != nil || positionErr != nil || !numberOk || !positionOk || number < 0 || position < 0 {
			return containerDecoded{}, errObjectStream
		}
		decoded.numbers = append(decoded.numbers, uint32(number))
		decoded.offsets = append(decoded.offsets, first+int(position))
		offset = positionEnd
	}
	assert.That(len(decoded.numbers) == len(decoded.offsets), "every number has an offset")
	return decoded, nil
}

func (container containerDecoded) object(number uint32, index int) (pdfobject.Object, error) {
	assert.That(len(container.numbers) == len(container.offsets), "every number has an offset")
	if index < 0 || index >= len(container.numbers) || container.numbers[index] != number {
		found := slices.Index(container.numbers, number)
		if found < 0 {
			return nil, errObjectStream
		}
		index = found
	}
	if container.offsets[index] > len(container.data) {
		return nil, errObjectStream
	}
	object, _, err := pdfobject.Parse(container.data, container.offsets[index])
	return object, err
}
