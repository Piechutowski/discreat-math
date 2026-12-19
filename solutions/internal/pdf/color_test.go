package pdf

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/Piechutowski/discreat-math/solutions/internal/draw"
	"github.com/Piechutowski/discreat-math/solutions/internal/fonts"
	"github.com/Piechutowski/discreat-math/solutions/internal/layout"
	"github.com/Piechutowski/discreat-math/solutions/internal/markup"
)

const sourceColored = `= 1. Kolory
+ Zadanie \textcolor{green}{1*}
Zwykły tekst i \textcolor{red}{czerwone słowo ż} oraz $\textcolor{red}{\frac{1}{2}} + \textcolor{blue}{\sqrt{x}}$.
?
Podpowiedź.
!
Rozwiązanie.
`

func pagesContent(t *testing.T, book draw.Book, theme draw.Theme) string {
	t.Helper()
	var all strings.Builder
	for index, page := range book.Pages {
		stream, err := contentStream(page, theme, book)
		if err != nil {
			t.Fatalf("page %d has no content stream: %v", index, err)
		}
		start := bytes.Index(stream, []byte("stream\n")) + len("stream\n")
		end := bytes.LastIndex(stream, []byte("\nendstream"))
		if start < len("stream\n") || end < start {
			t.Fatalf("page %d stream has no data", index)
		}
		reader, err := zlib.NewReader(bytes.NewReader(stream[start:end]))
		if err != nil {
			t.Fatalf("page %d stream does not inflate: %v", index, err)
		}
		plain, err := io.ReadAll(reader)
		if err != nil {
			t.Fatalf("page %d stream is cut: %v", index, err)
		}
		all.Write(plain)
	}
	return all.String()
}

func TestColouredTextPolishLettersFractionBarsAndRadicalsUseTheirColour(t *testing.T) {
	document, err := markup.Parse(sourceColored)
	if err != nil {
		t.Fatalf("the coloured sample does not parse: %v", err)
	}
	book, err := layout.Build(document, layout.Polish())
	if err != nil {
		t.Fatalf("the coloured sample does not lay out: %v", err)
	}
	theme := draw.ThemeDark()
	content := pagesContent(t, book, theme)
	red := fillColor(theme.Colors[draw.RoleColorRed])
	blue := strokeColor(theme.Colors[draw.RoleColorBlue])
	green := fillColor(theme.Colors[draw.RoleColorGreen])
	expectations := []struct {
		name string
		want string
	}{
		{"red glyphs", red + "BT "},
		{"green exercise title", green + "BT "},
		{"blue radical", blue},
	}
	for _, expectation := range expectations {
		if !strings.Contains(content, expectation.want) {
			t.Fatalf("%s: the content stream lacks %q", expectation.name, expectation.want)
		}
	}
	letter, _ := fonts.GlyphFind(fonts.FaceRegular, 'ż')
	letterHex := fmt.Sprintf("%X", letter.Bytes())
	letterFound := false
	for _, part := range strings.Split(content, red)[1:] {
		shown, _, _ := strings.Cut(part, "ET\n")
		letterFound = letterFound || strings.Contains(shown, letterHex)
	}
	if !letterFound {
		t.Fatalf("the red ż is not shown in red")
	}
	barFound := false
	for _, line := range strings.Split(content, red) {
		first := strings.SplitN(line, "\n", 2)[0]
		if strings.HasSuffix(first, " re f") {
			barFound = true
		}
	}
	if !barFound {
		t.Fatalf("the red fraction bar is not filled red")
	}
}

func TestUncolouredSampleNeverUsesATextColour(t *testing.T) {
	source := strings.NewReplacer("\\textcolor{green}", "", "\\textcolor{red}", "", "\\textcolor{blue}", "").
		Replace(sourceColored)
	document, err := markup.Parse(source)
	if err != nil {
		t.Fatalf("the plain sample does not parse: %v", err)
	}
	book, err := layout.Build(document, layout.Polish())
	if err != nil {
		t.Fatalf("the plain sample does not lay out: %v", err)
	}
	theme := draw.ThemeDark()
	content := pagesContent(t, book, theme)
	for role := draw.RoleColorRed; role <= draw.RoleColorGrey; role++ {
		if strings.Contains(content, fillColor(theme.Colors[role])) {
			t.Fatalf("role %d appears in a sample without colour", role)
		}
	}
}
