package layout

import (
	"github.com/Piechutowski/discreat-math/solutions/internal/draw"
	"github.com/Piechutowski/discreat-math/solutions/internal/fonts"
	"github.com/Piechutowski/discreat-math/solutions/internal/markup"
	"github.com/Piechutowski/volt/assert"
)

const (
	classNone  int8 = -1
	largeScale      = 1.35
	muPerEm         = 18.0
	axisHeight      = 0.25
)

var levelScales = [markup.LevelMax + 1]float64{1, 0.72, 0.58}

var spacingTable = [7][7]int8{
	{0, 1, 2, 3, 0, 0, 0},
	{1, 1, 0, 3, 0, 0, 0},
	{2, 2, 0, 0, 2, 0, 0},
	{3, 3, 0, 0, 3, 0, 0},
	{0, 0, 0, 0, 0, 0, 0},
	{0, 1, 2, 3, 0, 0, 0},
	{1, 1, 0, 1, 1, 1, 1},
}

type childPlacement struct {
	index int32
	x     float64
	y     float64
}

type nodeLayout struct {
	width    float64
	ascent   float64
	descent  float64
	ops      []draw.Op
	children []childPlacement
	class    int8
}

func mathBox(math markup.Math, size float64, role draw.Role) (box, error) {
	assert.That(len(math.Nodes) > 0, "math has nodes")
	assert.That(size >= sizeMin, "math size must not be tiny")
	layouts := make([]nodeLayout, len(math.Nodes))
	roles := mathRoles(math, role)
	for index := range math.Nodes {
		layout, err := nodeLayoutCompute(math, layouts[:index], index, size, roles[index])
		if err != nil {
			return box{}, err
		}
		layouts[index] = layout
	}
	root := math.Root()
	ops := mathOpsCollect(layouts, root)
	result := box{width: layouts[root].width, ascent: layouts[root].ascent, descent: layouts[root].descent, ops: ops}
	assert.That(result.width >= 0, "math has a width")
	return result, nil
}

func mathRoles(math markup.Math, role draw.Role) []draw.Role {
	assert.That(role < draw.RoleCount, "the base role must be known")
	roles := make([]draw.Role, len(math.Nodes))
	reached := make([]bool, len(math.Nodes))
	for index := range roles {
		roles[index] = role
	}
	root := math.Root()
	roles[root] = colorRole(math.Nodes[root].Color, role)
	reached[root] = true
	for index := int(root); index >= 0; index-- {
		if !reached[index] {
			continue
		}
		for _, child := range mathChildren(math.Nodes[index]) {
			assert.That(int(child) < index, "children come before their parents")
			reached[child] = true
			roles[child] = colorRole(math.Nodes[child].Color, roles[index])
		}
	}
	assert.That(len(roles) == len(math.Nodes), "every node has a role")
	return roles
}

func mathChildren(node markup.Node) []int32 {
	switch node.Kind {
	case markup.NodeRow:
		return node.Children
	case markup.NodeFraction, markup.NodeBinom:
		return []int32{node.First, node.Second}
	case markup.NodeSqrt:
		return []int32{node.First}
	case markup.NodeScripts:
		children := make([]int32, 0, 3)
		for _, child := range []int32{node.First, node.Second, node.Third} {
			if child != markup.NodeNone {
				children = append(children, child)
			}
		}
		return children
	}
	return nil
}

func colorRole(color markup.Color, fallback draw.Role) draw.Role {
	assert.That(color < markup.ColorCount, "the colour must be known")
	assert.That(fallback < draw.RoleCount, "the fallback role must be known")
	switch color {
	case markup.ColorRed:
		return draw.RoleColorRed
	case markup.ColorBlue:
		return draw.RoleColorBlue
	case markup.ColorNavy:
		return draw.RoleColorNavy
	case markup.ColorGreen:
		return draw.RoleColorGreen
	case markup.ColorPurple:
		return draw.RoleColorPurple
	case markup.ColorGrey:
		return draw.RoleColorGrey
	}
	return fallback
}

