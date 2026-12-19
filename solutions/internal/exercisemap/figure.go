package exercisemap

import (
	"fmt"
	"math"

	"github.com/Piechutowski/discreat-math/solutions/internal/markup"
	"github.com/Piechutowski/volt/assert"
)

const (
	vertexRadius      = 2.7
	edgeWidth         = 0.9
	edgeWidthStrong   = 2.2
	arrowLength       = 6.5
	arrowHalfWidth    = 2.8
	loopReach         = 30.0
	loopSpread        = 0.62
	labelGap          = 4.0
	edgeLabelGap      = 9.5
	diagonalGapRate   = 0.75
	labelShiftNone    = 0
	labelShiftHalf    = -50
	labelShiftWhole   = -100
	figureShapesLimit = 512
)

type jsonFigure struct {
	Width  float64     `json:"w"`
	Height float64     `json:"h"`
	Paths  []jsonPath  `json:"paths"`
	Labels []jsonLabel `json:"labels"`
}

type jsonPath struct {
	D      string  `json:"d"`
	Width  float64 `json:"w"`
	Color  uint8   `json:"c,omitempty"`
	Fill   bool    `json:"f,omitempty"`
	Strong bool    `json:"s,omitempty"`
}

type jsonLabel struct {
	X       float64      `json:"x"`
	Y       float64      `json:"y"`
	ShiftX  int          `json:"tx"`
	ShiftY  int          `json:"ty"`
	Inlines []jsonInline `json:"in"`
}

type point struct {
	x float64
	y float64
}

func figureEncode(figure markup.Figure) jsonFigure {
	assert.That(figure.Width > 0, "a figure has a width")
	assert.That(len(figure.Shapes) <= figureShapesLimit, "a figure has few shapes")
	encoded := jsonFigure{Width: figure.Width, Height: figure.Height, Paths: []jsonPath{}, Labels: []jsonLabel{}}
	flip := func(at point) point { return point{x: at.x, y: figure.Height - at.y} }
	for _, shape := range figure.Shapes {
		paths, labels := shapeEncode(shape)
		for _, path := range paths {
			encoded.Paths = append(encoded.Paths, path.flipped(figure.Height))
		}
		for _, label := range labels {
			at := flip(point{x: label.X, y: label.Y})
			label.X, label.Y = at.x, at.y
			encoded.Labels = append(encoded.Labels, label)
		}
	}
	return encoded
}

type pathDraft struct {
	points []point
	curve  bool
	closed bool
	width  float64
	color  markup.Color
	fill   bool
	strong bool
}

func (draft pathDraft) flipped(height float64) jsonPath {
	assert.That(len(draft.points) > 0, "a path has points")
	assert.That(height > 0, "a figure has a height")
	text := ""
	for index, at := range draft.points {
		command := " L"
		switch {
		case index == 0:
			command = "M"
		case draft.curve && index == 1:
			command = " C"
		case draft.curve:
			command = ""
		}
		text += fmt.Sprintf("%s %.2f %.2f", command, at.x, height-at.y)
	}
	if draft.closed {
		text += " Z"
	}
	return jsonPath{D: text, Width: draft.width, Color: uint8(draft.color), Fill: draft.fill, Strong: draft.strong}
}

func shapeEncode(shape markup.Shape) ([]pathDraft, []jsonLabel) {
	at := point{x: shape.X1, y: shape.Y1}
	switch shape.Kind {
	case markup.ShapeVertex:
		circle := circleDraft(at, vertexRadius, true, shape.Color)
		return []pathDraft{circle}, labelsAt(shape.Label, at, shape.Anchor, vertexRadius+labelGap)
	case markup.ShapeEdge:
		return edgeDrafts(shape)
	case markup.ShapeLoop:
		return loopDrafts(shape)
	case markup.ShapeLabel:
		return nil, labelsAt(shape.Label, at, markup.AnchorCenter, 0)
	case markup.ShapeLine:
		width, strong := strokeWidth(shape.Highlight)
		line := pathDraft{
			points: []point{at, {x: shape.X2, y: shape.Y2}}, width: width, color: shape.Color, strong: strong,
		}
		return []pathDraft{line}, nil
	case markup.ShapeCircle:
		return []pathDraft{circleDraft(at, shape.X2, false, shape.Color)}, nil
	case markup.ShapeRect:
		corners := []point{at, {x: shape.X2, y: shape.Y1}, {x: shape.X2, y: shape.Y2}, {x: shape.X1, y: shape.Y2}}
		rect := pathDraft{points: corners, closed: true, width: edgeWidth, color: shape.Color, fill: true}
		return []pathDraft{rect}, nil
	}
	assert.Fail("unknown shape kind %d", shape.Kind)
	return nil, nil
}

func strokeWidth(highlight bool) (float64, bool) {
	if highlight {
		return edgeWidthStrong, true
	} else {
		return edgeWidth, false
	}
}

func circleDraft(center point, radius float64, fill bool, color markup.Color) pathDraft {
	assert.That(radius > 0, "a circle has a radius")
	const control = 0.5523
	near := radius * control
	at := func(x float64, y float64) point { return point{x: center.x + x, y: center.y + y} }
	points := []point{
		at(radius, 0),
		at(radius, near), at(near, radius), at(0, radius),
		at(-near, radius), at(-radius, near), at(-radius, 0),
		at(-radius, -near), at(-near, -radius), at(0, -radius),
		at(near, -radius), at(radius, -near), at(radius, 0),
	}
	assert.That(len(points) == 13, "a circle is four cubic arcs")
	return pathDraft{points: points, curve: true, closed: true, width: edgeWidth, color: color, fill: fill}
}

func unitVector(from point, to point) (float64, float64) {
	length := math.Hypot(to.x-from.x, to.y-from.y)
	assert.That(length > 0, "a direction needs two distinct points")
	return (to.x - from.x) / length, (to.y - from.y) / length
}

func pointLerp(from point, to point, rate float64) point {
	assert.That(rate >= 0, "a rate is not negative")
	assert.That(rate <= 1, "a rate is at most one")
	return point{x: from.x + (to.x-from.x)*rate, y: from.y + (to.y-from.y)*rate}
}
