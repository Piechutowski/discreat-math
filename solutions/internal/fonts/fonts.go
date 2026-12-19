package fonts

import (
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

	unitsPerEm = 1000
)

type Glyph struct {
	Face  Face
	Code  byte
	Width float64
}

type Difference struct {
	Code byte
	Name string
}

type latinEntry struct {
	character    rune
	code         byte
	name         string
	widthRegular uint16
	widthBold    uint16
}

type symbolEntry struct {
	character rune
	code      byte
	width     uint16
}

var (
	latinByRune  = latinIndex()
	symbolByRune = symbolIndex()
)

func FaceName(face Face) string {
	switch face {
	case FaceRegular:
		return "Helvetica"
	case FaceBold:
		return "Helvetica-Bold"
	case FaceItalic:
		return "Helvetica-Oblique"
	case FaceBoldItalic:
		return "Helvetica-BoldOblique"
	case FaceSymbol:
		return "Symbol"
	}
	assert.Fail("unknown face %d", face)
	return ""
}

func GlyphFind(face Face, character rune) (Glyph, bool) {
	assert.That(face < FaceCount, "face must be known")
	if face != FaceSymbol {
		entry, ok := latinByRune[character]
		if ok {
			return Glyph{Face: face, Code: entry.code, Width: latinWidth(entry, face)}, true
		}
	}
	entry, ok := symbolByRune[character]
	if !ok {
		return Glyph{}, false
	}
	glyph := Glyph{Face: FaceSymbol, Code: entry.code, Width: float64(entry.width) / unitsPerEm}
	assert.That(glyph.Width > 0, "symbol glyph must have a width")
	return glyph, true
}

func latinWidth(entry latinEntry, face Face) float64 {
	assert.That(face != FaceSymbol, "latin width needs a latin face")
	assert.That(entry.widthRegular > 0, "latin glyph must have a width")
	if face == FaceBold || face == FaceBoldItalic {
		return float64(entry.widthBold) / unitsPerEm
	}
	return float64(entry.widthRegular) / unitsPerEm
}

func Widths(face Face) [CodeCount]uint16 {
	assert.That(face < FaceCount, "face must be known")
	widths := [CodeCount]uint16{}
	if face == FaceSymbol {
		for _, entry := range symbolEntries {
			widths[int(entry.code)-CodeFirst] = entry.width
		}
		return widths
	}
	bold := face == FaceBold || face == FaceBoldItalic
	for _, entry := range latinEntries() {
		width := entry.widthRegular
		if bold {
			width = entry.widthBold
		}
		widths[int(entry.code)-CodeFirst] = width
	}
	assert.That(widths[0] > 0, "space must have a width")
	return widths
}

func Differences() []Difference {
	differences := []Difference{}
	for _, entry := range latinEntries() {
		if entry.name != "" {
			differences = append(differences, Difference{Code: entry.code, Name: entry.name})
		}
	}
	assert.That(len(differences) > 0, "the encoding must differ from its base")
	return differences
}

