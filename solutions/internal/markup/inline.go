package markup

import (
	"errors"
	"strings"

	"github.com/Piechutowski/volt/assert"
)

const inlineRunesMax = 1 << 16

var (
	errInlineTooLong  = errors.New("akapit jest za długi")
	errMathUnclosed   = errors.New("niezamknięty znak $")
	errBoldUnclosed   = errors.New("niezamknięte **")
	errItalicUnclosed = errors.New("niezamknięte __")
	errMathEmpty      = errors.New("pusty wzór $$")
)

func inlineParse(text string) ([]Inline, error) {
	runes := []rune(text)
	if len(runes) > inlineRunesMax {
		return nil, errInlineTooLong
	}
	inlines := []Inline{}
	builder := strings.Builder{}
	bold := false
	italic := false
	position := 0
	for step := 0; step < len(runes) && position < len(runes); step++ {
		character := runes[position]
		pair := inlinePair(runes, position)
		switch {
		case character == '\\' && position+1 < len(runes) && strings.ContainsRune("$*_", runes[position+1]):
			builder.WriteRune(runes[position+1])
			position += 2
		case character == '$':
			end, ok := inlineMathEnd(runes, position+1)
			if !ok {
				return nil, errMathUnclosed
			}
			if end == position+1 {
				return nil, errMathEmpty
			}
			inlines = inlineFlush(inlines, builder.String(), bold, italic)
			builder.Reset()
			math, err := mathParse(string(runes[position+1:end]), false)
			if err != nil {
				return nil, err
			}
			inlines = append(inlines, MathInline{Math: math})
			position = end + 1
		case pair == "**" || pair == "__":
			inlines = inlineFlush(inlines, builder.String(), bold, italic)
			builder.Reset()
			bold = bold != (pair == "**")
			italic = italic != (pair == "__")
			position += 2
		default:
			builder.WriteRune(character)
			position++
		}
	}
	assert.That(position == len(runes), "the scan must consume every rune")
	if bold {
		return nil, errBoldUnclosed
	}
	if italic {
		return nil, errItalicUnclosed
	}
	return inlineFlush(inlines, builder.String(), bold, italic), nil
}

func inlinePair(runes []rune, position int) string {
	assert.That(position >= 0, "position must not be negative")
	assert.That(position < len(runes), "position must be inside the runes")
	if position+1 < len(runes) {
		return string(runes[position : position+2])
	}
	return ""
}

func inlineMathEnd(runes []rune, start int) (int, bool) {
	assert.That(start >= 1, "math starts after a dollar")
	assert.That(start <= len(runes), "math starts inside the runes")
	for index := start; index < len(runes); index++ {
		if runes[index] == '$' && runes[index-1] != '\\' {
			return index, true
		}
	}
	return 0, false
}

func inlineFlush(inlines []Inline, content string, bold bool, italic bool) []Inline {
	if content == "" {
		return inlines
	}
	style := StyleRegular
	if bold && italic {
		style = StyleBoldItalic
	}
	if bold && !italic {
		style = StyleBold
	}
	if italic && !bold {
		style = StyleItalic
	}
	flushed := append(inlines[:len(inlines):len(inlines)], Text{Content: content, Style: style})
	assert.That(len(flushed) == len(inlines)+1, "flush adds one inline")
	return flushed
}
