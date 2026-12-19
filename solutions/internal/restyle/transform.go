package restyle

import (
	"errors"
	"maps"
	"slices"

	"github.com/Piechutowski/discreat-math/solutions/internal/content"
	"github.com/Piechutowski/discreat-math/solutions/internal/fonts"
	"github.com/Piechutowski/discreat-math/solutions/internal/pdfobject"
	"github.com/Piechutowski/volt/assert"
)

const (
	stateDepthMax = 256
)

var (
	errStateDepth = errors.New("zbyt głębokie zagnieżdżenie stanu grafiki")
)

var FaceResourceNames = [fonts.FaceCount]string{
	"SansRegular", "SansBold", "SansItalic", "SansBoldItalic", "SansSymbol",
}

type colorSpaceKind uint8

const (
	spaceGray colorSpaceKind = iota
	spaceRGB
	spaceCMYK
	spaceOther
)

type colorSpace struct {
	kind       colorSpaceKind
	components int
}

type Resources struct {
	Fonts       map[string]Font
	ColorSpaces map[string]colorSpace
}

type paint struct {
	space      colorSpace
	values     []float64
	operations []content.Operation
}

type textState struct {
	font        string
	size        float64
	charSpacing float64
	wordSpacing float64
	scale       float64
	leading     float64
	rise        float64
}

type graphicsState struct {
	fill   paint
	stroke paint
	text   textState
	ctm    matrix
}

type Report struct {
	GlyphsReplaced    int
	GlyphsKept        int
	ShowsUnknownFont  int
	CharactersMissing map[rune]int
	FontsOriginalUsed map[string]bool
	glyphsUsed        [fonts.FaceCount]map[uint16]bool
}

func ReportNew() Report {
	report := Report{CharactersMissing: map[rune]int{}, FontsOriginalUsed: map[string]bool{}}
	for face := range fonts.FaceCount {
		report.glyphsUsed[face] = map[uint16]bool{}
	}
	return report
}

func (report Report) FaceUsed(face fonts.Face) bool {
	assert.That(face < fonts.FaceCount, "face must be known")
	return len(report.glyphsUsed[face]) > 0
}

func (report Report) GlyphsOf(face fonts.Face) []uint16 {
	assert.That(face < fonts.FaceCount, "face must be known")
	return slices.Sorted(maps.Keys(report.glyphsUsed[face]))
}

func (report Report) Merged(other Report) Report {
	merged := ReportNew()
	merged.GlyphsReplaced = report.GlyphsReplaced + other.GlyphsReplaced
	merged.GlyphsKept = report.GlyphsKept + other.GlyphsKept
	merged.ShowsUnknownFont = report.ShowsUnknownFont + other.ShowsUnknownFont
	maps.Copy(merged.CharactersMissing, report.CharactersMissing)
	for character, count := range other.CharactersMissing {
		merged.CharactersMissing[character] += count
	}
	maps.Copy(merged.FontsOriginalUsed, report.FontsOriginalUsed)
	maps.Copy(merged.FontsOriginalUsed, other.FontsOriginalUsed)
	for face := range fonts.FaceCount {
		maps.Copy(merged.glyphsUsed[face], report.glyphsUsed[face])
		maps.Copy(merged.glyphsUsed[face], other.glyphsUsed[face])
	}
	assert.That(merged.GlyphsReplaced >= report.GlyphsReplaced, "merging never loses glyphs")
	return merged
}

func graphicsStateInitial() graphicsState {
	black := paint{space: colorSpace{kind: spaceGray, components: 1}, values: []float64{0}}
	return graphicsState{fill: black, stroke: black, text: textState{scale: 1}, ctm: matrix{1, 0, 0, 1, 0, 0}}
}

func ctmApply(state graphicsState, operation content.Operation) graphicsState {
	numbers, numeric := numbersOf(operation.Operands)
	if !numeric || len(numbers) != 6 {
		return state
	}
	next := state
	next.ctm = matrix(numbers).multiplied(state.ctm)
	return next
}