func nodeLayoutCompute(
	math markup.Math,
	done []nodeLayout,
	index int,
	size float64,
	role draw.Role,
) (nodeLayout, error) {
	node := math.Nodes[index]
	assert.That(node.Level <= markup.LevelMax, "node level must be known")
	nodeSize := size * levelScales[node.Level]
	switch node.Kind {
	case markup.NodeAtom:
		return atomLayout(node, nodeSize, math.Display, role)
	case markup.NodeSpace:
		return nodeLayout{width: float64(node.Mu) * nodeSize / muPerEm, class: classNone}, nil
	case markup.NodeDrawn:
		return drawnLayout(node, nodeSize, role), nil
	case markup.NodeRow:
		return rowLayout(node, done, nodeSize), nil
	case markup.NodeScripts:
		limits := math.Display && node.Level == 0 && node.First != markup.NodeNone && math.Nodes[node.First].Large
		if limits {
			return limitsLayout(node, done, nodeSize), nil
		}
		return scriptsLayout(node, done, nodeSize), nil
	case markup.NodeFraction:
		return fractionLayout(node, done, nodeSize, math.Display, role), nil
	case markup.NodeBinom:
		return binomLayout(node, done, nodeSize, math.Display, role), nil
	case markup.NodeSqrt:
		return sqrtLayout(node, done, nodeSize, role), nil
	}
	assert.Fail("unknown node kind %d", node.Kind)
	return nodeLayout{}, nil
}

func variantFace(variant markup.Variant) fonts.Face {
	switch variant {
	case markup.VariantUpright:
		return fonts.FaceRegular
	case markup.VariantItalic:
		return fonts.FaceItalic
	case markup.VariantBold:
		return fonts.FaceBold
	}
	assert.Fail("unknown variant %d", variant)
	return fonts.FaceRegular
}

func atomLayout(node markup.Node, size float64, display bool, role draw.Role) (nodeLayout, error) {
	assert.That(node.Kind == markup.NodeAtom, "an atom layout needs an atom")
	large := node.Large && display && node.Level == 0
	atomSize := size
	if large {
		atomSize = size * largeScale
	}
	text, err := textBox(node.Text, variantFace(node.Variant), atomSize, role)
	if err != nil {
		return nodeLayout{}, err
	}
	layout := nodeLayout{
		width:   text.width,
		ascent:  text.ascent,
		descent: text.descent,
		ops:     text.ops,
		class:   int8(node.Class),
	}
	if large {
		shift := 0.185 * size
		layout.ops = draw.OpsTranslate(text.ops, 0, -shift)
		layout.ascent = 0.752*atomSize - shift
		layout.descent = 0.108*atomSize + shift
	}
	assert.That(layout.width > 0, "an atom has a width")
	return layout, nil
}

func drawnLayout(node markup.Node, size float64, role draw.Role) nodeLayout {
	assert.That(node.Kind == markup.NodeDrawn, "a drawn layout needs a drawn node")
	stroke := 0.065 * size
	line := func(x1 float64, y1 float64, x2 float64, y2 float64) draw.Op {
		return draw.LineOp(draw.Point{X: x1 * size, Y: y1 * size}, draw.Point{X: x2 * size, Y: y2 * size}, stroke, role)
	}
	layout := nodeLayout{ascent: 0.8 * size, descent: 0.22 * size, class: int8(node.Class)}
	switch node.Drawn {
	case markup.DrawnModels:
		layout.width = 0.95 * size
		layout.ops = []draw.Op{line(0.15, -0.02, 0.15, 0.72), line(0.15, 0.2, 0.8, 0.2), line(0.15, 0.48, 0.8, 0.48)}
	case markup.DrawnFloorLeft:
		layout.width = 0.4 * size
		layout.ops = []draw.Op{line(0.14, -0.2, 0.14, 0.78), line(0.14, -0.2, 0.36, -0.2)}
	case markup.DrawnFloorRight:
		layout.width = 0.4 * size
		layout.ops = []draw.Op{line(0.26, -0.2, 0.26, 0.78), line(0.04, -0.2, 0.26, -0.2)}
	case markup.DrawnCeilLeft:
		layout.width = 0.4 * size
		layout.ops = []draw.Op{line(0.14, -0.2, 0.14, 0.78), line(0.14, 0.78, 0.36, 0.78)}
	case markup.DrawnCeilRight:
		layout.width = 0.4 * size
		layout.ops = []draw.Op{line(0.26, -0.2, 0.26, 0.78), line(0.04, 0.78, 0.26, 0.78)}
	default:
		assert.Fail("unknown drawn symbol %d", node.Drawn)
	}
	return layout
}

