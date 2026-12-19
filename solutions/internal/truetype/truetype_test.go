package truetype_test

import (
	"os"
	"testing"

	"github.com/Piechutowski/discreat-math/solutions/internal/truetype"
)

var facePaths = []string{
	"../fonts/poppins/Poppins-Regular.ttf",
	"../fonts/poppins/Poppins-Bold.ttf",
	"../fonts/poppins/Poppins-Italic.ttf",
	"../fonts/poppins/Poppins-BoldItalic.ttf",
}

func fontLoad(t *testing.T, path string) truetype.Font {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s does not read: %v", path, err)
	}
	font, err := truetype.Parse(data)
	if err != nil {
		t.Fatalf("%s does not parse: %v", path, err)
	}
	return font
}

func TestEveryFaceHasEveryPolishLetterWithAWidth(t *testing.T) {
	letters := "aąbcćdeęfghijklłmnńoópqrsśtuvwxyzźżAĄBCĆDEĘFGHIJKLŁMNŃOÓPQRSŚTUVWXYZŹŻ0123456789 .,;:!?()[]{}"
	for _, path := range facePaths {
		font := fontLoad(t, path)
		for _, letter := range letters {
			glyph, ok := font.GlyphOf(letter)
			if !ok {
				t.Fatalf("%s lacks %q", path, letter)
			}
			if letter != ' ' && font.Advance(glyph) == 0 {
				t.Fatalf("%s has no width for %q", path, letter)
			}
		}
	}
}

func TestASubsetParsesAndKeepsItsGlyphsAndWidths(t *testing.T) {
	data, err := os.ReadFile(facePaths[0])
	if err != nil {
		t.Fatalf("the font does not read: %v", err)
	}
	font := fontLoad(t, facePaths[0])
	text := "Zażółć gęślą jaźń"
	glyphs := []uint16{}
	for _, letter := range text {
		glyph, _ := font.GlyphOf(letter)
		glyphs = append(glyphs, glyph)
	}
	program, err := font.Subset(glyphs)
	if err != nil {
		t.Fatalf("the subset fails: %v", err)
	}
	if len(program)*2 >= len(data) {
		t.Fatalf("the subset has %d bytes, the font %d", len(program), len(data))
	}
	subset, err := truetype.Parse(program)
	if err != nil {
		t.Fatalf("the subset does not parse: %v", err)
	}
	if subset.GlyphCount != font.GlyphCount || subset.UnitsPerEm != font.UnitsPerEm {
		t.Fatalf("the subset changed the glyph count or the units")
	}
	for _, letter := range text {
		glyph, _ := font.GlyphOf(letter)
		same, ok := subset.GlyphOf(letter)
		if !ok || same != glyph || subset.Advance(same) != font.Advance(glyph) {
			t.Fatalf("the subset lost %q", letter)
		}
	}
}
