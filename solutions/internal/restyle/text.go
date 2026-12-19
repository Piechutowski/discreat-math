package restyle

import (
	"math"

	"github.com/Piechutowski/discreat-math/solutions/internal/content"
	"github.com/Piechutowski/discreat-math/solutions/internal/fonts"
	"github.com/Piechutowski/discreat-math/solutions/internal/pdfobject"
	"github.com/Piechutowski/volt/assert"
)

const (
	embeddedSizeRatio = 0.82
	spaceOriginal     = 0.25
	adjustmentGapMin  = 150
	wordOperator      = "\x00word"
)

type matrix [6]float64

type textMatrices struct {
	text matrix
	line matrix
}

func textMatricesIdentity() textMatrices {
	identity := matrix{1, 0, 0, 1, 0, 0}
	return textMatrices{text: identity, line: identity}
}

func (value matrix) multiplied(other matrix) matrix {
	return matrix{
		value[0]*other[0] + value[1]*other[2],
		value[0]*other[1] + value[1]*other[3],
		value[2]*other[0] + value[3]*other[2],
		value[2]*other[1] + value[3]*other[3],
		value[4]*other[0] + value[5]*other[2] + other[4],
		value[4]*other[1] + value[5]*other[3] + other[5],
	}
}

func (value matrix) translated(x float64, y float64) matrix {
	return matrix{
		value[0], value[1], value[2], value[3],
		x*value[0] + y*value[2] + value[4],
		x*value[1] + y*value[3] + value[5],
	}
}

func textStateApply(text textState, operation content.Operation) textState {
	next := text
	numbers, numeric := numbersOf(operation.Operands)
	if operation.Operator == "Tf" {
		if len(operation.Operands) == 2 {
			next.font, _ = pdfobject.NameOf(operation.Operands[0])
			next.size, _ = pdfobject.NumberOf(operation.Operands[1])
		}
		return next
	}
	if !numeric || len(numbers) != 1 {
		return next
	}
	switch operation.Operator {
	case "Tc":
		next.charSpacing = numbers[0]
	case "Tw":
		next.wordSpacing = numbers[0]
	case "Tz":
		next.scale = numbers[0] / 100
	case "TL":
		next.leading = numbers[0]
	case "Ts":
		next.rise = numbers[0]
	default:
		assert.Fail("not a text state operator: %s", operation.Operator)
	}
	return next
}

func textPositionApply(
	matrices textMatrices, text textState, operation content.Operation,
) (textMatrices, textState) {
	numbers, numeric := numbersOf(operation.Operands)
	if !numeric {
		return matrices, text
	}
	switch {
	case operation.Operator == "Td" && len(numbers) == 2:
		line := matrices.line.translated(numbers[0], numbers[1])
		return textMatrices{text: line, line: line}, text
	case operation.Operator == "TD" && len(numbers) == 2:
		line := matrices.line.translated(numbers[0], numbers[1])
		next := text
		next.leading = -numbers[1]
		return textMatrices{text: line, line: line}, next
	case operation.Operator == "Tm" && len(numbers) == 6:
		value := matrix(numbers)
		return textMatrices{text: value, line: value}, text
	case operation.Operator == "T*":
		line := matrices.line.translated(0, -text.leading)
		return textMatrices{text: line, line: line}, text
	}
	return matrices, text
}

type showResult struct {
	matrices   textMatrices
	text       textState
	operations []content.Operation
	words      []placedWord
	report     Report
}

type placedWord struct {
	position      matrix
	ctm           matrix
	font          string
	size          float64
	sizeOriginal  float64
	fitted        bool
	charSpacing   float64
	wordSpacing   float64
	scale         float64
	rise          float64
	show          pdfobject.Array
	glyphWidth    float64
	fixedWidth    float64
	originalWidth float64
	spaceWidth    float64
}

type showElement struct {
	adjustment   bool
	code         []byte
	value        uint32
	text         string
	advance      float64
	space        bool
	adjustNumber float64
}

type segment struct {
	original bool
	face     fonts.Face
	elements []showElement
	pieces   [][]piece
	advance  float64
}