func StreamTransform(operations []content.Operation, resources Resources) ([]content.Operation, Report, error) {
	output := make([]content.Operation, 0, 2*len(operations))
	report := ReportNew()
	state := graphicsStateInitial()
	stack := make([]graphicsState, 0, 16)
	matrices := textMatricesIdentity()
	words := []placedWord{}
	inPath := false
	for _, operation := range operations {
		switch operation.Operator {
		case "cm":
			state = ctmApply(state, operation)
			output = append(output, operation)
		case wordOperator:
		case "q":
			if len(stack) >= stateDepthMax {
				return nil, Report{}, errStateDepth
			}
			stack = append(stack, state)
			output = append(output, operation)
		case "Q":
			if len(stack) > 0 {
				state = stack[len(stack)-1]
				stack = stack[:len(stack)-1]
			}
			output = append(output, operation)
		case "g", "rg", "k", "cs", "sc", "scn", "G", "RG", "K", "CS", "SC", "SCN":
			state = colorApply(state, operation, resources)
		case "Tf", "Tc", "Tw", "Tz", "TL", "Ts":
			state.text = textStateApply(state.text, operation)
		case "BT":
			matrices = textMatricesIdentity()
			output = append(output, operation)
		case "Td", "TD", "Tm", "T*":
			matrices, state.text = textPositionApply(matrices, state.text, operation)
		case "Tj", "TJ", "'", "\"":
			result, err := showApply(matrices, state, operation, resources, len(words))
			if err != nil {
				return nil, Report{}, err
			}
			matrices, state.text = result.matrices, result.text
			output = append(output, result.operations...)
			words = append(words, result.words...)
			report = report.Merged(result.report)
		case "m", "l", "c", "v", "y", "h", "re":
			if !inPath {
				output = append(output, paintOperations(state, RoleFill)...)
				inPath = true
			}
			output = append(output, operation)
		case "S", "s", "f", "F", "f*", "B", "B*", "b", "b*", "n":
			output = append(output, operation)
			inPath = false
		case "Do", "BI":
			output = append(output, paintOperations(state, RoleText)...)
			output = append(output, operation)
		default:
			output = append(output, operation)
		}
	}
	assert.That(len(stack) <= stateDepthMax, "the state stack stays within its limit")
	assert.That(report.GlyphsReplaced >= 0, "a glyph count is not negative")
	return wordsExpand(output, words, wordsPlace(words)), report, nil
}

func numbersOf(operands []pdfobject.Object) ([]float64, bool) {
	numbers := make([]float64, 0, len(operands))
	for _, operand := range operands {
		number, ok := pdfobject.NumberOf(operand)
		if !ok {
			return nil, false
		}
		numbers = append(numbers, number)
	}
	assert.That(len(numbers) == len(operands), "every operand is a number")
	return numbers, true
}

func colorApply(state graphicsState, operation content.Operation, resources Resources) graphicsState {
	next := state
	switch operation.Operator {
	case "g":
		next.fill = devicePaint(colorSpace{kind: spaceGray, components: 1}, operation)
	case "rg":
		next.fill = devicePaint(colorSpace{kind: spaceRGB, components: 3}, operation)
	case "k":
		next.fill = devicePaint(colorSpace{kind: spaceCMYK, components: 4}, operation)
	case "G":
		next.stroke = devicePaint(colorSpace{kind: spaceGray, components: 1}, operation)
	case "RG":
		next.stroke = devicePaint(colorSpace{kind: spaceRGB, components: 3}, operation)
	case "K":
		next.stroke = devicePaint(colorSpace{kind: spaceCMYK, components: 4}, operation)
	case "cs":
		next.fill = spacePaint(operation, resources)
	case "CS":
		next.stroke = spacePaint(operation, resources)
	case "sc", "scn":
		next.fill = valuePaint(state.fill, operation)
	case "SC", "SCN":
		next.stroke = valuePaint(state.stroke, operation)
	default:
		assert.Fail("not a colour operator: %s", operation.Operator)
	}
	return next
}

