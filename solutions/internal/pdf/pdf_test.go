package pdf_test

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/Piechutowski/discreat-math/solutions/internal/draw"
	"github.com/Piechutowski/discreat-math/solutions/internal/layout"
	"github.com/Piechutowski/discreat-math/solutions/internal/markup"
	"github.com/Piechutowski/discreat-math/solutions/internal/pdf"
)

const xrefEntryLength = 20

const sourceSample = `= 1. Logika
Wstęp: zażółć gęślą jaźń, ĄĆĘŁŃÓŚŹŻ.

== Sekcja
+ Zadanie 1
Udowodnij, że $\sum_{k=1}^{n} k = \frac{n(n+1)}{2}$ dla $n \ge 1$.
| $p$ | $q$ | $p \to q$ |
| 1 | 0 | 0 |
@rys 120 60
w a 10 10 s $a$
w b 110 10 s $b$
s a b 20 $e$
p b 90
@
?
Indukcja.
!
$$ \binom{n}{2} = \frac{n(n-1)}{2} $$
`

func bookBuild(t *testing.T, source string, language layout.Language) draw.Book {
	t.Helper()
	document, err := markup.Parse(source)
	if err != nil {
		t.Fatalf("the sample does not parse: %v", err)
	}
	book, err := layout.Build(document, language)
	if err != nil {
		t.Fatalf("the sample does not lay out: %v", err)
	}
	return book
}

func TestRenderWritesACrossReferenceTableThatPointsAtEveryObject(t *testing.T) {
	for _, language := range []layout.Language{layout.Polish(), layout.English()} {
		book := bookBuild(t, sourceSample, language)
		content, err := pdf.Render(book, draw.ThemeDark())
		if err != nil {
			t.Fatalf("render fails: %v", err)
		}
		if !bytes.HasPrefix(content, []byte("%PDF-1.7\n")) || !bytes.HasSuffix(content, []byte("%%EOF\n")) {
			t.Fatalf("the file lacks its header or its end marker")
		}
		xrefCheck(t, content)
	}
}

func xrefCheck(t *testing.T, content []byte) {
	t.Helper()
	tail := string(content[bytes.LastIndex(content, []byte("startxref\n")):])
	fields := strings.Fields(tail)
	start, err := strconv.Atoi(fields[1])
	if err != nil || start <= 0 || start >= len(content) {
		t.Fatalf("startxref is not an offset inside the file: %q", fields[1])
	}
	table := string(content[start:])
	if !strings.HasPrefix(table, "xref\n0 ") {
		t.Fatalf("startxref does not point at the xref table")
	}
	header := strings.SplitN(table, "\n", 3)
	count, err := strconv.Atoi(strings.TrimPrefix(header[1], "0 "))
	if err != nil || count < 2 {
		t.Fatalf("the xref table has no object count: %q", header[1])
	}
	entries := header[2]
	for number := 1; number < count; number++ {
		entry := entries[number*xrefEntryLength : (number+1)*xrefEntryLength]
		offset, err := strconv.Atoi(entry[:10])
		if err != nil {
			t.Fatalf("object %d has no offset: %q", number, entry)
		}
		want := strconv.Itoa(number) + " 0 obj"
		if !bytes.HasPrefix(content[offset:], []byte(want)) {
			t.Fatalf("object %d: offset %d points at %q", number, offset, content[offset:offset+len(want)])
		}
	}
}

func TestRenderIsDeterministicAndLanguagesDiffer(t *testing.T) {
	first, errFirst := pdf.Render(bookBuild(t, sourceSample, layout.Polish()), draw.ThemeDark())
	second, errSecond := pdf.Render(bookBuild(t, sourceSample, layout.Polish()), draw.ThemeDark())
	english, errEnglish := pdf.Render(bookBuild(t, sourceSample, layout.English()), draw.ThemeDark())
	if errFirst != nil || errSecond != nil || errEnglish != nil {
		t.Fatalf("render fails: %v %v %v", errFirst, errSecond, errEnglish)
	}
	if !bytes.Equal(first, second) {
		t.Fatalf("two renders of one book differ")
	}
	if bytes.Equal(first, english) {
		t.Fatalf("the Polish and the English book give the same file")
	}
}

func TestBuildRejectsWhatDoesNotFitOrHasNoGlyph(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{"figure wider than the text", "= R\n+ Z\n@rys 480 20\n@\n?\np\n!\nr\n", "rysunek ma"},
		{"character without a glyph", "= R\n+ Z\n漢\n?\np\n!\nr\n", "nie ma glifu"},
		{
			"word wider than a line",
			"= R\n+ Z\n" + strings.Repeat("m", 200) + "\n?\np\n!\nr\n",
			"nie mieści się w wierszu",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			document, err := markup.Parse(testCase.source)
			if err != nil {
				t.Fatalf("the source does not parse: %v", err)
			}
			_, err = layout.Build(document, layout.English())
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("error %v does not name %q", err, testCase.want)
			}
		})
	}
}
