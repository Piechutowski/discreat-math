package draw

import (
	"github.com/Piechutowski/discreat-math/solutions/internal/fonts"
	"github.com/Piechutowski/volt/assert"
)

type Role uint8

const (
	RolePage Role = iota
	RoleText
	RoleMuted
	RoleHeading
	RoleLink
	RoleRule
	RoleStatementBackground
	RoleStatementBar
	RoleHintBackground
	RoleHintBar
	RoleHintLabel
	RoleSolutionBackground
	RoleSolutionBar
	RoleSolutionLabel
	RoleTableHeader
	RoleFigure
	RoleFigureHighlight

	RoleCount
)

type Color struct {
	Red   uint8
	Green uint8
	Blue  uint8
}

type Theme struct {
	Name   string
	Colors [RoleCount]Color
}

type Point struct {
	X float64
	Y float64
}

type SegmentKind uint8

const (
	SegmentMove SegmentKind = iota
	SegmentLine
	SegmentCurve
)

type Segment struct {
	Kind   SegmentKind
	Points [3]Point
}

type Op interface{ op() }

type TextOp struct {
	Face  fonts.Face
	Size  float64
	X     float64
	Y     float64
	Codes []byte
	Role  Role
}

type AccentOp struct {
	Face    fonts.Face
	Size    float64
	X       float64
	Y       float64
	Base    byte
	Accent  byte
	OffsetX float64
	OffsetY float64
	Actual  rune
	Role    Role
}

type RectOp struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
	Role   Role
}

type PathOp struct {
	Segments []Segment
	Width    float64
	Role     Role
	Fill     bool
	Closed   bool
}

func (TextOp) op()   {}
func (AccentOp) op() {}
func (RectOp) op()   {}
func (PathOp) op()   {}

type Link struct {
	X          float64
	Y          float64
	Width      float64
	Height     float64
	TargetPage int
	TargetY    float64
}

type Page struct {
	Ops   []Op
	Links []Link
}

type OutlineEntry struct {
	Title string
	Level int
	Page  int
	Y     float64
}

type Book struct {
	Title   string
	Width   float64
	Height  float64
	Pages   []Page
	Outline []OutlineEntry
}

func LineOp(from Point, to Point, width float64, role Role) PathOp {
	assert.That(width > 0, "a line has a width")
	assert.That(role < RoleCount, "a line has a known role")
	return PathOp{
		Segments: []Segment{
			{Kind: SegmentMove, Points: [3]Point{from}},
			{Kind: SegmentLine, Points: [3]Point{to}},
		},
		Width: width,
		Role:  role,
	}
}

func OpTranslate(op Op, deltaX float64, deltaY float64) Op {
	assert.That(op != nil, "an op must not be nil")
	switch typed := op.(type) {
	case TextOp:
		typed.X += deltaX
		typed.Y += deltaY
		return typed
	case AccentOp:
		typed.X += deltaX
		typed.Y += deltaY
		return typed
	case RectOp:
		typed.X += deltaX
		typed.Y += deltaY
		return typed
	case PathOp:
		segments := make([]Segment, len(typed.Segments))
		for index, segment := range typed.Segments {
			for point := range segment.Points {
				segment.Points[point].X += deltaX
				segment.Points[point].Y += deltaY
			}
			segments[index] = segment
		}
		typed.Segments = segments
		return typed
	}
	assert.Fail("unknown op %T", op)
	return nil
}

func OpsTranslate(ops []Op, deltaX float64, deltaY float64) []Op {
	translated := make([]Op, 0, len(ops))
	for _, op := range ops {
		translated = append(translated, OpTranslate(op, deltaX, deltaY))
	}
	assert.That(len(translated) == len(ops), "translation keeps every op")
	return translated
}

func ThemeLight() Theme {
	theme := Theme{Name: "jasny"}
	theme.Colors = [RoleCount]Color{
		RolePage:                {255, 255, 255},
		RoleText:                {29, 36, 51},
		RoleMuted:               {96, 104, 120},
		RoleHeading:             {26, 86, 164},
		RoleLink:                {26, 98, 186},
		RoleRule:                {200, 206, 216},
		RoleStatementBackground: {242, 244, 248},
		RoleStatementBar:        {138, 148, 166},
		RoleHintBackground:      {255, 246, 222},
		RoleHintBar:             {224, 165, 38},
		RoleHintLabel:           {150, 96, 0},
		RoleSolutionBackground:  {238, 248, 241},
		RoleSolutionBar:         {46, 139, 87},
		RoleSolutionLabel:       {28, 116, 66},
		RoleTableHeader:         {229, 234, 243},
		RoleFigure:              {29, 36, 51},
		RoleFigureHighlight:     {206, 60, 80},
	}
	themeCheck(theme)
	return theme
}

func ThemeDark() Theme {
	theme := Theme{Name: "ciemny"}
	theme.Colors = [RoleCount]Color{
		RolePage:                {22, 24, 29},
		RoleText:                {226, 229, 236},
		RoleMuted:               {154, 163, 178},
		RoleHeading:             {130, 182, 255},
		RoleLink:                {130, 182, 255},
		RoleRule:                {64, 70, 84},
		RoleStatementBackground: {33, 37, 45},
		RoleStatementBar:        {110, 118, 136},
		RoleHintBackground:      {44, 38, 22},
		RoleHintBar:             {214, 160, 52},
		RoleHintLabel:           {243, 196, 92},
		RoleSolutionBackground:  {22, 40, 30},
		RoleSolutionBar:         {76, 175, 120},
		RoleSolutionLabel:       {124, 214, 160},
		RoleTableHeader:         {40, 46, 58},
		RoleFigure:              {226, 229, 236},
		RoleFigureHighlight:     {255, 122, 133},
	}
	themeCheck(theme)
	return theme
}

func themeCheck(theme Theme) {
	assert.That(theme.Name != "", "a theme has a name")
	page := theme.Colors[RolePage]
	text := theme.Colors[RoleText]
	assert.That(page != text, "text must differ from the page")
	assert.That(colorLight(page) != colorLight(text), "text must contrast with the page")
}

func colorLight(color Color) bool {
	luma := 299*int(color.Red) + 587*int(color.Green) + 114*int(color.Blue)
	assert.That(luma >= 0, "luma must not be negative")
	return luma > 128*1000
}