func showApply(
	matrices textMatrices, state graphicsState, operation content.Operation, resources Resources, wordBase int,
) (showResult, error) {
	text := state.text
	operand, ok := showOperand(operation)
	if !ok {
		return showResult{matrices: matrices, text: text}, nil
	}
	if operation.Operator == "\"" {
		text.wordSpacing, _ = pdfobject.NumberOf(operation.Operands[0])
		text.charSpacing, _ = pdfobject.NumberOf(operation.Operands[1])
	}
	if operation.Operator == "'" || operation.Operator == "\"" {
		matrices, text = textPositionApply(matrices, text, content.Operation{Operator: "T*"})
	}
	result := showResult{matrices: matrices, text: text, report: ReportNew()}
	result.operations = paintOperations(state, RoleText)
	font, known := resources.Fonts[text.font]
	if !known {
		result.report.ShowsUnknownFont++
		result.operations = append(result.operations, textSetOperations(matrices.text, text, text.font, text.scale,
			text.wordSpacing, text.rise)...)
		result.operations = append(result.operations, content.Operation{Operator: "TJ",
			Operands: []pdfobject.Object{showArray(operand)}})
		return result, nil
	}
	if font.opaque {
		return showResult{}, errFontEncoding
	}
	offset := 0.0
	for _, part := range segmentsBuild(showElements(operand, font, text), font) {
		words, report := segmentWords(part, font, text, matrices.text.translated(offset, 0), state.ctm)
		for _, word := range words {
			index := pdfobject.Integer(wordBase + len(result.words))
			result.operations = append(result.operations,
				content.Operation{Operator: wordOperator, Operands: []pdfobject.Object{index}})
			result.words = append(result.words, word)
		}
		result.report = result.report.Merged(report)
		offset += part.advance
	}
	result.matrices.text = matrices.text.translated(offset, 0)
	return result, nil
}

func showOperand(operation content.Operation) (pdfobject.Object, bool) {
	index := 0
	if operation.Operator == "\"" {
		index = 2
	}
	if len(operation.Operands) != index+1 {
		return nil, false
	}
	switch operation.Operands[index].(type) {
	case pdfobject.String, pdfobject.Array:
		return operation.Operands[index], true
	}
	return nil, false
}

func showArray(operand pdfobject.Object) pdfobject.Array {
	if array, ok := operand.(pdfobject.Array); ok {
		return array
	}
	return pdfobject.Array{operand}
}

func showElements(operand pdfobject.Object, font Font, text textState) []showElement {
	elements := []showElement{}
	for _, item := range showArray(operand) {
		if number, ok := pdfobject.NumberOf(item); ok {
			elements = append(elements, showElement{
				adjustment:   true,
				adjustNumber: number,
				advance:      -number / 1000 * text.size * text.scale,
			})
			continue
		}
		data, ok := item.(pdfobject.String)
		if !ok {
			continue
		}
		step := font.codeBytes()
		for index := 0; index+step <= len(data.Bytes); index += step {
			code := data.Bytes[index : index+step]
			value := codeOf(code)
			glyph := showElement{code: code, value: value, text: font.unicode[value]}
			spacing := text.charSpacing
			if font.kind != fontComposite && value == ' ' {
				spacing += text.wordSpacing
			}
			glyph.advance = (font.width(value)*text.size + spacing) * text.scale
			glyph.space = glyph.text != "" && isSpaceCharacter([]rune(glyph.text)[0])
			elements = append(elements, glyph)
		}
	}
	return elements
}

func elementPieces(element showElement, font Font) ([]piece, fonts.Face, bool) {
	if !font.replace || element.text == "" {
		return nil, fonts.FaceCount, false
	}
	pieces := []piece{}
	face := fonts.FaceCount
	for _, character := range element.text {
		found, ok := pieceFind(character, font.face)
		if !ok || (face != fonts.FaceCount && found.face != face) {
			return nil, fonts.FaceCount, false
		}
		face = found.face
		pieces = append(pieces, found)
	}
	assert.That(len(pieces) > 0, "a replaced glyph has pieces")
	return pieces, face, true
}

func segmentsBuild(elements []showElement, font Font) []segment {
	segments := []segment{}
	for _, element := range elements {
		if element.adjustment {
			if len(segments) == 0 {
				segments = append(segments, segment{original: true, face: fonts.FaceCount})
			}
			last := &segments[len(segments)-1]
			last.elements = append(last.elements, element)
			last.pieces = append(last.pieces, nil)
			last.advance += element.advance
			continue
		}
		pieces, face, replaced := elementPieces(element, font)
		if len(segments) == 0 || segments[len(segments)-1].original == replaced ||
			segments[len(segments)-1].face != face {
			segments = append(segments, segment{original: !replaced, face: face})
		}
		last := &segments[len(segments)-1]
		last.elements = append(last.elements, element)
		last.pieces = append(last.pieces, pieces)
		last.advance += element.advance
	}
	return segments
}

func textSetOperations(
	position matrix, text textState, fontName string, scale float64, wordSpacing float64, rise float64,
) []content.Operation {
	reals := func(values ...float64) []pdfobject.Object {
		objects := make([]pdfobject.Object, 0, len(values))
		for _, value := range values {
			objects = append(objects, pdfobject.Real(value))
		}
		return objects
	}
	return []content.Operation{
		{Operator: "Tm", Operands: reals(position[:]...)},
		{Operator: "Tf", Operands: []pdfobject.Object{pdfobject.Name(fontName), pdfobject.Real(text.size)}},
		{Operator: "Tc", Operands: reals(text.charSpacing)},
		{Operator: "Tw", Operands: reals(wordSpacing)},
		{Operator: "Tz", Operands: reals(scale * 100)},
		{Operator: "Ts", Operands: reals(rise)},
	}
}

