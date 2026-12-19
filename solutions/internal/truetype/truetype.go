package truetype

import (
	"encoding/binary"
	"errors"
	"maps"
	"slices"

	"github.com/Piechutowski/volt/assert"
)

const (
	tableCountMax    = 64
	cmapRecordMax    = 64
	cmapSegmentMax   = 1 << 14
	cmapGroupMax     = 1 << 16
	glyphCountMax    = 1 << 16
	runeMax          = 0x10FFFF
	tableDirectory   = 12
	tableRecordBytes = 16
)

var (
	errTruncated = errors.New("plik fontu TrueType jest ucięty")
	errTable     = errors.New("w pliku fontu TrueType brakuje wymaganej tablicy")
	errCmap      = errors.New("font TrueType nie ma tablicy znaków Unicode")
	errGlyph     = errors.New("font TrueType ma nieprawidłowy glif")
)

type Font struct {
	data        []byte
	tables      map[string][]byte
	UnitsPerEm  int
	GlyphCount  int
	Ascender    int
	Descender   int
	CapHeight   int
	ItalicAngle float64
	Box         [4]int
	advances    []uint16
	characters  map[rune]uint16
	locaLong    bool
}

func bytesAt(data []byte, offset int, count int) ([]byte, error) {
	if offset < 0 || count < 0 || offset > len(data) || count > len(data)-offset {
		return nil, errTruncated
	}
	return data[offset : offset+count], nil
}

func u16(data []byte, offset int) (int, error) {
	field, err := bytesAt(data, offset, 2)
	if err != nil {
		return 0, err
	}
	return int(binary.BigEndian.Uint16(field)), nil
}

func i16(data []byte, offset int) (int, error) {
	value, err := u16(data, offset)
	return int(int16(uint16(value))), err
}

func u32(data []byte, offset int) (int, error) {
	field, err := bytesAt(data, offset, 4)
	if err != nil {
		return 0, err
	}
	return int(binary.BigEndian.Uint32(field)), nil
}

func tablesRead(data []byte) (map[string][]byte, error) {
	count, err := u16(data, 4)
	if err != nil {
		return nil, err
	}
	if count > tableCountMax {
		return nil, errTruncated
	}
	tables := map[string][]byte{}
	for index := range count {
		record, err := bytesAt(data, tableDirectory+index*tableRecordBytes, tableRecordBytes)
		if err != nil {
			return nil, err
		}
		offset := int(binary.BigEndian.Uint32(record[8:12]))
		length := int(binary.BigEndian.Uint32(record[12:16]))
		table, err := bytesAt(data, offset, length)
		if err != nil {
			return nil, err
		}
		tables[string(record[0:4])] = table
	}
	for _, tag := range []string{"head", "hhea", "hmtx", "maxp", "loca", "glyf", "cmap"} {
		if _, ok := tables[tag]; !ok {
			return nil, errTable
		}
	}
	return tables, nil
}

func Parse(data []byte) (Font, error) {
	tables, err := tablesRead(data)
	if err != nil {
		return Font{}, err
	}
	font := Font{data: data, tables: tables}
	head, hhea := tables["head"], tables["hhea"]
	fields := []struct {
		target *int
		table  []byte
		offset int
		signed bool
	}{
		{&font.UnitsPerEm, head, 18, false}, {&font.Box[0], head, 36, true}, {&font.Box[1], head, 38, true},
		{&font.Box[2], head, 40, true}, {&font.Box[3], head, 42, true},
		{&font.Ascender, hhea, 4, true}, {&font.Descender, hhea, 6, true}, {&font.GlyphCount, tables["maxp"], 4, false},
	}
	for _, field := range fields {
		value, err := u16(field.table, field.offset)
		if err != nil {
			return Font{}, err
		}
		if field.signed {
			value = int(int16(uint16(value)))
		}
		*field.target = value
	}
	locaFormat, err := i16(head, 50)
	if err != nil || font.UnitsPerEm == 0 || font.GlyphCount == 0 {
		return Font{}, errTruncated
	}
	font.locaLong = locaFormat == 1
	font.CapHeight, font.ItalicAngle = metricsExtra(tables, font.Ascender)
	if font.advances, err = advancesRead(tables, font.GlyphCount); err != nil {
		return Font{}, err
	}
	if font.characters, err = cmapRead(tables["cmap"]); err != nil {
		return Font{}, err
	}
	assert.That(len(font.advances) == font.GlyphCount, "every glyph has an advance")
	return font, nil
}