func classesDemote(classes []int8) []int8 {
	demoted := make([]int8, len(classes))
	copy(demoted, classes)
	previous := classNone
	for index, class := range demoted {
		if class == classNone {
			continue
		}
		binary := class == int8(markup.ClassBin)
		if binary && (previous == classNone || classStopsBinary(previous)) {
			demoted[index] = int8(markup.ClassOrd)
		}
		previous = demoted[index]
	}
	next := classNone
	for index := len(demoted) - 1; index >= 0; index-- {
		class := demoted[index]
		if class == classNone {
			continue
		}
		closing := next == classNone || next == int8(markup.ClassRel)
		closing = closing || next == int8(markup.ClassClose) || next == int8(markup.ClassPunct)
		if class == int8(markup.ClassBin) && closing {
			demoted[index] = int8(markup.ClassOrd)
		}
		next = demoted[index]
	}
	assert.That(len(demoted) == len(classes), "demotion keeps the length")
	return demoted
}

func classStopsBinary(class int8) bool {
	assert.That(class >= 0, "a stopping class is a real class")
	switch markup.Class(class) {
	case markup.ClassBin, markup.ClassOp, markup.ClassRel, markup.ClassOpen, markup.ClassPunct:
		return true
	}
	return false
}

func spacingMu(left int8, right int8, level uint8) float64 {
	if left == classNone || right == classNone {
		return 0
	}
	assert.That(int(left) < len(spacingTable), "left class must be known")
	assert.That(int(right) < len(spacingTable), "right class must be known")
	switch spacingTable[left][right] {
	case 1:
		return 3
	case 2:
		if level == 0 {
			return 4
		}
	case 3:
		if level == 0 {
			return 5
		}
	}
	return 0
}

func rowLayout(node markup.Node, done []nodeLayout, size float64) nodeLayout {
	assert.That(node.Kind == markup.NodeRow, "a row layout needs a row")
	classes := make([]int8, len(node.Children))
	for index, child := range node.Children {
		assert.That(int(child) < len(done), "children come before their row")
		classes[index] = done[child].class
	}
	classes = classesDemote(classes)
	layout := nodeLayout{class: int8(markup.ClassOrd)}
	x := 0.0
	for index, child := range node.Children {
		if index > 0 {
			x += spacingMu(classes[index-1], classes[index], node.Level) * size / muPerEm
		}
		layout.children = append(layout.children, childPlacement{index: child, x: x})
		x += done[child].width
		layout.ascent = max(layout.ascent, done[child].ascent)
		layout.descent = max(layout.descent, done[child].descent)
	}
	layout.width = x
	return layout
}

func layoutOrEmpty(done []nodeLayout, index int32) nodeLayout {
	if index == markup.NodeNone {
		return nodeLayout{class: int8(markup.ClassOrd)}
	}
	assert.That(index >= 0, "a child index is not negative")
	assert.That(int(index) < len(done), "a child comes before its parent")
	return done[index]
}

