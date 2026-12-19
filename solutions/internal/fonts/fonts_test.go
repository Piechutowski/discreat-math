package fonts

import "testing"

func TestEveryPolishLetterIsAGlyphOrACompositeInEveryTextFace(t *testing.T) {
	letters := "aąbcćdeęfghijklłmnńoópqrsśtuvwxyzźżAĄBCĆDEĘFGHIJKLŁMNŃOÓPQRSŚTUVWXYZŹŻ"
	for face := FaceRegular; face < FaceSymbol; face++ {
		for _, letter := range letters {
			_, glyph := GlyphFind(face, letter)
			_, composite := CompositeFind(face, letter)
			if glyph == composite {
				t.Fatalf(
					"face %s, letter %q: glyph %v, composite %v, want exactly one",
					FaceName(face),
					letter,
					glyph,
					composite,
				)
			}
		}
	}
}

func TestEveryCompositeIsBuiltFromGlyphsOfItsFace(t *testing.T) {
	for face := FaceRegular; face < FaceSymbol; face++ {
		for _, entry := range compositeEntries {
			composite, ok := CompositeFind(face, entry.character)
			if !ok {
				t.Fatalf("face %s has no composite for %q", FaceName(face), entry.character)
			}
			base, okBase := GlyphFind(face, entry.base)
			accent, okAccent := GlyphFind(face, entry.accent)
			if !okBase || !okAccent || composite.Base != base || composite.Accent != accent {
				t.Fatalf(
					"face %s, letter %q: the composite does not use its own glyphs",
					FaceName(face),
					entry.character,
				)
			}
		}
	}
}
