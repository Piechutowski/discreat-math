package layout

import (
	"fmt"

	"github.com/Piechutowski/discreat-math/solutions/internal/draw"
	"github.com/Piechutowski/discreat-math/solutions/internal/fonts"
	"github.com/Piechutowski/discreat-math/solutions/internal/markup"
	"github.com/Piechutowski/volt/assert"
)

const (
	pageWidth    = 595.28
	pageHeight   = 841.89
	marginLeft   = 62.0
	marginRight  = 62.0
	marginTop    = 66.0
	marginBottom = 62.0
	textWidth    = pageWidth - marginLeft - marginRight
	bodySize     = 10.5
	ascentRate   = 0.98
	descentRate  = 0.42

	containerInset   = 12.0
	containerPad     = 6.0
	containerBar     = 3.0
	paragraphGap     = 5.0
	displayGap       = 3.0
	itemIndent       = 15.0
	tableCellPad     = 6.0
	tableRowPad      = 3.2
	tableRule        = 0.6
	figurePad        = 6.0
	exerciseGap      = 16.0
	anchorNone       = -1
	keepChainMax     = 6
	statementSize    = 9.8
	labelSize        = 9.5
	headingSize      = 12.5
	subheadingSize   = 12.0
	subheadingGap    = 11.0
	linkSize         = 8.5
	sectionSize      = 11.5
	sectionGap       = 20.0
	chapterSize      = 20.0
	partSize         = 13.0
	headerSize       = 8.0
	headerBaseline   = 40.0
	footerBaseline   = 34.0
	ruleWidth        = 0.6
	titleSizeMain    = 26.0
	titleSizeSecond  = 15.0
	tableOfContentsX = 300.0
)

type containerKind uint8

const (
	containerNone containerKind = iota
	containerStatement
	containerHint
	containerSolution
)

type header struct {
	left  string
	right string
}

type flow struct {
	x           float64
	width       float64
	size        float64
	face        fonts.Face
	role        draw.Role
	container   containerKind
	containerID int
	header      header
}

type rowLink struct {
	x       float64
	width   float64
	ascent  float64
	descent float64
	target  int
}

type row struct {
	ascent       float64
	descent      float64
	spaceBefore  float64
	ops          []draw.Op
	links        []rowLink
	container    containerKind
	containerID  int
	keepWithNext bool
	anchor       int
	breakBefore  bool
	header       header
}

func flowBody(header header) flow {
	return flow{
		x:      marginLeft,
		width:  textWidth,
		size:   bodySize,
		face:   fonts.FaceRegular,
		role:   draw.RoleText,
		header: header,
	}
}

func (flow flow) rowNew(ascent float64, descent float64, spaceBefore float64, ops []draw.Op) row {
	assert.That(ascent >= 0, "a row ascent is not negative")
	assert.That(descent >= 0, "a row descent is not negative")
	return row{
		ascent:      ascent,
		descent:     descent,
		spaceBefore: spaceBefore,
		ops:         ops,
		container:   flow.container,
		containerID: flow.containerID,
		anchor:      anchorNone,
		header:      flow.header,
	}
}

func blockRows(block markup.Block, flow flow) ([]row, error) {
	assert.That(block != nil, "a block must not be nil")
	assert.That(flow.width > 0, "a flow has room")
	switch typed := block.(type) {
	case markup.Paragraph:
		return paragraphRows(typed.Inlines, flow, 0, paragraphGap)
	case markup.Item:
		return paragraphRows(typed.Inlines, flow, itemIndent, paragraphGap*0.6)
	case markup.Display:
		return displayRows(typed.Math, flow)
	case markup.Table:
		return tableRows(typed, flow)
	case markup.Figure:
		return figureRows(typed, flow)
	case markup.Heading:
		return subheadingRows(typed, flow)
	}
	assert.Fail("unknown block %T", block)
	return nil, nil
}

func subheadingRows(heading markup.Heading, flow flow) ([]row, error) {
	assert.That(len(heading.Inlines) > 0, "a subheading has text")
	headingFlow := flow
	headingFlow.face = fonts.FaceBold
	headingFlow.size = subheadingSize
	headingFlow.role = draw.RoleHeading
	rows, err := paragraphRows(heading.Inlines, headingFlow, 0, subheadingGap)
	if err != nil {
		return nil, err
	}
	assert.That(len(rows) > 0, "a subheading has a row")
	for index := range rows {
		rows[index].keepWithNext = true
	}
	return rows, nil
}

