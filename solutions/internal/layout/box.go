package layout

import (
	"fmt"

	"github.com/Piechutowski/discreat-math/solutions/internal/draw"
	"github.com/Piechutowski/discreat-math/solutions/internal/fonts"
	"github.com/Piechutowski/discreat-math/solutions/internal/markup"
	"github.com/Piechutowski/volt/assert"
)

const (
	textAscent  = 0.74
	textDescent = 0.22
	sizeMin     = 4.0
	sizeMax     = 40.0
)

type box struct {
	width   float64
	ascent  float64
	descent float64
	ops     []draw.Op
}

func textBox(content string, face fonts.Face, size float64, role draw.Role) (box, error) {
	assert.That(size >= sizeMin, "text size must not be tiny")
	assert.That(size <= sizeMax, "text size must not be huge")
	ops := []draw.Op{}
	codes := []byte{}
	runFace := face
	runStart := 0.0
	width := 0.0
	for _, character := range content {
		if composite, ok := fonts.CompositeFind(face, character); ok {
			if len(codes) > 0 {
				ops = append(ops, draw.TextOp{Face: runFace, Size: size, X: runStart, Codes: codes, Role: role})
				codes = []byte{}
			}
			ops = append(ops, accentOp(composite, character, size, width, role))
			width += composite.Base.Width * size
			runStart = width
			continue
		}
		glyph, ok := fonts.GlyphFind(face, character)
		if !ok {
			return box{}, fmt.Errorf("znak %q nie ma glifu w fontach wbudowanych", character)
		}
		if len(codes) > 0 && glyph.Face != runFace {
			ops = append(ops, draw.TextOp{Face: runFace, Size: size, X: runStart, Codes: codes, Role: role})
			codes = []byte{}
			runStart = width
		}
		if len(codes) == 0 {
			runStart = width
		}
		runFace = glyph.Face
		codes = append(codes, glyph.Code)
		width += glyph.Width * size
	}
	if len(codes) > 0 {
		ops = append(ops, draw.TextOp{Face: runFace, Size: size, X: runStart, Codes: codes, Role: role})
	}
	assert.That(width >= 0, "text width must not be negative")
	return box{width: width, ascent: size * textAscent, descent: size * textDescent, ops: ops}, nil
}

func accentOp(composite fonts.Composite, character rune, size float64, x float64, role draw.Role) draw.AccentOp {
	assert.That(composite.Base.Face == composite.Accent.Face, "a composite stays in one face")
	assert.That(x >= 0, "an accent op starts inside its box")
	return draw.AccentOp{
		Face:    composite.Base.Face,
		Size:    size,
		X:       x,
		Base:    composite.Base.Code,
		Accent:  composite.Accent.Code,
		OffsetX: composite.OffsetX * size,
		OffsetY: composite.OffsetY * size,
		Actual:  character,
		Role:    role,
	}
}

func styleFace(style markup.Style) fonts.Face {
	switch style {
	case markup.StyleRegular:
		return fonts.FaceRegular
	case markup.StyleBold:
		return fonts.FaceBold
	case markup.StyleItalic:
		return fonts.FaceItalic
	case markup.StyleBoldItalic:
		return fonts.FaceBoldItalic
	}
	assert.Fail("unknown style %d", style)
	return fonts.FaceRegular
}

func faceBolder(face fonts.Face) fonts.Face {
	assert.That(face < fonts.FaceCount, "face must be known")
	switch face {
	case fonts.FaceRegular:
		return fonts.FaceBold
	case fonts.FaceItalic:
		return fonts.FaceBoldItalic
	}
	return face
}

func boxesJoin(boxes []box) box {
	joined := box{}
	for _, part := range boxes {
		joined.ops = append(joined.ops, draw.OpsTranslate(part.ops, joined.width, 0)...)
		joined.width += part.width
		joined.ascent = max(joined.ascent, part.ascent)
		joined.descent = max(joined.descent, part.descent)
	}
	assert.That(joined.width >= 0, "a joined box has a width")
	return joined
}

func inlineBox(inlines []markup.Inline, face fonts.Face, size float64, role draw.Role) (box, error) {
	assert.That(size >= sizeMin, "inline size must not be tiny")
	parts := make([]box, 0, len(inlines))
	for _, inline := range inlines {
		part, err := inlinePartBox(inline, face, size, role)
		if err != nil {
			return box{}, err
		}
		parts = append(parts, part)
	}
	joined := boxesJoin(parts)
	assert.That(len(parts) == len(inlines), "every inline becomes a box")
	return joined, nil
}

func inlinePartBox(inline markup.Inline, face fonts.Face, size float64, role draw.Role) (box, error) {
	assert.That(inline != nil, "an inline must not be nil")
	switch typed := inline.(type) {
	case markup.Text:
		partFace := styleFace(typed.Style)
		if face == fonts.FaceBold {
			partFace = faceBolder(partFace)
		}
		return textBox(typed.Content, partFace, size, colorRole(typed.Color, role))
	case markup.MathInline:
		return mathBox(typed.Math, size, colorRole(typed.Color, role))
	}
	assert.Fail("unknown inline %T", inline)
	return box{}, nil
}
