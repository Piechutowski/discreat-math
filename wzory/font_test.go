package main

import (
	"encoding/binary"
	"errors"
	"slices"
	"testing"

	"github.com/Piechutowski/volt/assert"
	"github.com/Piechutowski/volt/checked"
)

const fontSyntheticName = "Synthetic"

func bigEndianAppend16(data []byte, value int) []byte {
	converted, ok := checked.Convert[uint16](value)
	assert.That(ok, "value must fit 16 bits")
	return binary.BigEndian.AppendUint16(data, converted)
}

func bigEndianAppendSigned16(data []byte, value int) []byte {
	assert.That(value >= -1<<15, "value must fit a signed 16-bit field")
	if value < 0 {
		value += 1 << 16
	}
	return bigEndianAppend16(data, value)
}

func bigEndianAppend32(data []byte, value int) []byte {
	converted, ok := checked.Convert[uint32](value)
	assert.That(ok, "value must fit 32 bits")
	return binary.BigEndian.AppendUint32(data, converted)
}

func fontSynthetic() []byte {
	tables := []struct {
		tag  string
		data []byte
	}{
		{"cmap", fontSyntheticMap()},
		{"head", fontSyntheticHeader()},
		{"hhea", fontSyntheticHorizontal()},
		{"hmtx", bigEndianAppend16(bigEndianAppend16(bigEndianAppend16(bigEndianAppend16(nil, 500), 0), 600), 0)},
		{"maxp", bigEndianAppend16(bigEndianAppend32(nil, 0x00005000), 3)},
		{"name", fontSyntheticNameTable()},
	}
	data := bigEndianAppend32(nil, fontVersionTrueType)
	data = bigEndianAppend16(data, len(tables))
	data = append(data, make([]byte, 6)...)
	offset := 12 + 16*len(tables)
	for _, table := range tables {
		data = append(data, table.tag...)
		data = bigEndianAppend32(data, 0)
		data = bigEndianAppend32(data, offset)
		data = bigEndianAppend32(data, len(table.data))
		offset += len(table.data)
	}
	for _, table := range tables {
		data = append(data, table.data...)
	}
	assert.That(len(data) == offset, "every table must follow the directory")
	return data
}

func fontSyntheticHeader() []byte {
	data := bigEndianAppend32(nil, 0x00010000)
	data = bigEndianAppend32(data, 0x00010000)
	data = bigEndianAppend32(data, 0)
	data = bigEndianAppend32(data, fontHeaderMagic)
	data = bigEndianAppend16(data, 0)
	data = bigEndianAppend16(data, 1000)
	data = append(data, make([]byte, 16)...)
	data = bigEndianAppendSigned16(data, 0)
	data = bigEndianAppendSigned16(data, -200)
	data = bigEndianAppendSigned16(data, 1000)
	data = bigEndianAppendSigned16(data, 800)
	data = append(data, make([]byte, fontHeaderBytesMin-len(data))...)
	assert.That(len(data) == fontHeaderBytesMin, "head must have its minimum length")
	return data
}

func fontSyntheticHorizontal() []byte {
	data := bigEndianAppend32(nil, 0x00010000)
	data = bigEndianAppendSigned16(data, 800)
	data = bigEndianAppendSigned16(data, -200)
	data = append(data, make([]byte, 34-len(data))...)
	data = bigEndianAppend16(data, 2)
	assert.That(len(data) == fontHorizontalBytesMin, "hhea must have its minimum length")
	return data
}

func fontSyntheticMap() []byte {
	segments := []struct {
		end         int
		start       int
		delta       int
		rangeOffset int
	}{
		{end: 0x42, start: 0x41, delta: 1 - 0x41 + 1<<16, rangeOffset: 0},
		{end: 0x61, start: 0x61, delta: 0, rangeOffset: 4},
		{end: 0xFFFF, start: 0xFFFF, delta: 1, rangeOffset: 0},
	}
	data := bigEndianAppend16(nil, 0)
	data = bigEndianAppend16(data, 1)
	data = bigEndianAppend16(bigEndianAppend16(data, 3), 1)
	data = bigEndianAppend32(data, 12)
	data = bigEndianAppend16(data, 4)
	data = bigEndianAppend16(data, 16+8*len(segments)+2)
	data = bigEndianAppend16(data, 0)
	data = bigEndianAppend16(data, 2*len(segments))
	data = append(data, make([]byte, 6)...)
	for _, segment := range segments {
		data = bigEndianAppend16(data, segment.end)
	}
	data = bigEndianAppend16(data, 0)
	for _, segment := range segments {
		data = bigEndianAppend16(data, segment.start)
	}
	for _, segment := range segments {
		data = bigEndianAppend16(data, segment.delta)
	}
	for _, segment := range segments {
		data = bigEndianAppend16(data, segment.rangeOffset)
	}
	data = bigEndianAppend16(data, 2)
	assert.That(len(data) == 12+16+8*len(segments)+2, "the map must hold every segment and one glyph")
	return data
}

