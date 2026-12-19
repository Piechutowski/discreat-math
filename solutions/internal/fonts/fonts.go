package fonts

import (
	_ "embed"
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"slices"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/Piechutowski/discreat-math/solutions/internal/truetype"
	"github.com/Piechutowski/volt/assert"
)

type Face uint8

const (
	FaceRegular Face = iota
	FaceBold
	FaceItalic
	FaceBoldItalic
	FaceSymbol

	FaceCount
)

const (
	CodeFirst = 32
	CodeLast  = 255
	CodeCount = CodeLast - CodeFirst + 1

	symbolUnitsPerEm = 1000
	pdfUnitsPerEm    = 1000
	subsetTagLength  = 6
	flagSymbolic     = 4
	flagItalic       = 64
	stemRegular      = 80
	stemBold         = 140
)

var (
	//go:embed poppins/Poppins-Regular.ttf
	poppinsRegular []byte
	//go:embed poppins/Poppins-Bold.ttf
	poppinsBold []byte
	//go:embed poppins/Poppins-Italic.ttf
	poppinsItalic []byte
	//go:embed poppins/Poppins-BoldItalic.ttf
	poppinsBoldItalic []byte
)

type Glyph struct {
	Face  Face
	Code  uint16
	Width float64
}

type embeddedFace struct {
	font       truetype.Font
	characters map[uint16]rune
}

var (
	embeddedFaces = facesLoad()
	symbolByRune  = symbolIndex()
)

func facesLoad() [FaceSymbol]embeddedFace {
	faces := [FaceSymbol]embeddedFace{}
	for face, data := range [FaceSymbol][]byte{poppinsRegular, poppinsBold, poppinsItalic, poppinsBoldItalic} {
		font, err := truetype.Parse(data)
		assert.That(err == nil, "an embedded font parses")
		characters := map[uint16]rune{}
		for _, character := range font.Characters() {
			glyph, _ := font.GlyphOf(character)
			if _, seen := characters[glyph]; !seen {
				characters[glyph] = character
			}
		}
		faces[face] = embeddedFace{font: font, characters: characters}
	}
	return faces
}

func (face Face) Embedded() bool {
	assert.That(face < FaceCount, "face must be known")
	return face != FaceSymbol
}

func FaceName(face Face) string {
	names := [FaceCount]string{"Poppins-Regular", "Poppins-Bold", "Poppins-Italic", "Poppins-BoldItalic", "Symbol"}
	assert.That(face < FaceCount, "face must be known")
	return names[face]
}

func (glyph Glyph) Bytes() []byte {
	if glyph.Face.Embedded() {
		return binary.BigEndian.AppendUint16(nil, glyph.Code)
	}
	assert.That(glyph.Code >= CodeFirst && glyph.Code <= CodeLast, "a symbol code is one printable byte")
	return []byte{byte(glyph.Code)}
}

func CodeBytes(face Face) int {
	if face.Embedded() {
		return 2
	}
	return 1
}

func GlyphFind(face Face, character rune) (Glyph, bool) {
	assert.That(face < FaceCount, "face must be known")
	if face.Embedded() && !unicode.Is(unicode.Greek, character) {
		font := embeddedFaces[face].font
		if code, ok := font.GlyphOf(character); ok {
			width := float64(font.Advance(code)) / float64(font.UnitsPerEm)
			return Glyph{Face: face, Code: code, Width: width}, true
		}
	}
	entry, ok := symbolByRune[character]
	if !ok {
		return Glyph{}, false
	}
	glyph := Glyph{Face: FaceSymbol, Code: uint16(entry.code), Width: float64(entry.width) / symbolUnitsPerEm}
	assert.That(glyph.Width > 0, "symbol glyph must have a width")
	return glyph, true
}

func SymbolWidths() [CodeCount]uint16 {
	widths := [CodeCount]uint16{}
	listed := 0
	for _, entry := range symbolEntries {
		widths[int(entry.code)-CodeFirst] = entry.width
		listed++
	}
	assert.That(listed == len(symbolByRune), "every symbol has a width")
	return widths
}

type GlyphWidth struct {
	Code  uint16
	Width int
}

type Program struct {
	Name        string
	Data        []byte
	Widths      []GlyphWidth
	Unicode     []byte
	Ascent      int
	Descent     int
	CapHeight   int
	ItalicAngle float64
	Box         [4]int
	Flags       int
	StemV       int
}

func ProgramBuild(face Face, codes []uint16) (Program, error) {
	assert.That(face.Embedded(), "only an embedded face has a program")
	embedded := embeddedFaces[face]
	font := embedded.font
	sorted := slices.Compact(slices.Sorted(slices.Values(codes)))
	data, err := font.Subset(sorted)
	if err != nil {
		return Program{}, err
	}
	scale := func(value int) int { return value * pdfUnitsPerEm / font.UnitsPerEm }
	program := Program{
		Name:        subsetTag(face, sorted) + "+" + FaceName(face),
		Data:        data,
		Ascent:      scale(font.Ascender),
		Descent:     scale(font.Descender),
		CapHeight:   scale(font.CapHeight),
		ItalicAngle: font.ItalicAngle,
		Box:         [4]int{scale(font.Box[0]), scale(font.Box[1]), scale(font.Box[2]), scale(font.Box[3])},
		Flags:       flagSymbolic,
		StemV:       stemRegular,
	}
	if face == FaceItalic || face == FaceBoldItalic {
		program.Flags |= flagItalic
	}
	if face == FaceBold || face == FaceBoldItalic {
		program.StemV = stemBold
	}
	for _, code := range sorted {
		if int(code) < font.GlyphCount {
			program.Widths = append(program.Widths, GlyphWidth{Code: code, Width: scale(font.Advance(code))})
		}
	}
	program.Unicode = unicodeMap(embedded.characters, sorted)
	return program, nil
}

