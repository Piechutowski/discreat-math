package layout

import (
	"math"

	"github.com/Piechutowski/discreat-math/solutions/internal/draw"
	"github.com/Piechutowski/discreat-math/solutions/internal/fonts"
	"github.com/Piechutowski/discreat-math/solutions/internal/markup"
	"github.com/Piechutowski/volt/assert"
)

const (
	figureLabelSize   = 9.0
	vertexRadius      = 2.7
	edgeWidth         = 0.9
	edgeWidthStrong   = 2.2
	arrowLength       = 6.5
	arrowHalfWidth    = 2.8
	loopReach         = 30.0
	loopSpread        = 0.62
	labelGap          = 4.0
	edgeLabelGap      = 9.5
	circleControlRate = 0.5523
)

func figureBox(figure markup.Figure) (box, error) {
	assert.That(figure.Width > 0, "a figure has a width")
	assert.That(figure.Height > 0, "a figure has a height")
	ops := []draw.Op{}
	labels := []draw.Op{}
	for _, shape := range figure.Shapes {
		shapeOps, err := shapeDraw(shape)
		if err != nil {
			return box{}, err
		}
		if shape.Kind == markup.ShapeVertex {
			labels = append(labels, shapeOps...)
			continue
		}
		ops = append(ops, shapeOps...)
	}
	ops = append(ops, labels...)
	return box{width: figure.Width, ascent: figure.Height, ops: ops}, nil
}

func shapeDraw(shape markup.Shape) ([]draw.Op, error) {
	switch shape.Kind {
	case markup.ShapeVertex:
		role := colorRole(shape.Color, draw.RoleFigure)
		ops := []draw.Op{circlePath(draw.Point{X: shape.X1, Y: shape.Y1}, vertexRadius, true, role)}
		label, err := labelDraw(shape.Label, draw.Point{X: shape.X1, Y: shape.Y1}, shape.Anchor, vertexRadius+labelGap)
		return append(ops, label...), err
	case markup.ShapeEdge:
		return edgeDraw(shape)
	case markup.ShapeLoop:
		return loopDraw(shape)
	case markup.ShapeLabel:
		return labelDraw(shape.Label, draw.Point{X: shape.X1, Y: shape.Y1}, markup.AnchorCenter, 0)
	case markup.ShapeLine:
		role, width := strokeStyle(shape.Highlight, shape.Color)
		return []draw.Op{draw.LineOp(
			draw.Point{X: shape.X1, Y: shape.Y1},
			draw.Point{X: shape.X2, Y: shape.Y2},
			width,
			role,
		)}, nil
	case markup.ShapeCircle:
		role := colorRole(shape.Color, draw.RoleFigure)
		return []draw.Op{circlePath(draw.Point{X: shape.X1, Y: shape.Y1}, shape.X2, false, role)}, nil
	case markup.ShapeRect:
		return []draw.Op{rectPath(shape)}, nil
	}
	assert.Fail("unknown shape kind %d", shape.Kind)
	return nil, nil
}

func strokeStyle(highlight bool, color markup.Color) (draw.Role, float64) {
	assert.That(color < markup.ColorCount, "a stroke colour is known")
	role, width := draw.RoleFigure, edgeWidth
	if highlight {
		role, width = draw.RoleFigureHighlight, edgeWidthStrong
	}
	return colorRole(color, role), width
}

func circlePath(center draw.Point, radius float64, fill bool, role draw.Role) draw.Op {
	assert.That(radius > 0, "a circle has a radius")
	control := radius * circleControlRate
	at := func(x float64, y float64) draw.Point { return draw.Point{X: center.X + x, Y: center.Y + y} }
	segments := []draw.Segment{
		{Kind: draw.SegmentMove, Points: [3]draw.Point{at(radius, 0)}},
		{Kind: draw.SegmentCurve, Points: [3]draw.Point{at(radius, control), at(control, radius), at(0, radius)}},
		{Kind: draw.SegmentCurve, Points: [3]draw.Point{at(-control, radius), at(-radius, control), at(-radius, 0)}},
		{Kind: draw.SegmentCurve, Points: [3]draw.Point{at(-radius, -control), at(-control, -radius), at(0, -radius)}},
		{Kind: draw.SegmentCurve, Points: [3]draw.Point{at(control, -radius), at(radius, -control), at(radius, 0)}},
	}
	path := draw.PathOp{Segments: segments, Width: edgeWidth, Role: role, Fill: fill, Closed: true}
	assert.That(len(path.Segments) == 5, "a circle is four arcs")
	return path
}

