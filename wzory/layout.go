package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Piechutowski/volt/assert"
)

const (
	faceRegular uint8 = 0
	faceBold    uint8 = 1
	faceCount         = 2

	pageWidth      = 595.28
	pageHeight     = 841.89
	marginSide     = 44.0
	marginTop      = 40.0
	marginBottom   = 44.0
	textWidth      = pageWidth - 2*marginSide
	contentTop     = pageHeight - marginTop
	contentBottom  = marginBottom
	footerBaseline = 24.0
	footerSize     = 7.5
	pageCountMax   = 64

	bodySize         = 9.5
	tableSize        = 9.0
	lineHeightFactor = 1.3
	tableRowFactor   = 1.5
	scriptSizeFactor = 0.7
	superRiseFactor  = 0.36
	subRiseFactor    = -0.17
	ruleWidth        = 0.5
	ruleGap          = 1.5
	tableCellPadding = 5.0
	tableIndent      = 6.0
	labelRuneCount   = 40
)

var _ = [1]struct{}{}[faceCount-2]

var (
	errGlyphMissing = errors.New("font has no glyph for a character")
	errWordTooWide  = errors.New("word is wider than the line")
	errBlockEmpty   = errors.New("block has no text")
	errTableTooWide = errors.New("table is wider than the text")
	errPagesTooMany = errors.New("document has more pages than pageCountMax")
)

type textRun struct {
	face   uint8
	size   float64
	x      float64
	y      float64
	text   string
	glyphs []uint16
}

type rule struct {
	xStart float64
	yStart float64
	xEnd   float64
	yEnd   float64
	width  float64
}

type page struct {
	runs  []textRun
	rules []rule
}

type piece struct {
	face   uint8
	script script
	size   float64
	rise   float64
	text   string
	glyphs []uint16
	width  float64
}

type placedPiece struct {
	x     float64
	piece piece
}

type lineBox struct {
	height   float64
	baseline float64
	runs     []textRun
	rules    []rule
}

type blockBox struct {
	spaceBefore  float64
	spaceAfter   float64
	keepWithNext bool
	keepTogether bool
	lines        []lineBox
}

type blockStyle struct {
	size         float64
	spaceBefore  float64
	spaceAfter   float64
	indent       float64
	bold         bool
	keepWithNext bool
	ruleBelow    bool
	marker       string
	markerIndent float64
}

type tableCell struct {
	line  []placedPiece
	width float64
}

func layoutBuild(blocks []block, faces [faceCount]fontFace) ([]page, error) {
	assert.That(len(blocks) > 0, "blocks must not be empty")
	boxes := make([]blockBox, 0, len(blocks))
	for _, item := range blocks {
		box, err := blockSet(item, faces)
		if err != nil {
			return nil, fmt.Errorf("block %q: %w", blockLabel(item), err)
		}
		boxes = append(boxes, box)
	}
	pages, err := pagesBuild(boxes)
	if err != nil {
		return nil, err
	}
	assert.That(len(pages) > 0, "a document must have a page")
	return pagesNumbered(pages, faces)
}

func blockSet(item block, faces [faceCount]fontFace) (blockBox, error) {
	assert.That(item != nil, "block must not be nil")
	switch value := item.(type) {
	case blockTable:
		return tableBox(value.rows, faces)
	case blockHeading:
		return textBox(value.spans, blockStyleHeading(value.level), faces)
	case blockParagraph:
		return textBox(value.spans, blockStyleLeadIn(blockStyle{size: bodySize, spaceBefore: 2}, value.spans), faces)
	case blockBullet:
		return textBox(value.spans, blockStyleLeadIn(blockStyleBullet(value.level), value.spans), faces)
	case blockDisplay:
		style := blockStyle{size: bodySize, spaceBefore: 1.2, indent: 22}
		return textBox(value.spans, blockStyleLeadIn(style, value.spans), faces)
	}
	assert.Fail("unknown block kind %T", item)
	return blockBox{}, nil
}

