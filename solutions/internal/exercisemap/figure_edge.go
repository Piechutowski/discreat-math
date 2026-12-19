package exercisemap

import (
	"math"

	"github.com/Piechutowski/discreat-math/solutions/internal/markup"
	"github.com/Piechutowski/volt/assert"
)

func edgeDrafts(shape markup.Shape) ([]pathDraft, []jsonLabel) {
	assert.That(shape.Kind == markup.ShapeEdge, "only an edge is drawn as an edge")
	start := point{x: shape.X1, y: shape.Y1}
	end := point{x: shape.X2, y: shape.Y2}
	directionX, directionY := unitVector(start, end)
	middle := pointLerp(start, end, 0.5)
	control := point{x: middle.x - directionY*shape.Bend, y: middle.y + directionX*shape.Bend}
	if shape.Directed {
		tangentX, tangentY := unitVector(control, end)
		end = point{x: end.x - tangentX*vertexRadius, y: end.y - tangentY*vertexRadius}
	}
	width, strong := strokeWidth(shape.Highlight)
	curve := pathDraft{
		points: []point{start, pointLerp(start, control, 2.0/3), pointLerp(end, control, 2.0/3), end},
		curve:  true, width: width, color: shape.Color, strong: strong,
	}
	drafts := []pathDraft{curve}
	if shape.Directed {
		tangentX, tangentY := unitVector(control, end)
		drafts = append(drafts, arrowDraft(end, tangentX, tangentY, shape.Color, strong))
	}
	side := 1.0
	if shape.Bend < 0 {
		side = -1
	}
	curveMiddle := pointLerp(pointLerp(start, control, 0.5), pointLerp(control, end, 0.5), 0.5)
	labelAt := point{x: curveMiddle.x - directionY*side*edgeLabelGap, y: curveMiddle.y + directionX*side*edgeLabelGap}
	return drafts, labelsAt(shape.Label, labelAt, markup.AnchorCenter, 0)
}

func arrowDraft(tip point, directionX float64, directionY float64, color markup.Color, strong bool) pathDraft {
	assert.That(math.Abs(math.Hypot(directionX, directionY)-1) < 1e-6, "an arrow direction is a unit vector")
	base := point{x: tip.x - directionX*arrowLength, y: tip.y - directionY*arrowLength}
	left := point{x: base.x - directionY*arrowHalfWidth, y: base.y + directionX*arrowHalfWidth}
	right := point{x: base.x + directionY*arrowHalfWidth, y: base.y - directionX*arrowHalfWidth}
	return pathDraft{points: []point{tip, left, right}, closed: true, width: edgeWidth, color: color, fill: true,
		strong: strong}
}

func loopDrafts(shape markup.Shape) ([]pathDraft, []jsonLabel) {
	assert.That(shape.Kind == markup.ShapeLoop, "only a loop is drawn as a loop")
	vertex := point{x: shape.X1, y: shape.Y1}
	angle := shape.Angle * math.Pi / 180
	direction := func(offset float64) (float64, float64) { return math.Cos(angle + offset), math.Sin(angle + offset) }
	firstX, firstY := direction(-loopSpread)
	secondX, secondY := direction(loopSpread)
	first := point{x: vertex.x + firstX*loopReach, y: vertex.y + firstY*loopReach}
	second := point{x: vertex.x + secondX*loopReach, y: vertex.y + secondY*loopReach}
	end := vertex
	if shape.Directed {
		tangentX, tangentY := unitVector(second, vertex)
		end = point{x: vertex.x - tangentX*vertexRadius, y: vertex.y - tangentY*vertexRadius}
	}
	drafts := []pathDraft{{points: []point{vertex, first, second, end}, curve: true, width: edgeWidth,
		color: shape.Color}}
	if shape.Directed {
		tangentX, tangentY := unitVector(second, end)
		drafts = append(drafts, arrowDraft(end, tangentX, tangentY, shape.Color, false))
	}
	outX, outY := direction(0)
	reach := loopReach*0.75 + 8
	labelAt := point{x: vertex.x + outX*reach, y: vertex.y + outY*reach}
	return drafts, labelsAt(shape.Label, labelAt, markup.AnchorCenter, 0)
}

func labelsAt(inlines []markup.Inline, at point, anchor markup.Anchor, gap float64) []jsonLabel {
	assert.That(gap >= 0, "a label gap is not negative")
	if len(inlines) == 0 {
		return nil
	}
	diagonal := gap * diagonalGapRate
	label := jsonLabel{
		X: at.x, Y: at.y, ShiftX: labelShiftHalf, ShiftY: labelShiftHalf, Inlines: inlinesEncode(inlines),
	}
	switch anchor {
	case markup.AnchorNorth:
		label.Y, label.ShiftY = at.y+gap, labelShiftWhole
	case markup.AnchorSouth:
		label.Y, label.ShiftY = at.y-gap, labelShiftNone
	case markup.AnchorEast:
		label.X, label.ShiftX = at.x+gap, labelShiftNone
	case markup.AnchorWest:
		label.X, label.ShiftX = at.x-gap, labelShiftWhole
	case markup.AnchorNorthEast:
		label = labelCornered(label, at.x+diagonal, at.y+diagonal, labelShiftNone, labelShiftWhole)
	case markup.AnchorNorthWest:
		label = labelCornered(label, at.x-diagonal, at.y+diagonal, labelShiftWhole, labelShiftWhole)
	case markup.AnchorSouthEast:
		label = labelCornered(label, at.x+diagonal, at.y-diagonal, labelShiftNone, labelShiftNone)
	case markup.AnchorSouthWest:
		label = labelCornered(label, at.x-diagonal, at.y-diagonal, labelShiftWhole, labelShiftNone)
	}
	return []jsonLabel{label}
}

func labelCornered(label jsonLabel, x float64, y float64, shiftX int, shiftY int) jsonLabel {
	assert.That(shiftX <= 0, "a shift moves left or nowhere")
	assert.That(shiftY <= 0, "a shift moves up or nowhere")
	label.X, label.Y, label.ShiftX, label.ShiftY = x, y, shiftX, shiftY
	return label
}