func fontSyntheticNameTable() []byte {
	raw := []byte{}
	for _, character := range []byte(fontSyntheticName) {
		raw = append(raw, 0, character)
	}
	data := bigEndianAppend16(nil, 0)
	data = bigEndianAppend16(data, 1)
	data = bigEndianAppend16(data, 6+12)
	data = bigEndianAppend16(bigEndianAppend16(data, 3), 1)
	data = bigEndianAppend16(data, 0x409)
	data = bigEndianAppend16(data, fontNamePostScript)
	data = bigEndianAppend16(data, len(raw))
	data = bigEndianAppend16(data, 0)
	return append(data, raw...)
}

func fontRecordOffset(data []byte, tag string) int {
	count := int(binary.BigEndian.Uint16(data[4:]))
	for index := range count {
		record := 12 + 16*index
		if string(data[record:record+4]) == tag {
			return record
		}
	}
	assert.Fail("the synthetic font has no table %q", tag)
	return 0
}

func fontTableOffset(data []byte, tag string) int {
	record := fontRecordOffset(data, tag)
	offset := int(binary.BigEndian.Uint32(data[record+8:]))
	assert.That(offset < len(data), "a table must start inside the font")
	return offset
}

func fontChanged(change func(data []byte) []byte) []byte {
	return change(fontSynthetic())
}

func fontPut16(data []byte, at int, value int) []byte {
	converted, ok := checked.Convert[uint16](value)
	assert.That(ok, "value must fit 16 bits")
	binary.BigEndian.PutUint16(data[at:], converted)
	return data
}

func fontPut32(data []byte, at int, value int) []byte {
	converted, ok := checked.Convert[uint32](value)
	assert.That(ok, "value must fit 32 bits")
	binary.BigEndian.PutUint32(data[at:], converted)
	return data
}

func TestFontParseReadsMetricsMapAndName(t *testing.T) {
	face, err := fontParse(fontSynthetic())
	if err != nil {
		t.Fatalf("fontParse: %v", err)
	}
	if face.name != fontSyntheticName || face.unitsPerEm != 1000 || face.ascent != 800 || face.descent != -200 {
		t.Fatalf(
			"fontParse = name %q, units %d, ascent %d, descent %d",
			face.name, face.unitsPerEm, face.ascent, face.descent,
		)
	}
	if face.box != [4]int16{0, -200, 1000, 800} {
		t.Fatalf("box = %v", face.box)
	}
	if !slices.Equal(face.advances, []uint16{500, 600, 600}) {
		t.Fatalf("advances = %v, want the last metric repeated", face.advances)
	}
	cases := []struct {
		name      string
		character rune
		glyph     uint16
		found     bool
	}{
		{"a code shifted by its delta", 'A', 1, true},
		{"the end of a delta segment", 'B', 2, true},
		{"a code read through the glyph array", 'a', 2, true},
		{"a code between segments", 'C', 0, false},
		{"a code below the first segment", '@', 0, false},
		{"the closing segment maps to glyph zero", 0xFFFF, 0, false},
		{"a code past the Basic Multilingual Plane", 0x1F600, 0, false},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			glyph, found := glyphFind(face, item.character)
			if glyph != item.glyph || found != item.found {
				t.Fatalf("glyphFind(%U) = %d, %v, want %d, %v", item.character, glyph, found, item.glyph, item.found)
			}
		})
	}
}

