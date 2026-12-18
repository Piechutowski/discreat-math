package main

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Piechutowski/volt/assert"
)

func spansPlain(text string) []span {
	assert.That(text != "", "text must not be empty")
	return []span{{text: text}}
}

func spansMarkup(spans []span) string {
	var builder strings.Builder
	for _, item := range spans {
		if item.style.bold {
			builder.WriteString("**")
		}
		switch item.style.script {
		case scriptSuper:
			builder.WriteString("^{")
		case scriptSub:
			builder.WriteString("_{")
		case scriptNone:
		}
		for _, character := range item.text {
			if strings.ContainsRune(`\*^_{}`, character) {
				builder.WriteByte('\\')
			}
			builder.WriteRune(character)
		}
		if item.style.script != scriptNone {
			builder.WriteString("}")
		}
		if item.style.bold {
			builder.WriteString("**")
		}
	}
	return builder.String()
}

func spansMerged(spans []span) []span {
	merged := []span{}
	for _, item := range spans {
		last := len(merged) - 1
		if last >= 0 && merged[last].style == item.style {
			merged[last].text += item.text
			continue
		}
		merged = append(merged, item)
	}
	assert.That(len(merged) <= len(spans), "merging must not add spans")
	return merged
}

func TestInlineParseStylesTextByItsMarkers(t *testing.T) {
	bold := spanStyle{bold: true}
	super := spanStyle{script: scriptSuper}
	sub := spanStyle{script: scriptSub}
	long := strings.Repeat("x", lineRuneCountMax)
	cases := []struct {
		name    string
		content string
		spans   []span
	}{
		{"bold toggles on and off", "a **b** c", []span{{text: "a "}, {style: bold, text: "b"}, {text: " c"}}},
		{"a script takes one character or a group", "x^2 y_{i+1}", []span{
			{text: "x"}, {style: super, text: "2"}, {text: " y"}, {style: sub, text: "i+1"},
		}},
		{"a subscript and a superscript stay two spans", "a_n^2", []span{
			{text: "a"}, {style: sub, text: "n"}, {style: super, text: "2"},
		}},
		{"a backslash makes a marker plain text", `a\*b \^c \_d`, spansPlain("a*b ^c _d")},
		{"a lone star is plain text", "2 * 3", spansPlain("2 * 3")},
		{"a group holds an escaped brace", `a_{\}}`, []span{{text: "a"}, {style: sub, text: "}"}}},
		{"bold carries into a script", "**x^{n}**", []span{
			{style: bold, text: "x"}, {style: spanStyle{bold: true, script: scriptSuper}, text: "n"},
		}},
		{"a line at lineRuneCountMax is accepted", long, spansPlain(long)},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			spans, err := inlineParse(item.content)
			if err != nil {
				t.Fatalf("inlineParse(%q): %v", item.content, err)
			}
			if !slices.Equal(spans, item.spans) {
				t.Fatalf("inlineParse(%q) = %v, want %v", item.content, spans, item.spans)
			}
		})
	}
}