func rectPath(shape markup.Shape) draw.Op {
	assert.That(shape.Kind == markup.ShapeRect, "only a rectangle becomes a rectangle path")
	assert.That(shape.X1 != shape.X2 && shape.Y1 != shape.Y2, "a rectangle has an area")
	segments := []draw.Segment{
		{Kind: draw.SegmentMove, Points: [3]draw.Point{{X: shape.X1, Y: shape.Y1}}},
		{Kind: draw.SegmentLine, Points: [3]draw.Point{{X: shape.X2, Y: shape.Y1}}},
		{Kind: draw.SegmentLine, Points: [3]draw.Point{{X: shape.X2, Y: shape.Y2}}},
		{Kind: draw.SegmentLine, Points: [3]draw.Point{{X: shape.X1, Y: shape.Y2}}},
	}
	role := colorRole(shape.Color, draw.RoleFigure)
	return draw.PathOp{Segments: segments, Width: edgeWidth, Role: role, Fill: true, Closed: true}
}

func pointAdd(point draw.Point, x float64, y float64) draw.Point {
	return draw.Point{X: point.X + x, Y: point.Y + y}
}

func pointLerp(from draw.Point, to draw.Point, rate float64) draw.Point {
	assert.That(rate >= 0, "a rate is not negative")
	assert.That(rate <= 1, "a rate is at most one")
	return draw.Point{X: from.X + (to.X-from.X)*rate, Y: from.Y + (to.Y-from.Y)*rate}
}

func unitVector(from draw.Point, to draw.Point) (float64, float64) {
	deltaX := to.X - from.X
	deltaY := to.Y - from.Y
	length := math.Hypot(deltaX, deltaY)
	assert.That(length > 0, "a direction needs two distinct points")
	return deltaX / length, deltaY / length
}

func edgeDraw(shape markup.Shape) ([]draw.Op, error) {
	start := draw.Point{X: shape.X1, Y: shape.Y1}
	end := draw.Point{X: shape.X2, Y: shape.Y2}
	directionX, directionY := unitVector(start, end)
	middle := pointLerp(start, end, 0.5)
	control := pointAdd(middle, -directionY*shape.Bend, directionX*shape.Bend)
	if shape.Directed {
		tangentX, tangentY := unitVector(control, end)
		end = pointAdd(end, -tangentX*vertexRadius, -tangentY*vertexRadius)
	}
	role, width := strokeStyle(shape.Highlight, shape.Color)
	ops := []draw.Op{quadraticPath(start, control, end, width, role)}
	if shape.Directed {
		tangentX, tangentY := unitVector(control, end)
		ops = append(ops, arrowHead(end, tangentX, tangentY, role))
	}
	side := 1.0
	if shape.Bend < 0 {
		side = -1
	}
	curveMiddle := pointLerp(pointLerp(start, control, 0.5), pointLerp(control, end, 0.5), 0.5)
	labelAt := pointAdd(curveMiddle, -directionY*side*edgeLabelGap, directionX*side*edgeLabelGap)
	label, err := labelDraw(shape.Label, labelAt, markup.AnchorCenter, 0)
	return append(ops, label...), err
}

func quadraticPath(start draw.Point, control draw.Point, end draw.Point, width float64, role draw.Role) draw.Op {
	assert.That(width > 0, "a curve has a width")
	first := pointLerp(start, control, 2.0/3)
	second := pointLerp(end, control, 2.0/3)
	return draw.PathOp{
		Segments: []draw.Segment{
			{Kind: draw.SegmentMove, Points: [3]draw.Point{start}},
			{Kind: draw.SegmentCurve, Points: [3]draw.Point{first, second, end}},
		},
		Width: width,
		Role:  role,
	}
}

