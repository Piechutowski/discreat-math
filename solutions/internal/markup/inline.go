package markup

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Piechutowski/volt/assert"
)

const (
	inlineRunesMax = 1 << 16
	colorCommand   = "\\textcolor"
	colorSpansMax  = 16
)

var (
	errInlineTooLong  = errors.New("akapit jest za długi")
	errMathUnclosed   = errors.New("niezamknięty znak $")
	errBoldUnclosed   = errors.New("niezamknięte **")
	errItalicUnclosed = errors.New("niezamknięte __")
	errMathEmpty      = errors.New("pusty wzór $$")
	errColorSyntax    = errors.New("po \\textcolor musi być {kolor}{treść}")
	errColorUnclosed  = errors.New("niezamknięte \\textcolor{kolor}{treść}")
	errColorTooDeep   = errors.New("za dużo zagnieżdżonych \\textcolor")
)

type colorSpan struct {
	color Color
	depth int
}

type inlineScanner struct {
	runes    []rune
	position int
	inlines  []Inline
	builder  strings.Builder
	bold     bool
	italic   bool
	spans    []colorSpan
}

func inlineParse(text string) ([]Inline, error) {
	runes := []rune(text)
	if len(runes) > inlineRunesMax {
		return nil, errInlineTooLong
	}
	scanner := &inlineScanner{runes: runes, inlines: []Inline{}}
	for step := 0; step < len(runes) && scanner.position < len(runes); step++ {
		before := scanner.position
		if err := scanner.step(); err != nil {
			return nil, err
		}
		assert.That(scanner.position > before, "each step consumes a rune")
	}
	assert.That(scanner.position == len(runes), "the scan must consume every rune")
	if scanner.bold {
		return nil, errBoldUnclosed
	}
	if scanner.italic {
		return nil, errItalicUnclosed
	}
	if len(scanner.spans) > 0 {
		return nil, errColorUnclosed
	}
	scanner.flush()
	return scanner.inlines, nil
}

func (scanner *inlineScanner) step() error {
	runes := scanner.runes
	position := scanner.position
	assert.That(position < len(runes), "a step starts inside the runes")
	character := runes[position]
	pair := inlinePair(runes, position)
	switch {
	case character == '\\' && position+1 < len(runes) && strings.ContainsRune("$*_{}", runes[position+1]):
		scanner.builder.WriteRune(runes[position+1])
		scanner.position += 2
	case character == '\\' && runesPrefixed(runes, position, colorCommand):
		return scanner.colorOpen()
	case character == '$':
		return scanner.math()
	case pair == "**" || pair == "__":
		scanner.flush()
		scanner.bold = scanner.bold != (pair == "**")
		scanner.italic = scanner.italic != (pair == "__")
		scanner.position += 2
	case character == '{' && len(scanner.spans) > 0:
		scanner.spans[len(scanner.spans)-1].depth++
		scanner.builder.WriteRune(character)
		scanner.position++
	case character == '}' && len(scanner.spans) > 0:
		scanner.colorBrace()
	default:
		scanner.builder.WriteRune(character)
		scanner.position++
	}
	return nil
}

func (scanner *inlineScanner) colorOpen() error {
	runes := scanner.runes
	start := scanner.position + len(colorCommand)
	assert.That(runesPrefixed(runes, scanner.position, colorCommand), "a colour span starts with its command")
	if start >= len(runes) || runes[start] != '{' {
		return errColorSyntax
	}
	end := start + 1
	for end < len(runes) && runes[end] != '}' {
		end++
	}
	if end+1 >= len(runes) || runes[end+1] != '{' {
		return errColorSyntax
	}
	name := string(runes[start+1 : end])
	color, ok := colorFind(name)
	if !ok {
		return fmt.Errorf("nieznany kolor %q", name)
	}
	if len(scanner.spans) >= colorSpansMax {
		return errColorTooDeep
	}
	scanner.flush()
	scanner.spans = append(scanner.spans, colorSpan{color: color})
	scanner.position = end + 2
	return nil
}

func (scanner *inlineScanner) colorBrace() {
	top := len(scanner.spans) - 1
	assert.That(top >= 0, "a closing brace belongs to a span")
	assert.That(scanner.runes[scanner.position] == '}', "only a closing brace ends a span")
	if scanner.spans[top].depth > 0 {
		scanner.spans[top].depth--
		scanner.builder.WriteRune('}')
	} else {
		scanner.flush()
		scanner.spans = scanner.spans[:top]
	}
	scanner.position++
}

func (scanner *inlineScanner) math() error {
	runes := scanner.runes
	position := scanner.position
	assert.That(runes[position] == '$', "inline math starts with a dollar")
	end, ok := inlineMathEnd(runes, position+1)
	if !ok {
		return errMathUnclosed
	}
	if end == position+1 {
		return errMathEmpty
	}
	scanner.flush()
	math, err := mathParse(string(runes[position+1:end]), false)
	if err != nil {
		return err
	}
	scanner.inlines = append(scanner.inlines, MathInline{Math: math, Color: scanner.color()})
	scanner.position = end + 1
	return nil
}

func (scanner *inlineScanner) color() Color {
	if len(scanner.spans) == 0 {
		return ColorNone
	}
	color := scanner.spans[len(scanner.spans)-1].color
	assert.That(color > ColorNone && color < ColorCount, "a span carries a known colour")
	return color
}

func (scanner *inlineScanner) flush() {
	content := scanner.builder.String()
	scanner.builder.Reset()
	scanner.inlines = inlineFlush(scanner.inlines, content, scanner.bold, scanner.italic, scanner.color())
}

func runesPrefixed(runes []rune, position int, prefix string) bool {
	assert.That(position >= 0, "position must not be negative")
	assert.That(prefix != "", "a prefix has runes")
	index := position
	for _, character := range prefix {
		if index >= len(runes) || runes[index] != character {
			return false
		}
		index++
	}
	return true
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

func inlineFlush(inlines []Inline, content string, bold bool, italic bool, color Color) []Inline {
	assert.That(color < ColorCount, "the colour must be known")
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
	flushed := append(inlines[:len(inlines):len(inlines)], Text{Content: content, Style: style, Color: color})
	assert.That(len(flushed) == len(inlines)+1, "flush adds one inline")
	return flushed
}
