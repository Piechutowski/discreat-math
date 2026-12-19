package markup

import (
	"errors"
	"strings"
	"testing"
)

const sourceValid = `= 1. Rozdział
Wstęp z $x^2$ i **pogrubieniem**.

== Sekcja
+ Zadanie 1
Treść z __kursywą__ i ułamkiem $\frac{1}{2}$.
- punkt pierwszy,
- punkt drugi.

| a | b |
| $1$ | 2 |
$$ \sum_{k=1}^{n} k = \frac{n(n+1)}{2} $$
@rys 100 60
w a 10 10 s $a$
w b 90 10 s $b$
k a b 12 $e$
s b a -12
p a 90
t 50 50 napis
l 0 0 100 0
o 50 30 5
@
?
Podpowiedź \$5 i \*gwiazdka\*.
!
Rozwiązanie.
`

func TestParseBuildsEveryBlockKindFromAValidSource(t *testing.T) {
	document, err := Parse(sourceValid)
	if err != nil {
		t.Fatalf("a valid source fails: %v", err)
	}
	if len(document.Chapters) != 1 {
		t.Fatalf("chapters: got %d, want 1", len(document.Chapters))
	}
	chapter := document.Chapters[0]
	if chapter.Title != "1. Rozdział" || len(chapter.Intro) != 1 || len(chapter.Exercises) != 1 {
		t.Fatalf(
			"chapter shape: title %q, intro %d, exercises %d",
			chapter.Title,
			len(chapter.Intro),
			len(chapter.Exercises),
		)
	}
	exercise := chapter.Exercises[0]
	if exercise.Section != "Sekcja" || exercise.Label != "Zadanie 1" || exercise.Line != 5 {
		t.Fatalf("exercise heading: section %q, label %q, line %d", exercise.Section, exercise.Label, exercise.Line)
	}
	kinds := []string{}
	for _, block := range exercise.Statement {
		kinds = append(kinds, blockKind(block))
	}
	want := "paragraph item item table display figure"
	if strings.Join(kinds, " ") != want {
		t.Fatalf("statement blocks: got %q, want %q", strings.Join(kinds, " "), want)
	}
	if len(exercise.Hint) != 1 || len(exercise.Solution) != 1 {
		t.Fatalf("parts: hint %d, solution %d", len(exercise.Hint), len(exercise.Solution))
	}
	figure := exercise.Statement[5].(Figure)
	if len(figure.Shapes) != 8 || !figure.Shapes[3].Directed || figure.Shapes[2].Directed {
		t.Fatalf("figure shapes: %d, directed flags wrong", len(figure.Shapes))
	}
}

func TestParseKeepsEscapedMarkersAsText(t *testing.T) {
	document, err := Parse(sourceValid)
	if err != nil {
		t.Fatalf("a valid source fails: %v", err)
	}
	hint := document.Chapters[0].Exercises[0].Hint[0].(Paragraph)
	text := ""
	for _, inline := range hint.Inlines {
		if plain, ok := inline.(Text); ok {
			text += plain.Content
		}
	}
	if text != "Podpowiedź $5 i *gwiazdka*." {
		t.Fatalf("escaped text: got %q", text)
	}
}

func blockKind(block Block) string {
	switch block.(type) {
	case Paragraph:
		return "paragraph"
	case Item:
		return "item"
	case Display:
		return "display"
	case Table:
		return "table"
	case Figure:
		return "figure"
	}
	return "unknown"
}

func exerciseWrap(statement string) string {
	return "= R\n+ Z\n" + statement + "\n?\np\n!\nr\n"
}

func TestParseRejectsEachMalformedSourceWithItsReason(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{"empty source", "", "dokument nie ma żadnego rozdziału"},
		{"text before the first chapter", "tekst\n", "treść przed pierwszym rozdziałem"},
		{"exercise before the first chapter", "+ Z\n", "nagłówek przed pierwszym rozdziałem"},
		{"exercise title without visible text", "= R\n+ }\v}\nt\n?\np\n!\nr\n", "nie ma widocznego tekstu"},
		{"marker outside an exercise", "= R\n?\n", "znacznik części poza zadaniem"},
		{"solution before the hint", "= R\n+ Z\nt\n!\nr\n", "rozwiązanie musi następować po podpowiedzi"},
		{"second hint", "= R\n+ Z\nt\n?\np\n?\n", "podpowiedź musi następować po treści"},
		{"exercise without a statement", "= R\n+ Z\n?\np\n!\nr\n", "zadanie bez treści"},
		{"exercise without a hint", "= R\n+ Z\nt\n", "zadanie bez podpowiedzi"},
		{"exercise without a solution", "= R\n+ Z\nt\n?\np\n", "zadanie bez rozwiązania"},
		{"unclosed math", exerciseWrap("$x"), "niezamknięty znak $"},
		{"unclosed bold", exerciseWrap("**x"), "niezamknięte **"},
		{"unclosed italic", exerciseWrap("__x"), "niezamknięte __"},
		{"unknown math command", exerciseWrap("$\\nieznane$"), "nieznane polecenie"},
		{"unclosed math brace", exerciseWrap("$\\frac{1}{2$"), "niezamknięte {"},
		{"double superscript", exerciseWrap("$x^2^3$"), "podwójny indeks"},
		{"figure without its end", exerciseWrap("@rys 10 10\nw a 1 1 c"), "rysunek bez zamykającego wiersza @"},
		{"figure header without height", exerciseWrap("@rys 10\n@"), "nagłówek rysunku"},
		{"figure wider than the limit", exerciseWrap("@rys 481 10\n@"), "zły rozmiar rysunku"},
		{"edge to an unknown vertex", exerciseWrap("@rys 10 10\nw a 1 1 c\nk a b 0\n@"), "nieznany wierzchołek"},
		{"unknown figure command", exerciseWrap("@rys 10 10\nq 1\n@"), "nieznane polecenie rysunku"},
		{"circle with zero radius", exerciseWrap("@rys 10 10\no 1 1 0\n@"), "promień okręgu"},
		{"ragged table", exerciseWrap("| a | b |\n| c |"), "inną liczbę kolumn"},
		{
			"table past the column limit",
			exerciseWrap("|" + strings.Repeat(" a |", tableColumnsMax+1)),
			"za dużo kolumn",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := Parse(testCase.source)
			if err == nil {
				t.Fatalf("malformed source accepted: %q", testCase.source)
			}
			if !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("error %q does not name %q", err.Error(), testCase.want)
			}
		})
	}
}

