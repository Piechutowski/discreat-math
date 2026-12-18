package main

import (
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/Piechutowski/volt/assert"
)

const tableCenteredRuneCountMax = 8

type tableColumns struct {
	widths   []float64
	centered []bool
}

func tableBox(rows [][][]span, faces [faceCount]fontFace) (blockBox, error) {
	assert.That(len(rows) > 0, "table must have a row")
	assert.That(len(rows) <= tableRowCountMax, "parser must bound the rows")
	cells, err := tableCellsSet(rows, faces)
	if err != nil {
		return blockBox{}, err
	}
	widths := tableColumnWidths(cells)
	total := 0.0
	for _, width := range widths {
		total += width
	}
	if total > textWidth-tableIndent {
		return blockBox{}, errTableTooWide
	}
	centered := tableColumnsCentered(rows)
	height := tableSize * tableRowFactor
	box := blockBox{spaceBefore: 4, spaceAfter: 4, keepTogether: true}
	for _, row := range cells {
		box.lines = append(box.lines, tableRowBox(row, tableColumns{widths: widths, centered: centered}, height))
	}
	assert.That(len(box.lines) == len(rows), "every row must become a line")
	return box, nil
}

func tableCellsSet(rows [][][]span, faces [faceCount]fontFace) ([][]tableCell, error) {
	assert.That(len(rows) > 0, "table must have a row")
	cells := make([][]tableCell, 0, len(rows))
	for rowIndex, row := range rows {
		style := blockStyle{size: tableSize, bold: rowIndex == 0}
		space, err := pieceMake(" ", spanStyle{}, style, faces)
		if err != nil {
			return nil, err
		}
		cellsRow := make([]tableCell, 0, len(row))
		for _, spans := range row {
			words, err := wordsBuild(spans, style, faces)
			if err != nil {
				return nil, err
			}
			lines, err := linesFill(words, textWidth, space.width)
			if err != nil {
				return nil, err
			}
			if len(lines) > 1 {
				return nil, errTableTooWide
			}
			cell := tableCell{}
			if len(lines) == 1 {
				cell = tableCell{line: lines[0], width: lineWidth(lines[0])}
			}
			cellsRow = append(cellsRow, cell)
		}
		cells = append(cells, cellsRow)
	}
	assert.That(len(cells) == len(rows), "every row must be set")
	return cells, nil
}

func tableColumnWidths(cells [][]tableCell) []float64 {
	assert.That(len(cells) > 0, "table must have a row")
	widths := make([]float64, len(cells[0]))
	for _, row := range cells {
		assert.That(len(row) == len(widths), "rows must have equal cell counts")
		for column, cell := range row {
			widths[column] = max(widths[column], cell.width+2*tableCellPadding)
		}
	}
	return widths
}

func tableColumnsCentered(rows [][][]span) []bool {
	assert.That(len(rows) > 0, "table must have a row")
	centered := make([]bool, len(rows[0]))
	for column := range centered {
		centered[column] = true
		for _, row := range rows[1:] {
			if utf8.RuneCountInString(spansText(row[column])) > tableCenteredRuneCountMax {
				centered[column] = false
			}
		}
	}
	assert.That(len(centered) == len(rows[0]), "every column must be decided")
	return centered
}

func tableRowBox(row []tableCell, columns tableColumns, height float64) lineBox {
	assert.That(len(row) == len(columns.widths), "a row must have a cell per column")
	assert.That(len(columns.centered) == len(columns.widths), "every column must have an alignment")
	assert.That(height > 0, "row height must be positive")
	widths := columns.widths
	total := 0.0
	for _, width := range widths {
		total += width
	}
	runs := []textRun{}
	rules := []rule{
		{xStart: tableIndent, yStart: 0, xEnd: tableIndent + total, yEnd: 0, width: ruleWidth},
		{xStart: tableIndent, yStart: height, xEnd: tableIndent + total, yEnd: height, width: ruleWidth},
	}
	x := tableIndent
	for column, cell := range row {
		offset := x + tableCellPadding
		if columns.centered[column] {
			offset = x + (widths[column]-cell.width)/2
		}
		runs = append(runs, lineRuns(cell.line, offset)...)
		rules = append(rules, rule{xStart: x, yStart: 0, xEnd: x, yEnd: height, width: ruleWidth})
		x += widths[column]
	}
	rules = append(rules, rule{xStart: x, yStart: 0, xEnd: x, yEnd: height, width: ruleWidth})
	return lineBox{height: height, baseline: height/2 + tableSize*0.35, runs: runs, rules: rules}
}

