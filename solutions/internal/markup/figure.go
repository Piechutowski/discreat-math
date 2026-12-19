package markup

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Piechutowski/volt/assert"
)

type ShapeKind uint8

const (
	ShapeVertex ShapeKind = iota
	ShapeEdge
	ShapeLoop
	ShapeLabel
	ShapeLine
	ShapeCircle
	ShapeRect
)

type Anchor uint8

const (
	AnchorCenter Anchor = iota
	AnchorNorth
	AnchorSouth
	AnchorEast
	AnchorWest
	AnchorNorthEast
	AnchorNorthWest
	AnchorSouthEast
	AnchorSouthWest
)

type Shape struct {
	Kind      ShapeKind
	X1        float64
	Y1        float64
	X2        float64
	Y2        float64
	Bend      float64
	Angle     float64
	Directed  bool
	Highlight bool
	Color     Color
	Anchor    Anchor
	Label     []Inline
}

type Figure struct {
	Width  float64
	Height float64
	Shapes []Shape
}

const (
	figureSizeMax   = 480
	figureShapesMax = 512
)

type point struct {
	x float64
	y float64
}

var anchorNames = map[string]Anchor{
	"c": AnchorCenter, "n": AnchorNorth, "s": AnchorSouth, "e": AnchorEast, "w": AnchorWest,
	"ne": AnchorNorthEast, "nw": AnchorNorthWest, "se": AnchorSouthEast, "sw": AnchorSouthWest,
}

func figureParse(lines []sourceLine) (Block, error) {
	assert.That(len(lines) >= 2, "a figure has a header and an end")
	assert.That(lines[len(lines)-1].kind == lineFigureEnd, "a figure ends with its end line")
	header := strings.Fields(lines[0].text)
	if len(header) != 2 {
		return nil, fmt.Errorf("wiersz %d: nagłówek rysunku to @rys szerokość wysokość", lines[0].number)
	}
	width, errWidth := strconv.ParseFloat(header[0], 64)
	height, errHeight := strconv.ParseFloat(header[1], 64)
	sizeValid := width > 0 && height > 0 && width <= figureSizeMax && height <= figureSizeMax
	if errWidth != nil || errHeight != nil || !sizeValid {
		return nil, fmt.Errorf("wiersz %d: zły rozmiar rysunku", lines[0].number)
	}
	body := lines[1 : len(lines)-1]
	if len(body) > figureShapesMax {
		return nil, fmt.Errorf("wiersz %d: za dużo elementów rysunku", lines[0].number)
	}
	vertices := map[string]point{}
	shapes := make([]Shape, 0, len(body))
	color := ColorNone
	for _, line := range body {
		fields := strings.Fields(line.text)
		if len(fields) == 0 {
			continue
		}
		if fields[0] == "c" {
			next, err := figureColorParse(fields)
			if err != nil {
				return nil, fmt.Errorf("wiersz %d: %w", line.number, err)
			}
			color = next
			continue
		}
		shape, name, err := shapeParse(line.text, vertices)
		if err != nil {
			return nil, fmt.Errorf("wiersz %d: %w", line.number, err)
		}
		if shape.Kind == ShapeVertex {
			vertices[name] = point{x: shape.X1, y: shape.Y1}
		}
		shape.Color = color
		shapes = append(shapes, shape)
	}
	assert.That(len(shapes) <= len(body), "every shape comes from one line")
	return Figure{Width: width, Height: height, Shapes: shapes}, nil
}

func figureColorParse(fields []string) (Color, error) {
	assert.That(len(fields) > 0 && fields[0] == "c", "a colour line starts with c")
	if len(fields) != 2 {
		return ColorNone, fmt.Errorf("kolor rysunku to: c nazwa albo c -")
	}
	if fields[1] == "-" {
		return ColorNone, nil
	}
	color, ok := colorFind(fields[1])
	if !ok {
		return ColorNone, fmt.Errorf("nieznany kolor %q", fields[1])
	}
	assert.That(color != ColorNone && color < ColorCount, "a found colour is a real colour")
	return color, nil
}

func shapeParse(text string, vertices map[string]point) (Shape, string, error) {
	fields := strings.Fields(text)
	assert.That(len(fields) > 0, "a shape line is not blank")
	command := fields[0]
	switch command {
	case "w":
		return vertexParse(fields)
	case "k", "kh", "s", "sh":
		shape, err := edgeParse(fields, vertices)
		return shape, "", err
	case "p", "ps":
		shape, err := loopParse(fields, vertices)
		return shape, "", err
	case "t":
		shape, err := labelParse(fields)
		return shape, "", err
	case "l", "lh":
		shape, err := lineParse(fields)
		return shape, "", err
	case "o":
		shape, err := circleParse(fields)
		return shape, "", err
	case "r":
		shape, err := rectParse(fields)
		return shape, "", err
	}
	return Shape{}, "", fmt.Errorf("nieznane polecenie rysunku %q", command)
}

func numbersParse(fields []string) ([]float64, error) {
	assert.That(len(fields) <= figureShapesMax, "number lists are short")
	numbers := make([]float64, 0, len(fields))
	for _, field := range fields {
		number, err := strconv.ParseFloat(field, 64)
		if err != nil {
			return nil, fmt.Errorf("zła liczba %q", field)
		}
		if number < -figureSizeMax || number > figureSizeMax {
			return nil, fmt.Errorf("liczba %q poza zakresem", field)
		}
		numbers = append(numbers, number)
	}
	assert.That(len(numbers) == len(fields), "every field is a number")
	return numbers, nil
}

