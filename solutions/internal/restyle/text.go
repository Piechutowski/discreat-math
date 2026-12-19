package restyle

import (
	"math"
	"unicode/utf16"

	"github.com/Piechutowski/discreat-math/solutions/internal/content"
	"github.com/Piechutowski/discreat-math/solutions/internal/fonts"
	"github.com/Piechutowski/discreat-math/solutions/internal/pdfobject"
	"github.com/Piechutowski/volt/assert"
)

const (
	scaleRatioMin = 0.75
	scaleRatioMax = 1.25

	wordRatioShrink  = 1.15
	wordRatioGrow    = 1.03
	adjustmentGapMin = 150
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
	report     Report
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
	matrices textMatrices, state graphicsState, operation content.Operation, resources Resources,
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
		operations, report := segmentOperations(part, font, text, matrices.text.translated(offset, 0))
		result.operations = append(result.operations, operations...)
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

func segmentOperations(part segment, font Font, text textState, position matrix) ([]content.Operation, Report) {
	report := ReportNew()
	glyphCount := 0
	for _, element := range part.elements {
		if !element.adjustment {
			glyphCount++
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
		operations := textSetOperations(position, text, text.font, text.scale, text.wordSpacing, text.rise)
		return append(operations, originalShow(part)), report
	}
	report.GlyphsReplaced = glyphCount
	report.FacesUsed[part.face] = true
	scale := replacedScale(part, text)
	wordSpacing := 0.0
	if font.kind != fontComposite {
		wordSpacing = text.wordSpacing
	}
	operations := textSetOperations(position, text, FaceResourceNames[part.face], scale, wordSpacing, text.rise)
	return append(operations, replacedShow(part, text, scale, position)...), report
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

func originalShow(part segment) content.Operation {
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
	return content.Operation{Operator: "TJ", Operands: []pdfobject.Object{items}}
}

func replacedScale(part segment, text textState) float64 {
	originalWidth, replacedWidth := 0.0, 0.0
	for index, element := range part.elements {
		if element.adjustment || element.space {
			continue
		}
		originalWidth += element.advance
		for _, item := range part.pieces[index] {
			replacedWidth += (pieceWidth(item)*text.size + text.charSpacing) * text.scale
		}
	}
	if originalWidth*replacedWidth <= 0 {
		return text.scale
	}
	ratio := min(max(originalWidth/replacedWidth, scaleRatioMin), scaleRatioMax)
	assert.That(ratio > 0, "a scale ratio is positive")
	return text.scale * ratio
}

func pieceWidth(item piece) float64 {
	if item.isComposite {
		return item.composite.Base.Width
	}
	return item.glyph.Width
}

type replacedRun struct {
	operations []content.Operation
	items      pdfobject.Array
	run        []byte
}

func (state replacedRun) flushed() replacedRun {
	if len(state.run) == 0 {
		return state
	}
	next := state
	next.items = append(append(pdfobject.Array{}, state.items...), pdfobject.String{Bytes: state.run})
	next.run = nil
	return next
}

func (state replacedRun) closed() replacedRun {
	next := state.flushed()
	if len(next.items) == 0 {
		return next
	}
	tj := content.Operation{Operator: "TJ", Operands: []pdfobject.Object{next.items}}
	next.operations = append(append([]content.Operation{}, next.operations...), tj)
	next.items = nil
	return next
}

type replacedWord struct {
	start         float64
	originalWidth float64
	replacedWidth float64
	first         int
	last          int
	ended         bool
}

func wordsBuild(part segment, text textState) []replacedWord {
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
			current := &words[len(words)-1]
			current.originalWidth += element.advance
			for _, item := range part.pieces[index] {
				current.replacedWidth += (pieceWidth(item)*text.size + text.charSpacing) * text.scale
			}
		}
		if len(words) > 0 {
			words[len(words)-1].last = index + 1
		}
		offset += element.advance
	}
	return words
}

func wordScale(word replacedWord, text textState, segmentRatio float64) float64 {
	ratio := segmentRatio
	if word.originalWidth > 0 && word.replacedWidth > 0 {
		ratio = min(max(word.originalWidth/word.replacedWidth, segmentRatio/wordRatioShrink),
			segmentRatio*wordRatioGrow)
		ratio = min(max(ratio, scaleRatioMin), scaleRatioMax)
	}
	assert.That(ratio > 0, "a word scale ratio is positive")
	return text.scale * ratio
}

func replacedShow(part segment, text textState, scale float64, position matrix) []content.Operation {
	segmentRatio := 1.0
	if text.scale != 0 {
		segmentRatio = scale / text.scale
	}
	operations := []content.Operation{}
	for _, word := range wordsBuild(part, text) {
		assert.That(word.first < word.last, "a word holds elements")
		start := position.translated(word.start, 0)
		state := replacedRun{operations: []content.Operation{
			{Operator: "Tm", Operands: []pdfobject.Object{
				pdfobject.Real(start[0]), pdfobject.Real(start[1]), pdfobject.Real(start[2]),
				pdfobject.Real(start[3]), pdfobject.Real(start[4]), pdfobject.Real(start[5]),
			}},
			{Operator: "Tz", Operands: []pdfobject.Object{pdfobject.Real(wordScale(word, text, segmentRatio) * 100)}},
		}}
		for index := word.first; index < word.last; index++ {
			for _, item := range part.pieces[index] {
				if item.isComposite {
					state = state.closed()
					state.operations = append(state.operations, compositeOperations(item, text)...)
					continue
				}
				state.run = append(state.run, item.glyph.Code)
			}
		}
		operations = append(operations, state.closed().operations...)
	}
	return operations
}

func compositeOperations(item piece, text textState) []content.Operation {
	composite := item.composite
	base := pdfobject.String{Bytes: []byte{composite.Base.Code}}
	accent := pdfobject.String{Bytes: []byte{composite.Accent.Code}}
	if text.size == 0 {
		return []content.Operation{{Operator: "TJ", Operands: []pdfobject.Object{pdfobject.Array{base}}}}
	}
	spacing := text.charSpacing / text.size
	first := pdfobject.Real(1000 * (composite.Base.Width + spacing - composite.OffsetX))
	second := pdfobject.Real(-1000 * (composite.Base.Width - composite.OffsetX - composite.Accent.Width))
	units := utf16.Encode([]rune{item.character})
	actual := []byte{0xFE, 0xFF}
	for _, unit := range units {
		actual = append(actual, byte(unit>>8), byte(unit))
	}
	properties := pdfobject.DictionaryNew(map[string]pdfobject.Object{
		"ActualText": pdfobject.String{Bytes: actual, Hex: true},
	})
	span := content.Operation{Operator: "BDC", Operands: []pdfobject.Object{pdfobject.Name("Span"), properties}}
	end := content.Operation{Operator: "EMC"}
	if composite.OffsetY == 0 {
		show := pdfobject.Array{base, first, accent, second}
		return []content.Operation{span, {Operator: "TJ", Operands: []pdfobject.Object{show}}, end}
	}
	raised := pdfobject.Real(text.rise + composite.OffsetY*text.size)
	return []content.Operation{
		span,
		{Operator: "TJ", Operands: []pdfobject.Object{pdfobject.Array{base, first}}},
		{Operator: "Ts", Operands: []pdfobject.Object{raised}},
		{Operator: "TJ", Operands: []pdfobject.Object{pdfobject.Array{accent, second}}},
		{Operator: "Ts", Operands: []pdfobject.Object{pdfobject.Real(text.rise)}},
		end,
	}
}