func TestFontParseRejectsADamagedDirectory(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		err  error
	}{
		{"shorter than a directory header", fontSynthetic()[:11], errFontShort},
		{"a directory cut short", fontSynthetic()[:12+16*6-1], errFontShort},
		{"the signature of a CFF font", fontChanged(func(data []byte) []byte {
			return append([]byte("OTTO"), data[4:]...)
		}), errFontNotTrueType},
		{"more tables than fontTableCountMax", fontChanged(func(data []byte) []byte {
			return fontPut16(data, 4, fontTableCountMax+1)
		}), errFontTablesTooMany},
		{"a table that starts past the end", fontChanged(func(data []byte) []byte {
			return fontPut32(data, fontRecordOffset(data, "name")+8, len(data)+1)
		}), errFontTableOutside},
		{"a table that ends past the end", fontChanged(func(data []byte) []byte {
			return fontPut32(data, fontRecordOffset(data, "name")+12, len(data))
		}), errFontTableOutside},
		{"a missing head table", fontChanged(func(data []byte) []byte {
			copy(data[fontRecordOffset(data, "head"):], "heaX")
			return data
		}), errFontTableMissing},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			_, err := fontParse(item.data)
			if !errors.Is(err, item.err) {
				t.Fatalf("fontParse error = %v, want %v", err, item.err)
			}
		})
	}
}

func TestFontParseRejectsDamagedTables(t *testing.T) {
	change := func(tag string, at int, value int) []byte {
		return fontChanged(func(data []byte) []byte {
			return fontPut16(data, fontTableOffset(data, tag)+at, value)
		})
	}
	cases := []struct {
		name string
		data []byte
		err  error
	}{
		{"a broken head magic number", change("head", 12, 0), errFontHeader},
		{"unitsPerEm below fontUnitsPerEmMin", change("head", 18, fontUnitsPerEmMin-1), errFontHeader},
		{"unitsPerEm above fontUnitsPerEmMax", change("head", 18, fontUnitsPerEmMax+1), errFontHeader},
		{"a box whose left edge passes its right", change("head", 36, 2000), errFontHeader},
		{"no horizontal metrics", change("hhea", 34, 0), errFontMetrics},
		{"more metrics than glyphs", change("hhea", 34, 4), errFontMetrics},
		{"an ascent below the descent", change("hhea", 4, 0xFF00), errFontMetrics},
		{"no Unicode encoding", change("cmap", 4, 1), errFontMapMissing},
		{"a map that starts past its table", change("cmap", 10, 1000), errFontMapInvalid},
		{"an odd segment count", change("cmap", 12+6, 5), errFontMapMissing},
		{"no PostScript name", change("name", 12, 5), errFontNameMissing},
		{"a name with a delimiter", change("name", 18+8, '/'), errFontNameMissing},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			_, err := fontParse(item.data)
			if !errors.Is(err, item.err) {
				t.Fatalf("fontParse error = %v, want %v", err, item.err)
			}
		})
	}
}

func TestFontParseAcceptsUnitsPerEmAtItsLimits(t *testing.T) {
	for _, units := range []int{fontUnitsPerEmMin, fontUnitsPerEmMax} {
		data := fontChanged(func(data []byte) []byte {
			return fontPut16(data, fontTableOffset(data, "head")+18, units)
		})
		face, err := fontParse(data)
		if err != nil {
			t.Fatalf("fontParse with unitsPerEm %d: %v", units, err)
		}
		if int(face.unitsPerEm) != units {
			t.Fatalf("unitsPerEm = %d, want %d", face.unitsPerEm, units)
		}
	}
}

func TestFontParseReadsTheDefaultFaces(t *testing.T) {
	faces := facesLoad(t)
	for index, name := range []string{"DejaVuSans", "DejaVuSans-Bold"} {
		if faces[index].name != name {
			t.Fatalf("face %d is named %q, want %q", index, faces[index].name, name)
		}
	}
}

func FuzzFontParse(f *testing.F) {
	f.Add(fontSynthetic())
	f.Add(fontSynthetic()[:40])
	f.Fuzz(func(t *testing.T, data []byte) {
		face, err := fontParse(data)
		if err != nil {
			return
		}
		for _, character := range []rune{0, ' ', 'A', 'a', 'ą', '∀', 0xFFFF} {
			glyph, found := glyphFind(face, character)
			if found && int(glyph) >= len(face.advances) {
				t.Fatalf("glyphFind(%U) = %d, past %d glyphs", character, glyph, len(face.advances))
			}
		}
		for _, value := range []int16{face.box[0], face.box[1], face.box[2], face.box[3], face.ascent, face.descent} {
			_ = fontScaled(face, value)
		}
	})
}
