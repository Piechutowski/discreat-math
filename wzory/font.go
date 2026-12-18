package main

import (
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/Piechutowski/volt/assert"
	"github.com/Piechutowski/volt/checked"
)

const (
	fontTableCountMax      = 64
	fontEncodingCountMax   = 64
	fontNameRecordCountMax = 1024
	fontNameBytesMax       = 63
	fontUnitsPerEmMin      = 16
	fontUnitsPerEmMax      = 16384
	fontVersionTrueType    = 0x00010000
	fontHeaderMagic        = 0x5F0F3CF5
	fontHeaderBytesMin     = 54
	fontHorizontalBytesMin = 36
	fontProfileBytesMin    = 6
	fontMapBytesMin        = 4
	fontNameBytesMin       = 6
	fontNamePostScript     = 6
)

var (
	errFontShort         = errors.New("font is shorter than its table directory")
	errFontNotTrueType   = errors.New("font is not a TrueType font with glyf outlines")
	errFontTablesTooMany = errors.New("font has more tables than fontTableCountMax")
	errFontTableOutside  = errors.New("font table lies outside the file")
	errFontTableMissing  = errors.New("font table is missing or too short")
	errFontHeader        = errors.New("font head table is invalid")
	errFontMetrics       = errors.New("font horizontal metrics are invalid")
	errFontMapMissing    = errors.New("font has no Unicode format 4 character map")
	errFontMapInvalid    = errors.New("font character map is invalid")
	errFontNameMissing   = errors.New("font has no usable PostScript name")
)

type fontFace struct {
	name         string
	data         []byte
	unitsPerEm   uint16
	ascent       int16
	descent      int16
	box          [4]int16
	advances     []uint16
	characterMap []byte
	segmentCount int
}

type fontHorizontal struct {
	ascent   int16
	descent  int16
	advances []uint16
}

func fontParse(data []byte) (fontFace, error) {
	tables, err := fontTables(data)
	if err != nil {
		return fontFace{}, err
	}
	header, err := fontTable(tables, "head", fontHeaderBytesMin)
	if err != nil {
		return fontFace{}, err
	}
	unitsPerEm, box, err := fontHeaderParse(header)
	if err != nil {
		return fontFace{}, err
	}
	horizontal, err := fontHorizontalParse(tables)
	if err != nil {
		return fontFace{}, err
	}
	characterMap, segmentCount, err := fontCharacterMapParse(tables)
	if err != nil {
		return fontFace{}, err
	}
	name, err := fontNameParse(tables)
	if err != nil {
		return fontFace{}, err
	}
	face := fontFace{
		name:         name,
		data:         data,
		unitsPerEm:   unitsPerEm,
		ascent:       horizontal.ascent,
		descent:      horizontal.descent,
		box:          box,
		advances:     horizontal.advances,
		characterMap: characterMap,
		segmentCount: segmentCount,
	}
	assert.That(len(face.advances) > 0, "a parsed font must have glyphs")
	assert.That(face.segmentCount > 0, "a parsed font must have map segments")
	return face, nil
}

func fontTables(data []byte) (map[string][]byte, error) {
	if len(data) < 12 {
		return nil, errFontShort
	}
	if binary.BigEndian.Uint32(data[0:]) != fontVersionTrueType {
		return nil, errFontNotTrueType
	}
	count := int(binary.BigEndian.Uint16(data[4:]))
	if count > fontTableCountMax {
		return nil, errFontTablesTooMany
	}
	if len(data) < 12+16*count {
		return nil, errFontShort
	}
	tables := make(map[string][]byte, count)
	size := uint64(len(data))
	for index := range count {
		record := data[12+16*index : 12+16*index+16]
		offset := uint64(binary.BigEndian.Uint32(record[8:]))
		length := uint64(binary.BigEndian.Uint32(record[12:]))
		if offset > size {
			return nil, errFontTableOutside
		}
		if length > size-offset {
			return nil, errFontTableOutside
		}
		tables[string(record[0:4])] = data[offset : offset+length : offset+length]
	}
	assert.That(len(tables) <= count, "every table comes from a record")
	return tables, nil
}

func fontTable(tables map[string][]byte, tag string, bytesMin int) ([]byte, error) {
	assert.That(len(tag) == 4, "a table tag has four bytes")
	assert.That(bytesMin > 0, "bytesMin must be positive")
	table, ok := tables[tag]
	if !ok {
		return nil, fmt.Errorf("%w: %s", errFontTableMissing, tag)
	}
	if len(table) < bytesMin {
		return nil, fmt.Errorf("%w: %s", errFontTableMissing, tag)
	}
	return table, nil
}