func scriptsLayout(node markup.Node, done []nodeLayout, size float64) nodeLayout {
	assert.That(node.Kind == markup.NodeScripts, "a scripts layout needs scripts")
	base := layoutOrEmpty(done, node.First)
	sup := layoutOrEmpty(done, node.Second)
	sub := layoutOrEmpty(done, node.Third)
	supShift := max(0.42*size, base.ascent-0.3*size)
	subShift := max(0.22*size, base.descent)
	if node.Second != markup.NodeNone && node.Third != markup.NodeNone {
		gap := (supShift - sup.descent) - (sub.ascent - subShift)
		if gap < 0.12*size {
			subShift += 0.12*size - gap
		}
	}
	layout := nodeLayout{width: base.width, ascent: base.ascent, descent: base.descent, class: base.class}
	if node.First != markup.NodeNone {
		layout.children = append(layout.children, childPlacement{index: node.First})
	}
	if node.Second != markup.NodeNone {
		layout.children = append(
			layout.children,
			childPlacement{index: node.Second, x: base.width + 0.04*size, y: supShift},
		)
		layout.width = max(layout.width, base.width+0.04*size+sup.width)
		layout.ascent = max(layout.ascent, supShift+sup.ascent)
	}
	if node.Third != markup.NodeNone {
		layout.children = append(layout.children, childPlacement{index: node.Third, x: base.width, y: -subShift})
		layout.width = max(layout.width, base.width+sub.width)
		layout.descent = max(layout.descent, subShift+sub.descent)
	}
	layout.width += 0.03 * size
	return layout
}

func limitsLayout(node markup.Node, done []nodeLayout, size float64) nodeLayout {
	assert.That(node.Kind == markup.NodeScripts, "limits need scripts")
	assert.That(node.First != markup.NodeNone, "limits need a base")
	base := done[node.First]
	sup := layoutOrEmpty(done, node.Second)
	sub := layoutOrEmpty(done, node.Third)
	width := max(base.width, sup.width, sub.width)
	layout := nodeLayout{width: width, ascent: base.ascent, descent: base.descent, class: int8(markup.ClassOp)}
	layout.children = append(layout.children, childPlacement{index: node.First, x: (width - base.width) / 2})
	if node.Second != markup.NodeNone {
		y := base.ascent + 0.12*size + sup.descent
		layout.children = append(layout.children, childPlacement{index: node.Second, x: (width - sup.width) / 2, y: y})
		layout.ascent = y + sup.ascent
	}
	if node.Third != markup.NodeNone {
		y := base.descent + 0.12*size + sub.ascent
		layout.children = append(layout.children, childPlacement{index: node.Third, x: (width - sub.width) / 2, y: -y})
		layout.descent = y + sub.descent
	}
	return layout
}

func stackLayout(node markup.Node, done []nodeLayout, size float64, gap float64) nodeLayout {
	assert.That(node.First != markup.NodeNone, "a stack has a top")
	assert.That(node.Second != markup.NodeNone, "a stack has a bottom")
	top := done[node.First]
	bottom := done[node.Second]
	thickness := max(0.5, 0.055*size)
	topShift := axisHeight*size + thickness/2 + gap + top.descent
	bottomShift := bottom.ascent + gap + thickness/2 - axisHeight*size
	inner := max(top.width, bottom.width)
	pad := 0.12 * size
	layout := nodeLayout{width: inner + 2*pad, class: int8(markup.ClassOrd)}
	layout.children = []childPlacement{
		{index: node.First, x: pad + (inner-top.width)/2, y: topShift},
		{index: node.Second, x: pad + (inner-bottom.width)/2, y: -bottomShift},
	}
	layout.ascent = topShift + top.ascent
	layout.descent = bottomShift + bottom.descent
	return layout
}

func fractionLayout(node markup.Node, done []nodeLayout, size float64, display bool, role draw.Role) nodeLayout {
	assert.That(node.Kind == markup.NodeFraction, "a fraction layout needs a fraction")
	gap := 0.12 * size
	if display && node.Level == 0 {
		gap = 0.16 * size
	}
	layout := stackLayout(node, done, size, gap)
	thickness := max(0.5, 0.055*size)
	rule := draw.RectOp{
		X:      0.06 * size,
		Y:      axisHeight*size - thickness/2,
		Width:  layout.width - 0.12*size,
		Height: thickness,
		Role:   role,
	}
	layout.ops = []draw.Op{rule}
	assert.That(rule.Width > 0, "a fraction rule has a width")
	return layout
}

