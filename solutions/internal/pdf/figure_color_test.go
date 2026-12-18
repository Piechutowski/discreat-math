package pdf

import (
	"strings"
	"testing"

	"github.com/Piechutowski/discreat-math/solutions/internal/draw"
	"github.com/Piechutowski/discreat-math/solutions/internal/layout"
	"github.com/Piechutowski/discreat-math/solutions/internal/markup"
)

const sourceFigureColored = "= 1. Rysunek\n+ Zadanie 1\n@rys 120 60\nw a 10 10 s $a$\nw b 110 10 s $b$\n" +
	"c green\nk a b 20\nc blue\nlh 10 50 110 50\nc -\nl 10 30 110 30\nc purple\nr 20 35 40 55\n@\n?\np\n!\nr\n"

func TestFigureStrokesUseTheColourSetBeforeThemAndPlainStrokesStayPlain(t *testing.T) {
	document, err := markup.Parse(sourceFigureColored)
	if err != nil {
		t.Fatalf("the coloured figure does not parse: %v", err)
	}
	book, err := layout.Build(document, layout.Polish())
	if err != nil {
		t.Fatalf("the coloured figure does not lay out: %v", err)
	}
	theme := draw.ThemeDark()
	content := pagesContent(t, book, theme)
	expectations := []struct {
		name string
		want string
	}{
		{"green edge", strokeColor(theme.Colors[draw.RoleColorGreen])},
		{"blue highlighted line", strokeColor(theme.Colors[draw.RoleColorBlue])},
		{"plain line", strokeColor(theme.Colors[draw.RoleFigure])},
	}
	for _, expectation := range expectations {
		if !strings.Contains(content, expectation.want) {
			t.Fatalf("%s: the content stream lacks %q", expectation.name, expectation.want)
		}
	}
	if strings.Contains(content, strokeColor(theme.Colors[draw.RoleFigureHighlight])) {
		t.Fatalf("the blue highlighted line kept the highlight colour")
	}
	purple := theme.Colors[draw.RoleColorPurple]
	start := strings.Index(content, strokeColor(purple)+fillColor(purple)+"0.9 w 1 J 1 j\n")
	if start < 0 {
		t.Fatalf("the purple rectangle is missing")
	}
	end := strings.Index(content[start:], "h B\n")
	if end < 0 {
		t.Fatalf("the purple rectangle is not closed and filled")
	}
	path := content[start : start+end]
	if strings.Count(path, " m\n") != 1 || strings.Count(path, " l\n") != 3 || strings.Contains(path, " c\n") {
		t.Fatalf("the purple rectangle is not one move and three lines:\n%s", path)
	}
}