func blockLabel(item block) string {
	assert.That(item != nil, "block must not be nil")
	text := ""
	switch value := item.(type) {
	case blockTable:
		text = spansText(value.rows[0][0])
	case blockHeading:
		text = spansText(value.spans)
	case blockParagraph:
		text = spansText(value.spans)
	case blockBullet:
		text = spansText(value.spans)
	case blockDisplay:
		text = spansText(value.spans)
	}
	runes := []rune(text)
	label := string(runes[:min(len(runes), labelRuneCount)])
	assert.That(len(label) <= len(text), "a label must not be longer than its text")
	return label
}

func blockStyleHeading(level uint8) blockStyle {
	assert.That(level >= 1, "heading level must be at least 1")
	assert.That(level <= 3, "heading level must be at most 3")
	switch level {
	case 1:
		return blockStyle{size: 15, spaceAfter: 5, bold: true, keepWithNext: true, ruleBelow: true}
	case 2:
		return blockStyle{size: 12, spaceBefore: 10, spaceAfter: 3, bold: true, keepWithNext: true, ruleBelow: true}
	}
	return blockStyle{size: 10.2, spaceBefore: 5.5, spaceAfter: 0.5, bold: true, keepWithNext: true}
}

func blockStyleLeadIn(style blockStyle, spans []span) blockStyle {
	assert.That(style.size > 0, "style size must be positive")
	assert.That(spans != nil, "spans must not be nil")
	if strings.HasSuffix(spansText(spans), ":") {
		style.keepWithNext = true
	}
	return style
}

func blockStyleBullet(level uint8) blockStyle {
	assert.That(level >= 1, "bullet level must be at least 1")
	assert.That(level <= 2, "bullet level must be at most 2")
	if level == 1 {
		return blockStyle{size: bodySize, spaceBefore: 1.2, indent: 11, marker: "•", markerIndent: 2}
	}
	return blockStyle{size: bodySize, spaceBefore: 0.6, indent: 22, marker: "◦", markerIndent: 13}
}

func textBox(spans []span, style blockStyle, faces [faceCount]fontFace) (blockBox, error) {
	assert.That(style.size > 0, "style size must be positive")
	assert.That(style.indent < textWidth, "indent must leave room for text")
	words, err := wordsBuild(spans, style, faces)
	if err != nil {
		return blockBox{}, err
	}
	space, err := pieceMake(" ", spanStyle{}, style, faces)
	if err != nil {
		return blockBox{}, err
	}
	lines, err := linesFill(words, textWidth-style.indent, space.width)
	if err != nil {
		return blockBox{}, err
	}
	if len(lines) == 0 {
		return blockBox{}, errBlockEmpty
	}
	box := blockBox{spaceBefore: style.spaceBefore, spaceAfter: style.spaceAfter, keepWithNext: style.keepWithNext}
	height := style.size * lineHeightFactor
	for index, line := range lines {
		runs := lineRuns(line, style.indent)
		if index == 0 && style.marker != "" {
			marker, err := pieceMake(style.marker, spanStyle{}, style, faces)
			if err != nil {
				return blockBox{}, err
			}
			runs = append(runs, lineRuns([]placedPiece{{piece: marker}}, style.markerIndent)...)
		}
		box.lines = append(box.lines, lineBox{height: height, baseline: style.size, runs: runs})
	}
	if style.ruleBelow {
		offset := height + ruleGap
		last := len(box.lines) - 1
		box.lines[last].rules = []rule{{xStart: 0, yStart: offset, xEnd: textWidth, yEnd: offset, width: ruleWidth}}
	}
	return box, nil
}

func wordsBuild(spans []span, style blockStyle, faces [faceCount]fontFace) ([][]piece, error) {
	assert.That(spans != nil, "spans must not be nil")
	assert.That(style.size > 0, "style size must be positive")
	words := [][]piece{}
	word := []piece{}
	for _, item := range spans {
		for partIndex, part := range strings.Split(item.text, " ") {
			if partIndex > 0 && len(word) > 0 {
				words = append(words, word)
				word = []piece{}
			}
			if part == "" {
				continue
			}
			made, err := pieceMake(part, item.style, style, faces)
			if err != nil {
				return nil, err
			}
			word = append(word, made)
		}
	}
	if len(word) > 0 {
		words = append(words, word)
	}
	return words, nil
}

