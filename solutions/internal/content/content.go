package content

import (
	"bytes"
	"errors"

	"github.com/Piechutowski/discreat-math/solutions/internal/pdfobject"
	"github.com/Piechutowski/volt/assert"
)

const (
	operandCountMax    = 1 << 14
	inlineEntryMax     = 64
	operationCountMax  = 1 << 24
	inlineImageKeyword = "BI"
)

var (
	errOperands    = errors.New("zbyt wiele argumentów operatora w strumieniu treści PDF")
	errInlineImage = errors.New("obraz wbudowany w strumień treści PDF jest nieprawidłowy")
)

type Operation struct {
	Operator string
	Operands []pdfobject.Object
	Data     []byte
}

func Parse(data []byte) ([]Operation, error) {
	operations := []Operation{}
	operands := []pdfobject.Object{}
	offset := 0
	for steps := 0; steps < operationCountMax && steps <= len(data); steps++ {
		offset = pdfobject.Skip(data, offset)
		if offset >= len(data) {
			break
		}
		value, end, err := pdfobject.Parse(data, offset)
		if err != nil {
			return nil, pdfobject.ParseError(err, offset)
		}
		assert.That(end > offset, "parsing consumes bytes")
		offset = end
		if reference, ok := value.(pdfobject.Reference); ok {
			operands = append(operands, pdfobject.Integer(reference.Number), pdfobject.Integer(reference.Generation))
			operations = append(operations, Operation{Operator: "R", Operands: operands})
			operands = []pdfobject.Object{}
			continue
		}
		keyword, ok := value.(pdfobject.Keyword)
		if !ok {
			if len(operands) >= operandCountMax {
				return nil, errOperands
			}
			operands = append(operands, value)
			continue
		}
		if keyword == inlineImageKeyword {
			image, imageEnd, err := inlineImageParse(data, offset)
			if err != nil {
				return nil, pdfobject.ParseError(err, offset)
			}
			operations = append(operations, image)
			offset = imageEnd
			operands = []pdfobject.Object{}
			continue
		}
		operations = append(operations, Operation{Operator: string(keyword), Operands: operands})
		operands = []pdfobject.Object{}
	}
	return operations, nil
}

func inlineImageParse(data []byte, offset int) (Operation, int, error) {
	entries := map[string]pdfobject.Object{}
	for range inlineEntryMax {
		key, keyEnd, err := pdfobject.Parse(data, offset)
		if err != nil {
			return Operation{}, offset, err
		}
		if key == pdfobject.Keyword("ID") {
			start := keyEnd + 1
			if start > len(data) {
				return Operation{}, offset, errInlineImage
			}
			end, after := inlineImageEnd(data, start)
			if end < 0 {
				return Operation{}, offset, errInlineImage
			}
			image := Operation{
				Operator: inlineImageKeyword,
				Operands: []pdfobject.Object{pdfobject.DictionaryNew(entries)},
				Data:     data[start:end],
			}
			return image, after, nil
		}
		name, ok := key.(pdfobject.Name)
		if !ok {
			return Operation{}, offset, errInlineImage
		}
		value, valueEnd, err := pdfobject.Parse(data, keyEnd)
		if err != nil {
			return Operation{}, offset, err
		}
		entries[string(name)] = value
		offset = valueEnd
	}
	return Operation{}, offset, errInlineImage
}

func inlineImageEnd(data []byte, start int) (int, int) {
	assert.That(start <= len(data), "inline image data starts inside the stream")
	search := start
	for steps := 0; steps < len(data) && search < len(data); steps++ {
		found := bytes.Index(data[search:], []byte("EI"))
		if found < 0 {
			return -1, len(data)
		}
		position := search + found
		before := position == start || isSpace(data[position-1])
		after := position+2 >= len(data) || isSpace(data[position+2])
		if before && after {
			end := position
			if end > start && isSpace(data[end-1]) {
				end--
			}
			return end, position + 2
		}
		search = position + 2
	}
	return -1, len(data)
}

func isSpace(character byte) bool {
	switch character {
	case 0, '\t', '\n', '\f', '\r', ' ':
		return true
	}
	return false
}

func Append(buffer []byte, operations []Operation) []byte {
	for _, operation := range operations {
		assert.That(operation.Operator != "", "an operation has an operator")
		if operation.Operator == inlineImageKeyword {
			buffer = inlineImageAppend(buffer, operation)
			continue
		}
		for _, operand := range operation.Operands {
			buffer = pdfobject.Append(buffer, operand)
			buffer = append(buffer, ' ')
		}
		buffer = append(buffer, operation.Operator...)
		buffer = append(buffer, '\n')
	}
	return buffer
}

func inlineImageAppend(buffer []byte, operation Operation) []byte {
	assert.That(len(operation.Operands) == 1, "an inline image has one dictionary")
	dictionary, ok := operation.Operands[0].(pdfobject.Dictionary)
	assert.That(ok, "an inline image operand is a dictionary")
	buffer = append(buffer, "BI"...)
	for _, key := range dictionary.Keys() {
		value, _ := dictionary.Get(key)
		buffer = append(buffer, ' ')
		buffer = pdfobject.Append(buffer, pdfobject.Name(key))
		buffer = append(buffer, ' ')
		buffer = pdfobject.Append(buffer, value)
	}
	buffer = append(buffer, " ID "...)
	buffer = append(buffer, operation.Data...)
	return append(buffer, "\nEI\n"...)
}
