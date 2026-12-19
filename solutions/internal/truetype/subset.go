package truetype

import (
	"encoding/binary"
	"maps"
	"slices"

	"github.com/Piechutowski/volt/assert"
)

const (
	componentMore       = 0x0020
	componentWords      = 0x0001
	componentScale      = 0x0008
	componentScaleXY    = 0x0040
	componentTwoByTwo   = 0x0080
	componentCountMax   = 256
	checksumMagic       = 0xB1B0AFBA
	headChecksumOffset  = 8
	headLocaFormatField = 50
)

var subsetTables = []string{
	"OS/2", "cmap", "cvt ", "fpgm", "glyf", "head", "hhea", "hmtx", "loca", "maxp", "post", "prep",
}

func (font Font) glyphData(glyph int) ([]byte, error) {
	loca := font.tables["loca"]
	start, end := 0, 0
	var errStart, errEnd error
	if font.locaLong {
		start, errStart = u32(loca, glyph*4)
		end, errEnd = u32(loca, glyph*4+4)
	} else {
		start, errStart = u16(loca, glyph*2)
		end, errEnd = u16(loca, glyph*2+2)
		start, end = start*2, end*2
	}
	if errStart != nil || errEnd != nil || end < start {
		return nil, errGlyph
	}
	return bytesAt(font.tables["glyf"], start, end-start)
}

func componentsOf(data []byte) ([]int, error) {
	if len(data) < 10 || int16(binary.BigEndian.Uint16(data)) >= 0 {
		return nil, nil
	}
	components := []int{}
	offset := 10
	for range componentCountMax {
		flags, errFlags := u16(data, offset)
		glyph, errIndex := u16(data, offset+2)
		if errFlags != nil || errIndex != nil {
			return nil, errGlyph
		}
		components = append(components, glyph)
		offset += 4 + 2
		if flags&componentWords != 0 {
			offset += 2
		}
		switch {
		case flags&componentScale != 0:
			offset += 2
		case flags&componentScaleXY != 0:
			offset += 4
		case flags&componentTwoByTwo != 0:
			offset += 8
		}
		if flags&componentMore == 0 {
			return components, nil
		}
	}
	return nil, errGlyph
}

func (font Font) glyphsClosed(glyphs []uint16) (map[int]bool, error) {
	kept := map[int]bool{0: true}
	pending := []int{0}
	for _, glyph := range glyphs {
		if int(glyph) < font.GlyphCount && !kept[int(glyph)] {
			kept[int(glyph)] = true
			pending = append(pending, int(glyph))
		}
	}
	for steps := 0; steps < font.GlyphCount && len(pending) > 0; steps++ {
		glyph := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		data, err := font.glyphData(glyph)
		if err != nil {
			return nil, err
		}
		components, err := componentsOf(data)
		if err != nil {
			return nil, err
		}
		for _, component := range components {
			if component >= font.GlyphCount {
				return nil, errGlyph
			}
			if !kept[component] {
				kept[component] = true
				pending = append(pending, component)
			}
		}
	}
	assert.That(len(pending) == 0, "every component is visited")
	return kept, nil
}

func paddingOf(length int) int {
	return (4 - length%4) % 4
}

func padded(data []byte) []byte {
	result := make([]byte, len(data), len(data)+paddingOf(len(data)))
	copy(result, data)
	for range paddingOf(len(data)) {
		result = append(result, 0)
	}
	assert.That(len(result)%4 == 0, "a padded table fills whole words")
	return result
}

func checksum(data []byte) uint32 {
	sum := uint32(0)
	words := padded(data)
	for offset := 0; offset < len(words); offset += 4 {
		sum += binary.BigEndian.Uint32(words[offset:])
	}
	return sum
}

func (font Font) Subset(glyphs []uint16) ([]byte, error) {
	kept, err := font.glyphsClosed(glyphs)
	if err != nil {
		return nil, err
	}
	glyf := []byte{}
	loca := make([]byte, 0, (font.GlyphCount+1)*4)
	for glyph := range font.GlyphCount {
		loca = binary.BigEndian.AppendUint32(loca, uint32(len(glyf)))
		if !kept[glyph] {
			continue
		}
		data, err := font.glyphData(glyph)
		if err != nil {
			return nil, err
		}
		glyf = append(glyf, data...)
		for range paddingOf(len(data)) {
			glyf = append(glyf, 0)
		}
	}
	loca = binary.BigEndian.AppendUint32(loca, uint32(len(glyf)))
	head := slices.Clone(font.tables["head"])
	if len(head) < headLocaFormatField+2 {
		return nil, errTruncated
	}
	binary.BigEndian.PutUint32(head[headChecksumOffset:], 0)
	binary.BigEndian.PutUint16(head[headLocaFormatField:], 1)
	replaced := map[string][]byte{"glyf": glyf, "loca": loca, "head": head}
	tables := map[string][]byte{}
	for _, tag := range subsetTables {
		if table, ok := replaced[tag]; ok {
			tables[tag] = table
		} else if table, ok := font.tables[tag]; ok {
			tables[tag] = table
		}
	}
	return fileAssemble(tables), nil
}

func fileAssemble(tables map[string][]byte) []byte {
	tags := slices.Sorted(maps.Keys(tables))
	count := len(tags)
	power := 1
	exponent := 0
	for steps := 0; steps < 16 && power*2 <= count; steps++ {
		power *= 2
		exponent++
	}
	header := binary.BigEndian.AppendUint32(nil, 0x00010000)
	for _, value := range []int{count, power * 16, exponent, count*16 - power*16} {
		header = binary.BigEndian.AppendUint16(header, uint16(value))
	}
	offset := tableDirectory + count*tableRecordBytes
	body := []byte{}
	headOffset := 0
	for _, tag := range tags {
		table := tables[tag]
		header = append(header, tag...)
		header = binary.BigEndian.AppendUint32(header, checksum(table))
		header = binary.BigEndian.AppendUint32(header, uint32(offset+len(body)))
		header = binary.BigEndian.AppendUint32(header, uint32(len(table)))
		if tag == "head" {
			headOffset = offset + len(body)
		}
		body = append(body, padded(table)...)
	}
	assert.That(len(header) == offset, "the table directory has one record per table")
	assert.That(headOffset > 0, "a font file has a head table")
	file := append(header, body...)
	binary.BigEndian.PutUint32(file[headOffset+headChecksumOffset:], checksumMagic-checksum(file))
	return file
}
