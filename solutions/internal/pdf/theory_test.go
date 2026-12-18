package pdf_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Piechutowski/discreat-math/solutions/internal/draw"
	"github.com/Piechutowski/discreat-math/solutions/internal/layout"
	"github.com/Piechutowski/discreat-math/solutions/internal/markup"
	"github.com/Piechutowski/discreat-math/solutions/internal/pdf"
)

const theorySample = `= 1. Logika
Krótki wstęp do rachunku zdań.

=== Spójniki \textcolor{red}{i tabele}
- negacja $\sim p$,
- koniunkcja $p \wedge q$.
$$ \textcolor{blue}{p \to q} \equiv \sim p \vee q $$
| $p$ | $q$ | $p \to q$ |
| 1 | 0 | 0 |

=== Prawa de Morgana
Akapit.

= 2. Relacje
Relacja to podzbiór iloczynu kartezjańskiego.
=== Własności
Zwrotność, symetria, przechodniość.
`

func theoryBuild(t *testing.T, language layout.Language) draw.Book {
	t.Helper()
	document, err := markup.ParseTheory(theorySample)
	if err != nil {
		t.Fatalf("the theory sample does not parse: %v", err)
	}
	book, err := layout.BuildTheory(document, language)
	if err != nil {
		t.Fatalf("the theory sample does not lay out: %v", err)
	}
	return book
}

func TestTheoryBuildsACoverChapterPagesAndSubheadingBookmarks(t *testing.T) {
	book := theoryBuild(t, layout.Polish())
	if len(book.Pages) != 3 {
		t.Fatalf("the theory has %d pages, want a cover and one page per chapter", len(book.Pages))
	}
	if len(book.Pages[0].Links) != 4 {
		t.Fatalf("the cover has %d links, want two per chapter", len(book.Pages[0].Links))
	}
	want := []draw.OutlineEntry{
		{Title: "1. Logika", Level: 0, Page: 1},
		{Title: "Spójniki i tabele", Level: 1, Page: 1},
		{Title: "Prawa de Morgana", Level: 1, Page: 1},
		{Title: "2. Relacje", Level: 0, Page: 2},
		{Title: "Własności", Level: 1, Page: 2},
	}
	if len(book.Outline) != len(want) {
		t.Fatalf("the outline has %d entries, want %d", len(book.Outline), len(want))
	}
	for index, entry := range want {
		got := book.Outline[index]
		if got.Title != entry.Title || got.Level != entry.Level || got.Page != entry.Page {
			t.Fatalf("bookmark %d is %+v, want %+v", index, got, entry)
		}
	}
	if book.Outline[1].Y <= book.Outline[2].Y {
		t.Fatalf("the second subheading is not below the first")
	}
	for _, link := range book.Pages[0].Links {
		if link.TargetPage != 1 && link.TargetPage != 2 {
			t.Fatalf("a contents link points at page %d", link.TargetPage)
		}
	}
	if !strings.Contains(book.Title, "teoria") {
		t.Fatalf("the theory title is %q", book.Title)
	}
}

func TestTheoryRendersInBothLanguagesWithAValidCrossReference(t *testing.T) {
	polish, errPolish := pdf.Render(theoryBuild(t, layout.Polish()), draw.ThemeDark())
	english, errEnglish := pdf.Render(theoryBuild(t, layout.English()), draw.ThemeDark())
	if errPolish != nil || errEnglish != nil {
		t.Fatalf("render fails: %v %v", errPolish, errEnglish)
	}
	xrefCheck(t, polish)
	xrefCheck(t, english)
	if bytes.Equal(polish, english) {
		t.Fatalf("the Polish and the English theory give the same file")
	}
}

func TestTheoryRejectsAChapterWithExercises(t *testing.T) {
	document, err := markup.Parse("= R\nWstęp.\n+ Z\nt\n?\np\n!\nr\n")
	if err != nil {
		t.Fatalf("the solutions source does not parse: %v", err)
	}
	_, err = layout.BuildTheory(document, layout.Polish())
	if err == nil || !strings.Contains(err.Error(), "teoria nie ma zadań") {
		t.Fatalf("a theory with exercises gives %v", err)
	}
}