func TestInlineParseRejectsMalformedMarkup(t *testing.T) {
	cases := []struct {
		name    string
		content string
		err     error
	}{
		{"bold that never closes", "**a", errBoldUnclosed},
		{"a script at the end of the line", "a^", errScriptUnclosed},
		{"an escape at the end of the line", `a\`, errScriptUnclosed},
		{"a group that never closes", "a_{b", errScriptUnclosed},
		{"a script followed by a space", "a^ b", errScriptEmpty},
		{"a script followed by a closing brace", "a^}", errScriptEmpty},
		{"a script inside a group", "a^{b^c}", errScriptNested},
		{"a group inside a group", "a_{b{c}}", errScriptNested},
		{"a line past lineRuneCountMax", strings.Repeat("x", lineRuneCountMax+1), errLineTooLong},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			_, err := inlineParse(item.content)
			if !errors.Is(err, item.err) {
				t.Fatalf("inlineParse(%q) error = %v, want %v", item.content, err, item.err)
			}
		})
	}
}

func TestMarkupParseGroupsLinesIntoBlocks(t *testing.T) {
	source := "# T\n## S\n### U\n* a\n  * b\n> c\nd\n|h|k|\n|1|2|\n\ne\n|x|\n|y|"
	want := []block{
		blockHeading{level: 1, spans: spansPlain("T")},
		blockHeading{level: 2, spans: spansPlain("S")},
		blockHeading{level: 3, spans: spansPlain("U")},
		blockBullet{level: 1, spans: spansPlain("a")},
		blockBullet{level: 2, spans: spansPlain("b")},
		blockDisplay{spans: spansPlain("c")},
		blockParagraph{spans: spansPlain("d")},
		blockTable{rows: [][][]span{{spansPlain("h"), spansPlain("k")}, {spansPlain("1"), spansPlain("2")}}},
		blockParagraph{spans: spansPlain("e")},
		blockTable{rows: [][][]span{{spansPlain("x")}, {spansPlain("y")}}},
	}
	blocks, err := markupParse([]byte(source))
	if err != nil {
		t.Fatalf("markupParse: %v", err)
	}
	if !reflect.DeepEqual(blocks, want) {
		t.Fatalf("markupParse = %#v, want %#v", blocks, want)
	}
}

func TestMarkupParseAcceptsInputAtItsLimits(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		{"lineCountMax lines", strings.Repeat("a\n", lineCountMax-1) + "a"},
		{"tableColumnCountMax cells", "|" + strings.Repeat("a|", tableColumnCountMax)},
		{"tableRowCountMax rows", strings.Repeat("|a|\n", tableRowCountMax)},
		{"an escaped bar inside a cell", `|a \| b|`},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			_, err := markupParse([]byte(item.source))
			if err != nil {
				t.Fatalf("markupParse: %v", err)
			}
		})
	}
}

func TestMarkupParseRejectsInputPastItsLimits(t *testing.T) {
	cases := []struct {
		name   string
		source string
		err    error
	}{
		{"bytes that are not UTF-8", "a\xff", errSourceEncoding},
		{"more than lineCountMax lines", strings.Repeat("a\n", lineCountMax), errSourceTooLong},
		{"a row without its closing bar", "|a|b", errRowUnclosed},
		{"a row whose last bar is escaped", `|a\|`, errRowUnclosed},
		{"a bar alone", "|", errRowUnclosed},
		{"past tableColumnCountMax cells", "|" + strings.Repeat("a|", tableColumnCountMax+1), errRowColumnsTooMany},
		{"more than tableRowCountMax rows", strings.Repeat("|a|\n", tableRowCountMax+1), errTableRowsTooMany},
		{"rows of different widths", "|a|b|\n|c|\n", errTableRagged},
		{"malformed inline markup in a bullet", "* **a\n", errBoldUnclosed},
		{"malformed inline markup in a cell", "|a^|\n", errScriptUnclosed},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			_, err := markupParse([]byte(item.source))
			if !errors.Is(err, item.err) {
				t.Fatalf("markupParse error = %v, want %v", err, item.err)
			}
		})
	}
}

func FuzzInlineParse(f *testing.F) {
	seeds := []string{"a **b** c", "x^2 y_{i+1}", `a\*b`, "a_n^2", "**x^{n}**", "a^{b^c}", "**", `\`, "a****b"}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, content string) {
		spans, err := inlineParse(content)
		if err != nil {
			return
		}
		markup := spansMarkup(spans)
		if utf8.RuneCountInString(markup) > lineRuneCountMax {
			return
		}
		again, err := inlineParse(markup)
		if err != nil {
			t.Fatalf("inlineParse(%q), printed from %q: %v", markup, content, err)
		}
		if !slices.Equal(spansMerged(again), spansMerged(spans)) {
			t.Fatalf("printing %q as %q changed its spans: %v, then %v", content, markup, spans, again)
		}
	})
}

func FuzzMarkupParse(f *testing.F) {
	for _, seed := range []string{"# T\n* a\n|h|k|\n|1|2|\n", "|a\\|b|", "|", "> x^{2}\n  * y\n"} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, source []byte) {
		blocks, err := markupParse(source)
		if err != nil {
			return
		}
		for _, item := range blocks {
			table, ok := item.(blockTable)
			if !ok {
				continue
			}
			if len(table.rows) > tableRowCountMax {
				t.Fatalf("a table holds %d rows, past tableRowCountMax", len(table.rows))
			}
			for _, row := range table.rows {
				if len(row) != len(table.rows[0]) {
					t.Fatalf("a table holds rows of different widths")
				}
			}
		}
	})
}
