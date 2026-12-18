package main

import (
	"strings"
	"unicode/utf8"

	"github.com/Piechutowski/volt/assert"
)

type glueKind uint8

const (
	glueNone glueKind = iota
	glueWeak
	glueStrong
)

const (
	glueWeakWidthFactor = 0.5
	bracketDepthMax     = 64
	operatorRunes       = "∧∨→≡⇔⇒=≠<>≤≥+−·×∈∉⊆∪∩⊨⊢|±:"
)

type wordRange struct {
	start int
	end   int
}

func unitsBuild(words [][]piece, widthAvailable float64, spaceWidth float64) []wordRange {
	assert.That(widthAvailable > 0, "available width must be positive")
	assert.That(spaceWidth > 0, "space width must be positive")
	units := []wordRange{}
	if len(words) == 0 {
		return units
	}
	glue := wordsGlue(words)
	for _, loose := range unitsSplit(glue, wordRange{start: 0, end: len(words)}, glueWeak) {
		if unitWidth(words, loose, spaceWidth) <= widthAvailable*glueWeakWidthFactor {
			units = append(units, loose)
			continue
		}
		for _, firm := range unitsSplit(glue, loose, glueStrong) {
			if unitWidth(words, firm, spaceWidth) <= widthAvailable {
				units = append(units, firm)
				continue
			}
			for index := firm.start; index < firm.end; index++ {
				units = append(units, wordRange{start: index, end: index + 1})
			}
		}
	}
	assert.That(units[0].start == 0, "units must start at the first word")
	assert.That(units[len(units)-1].end == len(words), "units must end at the last word")
	return units
}

func unitsSplit(glue []glueKind, whole wordRange, minimum glueKind) []wordRange {
	assert.That(whole.start < whole.end, "a range must hold a word")
	assert.That(whole.end <= len(glue), "a range must lie inside the words")
	ranges := []wordRange{}
	start := whole.start
	for junction := whole.start + 1; junction < whole.end; junction++ {
		if glue[junction] < minimum {
			ranges = append(ranges, wordRange{start: start, end: junction})
			start = junction
		}
	}
	return append(ranges, wordRange{start: start, end: whole.end})
}

func wordsGlue(words [][]piece) []glueKind {
	assert.That(len(words) > 0, "words must not be empty")
	glue := make([]glueKind, len(words))
	depth := 0
	for index, word := range words {
		if index > 0 {
			glue[index] = glueJoin(words[index-1], word, depth)
		}
		depth = bracketDepthNext(depth, word)
	}
	assert.That(glue[0] == glueNone, "the first word joins nothing before it")
	return glue
}

func glueJoin(before []piece, after []piece, depth int) glueKind {
	assert.That(depth >= 0, "depth must not be negative")
	if wordIsOperator(before) {
		return glueStrong
	}
	if wordIsOperator(after) {
		return glueStrong
	}
	if depth > 0 {
		return glueWeak
	}
	return glueNone
}

func wordIsOperator(word []piece) bool {
	assert.That(len(word) > 0, "a word must have a piece")
	if len(word) > 1 {
		return false
	}
	text := word[0].text
	if utf8.RuneCountInString(text) != 1 {
		return false
	}
	return strings.Contains(operatorRunes, text)
}

func bracketDepthNext(depth int, word []piece) int {
	assert.That(depth >= 0, "depth must not be negative")
	assert.That(depth <= bracketDepthMax, "depth must be bounded")
	next := depth
	for _, item := range word {
		for _, character := range item.text {
			switch character {
			case '(', '[', '{':
				next = min(next+1, bracketDepthMax)
			case ')', ']', '}':
				next = max(next-1, 0)
			}
		}
	}
	return next
}

func unitWidth(words [][]piece, unit wordRange, spaceWidth float64) float64 {
	_, width := unitSet(words, unit, spaceWidth)
	return width
}

func unitSet(words [][]piece, unit wordRange, spaceWidth float64) ([]placedPiece, float64) {
	assert.That(unit.start < unit.end, "a unit must hold a word")
	assert.That(unit.end <= len(words), "a unit must lie inside the words")
	placed := []placedPiece{}
	cursor := 0.0
	for index, word := range words[unit.start:unit.end] {
		if index > 0 {
			cursor += spaceWidth
		}
		pieces, width := wordSet(word)
		for _, item := range pieces {
			placed = append(placed, placedPiece{x: cursor + item.x, piece: item.piece})
		}
		cursor += width
	}
	return placed, cursor
}

func unitText(words [][]piece, unit wordRange) string {
	assert.That(unit.start < unit.end, "a unit must hold a word")
	texts := make([]string, 0, unit.end-unit.start)
	for _, word := range words[unit.start:unit.end] {
		texts = append(texts, wordText(word))
	}
	return strings.Join(texts, " ")
}
