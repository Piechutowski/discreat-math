package main

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Piechutowski/volt/assert"
)

const (
	lineCountMax        = 8192
	lineRuneCountMax    = 2048
	tableColumnCountMax = 8
	tableRowCountMax    = 64
)

var (
	errSourceEncoding    = errors.New("source is not valid UTF-8")
	errSourceTooLong     = errors.New("source has more lines than lineCountMax")
	errLineTooLong       = errors.New("line has more runes than lineRuneCountMax")
	errBoldUnclosed      = errors.New("bold is opened with ** and never closed")
	errScriptUnclosed    = errors.New("script or escape is not closed at the end of the line")
	errScriptEmpty       = errors.New("^ or _ must be followed by a character or by a {group}")
	errScriptNested      = errors.New("a {group} must not contain {, ^ or _")
	errRowUnclosed       = errors.New("table row must end with an unescaped |")
	errRowColumnsTooMany = errors.New("table row has more cells than tableColumnCountMax")
	errTableRowsTooMany  = errors.New("table has more rows than tableRowCountMax")
	errTableRagged       = errors.New("table rows have different numbers of cells")
)

type script uint8

const (
	scriptNone script = iota
	scriptSuper
	scriptSub
)

type spanStyle struct {
	bold   bool
	script script
}

type span struct {
	style spanStyle
	text  string
}

type block interface {
	blockSealed()
}

type blockHeading struct {
	level uint8
	spans []span
}

type blockParagraph struct {
	spans []span
}

type blockBullet struct {
	level uint8
	spans []span
}

type blockDisplay struct {
	spans []span
}

type blockTable struct {
	rows [][][]span
}

func (blockHeading) blockSealed()   {}
func (blockParagraph) blockSealed() {}
func (blockBullet) blockSealed()    {}
func (blockDisplay) blockSealed()   {}
func (blockTable) blockSealed()     {}

type lineKind uint8

const (
	lineParagraph lineKind = iota
	lineHeading
	lineBullet
	lineDisplay
)

func markupParse(source []byte) ([]block, error) {
	if !utf8.Valid(source) {
		return nil, errSourceEncoding
	}
	lines := strings.Split(string(source), "\n")
	if len(lines) > lineCountMax {
		return nil, errSourceTooLong
	}
	blocks := make([]block, 0, len(lines))
	rows := [][][]span{}
	for index, line := range append(lines, "") {
		text := strings.TrimRight(line, " \t\r")
		if strings.HasPrefix(text, "|") {
			row, err := rowParse(text)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", index+1, err)
			}
			rows = append(rows, row)
			continue
		}
		if len(rows) > 0 {
			table, err := tableMake(rows)
			if err != nil {
				return nil, fmt.Errorf("table ending at line %d: %w", index, err)
			}
			blocks = append(blocks, table)
			rows = [][][]span{}
		}
		if text == "" {
			continue
		}
		parsed, err := lineParse(text)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", index+1, err)
		}
		blocks = append(blocks, parsed)
	}
	assert.That(len(rows) == 0, "the closing empty line must flush the last table")
	return blocks, nil
}

func lineParse(text string) (block, error) {
	assert.That(text != "", "line must not be empty")
	kind, level, content := lineClassify(text)
	spans, err := inlineParse(content)
	if err != nil {
		return nil, err
	}
	switch kind {
	case lineHeading:
		assert.That(level >= 1, "heading level must be at least 1")
		return blockHeading{level: level, spans: spans}, nil
	case lineBullet:
		assert.That(level >= 1, "bullet level must be at least 1")
		return blockBullet{level: level, spans: spans}, nil
	case lineDisplay:
		return blockDisplay{spans: spans}, nil
	case lineParagraph:
		return blockParagraph{spans: spans}, nil
	}
	assert.Fail("unknown line kind %d", kind)
	return nil, nil
}

func lineClassify(text string) (lineKind, uint8, string) {
	assert.That(text != "", "line must not be empty")
	switch {
	case strings.HasPrefix(text, "### "):
		return lineHeading, 3, text[len("### "):]
	case strings.HasPrefix(text, "## "):
		return lineHeading, 2, text[len("## "):]
	case strings.HasPrefix(text, "# "):
		return lineHeading, 1, text[len("# "):]
	case strings.HasPrefix(text, "  * "):
		return lineBullet, 2, text[len("  * "):]
	case strings.HasPrefix(text, "* "):
		return lineBullet, 1, text[len("* "):]
	case strings.HasPrefix(text, "> "):
		return lineDisplay, 0, text[len("> "):]
	}
	return lineParagraph, 0, text
}

func rowParse(text string) ([][]span, error) {
	assert.That(strings.HasPrefix(text, "|"), "row must start with a bar")
	cells, err := rowSplit(text)
	if err != nil {
		return nil, err
	}
	row := make([][]span, 0, len(cells))
	for _, cell := range cells {
		spans, err := inlineParse(cell)
		if err != nil {
			return nil, err
		}
		row = append(row, spans)
	}
	assert.That(len(row) == len(cells), "every cell must be parsed")
	return row, nil
}

func rowSplit(text string) ([]string, error) {
	assert.That(strings.HasPrefix(text, "|"), "row must start with a bar")
	if len(text) < 2 {
		return nil, errRowUnclosed
	}
	cells := []string{}
	cell := []rune{}
	escaped := false
	for _, character := range text[1:] {
		if escaped {
			cell = append(cell, '\\', character)
			escaped = false
			continue
		}
		if character == '\\' {
			escaped = true
			continue
		}
		if character == '|' {
			cells = append(cells, strings.TrimSpace(string(cell)))
			cell = cell[:0]
			continue
		}
		cell = append(cell, character)
	}
	if escaped || len(cell) > 0 {
		return nil, errRowUnclosed
	}
	if len(cells) > tableColumnCountMax {
		return nil, errRowColumnsTooMany
	}
	assert.That(len(cells) >= 1, "a closed row must have a cell")
	return cells, nil
}

func tableMake(rows [][][]span) (blockTable, error) {
	assert.That(len(rows) > 0, "table must have a row")
	if len(rows) > tableRowCountMax {
		return blockTable{}, errTableRowsTooMany
	}
	columnCount := len(rows[0])
	for _, row := range rows {
		if len(row) != columnCount {
			return blockTable{}, errTableRagged
		}
	}
	assert.That(columnCount <= tableColumnCountMax, "row split must bound the columns")
	return blockTable{rows: rows}, nil
}

func inlineParse(content string) ([]span, error) {
	tokens, err := inlineTokenize(content)
	if err != nil {
		return nil, err
	}
	spans, err := spansBuild(tokens)
	if err != nil {
		return nil, err
	}
	assert.That(len(spans) <= len(tokens), "every span must come from a token")
	return spans, nil
}

func spansText(spans []span) string {
	assert.That(spans != nil, "spans must not be nil")
	var builder strings.Builder
	for _, item := range spans {
		builder.WriteString(item.text)
	}
	text := builder.String()
	assert.That(len(text) >= len(spans), "every span must hold text")
	return text
}
