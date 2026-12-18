package markup

import (
	"errors"
	"strings"
	"testing"
)

type inlineShape struct {
	content string
	style   Style
	color   Color
}

func inlineShapes(inlines []Inline) []inlineShape {
	shapes := []inlineShape{}
	for _, inline := range inlines {
		switch typed := inline.(type) {
		case Text:
			shapes = append(shapes, inlineShape{content: typed.Content, style: typed.Style, color: typed.Color})
		case MathInline:
			shapes = append(shapes, inlineShape{content: "$", color: typed.Color})
		}
	}
	return shapes
}

func shapesEqual(got []inlineShape, want []inlineShape) bool {
	if len(got) != len(want) {
		return false
	}
	for index := range got {
		if got[index] != want[index] {
			return false
		}
	}
	return true
}

func TestColorSpansInProseCarryTheirColourAndNestInnermostFirst(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   []inlineShape
	}{
		{"plain span", `a \textcolor{red}{b} c`, []inlineShape{
			{"a ", StyleRegular, ColorNone}, {"b", StyleRegular, ColorRed}, {" c", StyleRegular, ColorNone},
		}},
		{"span with math and bold", `\textcolor{blue}{x $y$ **z**}`, []inlineShape{
			{"x ", StyleRegular, ColorBlue}, {"$", StyleRegular, ColorBlue}, {" ", StyleRegular, ColorBlue},
			{"z", StyleBold, ColorBlue},
		}},
		{"nested spans", `\textcolor{red}{a \textcolor{navy}{b} c}`, []inlineShape{
			{"a ", StyleRegular, ColorRed}, {"b", StyleRegular, ColorNavy}, {" c", StyleRegular, ColorRed},
		}},
		{"balanced braces inside", `\textcolor{green}{f = {1, 2}}`, []inlineShape{
			{"f = {1, 2}", StyleRegular, ColorGreen},
		}},
		{"escaped braces", `\{a\} \textcolor{purple}{\}}`, []inlineShape{
			{"{a} ", StyleRegular, ColorNone}, {"}", StyleRegular, ColorPurple},
		}},
		{"lone braces outside spans stay text", `{x} }`, []inlineShape{{"{x} }", StyleRegular, ColorNone}}},
		{"every colour name", `\textcolor{grey}{g}`, []inlineShape{{"g", StyleRegular, ColorGrey}}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			inlines, err := inlineParse(testCase.source)
			if err != nil {
				t.Fatalf("the span fails: %v", err)
			}
			if got := inlineShapes(inlines); !shapesEqual(got, testCase.want) {
				t.Fatalf("got %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestColorSpansWorkInTitlesTableCellsItemsAndSubheadings(t *testing.T) {
	source := "= R\n=== Śródtytuł \\textcolor{red}{czerwony}\nWstęp.\n" +
		"+ Zadanie \\textcolor{red}{13*}\n- \\textcolor{blue}{punkt}\n| \\textcolor{green}{x} | y |\n?\np\n!\nr\n"
	document, err := Parse(source)
	if err != nil {
		t.Fatalf("the coloured source fails: %v", err)
	}
	chapter := document.Chapters[0]
	heading, ok := chapter.Intro[0].(Heading)
	if !ok || heading.Label != "Śródtytuł czerwony" {
		t.Fatalf("the subheading is %#v", chapter.Intro[0])
	}
	if shapes := inlineShapes(heading.Inlines); shapes[len(shapes)-1].color != ColorRed {
		t.Fatalf("the subheading span lost its colour: %+v", shapes)
	}
	exercise := chapter.Exercises[0]
	if exercise.Label != "Zadanie 13*" {
		t.Fatalf("the bookmark label is %q, want %q", exercise.Label, "Zadanie 13*")
	}
	if shapes := inlineShapes(exercise.Title); shapes[1] != (inlineShape{"13*", StyleRegular, ColorRed}) {
		t.Fatalf("the title span is %+v", shapes)
	}
	item := exercise.Statement[0].(Item)
	if shapes := inlineShapes(item.Inlines); shapes[0].color != ColorBlue {
		t.Fatalf("the item span is %+v", shapes)
	}
	table := exercise.Statement[1].(Table)
	if shapes := inlineShapes(table.Rows[0][0]); shapes[0].color != ColorGreen {
		t.Fatalf("the cell span is %+v", shapes)
	}
	if shapes := inlineShapes(table.Rows[0][1]); shapes[0].color != ColorNone {
		t.Fatalf("the plain cell has a colour: %+v", shapes)
	}
}

func TestLabelPlainDropsColourMarkupAndKeepsItsContent(t *testing.T) {
	cases := map[string]string{
		`Zadanie \textcolor{red}{13*}`:                       "Zadanie 13*",
		`\textcolor{navy}{Zbiory} i \textcolor{grey}{$A^c$}`: "Zbiory i Ac",
		`Zadanie 7`:                              "Zadanie 7",
		`\textcolor{blue}{a \textcolor{red}{b}}`: "a b",
	}
	for source, want := range cases {
		if got := labelPlain(source); got != want {
			t.Fatalf("labelPlain(%q) = %q, want %q", source, got, want)
		}
	}
}

func mathColors(t *testing.T, source string) map[string]Color {
	t.Helper()
	math, err := mathParse(source, true)
	if err != nil {
		t.Fatalf("the math %q fails: %v", source, err)
	}
	colors := map[string]Color{}
	for _, node := range math.Nodes {
		if node.Kind == NodeAtom {
			colors[node.Text] = node.Color
		}
	}
	return colors
}

func TestColorGroupsInMathColourTheirNodesAndNestInnermostFirst(t *testing.T) {
	colors := mathColors(t, `\textcolor{red}{a \textcolor{blue}{b} c} + d`)
	want := map[string]Color{"a": ColorRed, "b": ColorBlue, "c": ColorRed, "+": ColorNone, "d": ColorNone}
	for text, color := range want {
		if colors[text] != color {
			t.Fatalf("atom %q has colour %d, want %d", text, colors[text], color)
		}
	}
	math, err := mathParse(`x^\textcolor{green}{2}`, false)
	if err != nil {
		t.Fatalf("a coloured script fails: %v", err)
	}
	scripts := math.Nodes[len(math.Nodes)-2]
	if scripts.Kind != NodeScripts || math.Nodes[scripts.Second].Color != ColorGreen {
		t.Fatalf("the coloured script is not a green row: %+v", scripts)
	}
	braces := mathColors(t, `\textcolor{purple}{\{1\}}`)
	if braces["1"] != ColorPurple || braces["{"] != ColorPurple {
		t.Fatalf("set braces inside a colour group lost it: %+v", braces)
	}
	fraction, err := mathParse(`\textcolor{red}{\frac{1}{2}}`, true)
	if err != nil {
		t.Fatalf("a coloured fraction fails: %v", err)
	}
	if root := fraction.Nodes[fraction.Root()]; fraction.Nodes[root.Children[0]].Color != ColorRed {
		t.Fatalf("the fraction node is not red")
	}
}

func TestColorRejectsUnknownNamesAndUnbalancedSpansWithALine(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{"unknown colour in prose", exerciseWrap(`\textcolor{pink}{x}`), `nieznany kolor "pink"`},
		{"unknown colour in math", exerciseWrap(`$\textcolor{Red}{x}$`), `nieznany kolor "Red"`},
		{"unclosed span", exerciseWrap(`\textcolor{red}{x`), "niezamknięte \\textcolor"},
		{"unbalanced inner brace", exerciseWrap(`\textcolor{red}{a {b}`), "niezamknięte \\textcolor"},
		{"span without content braces", exerciseWrap(`\textcolor{red} x`), "po \\textcolor musi być"},
		{"span without a name", exerciseWrap(`\textcolor`), "po \\textcolor musi być"},
		{"math group without braces", exerciseWrap(`$\textcolor{red}x$`), "oczekiwano {"},
		{"math colour without a name", exerciseWrap(`$\textcolor x$`), "po \\textcolor musi być"},
		{"unclosed math group", exerciseWrap(`$\textcolor{red}{x$`), "niezamknięte {"},
		{"unclosed span in a title", "= R\n+ Z \\textcolor{red}{1\nt\n?\np\n!\nr\n", "wiersz 2"},
		{"unknown colour in a cell", exerciseWrap(`| \textcolor{teal}{x} |`), "wiersz 3"},
		{"unknown colour in a subheading", "= R\n\n=== \\textcolor{gray}{x}\n", "wiersz 3"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := Parse(testCase.source)
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("error %v does not name %q", err, testCase.want)
			}
		})
	}
	if _, err := inlineParse(strings.Repeat(`\textcolor{red}{`, colorSpansMax+1)); !errors.Is(err, errColorTooDeep) {
		t.Fatalf("too deep nesting gives %v", err)
	}
}

func TestSubheadingIsABlockWhereverBlocksAreAllowed(t *testing.T) {
	source := "= R\n=== Wstęp\nTekst.\n+ Z\n=== W treści\nt\n?\n=== W podpowiedzi\np\n!\n=== W rozwiązaniu\nr\n"
	document, err := Parse(source)
	if err != nil {
		t.Fatalf("subheadings fail: %v", err)
	}
	chapter := document.Chapters[0]
	exercise := chapter.Exercises[0]
	parts := [][]Block{chapter.Intro, exercise.Statement, exercise.Hint, exercise.Solution}
	labels := []string{"Wstęp", "W treści", "W podpowiedzi", "W rozwiązaniu"}
	for index, blocks := range parts {
		heading, ok := blocks[0].(Heading)
		if !ok || heading.Label != labels[index] {
			t.Fatalf("part %d starts with %#v", index, blocks[0])
		}
	}
	if _, err := Parse("=== Przed rozdziałem\n"); err == nil {
		t.Fatalf("a subheading before the first chapter is accepted")
	}
	if _, err := Parse("= R\n===\n"); err != nil {
		t.Fatalf("three equals signs alone are text, got %v", err)
	}
}