func segmentWords(part segment, font Font, text textState, position matrix, ctm matrix) ([]placedWord, Report) {
	report := ReportNew()
	glyphCount := 0
	extent := 0.0
	offset := 0.0
	for _, element := range part.elements {
		offset += element.advance
		if !element.adjustment {
			glyphCount++
			extent = offset
		}
	}
	if glyphCount == 0 {
		return nil, report
	}
	if part.original {
		report.GlyphsKept = glyphCount
		report.FontsOriginalUsed[text.font] = true
		if font.replace {
			report.CharactersMissing = charactersMissing(part, font)
		}
		word := placedWord{
			position: position, ctm: ctm, font: text.font, size: text.size, sizeOriginal: text.size,
			charSpacing: text.charSpacing, wordSpacing: text.wordSpacing, scale: text.scale, rise: text.rise,
			show: originalItems(part), fixedWidth: extent, originalWidth: extent,
			spaceWidth: spaceOriginal * text.size * text.scale,
		}
		return []placedWord{word}, report
	}
	report.GlyphsReplaced = glyphCount
	for _, pieces := range part.pieces {
		for _, item := range pieces {
			report.glyphsUsed[part.face][item.glyph.Code] = true
		}
	}
	return replacedWords(part, text, position, ctm), report
}

func charactersMissing(part segment, font Font) map[rune]int {
	missing := map[rune]int{}
	for _, element := range part.elements {
		if element.adjustment {
			continue
		}
		if element.text == "" {
			missing[0xFFFD]++
			continue
		}
		for _, character := range element.text {
			if _, ok := pieceFind(character, font.face); !ok {
				missing[character]++
			}
		}
	}
	return missing
}

func originalItems(part segment) pdfobject.Array {
	items := pdfobject.Array{}
	for _, element := range part.elements {
		if element.adjustment {
			items = append(items, pdfobject.Real(element.adjustNumber))
			continue
		}
		last := len(items) - 1
		if last >= 0 {
			if previous, ok := items[last].(pdfobject.String); ok {
				joined := append(append([]byte{}, previous.Bytes...), element.code...)
				items[last] = pdfobject.String{Bytes: joined, Hex: true}
				continue
			}
		}
		items = append(items, pdfobject.String{Bytes: append([]byte{}, element.code...), Hex: true})
	}
	return items
}

func faceSizeRatio(face fonts.Face) float64 {
	if face.Embedded() {
		return embeddedSizeRatio
	}
	return 1
}

func faceSpaceWidth(face fonts.Face) float64 {
	if glyph, ok := fonts.GlyphFind(face, ' '); ok && glyph.Width > 0 {
		return glyph.Width
	}
	glyph, ok := fonts.GlyphFind(fonts.FaceRegular, ' ')
	assert.That(ok, "the regular face has a space")
	return glyph.Width
}

func replacedWords(part segment, text textState, position matrix, ctm matrix) []placedWord {
	size := text.size * faceSizeRatio(part.face)
	space := (faceSpaceWidth(part.face)*size + text.charSpacing) * text.scale
	words := []placedWord{}
	for _, item := range wordsBuild(part) {
		assert.That(item.first < item.last, "a word holds elements")
		word := placedWord{
			position: position.translated(item.start, 0), ctm: ctm, font: FaceResourceNames[part.face],
			size: size, sizeOriginal: text.size, fitted: true, charSpacing: text.charSpacing,
			scale: text.scale, rise: text.rise, originalWidth: item.originalWidth, spaceWidth: space,
		}
		run := []byte{}
		for index := item.first; index < item.last; index++ {
			for _, found := range part.pieces[index] {
				run = append(run, found.glyph.Bytes()...)
				if !part.elements[index].space {
					word.glyphWidth += found.glyph.Width * size * text.scale
					word.fixedWidth += text.charSpacing * text.scale
				}
			}
		}
		word.show = pdfobject.Array{pdfobject.String{Bytes: run}}
		words = append(words, word)
	}
	return words
}

type replacedWord struct {
	start         float64
	originalWidth float64
	first         int
	last          int
	ended         bool
}

func wordsBuild(part segment) []replacedWord {
	words := []replacedWord{}
	offset := 0.0
	for index, element := range part.elements {
		open := len(words) > 0 && !words[len(words)-1].ended
		switch {
		case element.adjustment:
			if open && math.Abs(element.adjustNumber) >= adjustmentGapMin {
				words[len(words)-1].ended = true
			} else if open {
				words[len(words)-1].originalWidth += element.advance
			}
		case element.space:
			if len(words) == 0 {
				words = append(words, replacedWord{start: offset, first: index})
			}
			words[len(words)-1].ended = true
		default:
			if !open {
				words = append(words, replacedWord{start: offset, first: index})
			}
			words[len(words)-1].originalWidth += element.advance
		}
		if len(words) > 0 {
			words[len(words)-1].last = index + 1
		}
		offset += element.advance
	}
	assert.That(len(words) <= len(part.elements), "a word holds at least one element")
	return words
}