func subsetTag(face Face, codes []uint16) string {
	hash := fnv.New32a()
	hash.Write([]byte{byte(face)})
	for _, code := range codes {
		hash.Write(binary.BigEndian.AppendUint16(nil, code))
	}
	value := hash.Sum32()
	tag := make([]byte, 0, subsetTagLength)
	for range subsetTagLength {
		tag = append(tag, byte('A'+value%26))
		value /= 26
	}
	return string(tag)
}

func unicodeMap(characters map[uint16]rune, codes []uint16) []byte {
	lines := []string{}
	for _, code := range codes {
		character, ok := characters[code]
		if !ok {
			continue
		}
		units := []string{}
		for _, unit := range utf16.Encode([]rune{character}) {
			units = append(units, fmt.Sprintf("%04X", unit))
		}
		lines = append(lines, fmt.Sprintf("<%04X> <%s>", code, strings.Join(units, "")))
	}
	var builder strings.Builder
	builder.WriteString("/CIDInit /ProcSet findresource begin\n12 dict begin\nbegincmap\n")
	builder.WriteString("/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def\n")
	builder.WriteString("/CMapName /Adobe-Identity-UCS def\n/CMapType 2 def\n")
	builder.WriteString("1 begincodespacerange\n<0000> <FFFF>\nendcodespacerange\n")
	for start := 0; start < len(lines); start += 100 {
		chunk := lines[start:min(start+100, len(lines))]
		builder.WriteString(fmt.Sprintf("%d beginbfchar\n%s\nendbfchar\n", len(chunk), strings.Join(chunk, "\n")))
	}
	builder.WriteString("endcmap\nCMapName currentdict /CMap defineresource pop\nend\nend\n")
	return []byte(builder.String())
}

type symbolEntry struct {
	character rune
	code      byte
	width     uint16
}

func symbolIndex() map[rune]symbolEntry {
	index := make(map[rune]symbolEntry, len(symbolEntries))
	codes := map[byte]bool{}
	for _, entry := range symbolEntries {
		assert.That(int(entry.code) >= CodeFirst, "symbol code must be printable")
		assert.That(!codes[entry.code], "symbol codes must be unique")
		codes[entry.code] = true
		index[entry.character] = entry
	}
	assert.That(len(index) == len(symbolEntries), "symbol runes must be unique")
	return index
}

var symbolEntries = []symbolEntry{
	{'∀', 0x22, 713}, {'∃', 0x24, 549}, {'∗', 0x2A, 500}, {'≅', 0x40, 549},
	{'Δ', 0x44, 612}, {'Φ', 0x46, 763}, {'Γ', 0x47, 603}, {'Λ', 0x4C, 686},
	{'Π', 0x50, 768}, {'Θ', 0x51, 741}, {'Σ', 0x53, 592}, {'Ω', 0x57, 768},
	{'Ξ', 0x58, 645}, {'Ψ', 0x59, 795}, {'∴', 0x5C, 863}, {'⊥', 0x5E, 658},
	{'α', 0x61, 631}, {'β', 0x62, 549}, {'χ', 0x63, 549}, {'δ', 0x64, 494},
	{'ε', 0x65, 439}, {'φ', 0x66, 521}, {'γ', 0x67, 411}, {'η', 0x68, 603},
	{'ι', 0x69, 329}, {'κ', 0x6B, 549}, {'λ', 0x6C, 549}, {'μ', 0x6D, 576},
	{'ν', 0x6E, 521}, {'π', 0x70, 549}, {'θ', 0x71, 521}, {'ρ', 0x72, 549},
	{'σ', 0x73, 603}, {'τ', 0x74, 439}, {'υ', 0x75, 576}, {'ω', 0x77, 686},
	{'ξ', 0x78, 493}, {'ψ', 0x79, 686}, {'ζ', 0x7A, 494}, {'∼', 0x7E, 549},
	{'′', 0xA2, 247}, {'≤', 0xA3, 549}, {'∞', 0xA5, 713}, {'↔', 0xAB, 1042},
	{'←', 0xAC, 987}, {'↑', 0xAD, 603}, {'→', 0xAE, 987}, {'↓', 0xAF, 603},
	{'″', 0xB2, 411}, {'≥', 0xB3, 549}, {'∝', 0xB5, 713}, {'∂', 0xB6, 494},
	{'÷', 0xB8, 549}, {'≠', 0xB9, 549}, {'≡', 0xBA, 549}, {'≈', 0xBB, 549},
	{'⋯', 0xBC, 1000}, {'℘', 0xC3, 987}, {'⊗', 0xC4, 768}, {'⊕', 0xC5, 768},
	{'∅', 0xC6, 823}, {'∩', 0xC7, 768}, {'∪', 0xC8, 768}, {'⊃', 0xC9, 713},
	{'⊇', 0xCA, 713}, {'⊄', 0xCB, 713}, {'⊂', 0xCC, 713}, {'⊆', 0xCD, 713},
	{'∈', 0xCE, 713}, {'∉', 0xCF, 713}, {'∏', 0xD5, 823}, {'√', 0xD6, 549},
	{'⋅', 0xD7, 250}, {'¬', 0xD8, 713}, {'∧', 0xD9, 603}, {'∨', 0xDA, 603},
	{'⇔', 0xDB, 1042}, {'⇐', 0xDC, 987}, {'⇒', 0xDE, 987}, {'〈', 0xE1, 329},
	{'∑', 0xE5, 713}, {'〉', 0xF1, 329},
}