func metricsExtra(tables map[string][]byte, ascender int) (int, float64) {
	capHeight := ascender * 7 / 10
	if os2, ok := tables["OS/2"]; ok {
		version, err := u16(os2, 0)
		height, heightErr := i16(os2, 88)
		if err == nil && heightErr == nil && version >= 2 && height > 0 {
			capHeight = height
		}
	}
	angle := 0.0
	if post, ok := tables["post"]; ok {
		if fixed, err := u32(post, 4); err == nil {
			angle = float64(int32(uint32(fixed))) / 65536
		}
	}
	return capHeight, angle
}

func advancesRead(tables map[string][]byte, glyphCount int) ([]uint16, error) {
	metricCount, err := u16(tables["hhea"], 34)
	if err != nil {
		return nil, err
	}
	if metricCount == 0 || metricCount > glyphCount {
		return nil, errTruncated
	}
	metrics, err := bytesAt(tables["hmtx"], 0, metricCount*4)
	if err != nil {
		return nil, err
	}
	advances := make([]uint16, glyphCount)
	for glyph := range glyphCount {
		record := min(glyph, metricCount-1)
		advances[glyph] = binary.BigEndian.Uint16(metrics[record*4:])
	}
	return advances, nil
}

func cmapRead(cmap []byte) (map[rune]uint16, error) {
	count, err := u16(cmap, 2)
	if err != nil {
		return nil, err
	}
	best, bestRank := -1, 0
	for index := range min(count, cmapRecordMax) {
		platform, errPlatform := u16(cmap, 4+index*8)
		encoding, errEncoding := u16(cmap, 6+index*8)
		offset, errOffset := u32(cmap, 8+index*8)
		if errPlatform != nil || errEncoding != nil || errOffset != nil {
			return nil, errTruncated
		}
		rank := 0
		switch {
		case platform == 3 && encoding == 10:
			rank = 3
		case platform == 3 && encoding == 1:
			rank = 2
		case platform == 0:
			rank = 1
		}
		if rank > bestRank {
			best, bestRank = offset, rank
		}
	}
	if best < 0 {
		return nil, errCmap
	}
	format, err := u16(cmap, best)
	if err != nil {
		return nil, err
	}
	switch format {
	case 4:
		return cmapFormat4(cmap, best)
	case 12:
		return cmapFormat12(cmap, best)
	}
	return nil, errCmap
}

func cmapFormat4(cmap []byte, start int) (map[rune]uint16, error) {
	doubled, err := u16(cmap, start+6)
	if err != nil {
		return nil, err
	}
	segments := doubled / 2
	if segments == 0 || segments > cmapSegmentMax {
		return nil, errCmap
	}
	ends, starts := start+14, start+16+doubled
	deltas, ranges := starts+doubled, starts+2*doubled
	if _, err := bytesAt(cmap, ends, 4*doubled+2); err != nil {
		return nil, err
	}
	characters := map[rune]uint16{}
	for segment := range segments {
		end, _ := u16(cmap, ends+2*segment)
		first, _ := u16(cmap, starts+2*segment)
		delta, _ := u16(cmap, deltas+2*segment)
		rangeOffset, _ := u16(cmap, ranges+2*segment)
		for character := first; character <= end && character < 0xFFFF; character++ {
			glyph := (character + delta) & 0xFFFF
			if rangeOffset != 0 {
				indexed, err := u16(cmap, ranges+2*segment+rangeOffset+2*(character-first))
				if err != nil {
					return nil, err
				}
				glyph = 0
				if indexed != 0 {
					glyph = (indexed + delta) & 0xFFFF
				}
			}
			if glyph != 0 {
				characters[rune(character)] = uint16(glyph)
			}
		}
	}
	return characters, nil
}

func cmapFormat12(cmap []byte, start int) (map[rune]uint16, error) {
	groups, err := u32(cmap, start+12)
	if err != nil {
		return nil, err
	}
	if groups > cmapGroupMax {
		return nil, errCmap
	}
	characters := map[rune]uint16{}
	for group := range groups {
		first, errFirst := u32(cmap, start+16+group*12)
		last, errLast := u32(cmap, start+20+group*12)
		glyph, errGlyph := u32(cmap, start+24+group*12)
		if errFirst != nil || errLast != nil || errGlyph != nil {
			return nil, errTruncated
		}
		if first > last || last > runeMax || glyph+last-first >= glyphCountMax {
			return nil, errCmap
		}
		for character := first; character <= last; character++ {
			characters[rune(character)] = uint16(glyph + character - first)
		}
	}
	return characters, nil
}

func (font Font) GlyphOf(character rune) (uint16, bool) {
	glyph, ok := font.characters[character]
	if !ok || int(glyph) >= font.GlyphCount {
		return 0, false
	}
	return glyph, true
}

func (font Font) Advance(glyph uint16) int {
	assert.That(int(glyph) < len(font.advances), "a glyph is inside the font")
	return int(font.advances[glyph])
}

func (font Font) Characters() []rune {
	return slices.Sorted(maps.Keys(font.characters))
}