func TestParseRejectsASourcePastTheLineLimit(t *testing.T) {
	_, err := Parse(strings.Repeat("\n", lineCountMax))
	if !errors.Is(err, errLinesTooMany) {
		t.Fatalf("a source of %d lines: got %v", lineCountMax+1, err)
	}
}

func TestParseAcceptsInputExactlyAtTheLimits(t *testing.T) {
	sources := []string{
		exerciseWrap("@rys 480 480\nw a 480 480 c\nw b -480 -480 c\nk a b 480\n@"),
		exerciseWrap("|" + strings.Repeat(" a |", tableColumnsMax)),
		strings.Repeat("\n", lineCountMax-len(strings.Split(exerciseWrap("t"), "\n"))) + exerciseWrap("t"),
	}
	for index, source := range sources {
		if _, err := Parse(source); err != nil {
			t.Fatalf("source %d at the limit fails: %v", index, err)
		}
	}
}

func FuzzParse(f *testing.F) {
	f.Add(sourceValid)
	f.Add(exerciseWrap("$\\frac{a}{b}^{2}_{3} \\sqrt{x}$ **b** __i__"))
	f.Add(exerciseWrap("@rys 50 50\nw a 1 1 n $a$\nps a 45 $p$\n@"))
	f.Add(exerciseWrap("| $x$ | **y** |\n| 1 | 2 |"))
	f.Add(exerciseWrap(`a \textcolor{red}{b $\textcolor{blue}{x}^2$ \textcolor{navy}{{c}}} \{d\}`))
	f.Add(exerciseWrap(`$$ \textcolor{green}{\frac{1}{2}} + x^\textcolor{purple}{n} \textcolor{grey}{\sqrt{y}} $$`))
	f.Add("= R\n=== \\textcolor{red}{Śródtytuł}\n+ Zadanie \\textcolor{red}{13*}\nt\n?\n=== P\np\n!\nr\n")
	f.Add("= Teoria\n=== Pojęcia\n- punkt $\\textcolor{red}{a}$\n| \\textcolor{blue}{x} | y |\n")
	f.Add(exerciseWrap(`\textcolor{red}{a {b} \textcolor{blue}{c`))
	f.Add(exerciseWrap("@rys 50 50\nc red\nw a 1 1 n\nc -\np a 45\nc navy\nlh 0 0 9 9\nc\n@"))
	f.Add(exerciseWrap("@rys 50 50\nc green\nr 0 0 20 10\nr 5 5 5 9\nc -\nr -1 2 3\n@"))
	f.Fuzz(func(t *testing.T, source string) {
		theory, errTheory := ParseTheory(source)
		if errTheory == nil {
			for _, chapter := range theory.Chapters {
				if len(chapter.Exercises) > 0 {
					t.Fatalf("an accepted theory has exercises")
				}
			}
		}
		document, err := Parse(source)
		if err != nil {
			return
		}
		if len(document.Chapters) == 0 {
			t.Fatalf("an accepted source has no chapter")
		}
		for _, chapter := range document.Chapters {
			blocksColorsCheck(t, chapter.Intro)
			for _, exercise := range chapter.Exercises {
				if len(exercise.Statement) == 0 || len(exercise.Hint) == 0 || len(exercise.Solution) == 0 {
					t.Fatalf("an accepted exercise misses a part at line %d", exercise.Line)
				}
				inlinesColorsCheck(t, exercise.Title)
				blocksColorsCheck(t, exercise.Statement)
				blocksColorsCheck(t, exercise.Solution)
			}
		}
	})
}

func blocksColorsCheck(t *testing.T, blocks []Block) {
	t.Helper()
	for _, block := range blocks {
		switch typed := block.(type) {
		case Paragraph:
			inlinesColorsCheck(t, typed.Inlines)
		case Item:
			inlinesColorsCheck(t, typed.Inlines)
		case Heading:
			inlinesColorsCheck(t, typed.Inlines)
			if typed.Label == "" {
				t.Fatalf("an accepted subheading has no label")
			}
		case Display:
			mathColorsCheck(t, typed.Math)
		}
	}
}

func inlinesColorsCheck(t *testing.T, inlines []Inline) {
	t.Helper()
	for _, inline := range inlines {
		switch typed := inline.(type) {
		case Text:
			if typed.Color >= ColorCount || typed.Content == "" {
				t.Fatalf("an accepted text has colour %d and content %q", typed.Color, typed.Content)
			}
		case MathInline:
			if typed.Color >= ColorCount {
				t.Fatalf("an accepted formula has colour %d", typed.Color)
			}
			mathColorsCheck(t, typed.Math)
		}
	}
}

func mathColorsCheck(t *testing.T, math Math) {
	t.Helper()
	for index, node := range math.Nodes {
		if node.Color >= ColorCount {
			t.Fatalf("node %d has colour %d", index, node.Color)
		}
		for _, child := range node.Children {
			if int(child) >= index {
				t.Fatalf("node %d has the later child %d", index, child)
			}
		}
	}
}