func fontHeaderParse(table []byte) (uint16, [4]int16, error) {
	assert.That(len(table) >= fontHeaderBytesMin, "head must be checked for length")
	if binary.BigEndian.Uint32(table[12:]) != fontHeaderMagic {
		return 0, [4]int16{}, errFontHeader
	}
	unitsPerEm := binary.BigEndian.Uint16(table[18:])
	if unitsPerEm < fontUnitsPerEmMin {
		return 0, [4]int16{}, errFontHeader
	}
	if unitsPerEm > fontUnitsPerEmMax {
		return 0, [4]int16{}, errFontHeader
	}
	box := [4]int16{
		fontSigned(table, 36),
		fontSigned(table, 38),
		fontSigned(table, 40),
		fontSigned(table, 42),
	}
	if box[0] > box[2] {
		return 0, [4]int16{}, errFontHeader
	}
	if box[1] > box[3] {
		return 0, [4]int16{}, errFontHeader
	}
	return unitsPerEm, box, nil
}

func fontSigned(table []byte, offset int) int16 {
	assert.That(offset >= 0, "offset must not be negative")
	assert.That(offset <= len(table)-2, "offset must leave two bytes")
	raw := int32(binary.BigEndian.Uint16(table[offset:]))
	if raw >= 0x8000 {
		raw -= 0x10000
	}
	value, ok := checked.Convert[int16](raw)
	assert.That(ok, "a two's complement 16-bit value fits int16")
	return value
}

func fontHorizontalParse(tables map[string][]byte) (fontHorizontal, error) {
	header, err := fontTable(tables, "hhea", fontHorizontalBytesMin)
	if err != nil {
		return fontHorizontal{}, err
	}
	profile, err := fontTable(tables, "maxp", fontProfileBytesMin)
	if err != nil {
		return fontHorizontal{}, err
	}
	glyphCount := int(binary.BigEndian.Uint16(profile[4:]))
	metricCount := int(binary.BigEndian.Uint16(header[34:]))
	if metricCount < 1 {
		return fontHorizontal{}, errFontMetrics
	}
	if metricCount > glyphCount {
		return fontHorizontal{}, errFontMetrics
	}
	metrics, err := fontTable(tables, "hmtx", 4*metricCount)
	if err != nil {
		return fontHorizontal{}, err
	}
	advances := make([]uint16, glyphCount)
	for glyph := range glyphCount {
		if glyph < metricCount {
			advances[glyph] = binary.BigEndian.Uint16(metrics[4*glyph:])
		} else {
			advances[glyph] = advances[metricCount-1]
		}
	}
	horizontal := fontHorizontal{
		ascent:   fontSigned(header, 4),
		descent:  fontSigned(header, 6),
		advances: advances,
	}
	if horizontal.ascent <= horizontal.descent {
		return fontHorizontal{}, errFontMetrics
	}
	return horizontal, nil
}

func fontCharacterMapParse(tables map[string][]byte) ([]byte, int, error) {
	table, err := fontTable(tables, "cmap", fontMapBytesMin)
	if err != nil {
		return nil, 0, err
	}
	count := int(binary.BigEndian.Uint16(table[2:]))
	if count > fontEncodingCountMax {
		return nil, 0, errFontMapInvalid
	}
	if len(table) < 4+8*count {
		return nil, 0, errFontMapInvalid
	}
	for index := range count {
		record := table[4+8*index : 4+8*index+8]
		platform := binary.BigEndian.Uint16(record[0:])
		encoding := binary.BigEndian.Uint16(record[2:])
		offset := uint64(binary.BigEndian.Uint32(record[4:]))
		if !fontEncodingUnicode(platform, encoding) {
			continue
		}
		if offset > uint64(len(table)) {
			return nil, 0, errFontMapInvalid
		}
		subtable, segmentCount, ok := fontMapFormatFour(table[offset:])
		if ok {
			return subtable, segmentCount, nil
		}
	}
	return nil, 0, errFontMapMissing
}

func fontEncodingUnicode(platform uint16, encoding uint16) bool {
	if platform == 3 {
		return encoding == 1
	}
	if platform == 0 {
		return encoding <= 4
	}
	return false
}