func latinIndex() map[rune]latinEntry {
	entries := latinEntries()
	index := make(map[rune]latinEntry, len(entries))
	codes := map[byte]bool{}
	for _, entry := range entries {
		assert.That(!codes[entry.code], "latin codes must be unique")
		codes[entry.code] = true
		index[entry.character] = entry
	}
	assert.That(len(index) == len(entries), "latin runes must be unique")
	return index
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

func latinEntries() []latinEntry {
	entries := make([]latinEntry, 0, len(asciiWidthsRegular)+len(latinExtra))
	for index := range asciiWidthsRegular {
		code := byte(CodeFirst + index)
		entries = append(entries, latinEntry{
			character:    rune(code),
			code:         code,
			widthRegular: asciiWidthsRegular[index],
			widthBold:    asciiWidthsBold[index],
		})
	}
	entries = append(entries, latinExtra...)
	assert.That(len(entries) <= CodeCount, "latin entries must fit the code range")
	return entries
}

var asciiWidthsRegular = [95]uint16{
	278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278,
	556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 278, 278, 584, 584, 584, 556,
	1015, 667, 667, 722, 722, 667, 611, 778, 722, 278, 500, 667, 556, 833, 722, 778,
	667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 278, 278, 278, 469, 556,
	333, 556, 556, 500, 556, 556, 278, 556, 556, 222, 222, 500, 222, 833, 556, 556,
	556, 556, 333, 500, 278, 556, 500, 722, 500, 500, 500, 334, 260, 334, 584,
}

var asciiWidthsBold = [95]uint16{
	278, 333, 474, 556, 556, 889, 722, 238, 333, 333, 389, 584, 278, 333, 278, 278,
	556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 333, 333, 584, 584, 584, 611,
	975, 722, 722, 722, 722, 667, 611, 778, 722, 278, 556, 722, 611, 833, 722, 778,
	667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 333, 278, 333, 584, 556,
	333, 556, 611, 556, 611, 556, 333, 611, 611, 278, 278, 556, 278, 889, 611, 611,
	611, 611, 389, 556, 333, 611, 556, 778, 556, 556, 500, 389, 280, 389, 584,
}

var latinExtra = []latinEntry{
	{character: '„', code: 0x84, widthRegular: 333, widthBold: 500},
	{character: '…', code: 0x85, widthRegular: 1000, widthBold: 1000},
	{character: '“', code: 0x93, widthRegular: 333, widthBold: 500},
	{character: '”', code: 0x94, widthRegular: 333, widthBold: 500},
	{character: '•', code: 0x95, widthRegular: 350, widthBold: 350},
	{character: '§', code: 0xA7, widthRegular: 556, widthBold: 556},
	{character: '°', code: 0xB0, widthRegular: 400, widthBold: 400},
	{character: '±', code: 0xB1, widthRegular: 584, widthBold: 584},
	{character: '·', code: 0xB7, widthRegular: 278, widthBold: 278},
	{character: 'Ó', code: 0xD3, widthRegular: 778, widthBold: 778},
	{character: '×', code: 0xD7, widthRegular: 584, widthBold: 584},
	{character: 'ó', code: 0xF3, widthRegular: 556, widthBold: 611},
	{character: '´', code: 0xB4, widthRegular: 333, widthBold: 333},
	{character: '˛', code: 0xC0, name: "ogonek", widthRegular: 333, widthBold: 333},
	{character: '˙', code: 0xC1, name: "dotaccent", widthRegular: 333, widthBold: 333},
	{character: 'Ł', code: 0xC3, name: "Lslash", widthRegular: 556, widthBold: 611},
	{character: '−', code: 0xC8, name: "minus", widthRegular: 584, widthBold: 584},
	{character: 'ł', code: 0xE3, name: "lslash", widthRegular: 222, widthBold: 278},
	{character: '‚', code: 0x82, widthRegular: 222, widthBold: 278},
	{character: '‘', code: 0x91, widthRegular: 222, widthBold: 278},
	{character: '’', code: 0x92, widthRegular: 222, widthBold: 278},
	{character: '–', code: 0x96, widthRegular: 556, widthBold: 556},
	{character: '—', code: 0x97, widthRegular: 1000, widthBold: 1000},
	{character: '€', code: 0x80, widthRegular: 556, widthBold: 556},
	{character: '™', code: 0x99, widthRegular: 1000, widthBold: 1000},
	{character: '«', code: 0xAB, widthRegular: 556, widthBold: 556},
	{character: '»', code: 0xBB, widthRegular: 556, widthBold: 556},
	{character: '©', code: 0xA9, widthRegular: 737, widthBold: 737},
	{character: '®', code: 0xAE, widthRegular: 737, widthBold: 737},
	{character: '¹', code: 0xB9, widthRegular: 333, widthBold: 333},
	{character: '²', code: 0xB2, widthRegular: 333, widthBold: 333},
	{character: '³', code: 0xB3, widthRegular: 333, widthBold: 333},
	{character: '½', code: 0xBD, widthRegular: 834, widthBold: 834},
	{character: 'é', code: 0xE9, widthRegular: 556, widthBold: 556},
	{character: 'É', code: 0xC9, widthRegular: 667, widthBold: 667},
	{character: 'ä', code: 0xE4, widthRegular: 556, widthBold: 556},
	{character: 'ö', code: 0xF6, widthRegular: 556, widthBold: 611},
	{character: 'ü', code: 0xFC, widthRegular: 556, widthBold: 611},
	{character: 'ß', code: 0xDF, widthRegular: 611, widthBold: 611},
}

const (
	accentRaise = 0.218
	ogonekShift = 0.03
	obliqueRate = 0.2126
)

type compositeEntry struct {
	character rune
	base      rune
	accent    rune
	right     bool
	raised    bool
}

var compositeEntries = []compositeEntry{
	{'ą', 'a', '˛', true, false}, {'ę', 'e', '˛', true, false},
	{'ć', 'c', '´', false, false}, {'ń', 'n', '´', false, false},
	{'ś', 's', '´', false, false}, {'ź', 'z', '´', false, false},
	{'ż', 'z', '˙', false, false},
	{'Ą', 'A', '˛', true, false}, {'Ę', 'E', '˛', true, false},
	{'Ć', 'C', '´', false, true}, {'Ń', 'N', '´', false, true},
	{'Ś', 'S', '´', false, true}, {'Ź', 'Z', '´', false, true},
	{'Ż', 'Z', '˙', false, true},
}

var compositeByRune = compositeIndex()

type Composite struct {
	Base    Glyph
	Accent  Glyph
	OffsetX float64
	OffsetY float64
}

func compositeIndex() map[rune]compositeEntry {
	index := make(map[rune]compositeEntry, len(compositeEntries))
	for _, entry := range compositeEntries {
		_, baseKnown := latinByRune[entry.base]
		_, accentKnown := latinByRune[entry.accent]
		assert.That(baseKnown, "a composite base must be a latin glyph")
		assert.That(accentKnown, "a composite accent must be a latin glyph")
		index[entry.character] = entry
	}
	return index
}

func CompositeFind(face Face, character rune) (Composite, bool) {
	assert.That(face < FaceCount, "face must be known")
	entry, ok := compositeByRune[character]
	if !ok || face == FaceSymbol {
		return Composite{}, false
	}
	base, baseOk := GlyphFind(face, entry.base)
	accent, accentOk := GlyphFind(face, entry.accent)
	assert.That(baseOk, "a composite base has a glyph")
	assert.That(accentOk, "a composite accent has a glyph")
	composite := Composite{Base: base, Accent: accent, OffsetX: (base.Width - accent.Width) / 2}
	if entry.right {
		composite.OffsetX = base.Width - accent.Width + ogonekShift
	}
	if entry.raised {
		composite.OffsetY = accentRaise
	}
	if face == FaceItalic || face == FaceBoldItalic {
		composite.OffsetX += composite.OffsetY * obliqueRate
	}
	return composite, true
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