func pieceMake(text string, style spanStyle, block blockStyle, faces [faceCount]fontFace) (piece, error) {
	assert.That(text != "", "piece text must not be empty")
	assert.That(block.size > 0, "block size must be positive")
	face := faceRegular
	if style.bold || block.bold {
		face = faceBold
	}
	size := block.size
	rise := 0.0
	switch style.script {
	case scriptSuper:
		size = block.size * scriptSizeFactor
		rise = block.size * superRiseFactor
	case scriptSub:
		size = block.size * scriptSizeFactor
		rise = block.size * subRiseFactor
	case scriptNone:
	default:
		assert.Fail("unknown script %d", style.script)
	}
	glyphs, width, err := glyphsMeasure(faces[face], text, size)
	if err != nil {
		return piece{}, err
	}
	made := piece{face: face, script: style.script, size: size, rise: rise, text: text, glyphs: glyphs, width: width}
	return made, nil
}

func glyphsMeasure(face fontFace, text string, size float64) ([]uint16, float64, error) {
	assert.That(size > 0, "size must be positive")
	assert.That(face.unitsPerEm > 0, "face must be parsed")
	glyphs := make([]uint16, 0, len(text))
	units := 0
	for _, character := range text {
		glyph, ok := glyphFind(face, character)
		if !ok {
			return nil, 0, fmt.Errorf("%w: %q U+%04X in %s", errGlyphMissing, character, character, face.name)
		}
		glyphs = append(glyphs, glyph)
		units += int(face.advances[glyph])
	}
	width := float64(units) * size / float64(face.unitsPerEm)
	assert.That(width >= 0, "width must not be negative")
	return glyphs, width, nil
}

func linesFill(words [][]piece, widthAvailable float64, spaceWidth float64) ([][]placedPiece, error) {
	assert.That(widthAvailable > 0, "available width must be positive")
	assert.That(spaceWidth > 0, "space width must be positive")
	lines := [][]placedPiece{}
	line := []placedPiece{}
	cursor := 0.0
	for _, unit := range unitsBuild(words, widthAvailable, spaceWidth) {
		placed, width := unitSet(words, unit, spaceWidth)
		if width > widthAvailable {
			return nil, fmt.Errorf("%w: %q", errWordTooWide, unitText(words, unit))
		}
		if len(line) > 0 {
			if cursor+spaceWidth+width > widthAvailable {
				lines = append(lines, line)
				line = []placedPiece{}
				cursor = 0
			} else {
				cursor += spaceWidth
			}
		}
		for _, item := range placed {
			line = append(line, placedPiece{x: cursor + item.x, piece: item.piece})
		}
		cursor += width
	}
	if len(line) > 0 {
		lines = append(lines, line)
	}
	return lines, nil
}

func wordSet(word []piece) ([]placedPiece, float64) {
	assert.That(len(word) > 0, "a word must have a piece")
	placed := make([]placedPiece, 0, len(word))
	cursor := 0.0
	for index, item := range word {
		if index > 0 && item.script == scriptSuper && word[index-1].script == scriptSub {
			below := placed[index-1]
			placed = append(placed, placedPiece{x: below.x, piece: item})
			cursor = below.x + max(below.piece.width, item.width)
			continue
		}
		placed = append(placed, placedPiece{x: cursor, piece: item})
		cursor += item.width
	}
	assert.That(len(placed) == len(word), "every piece must be placed")
	assert.That(cursor >= 0, "width must not be negative")
	return placed, cursor
}

func wordText(word []piece) string {
	assert.That(len(word) > 0, "a word must have a piece")
	var builder strings.Builder
	for _, item := range word {
		builder.WriteString(item.text)
	}
	return builder.String()
}

func lineRuns(line []placedPiece, indent float64) []textRun {
	assert.That(indent >= 0, "indent must not be negative")
	runs := make([]textRun, 0, len(line))
	for _, placed := range line {
		item := placed.piece
		runs = append(runs, textRun{
			face:   item.face,
			size:   item.size,
			x:      indent + placed.x,
			y:      item.rise,
			text:   item.text,
			glyphs: item.glyphs,
		})
	}
	assert.That(len(runs) == len(line), "every piece must become a run")
	return runs
}

func lineWidth(line []placedPiece) float64 {
	if len(line) == 0 {
		return 0
	}
	last := line[len(line)-1]
	width := last.x + last.piece.width
	assert.That(width >= 0, "width must not be negative")
	return width
}