func arrowHead(tip draw.Point, directionX float64, directionY float64, role draw.Role) draw.Op {
	assert.That(math.Abs(math.Hypot(directionX, directionY)-1) < 1e-6, "an arrow direction is a unit vector")
	base := pointAdd(tip, -directionX*arrowLength, -directionY*arrowLength)
	left := pointAdd(base, -directionY*arrowHalfWidth, directionX*arrowHalfWidth)
	right := pointAdd(base, directionY*arrowHalfWidth, -directionX*arrowHalfWidth)
	return draw.PathOp{
		Segments: []draw.Segment{
			{Kind: draw.SegmentMove, Points: [3]draw.Point{tip}},
			{Kind: draw.SegmentLine, Points: [3]draw.Point{left}},
			{Kind: draw.SegmentLine, Points: [3]draw.Point{right}},
		},
		Width:  edgeWidth,
		Role:   role,
		Fill:   true,
		Closed: true,
	}
}

func loopDraw(shape markup.Shape) ([]draw.Op, error) {
	vertex := draw.Point{X: shape.X1, Y: shape.Y1}
	angle := shape.Angle * math.Pi / 180
	direction := func(offset float64) (float64, float64) { return math.Cos(angle + offset), math.Sin(angle + offset) }
	firstX, firstY := direction(-loopSpread)
	secondX, secondY := direction(loopSpread)
	first := pointAdd(vertex, firstX*loopReach, firstY*loopReach)
	second := pointAdd(vertex, secondX*loopReach, secondY*loopReach)
	end := vertex
	role, width := strokeStyle(false, shape.Color)
	if shape.Directed {
		tangentX, tangentY := unitVector(second, vertex)
		end = pointAdd(vertex, -tangentX*vertexRadius, -tangentY*vertexRadius)
	}
	ops := []draw.Op{draw.PathOp{
		Segments: []draw.Segment{
			{Kind: draw.SegmentMove, Points: [3]draw.Point{vertex}},
			{Kind: draw.SegmentCurve, Points: [3]draw.Point{first, second, end}},
		},
		Width: width,
		Role:  role,
	}}
	if shape.Directed {
		tangentX, tangentY := unitVector(second, end)
		ops = append(ops, arrowHead(end, tangentX, tangentY, role))
	}
	outX, outY := direction(0)
	labelAt := pointAdd(vertex, outX*(loopReach*0.75+8), outY*(loopReach*0.75+8))
	label, err := labelDraw(shape.Label, labelAt, markup.AnchorCenter, 0)
	return append(ops, label...), err
}

func labelDraw(inlines []markup.Inline, at draw.Point, anchor markup.Anchor, gap float64) ([]draw.Op, error) {
	assert.That(gap >= 0, "a label gap is not negative")
	if len(inlines) == 0 {
		return nil, nil
	}
	label, err := inlineBox(inlines, fonts.FaceRegular, figureLabelSize, draw.RoleFigure)
	if err != nil {
		return nil, err
	}
	height := label.ascent + label.descent
	x := at.X - label.width/2
	baseline := at.Y - height/2 + label.descent
	diagonal := gap * 0.75
	switch anchor {
	case markup.AnchorNorth:
		baseline = at.Y + gap + label.descent
	case markup.AnchorSouth:
		baseline = at.Y - gap - label.ascent
	case markup.AnchorEast:
		x = at.X + gap
	case markup.AnchorWest:
		x = at.X - gap - label.width
	case markup.AnchorNorthEast:
		x, baseline = at.X+diagonal, at.Y+diagonal+label.descent
	case markup.AnchorNorthWest:
		x, baseline = at.X-diagonal-label.width, at.Y+diagonal+label.descent
	case markup.AnchorSouthEast:
		x, baseline = at.X+diagonal, at.Y-diagonal-label.ascent
	case markup.AnchorSouthWest:
		x, baseline = at.X-diagonal-label.width, at.Y-diagonal-label.ascent
	}
	return draw.OpsTranslate(label.ops, x, baseline), nil
}
