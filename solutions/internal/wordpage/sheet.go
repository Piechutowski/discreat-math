package wordpage

import (
	"fmt"
	"strings"

	"github.com/Piechutowski/volt/assert"
)

const (
	sheetLinesMax    = 4096
	patternsMax      = 64
	fieldSeparator   = " | "
	patternFields    = 5
	questionFields   = 2
	cuesSeparator    = "; "
	patternMark      = "= "
	questionMark     = "+ "
	noteMark         = "> "
	familyShape      = "shape"
	familyCondition  = "condition"
	familyCertainty  = "certain"
	lineNumberOffset = 1
)

type sheet struct {
	patterns []pattern
}

type pattern struct {
	name      string
	family    string
	formula   string
	advice    string
	cues      []string
	questions []question
}

type question struct {
	name        string
	calculation string
	text        []piece
	note        []piece
}

type piece struct {
	words   string
	pattern string
}

func sheetParse(source string) (sheet, error) {
	lines := strings.Split(source, "\n")
	if len(lines) > sheetLinesMax {
		return sheet{}, fmt.Errorf("the sheet has %d lines, at most %d are allowed", len(lines), sheetLinesMax)
	}
	parsed := sheet{}
	for index, line := range lines {
		if line == "" {
			continue
		}
		if err := parsed.lineAdd(line); err != nil {
			return sheet{}, fmt.Errorf("line %d: %w", index+lineNumberOffset, err)
		}
	}
	if err := parsed.check(); err != nil {
		return sheet{}, err
	}
	assert.That(len(parsed.patterns) > 0, "a checked sheet has patterns")
	assert.That(len(parsed.patterns) <= patternsMax, "a checked sheet has few patterns")
	return parsed, nil
}

func (sheet *sheet) lineAdd(line string) error {
	assert.That(line != "", "an empty line is skipped before")
	if content, found := strings.CutPrefix(line, patternMark); found {
		next, err := patternParse(content)
		if err != nil {
			return err
		}
		sheet.patterns = append(sheet.patterns, next)
		return nil
	}
	if len(sheet.patterns) == 0 {
		return fmt.Errorf("the first line must name a pattern")
	}
	last := &sheet.patterns[len(sheet.patterns)-1]
	if content, found := strings.CutPrefix(line, questionMark); found {
		fields := strings.Split(content, fieldSeparator)
		if len(fields) != questionFields || fields[0] == "" || fields[1] == "" {
			return fmt.Errorf("a question needs a name and a calculation")
		}
		last.questions = append(last.questions, question{name: fields[0], calculation: fields[1]})
		return nil
	}
	if len(last.questions) == 0 {
		return fmt.Errorf("the text %q belongs to no question", line)
	}
	return last.questions[len(last.questions)-1].textAdd(line)
}

func patternParse(content string) (pattern, error) {
	fields := strings.Split(content, fieldSeparator)
	if len(fields) != patternFields {
		return pattern{}, fmt.Errorf("a pattern has %d fields, not %d", patternFields, len(fields))
	}
	for _, field := range fields {
		if strings.TrimSpace(field) == "" {
			return pattern{}, fmt.Errorf("a pattern has an empty field")
		}
	}
	family := fields[1]
	if family != familyShape && family != familyCondition && family != familyCertainty {
		return pattern{}, fmt.Errorf("the family %q is unknown", family)
	}
	assert.That(fields[0] != "", "a pattern has a name")
	return pattern{
		name: fields[0], family: family, formula: fields[2], advice: fields[3],
		cues: strings.Split(fields[4], cuesSeparator),
	}, nil
}

func (question *question) textAdd(line string) error {
	assert.That(question.name != "", "a question has a name")
	content, isNote := strings.CutPrefix(line, noteMark)
	pieces, err := piecesParse(content)
	if err != nil {
		return err
	}
	if isNote && question.note == nil {
		question.note = pieces
		return nil
	}
	if !isNote && question.text == nil {
		question.text = pieces
		return nil
	}
	return fmt.Errorf("the question %s has two texts or two notes", question.name)
}

func piecesParse(content string) ([]piece, error) {
	pieces := []piece{}
	rest := content
	for range len(content) {
		before, after, found := strings.Cut(rest, "[")
		if before != "" {
			pieces = append(pieces, piece{words: before})
		}
		if !found {
			break
		}
		words, target, linked := strings.Cut(after, "](")
		name, next, closed := strings.Cut(target, ")")
		if !linked || !closed || words == "" || name == "" || strings.Contains(words, "[") {
			return nil, fmt.Errorf("the marked words %q name no pattern", after)
		}
		pieces = append(pieces, piece{words: words, pattern: name})
		rest = next
	}
	if len(pieces) == 0 {
		return nil, fmt.Errorf("a text is empty")
	}
	return pieces, nil
}