func devicePaint(space colorSpace, operation content.Operation) paint {
	values, ok := numbersOf(operation.Operands)
	if !ok || len(values) != space.components {
		return paint{space: colorSpace{kind: spaceOther}, operations: []content.Operation{operation}}
	}
	assert.That(space.kind != spaceOther, "a device paint has a device space")
	return paint{space: space, values: values}
}

func spacePaint(operation content.Operation, resources Resources) paint {
	other := paint{space: colorSpace{kind: spaceOther}, operations: []content.Operation{operation}}
	if len(operation.Operands) != 1 {
		return other
	}
	name, ok := pdfobject.NameOf(operation.Operands[0])
	if !ok {
		return other
	}
	space, ok := spaceNamed(name)
	if !ok {
		space, ok = resources.ColorSpaces[name]
	}
	if !ok || space.kind == spaceOther {
		return other
	}
	values := make([]float64, space.components)
	if space.kind == spaceCMYK {
		values[3] = 1
	}
	return paint{space: space, values: values, operations: []content.Operation{operation}}
}

func spaceNamed(name string) (colorSpace, bool) {
	switch name {
	case "DeviceGray", "G", "CalGray":
		return colorSpace{kind: spaceGray, components: 1}, true
	case "DeviceRGB", "RGB", "CalRGB":
		return colorSpace{kind: spaceRGB, components: 3}, true
	case "DeviceCMYK", "CMYK":
		return colorSpace{kind: spaceCMYK, components: 4}, true
	}
	return colorSpace{}, false
}

func valuePaint(current paint, operation content.Operation) paint {
	values, ok := numbersOf(operation.Operands)
	if ok && current.space.kind != spaceOther && len(values) == current.space.components {
		return paint{space: current.space, values: values, operations: current.operations}
	}
	operations := []content.Operation{}
	if len(current.operations) > 0 {
		if first := current.operations[0].Operator; first == "cs" || first == "CS" {
			operations = append(operations, current.operations[0])
		}
	}
	operations = append(operations, operation)
	return paint{space: colorSpace{kind: spaceOther}, operations: operations}
}

func paintColor(value paint) Color {
	assert.That(len(value.values) == value.space.components, "a paint has one value per component")
	switch value.space.kind {
	case spaceGray:
		return Color{Red: value.values[0], Green: value.values[0], Blue: value.values[0]}
	case spaceRGB:
		return Color{Red: value.values[0], Green: value.values[1], Blue: value.values[2]}
	case spaceCMYK:
		key := 1 - value.values[3]
		return Color{
			Red:   (1 - value.values[0]) * key,
			Green: (1 - value.values[1]) * key,
			Blue:  (1 - value.values[2]) * key,
		}
	}
	assert.Fail("a device paint is gray, RGB or CMYK, not %d", value.space.kind)
	return Color{}
}

func paintEmit(value paint, stroke bool, role Role) []content.Operation {
	if value.space.kind == spaceOther {
		return slices.Clone(value.operations)
	}
	mapped := ColorMap(paintColor(value), role)
	operator := "rg"
	if stroke {
		operator = "RG"
	}
	operands := []pdfobject.Object{
		pdfobject.Real(mapped.Red), pdfobject.Real(mapped.Green), pdfobject.Real(mapped.Blue),
	}
	return []content.Operation{{Operator: operator, Operands: operands}}
}

func paintOperations(state graphicsState, fillRole Role) []content.Operation {
	fill := paintEmit(state.fill, false, fillRole)
	stroke := paintEmit(state.stroke, true, RoleText)
	operations := append(slices.Clone(fill), stroke...)
	assert.That(len(operations) >= 2, "both paints are emitted")
	return operations
}