func pagesBuild(boxes []blockBox) ([]page, error) {
	assert.That(len(boxes) > 0, "boxes must not be empty")
	pages := []page{}
	current := page{}
	cursor := contentTop
	for index, box := range boxes {
		assert.That(len(box.lines) > 0, "every box must have a line")
		if cursor-boxNeed(boxes, index) < contentBottom {
			if pageUsed(current) {
				pages = append(pages, current)
				current = page{}
				cursor = contentTop
			}
		}
		if cursor < contentTop {
			cursor -= box.spaceBefore
		}
		for _, line := range box.lines {
			if cursor-line.height < contentBottom {
				if pageUsed(current) {
					pages = append(pages, current)
					current = page{}
					cursor = contentTop
				}
			}
			runs, rules := linePlace(line, cursor)
			current.runs = append(current.runs, runs...)
			current.rules = append(current.rules, rules...)
			cursor -= line.height
		}
		cursor -= box.spaceAfter
		if len(pages) >= pageCountMax {
			return nil, errPagesTooMany
		}
	}
	pages = append(pages, current)
	return pages, nil
}

func pageUsed(item page) bool {
	used := len(item.runs) > 0 || len(item.rules) > 0
	assert.That(used || len(item.runs) == 0, "a page with runs is used")
	return used
}

func boxNeed(boxes []blockBox, index int) float64 {
	assert.That(index >= 0, "index must not be negative")
	assert.That(index < len(boxes), "index must be inside boxes")
	need := 0.0
	for next := index; next < len(boxes); next++ {
		box := boxes[next]
		if !box.keepWithNext {
			need += box.spaceBefore + box.lines[0].height
			if box.keepTogether {
				for _, line := range box.lines[1:] {
					need += line.height
				}
			}
			break
		}
		need += box.spaceBefore + box.spaceAfter
		for _, line := range box.lines {
			need += line.height
		}
	}
	assert.That(need > 0, "need must be positive")
	return need
}

func linePlace(line lineBox, top float64) ([]textRun, []rule) {
	assert.That(line.height > 0, "line height must be positive")
	assert.That(top <= contentTop, "a line must start inside the page")
	runs := make([]textRun, 0, len(line.runs))
	for _, run := range line.runs {
		runs = append(runs, textRun{
			face:   run.face,
			size:   run.size,
			x:      marginSide + run.x,
			y:      top - line.baseline + run.y,
			text:   run.text,
			glyphs: run.glyphs,
		})
	}
	rules := make([]rule, 0, len(line.rules))
	for _, item := range line.rules {
		rules = append(rules, rule{
			xStart: marginSide + item.xStart,
			yStart: top - item.yStart,
			xEnd:   marginSide + item.xEnd,
			yEnd:   top - item.yEnd,
			width:  item.width,
		})
	}
	return runs, rules
}

func pagesNumbered(pages []page, faces [faceCount]fontFace) ([]page, error) {
	assert.That(len(pages) > 0, "pages must not be empty")
	numbered := make([]page, 0, len(pages))
	for index, item := range pages {
		label := fmt.Sprintf("%d / %d", index+1, len(pages))
		glyphs, width, err := glyphsMeasure(faces[faceRegular], label, footerSize)
		if err != nil {
			return nil, err
		}
		runs := append(slices.Clone(item.runs), textRun{
			face:   faceRegular,
			size:   footerSize,
			x:      (pageWidth - width) / 2,
			y:      footerBaseline,
			text:   label,
			glyphs: glyphs,
		})
		numbered = append(numbered, page{runs: runs, rules: item.rules})
	}
	assert.That(len(numbered) == len(pages), "every page must be numbered")
	return numbered, nil
}
