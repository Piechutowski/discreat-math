package layout

import (
	"fmt"
	"strings"

	"github.com/Piechutowski/discreat-math/solutions/internal/draw"
	"github.com/Piechutowski/discreat-math/solutions/internal/fonts"
	"github.com/Piechutowski/discreat-math/solutions/internal/markup"
	"github.com/Piechutowski/volt/assert"
)

const (
	spaceEm        = 0.278
	stretchRateMax = 2.4
)

type piece struct {
	glue bool
	box  box
}

type textLine struct {
	width   float64
	ascent  float64
	descent float64
	ops     []draw.Op
}

func piecesBuild(inlines []markup.Inline, face fonts.Face, size float64, role draw.Role) ([]piece, error) {
	assert.That(size >= sizeMin, "pieces need a real size")
	pieces := []piece{}
	for _, inline := range inlines {
		text, isText := inline.(markup.Text)
		if !isText {
			part, err := inlinePartBox(inline, face, size, role)
			if err != nil {
				return nil, err
			}
			pieces = append(pieces, piece{box: part})
			continue
		}
		words := strings.Split(text.Content, " ")
		for index, word := range words {
			if index > 0 {
				pieces = append(pieces, piece{glue: true})
			}
			if word == "" {
				continue
			}
			wordText := markup.Text{Content: word, Style: text.Style, Color: text.Color}
			part, err := inlinePartBox(wordText, face, size, role)
			if err != nil {
				return nil, err
			}
			pieces = append(pieces, piece{box: part})
		}
	}
	assert.That(len(pieces) >= len(inlines)-1, "pieces cover the inlines")
	return pieces, nil
}

func unitsBuild(pieces []piece) []box {
	units := []box{}
	current := []box{}
	for _, part := range pieces {
		if part.glue {
			if len(current) > 0 {
				units = append(units, boxesJoin(current))
				current = []box{}
			}
			continue
		}
		current = append(current, part.box)
	}
	if len(current) > 0 {
		units = append(units, boxesJoin(current))
	}
	assert.That(len(units) <= len(pieces), "units do not outnumber pieces")
	return units
}

func linesBreak(units []box, widthMax float64, size float64, justify bool) ([]textLine, error) {
	assert.That(widthMax > 0, "lines need room")
	assert.That(size >= sizeMin, "lines need a real size")
	glue := spaceEm * size
	lines := []textLine{}
	start := 0
	natural := 0.0
	for index, unit := range units {
		if unit.width > widthMax {
			return nil, fmt.Errorf(
				"fragment szerokości %.0f pt nie mieści się w wierszu %.0f pt (%s)",
				unit.width,
				widthMax,
				unitSample(unit),
			)
		}
		if index > start && natural+glue+unit.width > widthMax {
			lines = append(lines, lineAssemble(units[start:index], widthMax, glue, justify))
			start = index
			natural = unit.width
			continue
		}
		if index > start {
			natural += glue
		}
		natural += unit.width
	}
	if start < len(units) {
		lines = append(lines, lineAssemble(units[start:], widthMax, glue, false))
	}
	return lines, nil
}

func unitSample(unit box) string {
	assert.That(unit.width > 0, "a sample comes from a real unit")
	codes := []string{}
	for _, op := range unit.ops {
		if text, ok := op.(draw.TextOp); ok && text.Face != fonts.FaceSymbol {
			codes = append(codes, string(text.Codes))
		}
	}
	return strings.Join(codes, "")
}

func lineAssemble(units []box, widthMax float64, glue float64, justify bool) textLine {
	assert.That(len(units) > 0, "a line has units")
	assert.That(glue > 0, "a line has glue")
	natural := glue * float64(len(units)-1)
	for _, unit := range units {
		natural += unit.width
	}
	stretch := glue
	gaps := len(units) - 1
	if justify && gaps > 0 {
		extra := (widthMax - natural) / float64(gaps)
		if extra >= 0 && extra <= glue*stretchRateMax {
			stretch = glue + extra
		}
	}
	line := textLine{}
	x := 0.0
	for index, unit := range units {
		if index > 0 {
			x += stretch
		}
		line.ops = append(line.ops, draw.OpsTranslate(unit.ops, x, 0)...)
		x += unit.width
		line.ascent = max(line.ascent, unit.ascent)
		line.descent = max(line.descent, unit.descent)
	}
	line.width = x
	return line
}

func paragraphLines(inlines []markup.Inline, flow flow, widthMax float64) ([]textLine, error) {
	assert.That(widthMax > 0, "a paragraph needs room")
	pieces, err := piecesBuild(inlines, flow.face, flow.size, flow.role)
	if err != nil {
		return nil, err
	}
	units := unitsBuild(pieces)
	if len(units) == 0 {
		return nil, nil
	}
	return linesBreak(units, widthMax, flow.size, true)
}