func binomLayout(node markup.Node, done []nodeLayout, size float64, display bool, role draw.Role) nodeLayout {
	assert.That(node.Kind == markup.NodeBinom, "a binom layout needs a binom")
	gap := 0.16 * size
	if display && node.Level == 0 {
		gap = 0.2 * size
	}
	inner := stackLayout(node, done, size, gap)
	height := inner.ascent + inner.descent
	parenWidth := min(max(0.16*height, 0.3*size), 0.5*size)
	layout := inner
	layout.width = inner.width + 2*parenWidth
	layout.children = []childPlacement{}
	for _, child := range inner.children {
		layout.children = append(
			layout.children,
			childPlacement{index: child.index, x: child.x + parenWidth, y: child.y},
		)
	}
	top := inner.ascent - 0.02*height
	bottom := -inner.descent + 0.02*height
	stroke := 0.065 * size
	layout.ops = []draw.Op{
		parenPath(0.85*parenWidth, 0.1*parenWidth, top, bottom, stroke, role),
		parenPath(layout.width-0.85*parenWidth, layout.width-0.1*parenWidth, top, bottom, stroke, role),
	}
	assert.That(layout.width > inner.width, "parentheses add width")
	return layout
}

func parenPath(outer float64, inner float64, top float64, bottom float64, stroke float64, role draw.Role) draw.Op {
	assert.That(top > bottom, "a parenthesis has height")
	assert.That(stroke > 0, "a parenthesis has a stroke")
	height := top - bottom
	return draw.PathOp{
		Segments: []draw.Segment{
			{Kind: draw.SegmentMove, Points: [3]draw.Point{{X: outer, Y: top}}},
			{Kind: draw.SegmentCurve, Points: [3]draw.Point{
				{X: inner, Y: top - 0.28*height},
				{X: inner, Y: bottom + 0.28*height},
				{X: outer, Y: bottom},
			}},
		},
		Width: stroke,
		Role:  role,
	}
}

func sqrtLayout(node markup.Node, done []nodeLayout, size float64, role draw.Role) nodeLayout {
	assert.That(node.Kind == markup.NodeSqrt, "a sqrt layout needs a sqrt")
	inner := layoutOrEmpty(done, node.First)
	stroke := 0.06 * size
	top := inner.ascent + 0.12*size
	bottom := -inner.descent - 0.04*size
	signWidth := 0.62 * size
	width := signWidth + inner.width + 0.1*size
	middle := bottom + 0.45*(top-bottom)
	layout := nodeLayout{width: width + 0.04*size, ascent: top + stroke, descent: -bottom, class: int8(markup.ClassOrd)}
	layout.children = []childPlacement{{index: node.First, x: signWidth}}
	layout.ops = []draw.Op{draw.PathOp{
		Segments: []draw.Segment{
			{Kind: draw.SegmentMove, Points: [3]draw.Point{{X: 0.02 * size, Y: middle - 0.04*size}}},
			{Kind: draw.SegmentLine, Points: [3]draw.Point{{X: 0.12 * size, Y: middle}}},
			{Kind: draw.SegmentLine, Points: [3]draw.Point{{X: 0.28 * size, Y: bottom}}},
			{Kind: draw.SegmentLine, Points: [3]draw.Point{{X: 0.56 * size, Y: top}}},
			{Kind: draw.SegmentLine, Points: [3]draw.Point{{X: width, Y: top}}},
		},
		Width: stroke,
		Role:  role,
	}}
	assert.That(node.First != markup.NodeNone, "a root has a radicand")
	return layout
}

func mathOpsCollect(layouts []nodeLayout, root int32) []draw.Op {
	assert.That(int(root) == len(layouts)-1, "the root is the last layout")
	originX := make([]float64, len(layouts))
	originY := make([]float64, len(layouts))
	reached := make([]bool, len(layouts))
	reached[root] = true
	ops := []draw.Op{}
	for index := int(root); index >= 0; index-- {
		if !reached[index] {
			continue
		}
		layout := layouts[index]
		ops = append(ops, draw.OpsTranslate(layout.ops, originX[index], originY[index])...)
		for _, child := range layout.children {
			assert.That(int(child.index) < index, "children come before their parent")
			originX[child.index] = originX[index] + child.x
			originY[child.index] = originY[index] + child.y
			reached[child.index] = true
		}
	}
	return ops
}
