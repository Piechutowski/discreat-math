package pdffile

import (
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/Piechutowski/discreat-math/solutions/internal/pdfobject"
	"github.com/Piechutowski/volt/assert"
)

const (
	walkStepsMax = 1 << 26
)

func Prune(document Document) Document {
	reached := map[uint32]bool{}
	pending := []pdfobject.Object{}
	for _, key := range []string{"Root", "Info"} {
		if value, ok := document.Trailer.Get(key); ok {
			pending = append(pending, value)
		}
	}
	for steps := 0; steps < walkStepsMax && len(pending) > 0; steps++ {
		object := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		switch typed := object.(type) {
		case pdfobject.Reference:
			target, ok := document.Objects[typed.Number]
			if ok && !reached[typed.Number] {
				reached[typed.Number] = true
				pending = append(pending, target)
			}
		case pdfobject.Array:
			pending = append(pending, typed...)
		case pdfobject.Dictionary:
			pending = append(pending, dictionaryValues(typed)...)
		case pdfobject.Stream:
			pending = append(pending, dictionaryValues(typed.Dictionary)...)
		}
	}
	assert.That(len(pending) == 0, "the walk visits every reachable object")
	pruned := Document{
		Objects:     map[uint32]pdfobject.Object{},
		Generations: map[uint32]uint16{},
		Trailer:     document.Trailer,
	}
	for number := range reached {
		pruned.Objects[number] = document.Objects[number]
		pruned.Generations[number] = document.Generations[number]
	}
	return pruned
}

func dictionaryValues(dictionary pdfobject.Dictionary) []pdfobject.Object {
	values := make([]pdfobject.Object, 0, dictionary.Len())
	for _, key := range dictionary.Keys() {
		value, _ := dictionary.Get(key)
		values = append(values, value)
	}
	assert.That(len(values) == dictionary.Len(), "every value is listed")
	return values
}

func Write(document Document) []byte {
	numbers := slices.Sorted(maps.Keys(document.Objects))
	assert.That(len(numbers) > 0, "a document has objects")
	size := int(numbers[len(numbers)-1]) + 1
	offsets := make([]int, size)
	buffer := []byte("%PDF-1.7\n%\xE2\xE3\xCF\xD3\n")
	for _, number := range numbers {
		assert.That(number > 0, "object zero is never written")
		offsets[number] = len(buffer)
		generation := document.Generations[number]
		buffer = fmt.Appendf(buffer, "%d %d obj\n", number, generation)
		buffer = objectAppend(buffer, document.Objects[number])
		buffer = append(buffer, "\nendobj\n"...)
	}
	xrefOffset := len(buffer)
	buffer = fmt.Appendf(buffer, "xref\n0 %d\n0000000000 65535 f \n", size)
	for number := 1; number < size; number++ {
		if _, ok := document.Objects[uint32(number)]; !ok {
			buffer = append(buffer, "0000000000 65535 f \n"...)
			continue
		}
		buffer = fmt.Appendf(buffer, "%010d %05d n \n", offsets[number], document.Generations[uint32(number)])
	}
	trailer := pdfobject.DictionaryNew(map[string]pdfobject.Object{"Size": pdfobject.Integer(size)})
	for _, key := range []string{"Root", "Info", "ID"} {
		if value, ok := document.Trailer.Get(key); ok {
			trailer = trailer.With(key, value)
		}
	}
	buffer = append(buffer, "trailer\n"...)
	buffer = pdfobject.Append(buffer, trailer)
	buffer = append(buffer, "\nstartxref\n"+strconv.Itoa(xrefOffset)+"\n%%EOF\n"...)
	return buffer
}

func objectAppend(buffer []byte, object pdfobject.Object) []byte {
	stream, ok := object.(pdfobject.Stream)
	if !ok {
		return pdfobject.Append(buffer, object)
	}
	dictionary := stream.Dictionary.With("Length", pdfobject.Integer(len(stream.Data)))
	buffer = pdfobject.Append(buffer, dictionary)
	buffer = append(buffer, "\nstream\n"...)
	buffer = append(buffer, stream.Data...)
	return append(buffer, "\nendstream"...)
}