func fontMapFormatFour(subtable []byte) ([]byte, int, bool) {
	if len(subtable) < 16 {
		return nil, 0, false
	}
	if binary.BigEndian.Uint16(subtable[0:]) != 4 {
		return nil, 0, false
	}
	length := int(binary.BigEndian.Uint16(subtable[2:]))
	if length > len(subtable) {
		return nil, 0, false
	}
	doubled := binary.BigEndian.Uint16(subtable[6:])
	if doubled%2 != 0 {
		return nil, 0, false
	}
	segmentCount := int(doubled >> 1)
	if segmentCount < 1 {
		return nil, 0, false
	}
	if length < 16+8*segmentCount {
		return nil, 0, false
	}
	assert.That(2*segmentCount == int(doubled), "an even count halves exactly")
	return subtable[:length:length], segmentCount, true
}

func glyphFind(face fontFace, character rune) (uint16, bool) {
	assert.That(face.segmentCount > 0, "face must have map segments")
	assert.That(len(face.characterMap) >= 16+8*face.segmentCount, "map must hold every segment")
	code, ok := checked.Convert[uint16](character)
	if !ok {
		return 0, false
	}
	table := face.characterMap
	count := face.segmentCount
	for segment := range count {
		end := binary.BigEndian.Uint16(table[14+2*segment:])
		if code > end {
			continue
		}
		start := binary.BigEndian.Uint16(table[16+2*count+2*segment:])
		if code < start {
			return 0, false
		}
		delta := binary.BigEndian.Uint16(table[16+4*count+2*segment:])
		rangeAt := 16 + 6*count + 2*segment
		rangeOffset := int(binary.BigEndian.Uint16(table[rangeAt:]))
		if rangeOffset == 0 {
			return glyphValid(face, glyphShifted(code, delta))
		}
		address := rangeAt + rangeOffset + 2*int(code-start)
		if address > len(table)-2 {
			return 0, false
		}
		glyph := binary.BigEndian.Uint16(table[address:])
		if glyph == 0 {
			return 0, false
		}
		return glyphValid(face, glyphShifted(glyph, delta))
	}
	return 0, false
}

func glyphShifted(glyph uint16, delta uint16) uint16 {
	sum := (uint32(glyph) + uint32(delta)) % 65536
	shifted, ok := checked.Convert[uint16](sum)
	assert.That(ok, "a sum modulo 65536 fits uint16")
	return shifted
}

func glyphValid(face fontFace, glyph uint16) (uint16, bool) {
	assert.That(len(face.advances) > 0, "face must have glyphs")
	if glyph == 0 {
		return 0, false
	}
	if int(glyph) < len(face.advances) {
		return glyph, true
	}
	return 0, false
}

func fontNameParse(tables map[string][]byte) (string, error) {
	table, err := fontTable(tables, "name", fontNameBytesMin)
	if err != nil {
		return "", err
	}
	count := int(binary.BigEndian.Uint16(table[2:]))
	storage := int(binary.BigEndian.Uint16(table[4:]))
	if count > fontNameRecordCountMax {
		return "", errFontNameMissing
	}
	if len(table) < 6+12*count {
		return "", errFontNameMissing
	}
	for index := range count {
		record := table[6+12*index : 6+12*index+12]
		if binary.BigEndian.Uint16(record[6:]) != fontNamePostScript {
			continue
		}
		start := storage + int(binary.BigEndian.Uint16(record[10:]))
		length := int(binary.BigEndian.Uint16(record[8:]))
		if start > len(table) {
			continue
		}
		if length > len(table)-start {
			continue
		}
		name, ok := fontNameDecode(binary.BigEndian.Uint16(record[0:]), table[start:start+length])
		if ok {
			return name, nil
		}
	}
	return "", errFontNameMissing
}

func fontNameDecode(platform uint16, raw []byte) (string, bool) {
	name := []byte{}
	if platform == 1 {
		name = raw
	}
	if platform == 3 {
		if len(raw)%2 != 0 {
			return "", false
		}
		for index := 0; index < len(raw); index += 2 {
			if raw[index] != 0 {
				return "", false
			}
			name = append(name, raw[index+1])
		}
	}
	if !fontNameValid(name) {
		return "", false
	}
	return string(name), true
}

func fontNameValid(name []byte) bool {
	if len(name) < 1 {
		return false
	}
	if len(name) > fontNameBytesMax {
		return false
	}
	for _, character := range name {
		if character < 33 {
			return false
		}
		if character > 126 {
			return false
		}
		switch character {
		case '(', ')', '<', '>', '[', ']', '{', '}', '/', '%', '#':
			return false
		}
	}
	return true
}