func paragraphRows(inlines []markup.Inline, flow flow, indent float64, gap float64) ([]row, error) {
	assert.That(indent >= 0, "an indent is not negative")
	lines, err := paragraphLines(inlines, flow, flow.width-indent)
	if err != nil {
		return nil, err
	}
	rows := make([]row, 0, len(lines))
	for index, line := range lines {
		spaceBefore := 0.0
		if index == 0 {
			spaceBefore = gap
		}
		ops := draw.OpsTranslate(line.ops, flow.x+indent, 0)
		if index == 0 && indent > 0 {
			bullet, err := textBox("•", fonts.FaceRegular, flow.size, flow.role)
			if err != nil {
				return nil, err
			}
			ops = append(ops, draw.OpsTranslate(bullet.ops, flow.x+4, 0)...)
		}
		ascent := max(line.ascent+1, flow.size*ascentRate)
		descent := max(line.descent+1, flow.size*descentRate)
		rows = append(rows, flow.rowNew(ascent, descent, spaceBefore, ops))
	}
	assert.That(len(rows) == len(lines), "every line is a row")
	return rows, nil
}

func displayRows(math markup.Math, flow flow) ([]row, error) {
	assert.That(math.Display, "a display block holds display math")
	formula, err := mathBox(math, flow.size, flow.role)
	if err != nil {
		return nil, err
	}
	if formula.width > flow.width {
		return nil, fmt.Errorf("wzór wyświetlany ma %.0f pt, a miejsca jest %.0f pt", formula.width, flow.width)
	}
	x := flow.x + (flow.width-formula.width)/2
	ascent := max(formula.ascent+displayGap, flow.size*ascentRate)
	descent := max(formula.descent+displayGap, flow.size*descentRate)
	return []row{flow.rowNew(ascent, descent, paragraphGap, draw.OpsTranslate(formula.ops, x, 0))}, nil
}

func figureRows(figure markup.Figure, flow flow) ([]row, error) {
	picture, err := figureBox(figure)
	if err != nil {
		return nil, err
	}
	if picture.width > flow.width {
		return nil, fmt.Errorf("rysunek ma %.0f pt, a miejsca jest %.0f pt", picture.width, flow.width)
	}
	x := flow.x + (flow.width-picture.width)/2
	ops := draw.OpsTranslate(picture.ops, x, figurePad)
	return []row{flow.rowNew(picture.ascent+figurePad, figurePad, paragraphGap, ops)}, nil
}

func tableRows(table markup.Table, flow flow) ([]row, error) {
	assert.That(len(table.Rows) > 0, "a table has rows")
	cells := make([][]box, 0, len(table.Rows))
	for rowIndex, cellsSource := range table.Rows {
		face := flow.face
		if rowIndex == 0 {
			face = faceBolder(face)
		}
		boxes := make([]box, 0, len(cellsSource))
		for _, cell := range cellsSource {
			cellBox, err := inlineBox(cell, face, flow.size, flow.role)
			if err != nil {
				return nil, err
			}
			boxes = append(boxes, cellBox)
		}
		cells = append(cells, boxes)
	}
	columns, heights := tableMeasure(cells, flow.size)
	total := 0.0
	for _, width := range columns {
		total += width
	}
	if total > flow.width {
		return nil, fmt.Errorf("tabela ma %.0f pt, a miejsca jest %.0f pt", total, flow.width)
	}
	ops := tableDraw(cells, columns, heights, flow.x+(flow.width-total)/2)
	height := 0.0
	for _, value := range heights {
		height += value
	}
	return []row{flow.rowNew(height+2, 2, paragraphGap+2, ops)}, nil
}

func tableMeasure(cells [][]box, size float64) ([]float64, []float64) {
	assert.That(len(cells) > 0, "a table has rows")
	assert.That(size >= sizeMin, "a table has a size")
	columns := make([]float64, len(cells[0]))
	heights := make([]float64, len(cells))
	for rowIndex, boxes := range cells {
		ascent := size * textAscent
		descent := size * textDescent
		for column, cell := range boxes {
			columns[column] = max(columns[column], cell.width+2*tableCellPad)
			ascent = max(ascent, cell.ascent)
			descent = max(descent, cell.descent)
		}
		heights[rowIndex] = ascent + descent + 2*tableRowPad
	}
	return columns, heights
}

