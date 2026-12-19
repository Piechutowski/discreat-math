package fonts

import (
	"strings"
	"testing"
)

func TestEveryPolishLetterIsAPoppinsGlyphInEveryTextFace(t *testing.T) {
	letters := "aąbcćdeęfghijklłmnńoópqrsśtuvwxyzźżAĄBCĆDEĘFGHIJKLŁMNŃOÓPQRSŚTUVWXYZŹŻ„”–—…"
	for face := FaceRegular; face < FaceSymbol; face++ {
		for _, letter := range letters {
			glyph, ok := GlyphFind(face, letter)
			if !ok || glyph.Face != face || glyph.Width <= 0 || len(glyph.Bytes()) != 2 {
				t.Fatalf("face %s, letter %q: glyph %v, found %v", FaceName(face), letter, glyph, ok)
			}
		}
	}
}

func TestGreekAndLogicComeFromSymbolInOneByte(t *testing.T) {
	for _, character := range "αβπΣ∀∃∧∨→⇔∈∅" {
		glyph, ok := GlyphFind(FaceItalic, character)
		if !ok || glyph.Face != FaceSymbol || len(glyph.Bytes()) != 1 {
			t.Fatalf("%q maps to %v, found %v", character, glyph, ok)
		}
	}
}

func TestAProgramHasWidthsAndAUnicodeMapForItsGlyphs(t *testing.T) {
	codes := []uint16{}
	for _, character := range "Zażółć" {
		glyph, _ := GlyphFind(FaceBold, character)
		codes = append(codes, glyph.Code, glyph.Code)
	}
	program, err := ProgramBuild(FaceBold, codes)
	if err != nil {
		t.Fatalf("the program does not build: %v", err)
	}
	if len(program.Widths) != 6 || !strings.HasSuffix(program.Name, "+Poppins-Bold") || len(program.Name) != 19 {
		t.Fatalf("the program has %d widths and the name %q", len(program.Widths), program.Name)
	}
	unicode := string(program.Unicode)
	if !strings.Contains(unicode, "<017C>") || !strings.Contains(unicode, "6 beginbfchar") {
		t.Fatalf("the unicode map lacks ż:\n%s", program.Unicode)
	}
	if program.Ascent <= 0 || program.Descent >= 0 || program.CapHeight <= 0 || program.StemV != stemBold {
		t.Fatalf("the program has odd metrics: %+v", program)
	}
}
