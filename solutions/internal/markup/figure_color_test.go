package markup

import (
	"strings"
	"testing"
)

func TestFigureColourCommandColoursTheShapesThatFollowUntilReset(t *testing.T) {
	body := "@rys 100 50\nw a 10 10 s\nw b 90 10 s\nc blue\nk a b 0\nlh 0 0 10 10\nc -\n" +
		"l 0 0 5 5\nc green\no 50 25 5\np a 90\nc red\nc purple\nt 50 40 x\n@"
	document, err := Parse(exerciseWrap(body))
	if err != nil {
		t.Fatalf("the coloured figure fails: %v", err)
	}
	figure := document.Chapters[0].Exercises[0].Statement[0].(Figure)
	want := []Color{ColorNone, ColorNone, ColorBlue, ColorBlue, ColorNone, ColorGreen, ColorGreen, ColorPurple}
	if len(figure.Shapes) != len(want) {
		t.Fatalf("the figure has %d shapes, want %d", len(figure.Shapes), len(want))
	}
	for index, shape := range figure.Shapes {
		if shape.Color != want[index] {
			t.Fatalf("shape %d has colour %d, want %d", index, shape.Color, want[index])
		}
	}
	if !figure.Shapes[3].Highlight || figure.Shapes[4].Highlight {
		t.Fatalf("the colour command changed the highlight flags")
	}
}

func TestFigureRectangleKeepsItsCornersAndTakesTheCurrentColour(t *testing.T) {
	document, err := Parse(exerciseWrap("@rys 100 50\nr 10 5 40 45\nc purple\nr 70 45 40 5\n@"))
	if err != nil {
		t.Fatalf("the rectangles fail: %v", err)
	}
	figure := document.Chapters[0].Exercises[0].Statement[0].(Figure)
	want := []Shape{
		{Kind: ShapeRect, X1: 10, Y1: 5, X2: 40, Y2: 45},
		{Kind: ShapeRect, X1: 70, Y1: 45, X2: 40, Y2: 5, Color: ColorPurple},
	}
	if len(figure.Shapes) != len(want) {
		t.Fatalf("the figure has %d shapes, want %d", len(figure.Shapes), len(want))
	}
	for index, shape := range figure.Shapes {
		got := want[index]
		if shape.Kind != got.Kind || shape.Color != got.Color || shape.X1 != got.X1 || shape.Y1 != got.Y1 ||
			shape.X2 != got.X2 || shape.Y2 != got.Y2 {
			t.Fatalf("shape %d is %+v, want %+v", index, shape, got)
		}
	}
}

func TestFigureRectangleRejectsAFlatShapeAndWrongArityWithALine(t *testing.T) {
	cases := []struct {
		name string
		line string
		want string
	}{
		{"zero width", "r 5 1 5 9", "dodatnią szerokość i wysokość"},
		{"zero height", "r 1 5 9 5", "dodatnią szerokość i wysokość"},
		{"three numbers", "r 1 2 3", "prostokąt to: r x1 y1 x2 y2"},
		{"a label after the corners", "r 1 2 3 4 x", "prostokąt to: r x1 y1 x2 y2"},
		{"a corner past the limit", "r 1 2 3 481", "poza zakresem"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := Parse(exerciseWrap("@rys 10 10\n" + testCase.line + "\n@"))
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("error %v does not name %q", err, testCase.want)
			}
			if !strings.Contains(err.Error(), "wiersz 4") {
				t.Fatalf("error %v does not name line 4", err)
			}
		})
	}
}

func TestFigureColourCommandRejectsUnknownNamesAndWrongArityWithALine(t *testing.T) {
	cases := []struct {
		name string
		line string
		want string
	}{
		{"unknown name", "c pink", `nieznany kolor "pink"`},
		{"names are lower case", "c Red", `nieznany kolor "Red"`},
		{"the empty colour has no spelling", "c none", `nieznany kolor "none"`},
		{"missing name", "c", "kolor rysunku to"},
		{"two names", "c red blue", "kolor rysunku to"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := Parse(exerciseWrap("@rys 10 10\n" + testCase.line + "\n@"))
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("error %v does not name %q", err, testCase.want)
			}
			if !strings.Contains(err.Error(), "wiersz 4") {
				t.Fatalf("error %v does not name line 4", err)
			}
		})
	}
}