func tableDraw(cells [][]box, columns []float64, heights []float64, left float64) []draw.Op {
	assert.That(len(heights) == len(cells), "every row has a height")
	total := 0.0
	for _, width := range columns {
		total += width
	}
	height := 0.0
	for _, value := range heights {
		height += value
	}
	ops := []draw.Op{draw.RectOp{
		X:      left,
		Y:      height - heights[0],
		Width:  total,
		Height: heights[0],
		Role:   draw.RoleTableHeader,
	}}
	top := height
	for rowIndex, boxes := range cells {
		bottom := top - heights[rowIndex]
		ops = append(
			ops,
			draw.LineOp(draw.Point{X: left, Y: top}, draw.Point{X: left + total, Y: top}, tableRule, draw.RoleRule),
		)
		x := left
		for column, cell := range boxes {
			cellX := x + (columns[column]-cell.width)/2
			slack := heights[rowIndex] - 2*tableRowPad - cell.ascent - cell.descent
			baseline := bottom + tableRowPad + slack/2 + cell.descent
			ops = append(ops, draw.OpsTranslate(cell.ops, cellX, baseline)...)
			x += columns[column]
		}
		top = bottom
	}
	ops = append(
		ops,
		draw.LineOp(draw.Point{X: left, Y: 0}, draw.Point{X: left + total, Y: 0}, tableRule, draw.RoleRule),
	)
	x := left
	for index := 0; index <= len(columns); index++ {
		ops = append(ops, draw.LineOp(draw.Point{X: x, Y: 0}, draw.Point{X: x, Y: height}, tableRule, draw.RoleRule))
		if index < len(columns) {
			x += columns[index]
		}
	}
	return ops
}

func blocksRows(blocks []markup.Block, flow flow) ([]row, error) {
	rows := []row{}
	for index, block := range blocks {
		blockRowsList, err := blockRows(block, flow)
		if err != nil {
			return nil, err
		}
		if index == 0 && len(blockRowsList) > 0 {
			blockRowsList[0].spaceBefore = min(blockRowsList[0].spaceBefore, 2)
		}
		rows = append(rows, blockRowsList...)
	}
	assert.That(len(rows) >= len(blocks)-1, "blocks produce rows")
	return rows, nil
}

func containerRows(kind containerKind, id int, label string, blocks []markup.Block, outer flow) ([]row, error) {
	assert.That(kind != containerNone, "a container has a kind")
	assert.That(id > 0, "a container has an id")
	inner := outer
	inner.x = outer.x + containerInset
	inner.width = outer.width - 2*containerInset
	inner.container = kind
	inner.containerID = id
	rows := []row{inner.rowNew(containerPad, 0, paragraphGap+2, nil)}
	rows[0].keepWithNext = true
	if label != "" {
		labelBox, err := textBox(label, fonts.FaceBold, labelSize, containerLabelRole(kind))
		if err != nil {
			return nil, err
		}
		labelRow := inner.rowNew(labelSize*0.9, labelSize*0.3, 0, draw.OpsTranslate(labelBox.ops, inner.x, 0))
		labelRow.keepWithNext = true
		rows = append(rows, labelRow)
	}
	body, err := blocksRows(blocks, inner)
	if err != nil {
		return nil, err
	}
	assert.That(len(body) > 0, "a container has body rows")
	body[len(body)-1].keepWithNext = true
	rows = append(rows, body...)
	rows = append(rows, inner.rowNew(containerPad, 0, 0, nil))
	return rows, nil
}

func containerLabelRole(kind containerKind) draw.Role {
	switch kind {
	case containerHint:
		return draw.RoleHintLabel
	case containerSolution:
		return draw.RoleSolutionLabel
	case containerStatement:
		return draw.RoleMuted
	}
	assert.Fail("unknown container kind %d", kind)
	return draw.RoleText
}

func containerRoles(kind containerKind) (draw.Role, draw.Role) {
	switch kind {
	case containerHint:
		return draw.RoleHintBackground, draw.RoleHintBar
	case containerSolution:
		return draw.RoleSolutionBackground, draw.RoleSolutionBar
	case containerStatement:
		return draw.RoleStatementBackground, draw.RoleStatementBar
	}
	assert.Fail("unknown container kind %d", kind)
	return draw.RolePage, draw.RolePage
}