func labelInline(fields []string) ([]Inline, error) {
	assert.That(len(fields) <= figureShapesMax, "a label is short")
	if len(fields) == 0 {
		return nil, nil
	}
	return inlineParse(strings.Join(fields, " "))
}

func vertexParse(fields []string) (Shape, string, error) {
	assert.That(fields[0] == "w", "a vertex line starts with w")
	if len(fields) < 5 {
		return Shape{}, "", fmt.Errorf("wierzchołek to: w nazwa x y kierunek [etykieta]")
	}
	numbers, err := numbersParse(fields[2:4])
	if err != nil {
		return Shape{}, "", err
	}
	anchor, ok := anchorNames[fields[4]]
	if !ok {
		return Shape{}, "", fmt.Errorf("nieznany kierunek etykiety %q", fields[4])
	}
	label, err := labelInline(fields[5:])
	if err != nil {
		return Shape{}, "", err
	}
	shape := Shape{Kind: ShapeVertex, X1: numbers[0], Y1: numbers[1], Anchor: anchor, Label: label}
	return shape, fields[1], nil
}

func edgeParse(fields []string, vertices map[string]point) (Shape, error) {
	if len(fields) < 4 {
		return Shape{}, fmt.Errorf("krawędź to: k od do wygięcie [etykieta]")
	}
	from, okFrom := vertices[fields[1]]
	to, okTo := vertices[fields[2]]
	if !okFrom || !okTo {
		return Shape{}, fmt.Errorf("nieznany wierzchołek w krawędzi %s %s", fields[1], fields[2])
	}
	numbers, err := numbersParse(fields[3:4])
	if err != nil {
		return Shape{}, err
	}
	label, err := labelInline(fields[4:])
	if err != nil {
		return Shape{}, err
	}
	shape := Shape{Kind: ShapeEdge, X1: from.x, Y1: from.y, X2: to.x, Y2: to.y, Bend: numbers[0], Label: label}
	shape.Directed = fields[0] == "s" || fields[0] == "sh"
	shape.Highlight = fields[0] == "kh" || fields[0] == "sh"
	return shape, nil
}

func loopParse(fields []string, vertices map[string]point) (Shape, error) {
	if len(fields) < 3 {
		return Shape{}, fmt.Errorf("pętla to: p wierzchołek kąt [etykieta]")
	}
	at, ok := vertices[fields[1]]
	if !ok {
		return Shape{}, fmt.Errorf("nieznany wierzchołek pętli %s", fields[1])
	}
	numbers, err := numbersParse(fields[2:3])
	if err != nil {
		return Shape{}, err
	}
	label, err := labelInline(fields[3:])
	if err != nil {
		return Shape{}, err
	}
	shape := Shape{Kind: ShapeLoop, X1: at.x, Y1: at.y, Angle: numbers[0], Label: label}
	shape.Directed = fields[0] == "ps"
	return shape, nil
}

func labelParse(fields []string) (Shape, error) {
	if len(fields) < 4 {
		return Shape{}, fmt.Errorf("napis to: t x y etykieta")
	}
	numbers, err := numbersParse(fields[1:3])
	if err != nil {
		return Shape{}, err
	}
	label, err := labelInline(fields[3:])
	if err != nil {
		return Shape{}, err
	}
	assert.That(len(label) > 0, "a label line has a label")
	return Shape{Kind: ShapeLabel, X1: numbers[0], Y1: numbers[1], Anchor: AnchorCenter, Label: label}, nil
}

func lineParse(fields []string) (Shape, error) {
	if len(fields) != 5 {
		return Shape{}, fmt.Errorf("linia to: l x1 y1 x2 y2")
	}
	numbers, err := numbersParse(fields[1:5])
	if err != nil {
		return Shape{}, err
	}
	shape := Shape{Kind: ShapeLine, X1: numbers[0], Y1: numbers[1], X2: numbers[2], Y2: numbers[3]}
	shape.Highlight = fields[0] == "lh"
	assert.That(len(numbers) == 4, "a line has two points")
	return shape, nil
}

func circleParse(fields []string) (Shape, error) {
	if len(fields) != 4 {
		return Shape{}, fmt.Errorf("okrąg to: o x y promień")
	}
	numbers, err := numbersParse(fields[1:4])
	if err != nil {
		return Shape{}, err
	}
	if numbers[2] <= 0 {
		return Shape{}, fmt.Errorf("promień okręgu musi być dodatni")
	}
	assert.That(len(numbers) == 3, "a circle has a center and a radius")
	return Shape{Kind: ShapeCircle, X1: numbers[0], Y1: numbers[1], X2: numbers[2]}, nil
}

func rectParse(fields []string) (Shape, error) {
	if len(fields) != 5 {
		return Shape{}, fmt.Errorf("prostokąt to: r x1 y1 x2 y2")
	}
	numbers, err := numbersParse(fields[1:5])
	if err != nil {
		return Shape{}, err
	}
	if numbers[0] == numbers[2] || numbers[1] == numbers[3] {
		return Shape{}, fmt.Errorf("prostokąt musi mieć dodatnią szerokość i wysokość")
	}
	shape := Shape{Kind: ShapeRect, X1: numbers[0], Y1: numbers[1], X2: numbers[2], Y2: numbers[3]}
	assert.That(shape.X1 != shape.X2 && shape.Y1 != shape.Y2, "a rectangle has an area")
	return shape, nil
}
