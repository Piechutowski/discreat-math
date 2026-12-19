package pdfobject

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/Piechutowski/volt/assert"
)

const (
	depthMax = 64
)

var (
	ErrEnd             = errors.New("dane PDF kończą się przed końcem obiektu")
	errDepth           = errors.New("obiekt PDF jest zagnieżdżony zbyt głęboko")
	errDelimiter       = errors.New("niespodziewany ogranicznik w obiekcie PDF")
	errDictionaryKey   = errors.New("klucz słownika PDF nie jest nazwą")
	errDictionaryOdd   = errors.New("słownik PDF ma klucz bez wartości")
	errKeywordInside   = errors.New("słowo kluczowe wewnątrz tablicy albo słownika PDF")
	errStringEnd       = errors.New("napis PDF nie ma końca")
	errHexadecimalByte = errors.New("napis szesnastkowy PDF ma niedozwolony znak")
)

type tokenKind uint8

const (
	tokenEnd tokenKind = iota
	tokenArrayOpen
	tokenArrayClose
	tokenDictionaryOpen
	tokenDictionaryClose
	tokenValue
)

type token struct {
	kind  tokenKind
	value Object
	end   int
}

type frame struct {
	dictionary bool
	items      []Object
}

func Parse(data []byte, offset int) (Object, int, error) {
	assert.That(offset >= 0, "an offset is not negative")
	assert.That(offset <= len(data), "an offset lies inside the data")
	stack := make([]frame, 0, 8)
	for steps := 0; steps <= len(data); steps++ {
		next, err := tokenNext(data, offset)
		if err != nil {
			return nil, offset, err
		}
		offset = next.end
		var value Object
		switch next.kind {
		case tokenEnd:
			return nil, offset, ErrEnd
		case tokenArrayOpen, tokenDictionaryOpen:
			if len(stack) >= depthMax {
				return nil, offset, errDepth
			}
			stack = append(stack, frame{dictionary: next.kind == tokenDictionaryOpen})
			continue
		case tokenArrayClose, tokenDictionaryClose:
			closed, err := frameClose(stack, next.kind)
			if err != nil {
				return nil, offset, err
			}
			stack = stack[:len(stack)-1]
			value = closed
		case tokenValue:
			value = next.value
			if integer, ok := value.(Integer); ok {
				value, offset = referenceLookahead(data, integer, offset)
			}
		}
		assert.That(value != nil, "a delivered value is an object")
		if len(stack) == 0 {
			return value, offset, nil
		}
		if _, ok := value.(Keyword); ok {
			return nil, offset, errKeywordInside
		}
		stack[len(stack)-1].items = append(stack[len(stack)-1].items, value)
	}
	assert.Fail("parsing consumes a byte on every step of %d", len(data))
	return nil, offset, nil
}

func frameClose(stack []frame, kind tokenKind) (Object, error) {
	assert.That(kind == tokenArrayClose || kind == tokenDictionaryClose, "only a closing token closes a frame")
	if len(stack) == 0 {
		return nil, errDelimiter
	}
	top := stack[len(stack)-1]
	if top.dictionary != (kind == tokenDictionaryClose) {
		return nil, errDelimiter
	}
	if !top.dictionary {
		return Array(top.items), nil
	}
	return dictionaryBuild(top.items)
}

func dictionaryBuild(items []Object) (Dictionary, error) {
	if len(items)%2 != 0 {
		return Dictionary{}, errDictionaryOdd
	}
	entries := make(map[string]Object, len(items)/2)
	for index := 0; index < len(items); index += 2 {
		key, ok := items[index].(Name)
		if !ok {
			return Dictionary{}, errDictionaryKey
		}
		entries[string(key)] = items[index+1]
	}
	assert.That(len(entries) <= len(items)/2, "a dictionary has at most one entry per pair")
	return Dictionary{entries: entries}, nil
}

func referenceLookahead(data []byte, number Integer, offset int) (Object, int) {
	if number < 0 || number > 1<<31 {
		return number, offset
	}
	generation, err := tokenNext(data, offset)
	if err != nil || generation.kind != tokenValue {
		return number, offset
	}
	value, ok := generation.value.(Integer)
	if !ok || value < 0 || value > 65535 {
		return number, offset
	}
	keyword, err := tokenNext(data, generation.end)
	if err != nil || keyword.kind != tokenValue || keyword.value != Keyword("R") {
		return number, offset
	}
	assert.That(keyword.end > offset, "a reference consumes bytes")
	return Reference{Number: uint32(number), Generation: uint16(value)}, keyword.end
}

func Skip(data []byte, offset int) int {
	assert.That(offset >= 0, "an offset is not negative")
	comment := false
	for ; offset < len(data); offset++ {
		character := data[offset]
		if comment {
			comment = character != '\n' && character != '\r'
			continue
		}
		if character == '%' {
			comment = true
			continue
		}
		if !isWhitespace(character) {
			break
		}
	}
	assert.That(offset <= len(data), "skipping stays inside the data")
	return offset
}

func isWhitespace(character byte) bool {
	switch character {
	case 0, '\t', '\n', '\f', '\r', ' ':
		return true
	}
	return false
}

func isDelimiter(character byte) bool {
	switch character {
	case '(', ')', '<', '>', '[', ']', '{', '}', '/', '%':
		return true
	}
	return false
}

func tokenNext(data []byte, offset int) (token, error) {
	offset = Skip(data, offset)
	if offset >= len(data) {
		return token{kind: tokenEnd, end: offset}, nil
	}
	switch data[offset] {
	case '[':
		return token{kind: tokenArrayOpen, end: offset + 1}, nil
	case ']':
		return token{kind: tokenArrayClose, end: offset + 1}, nil
	case '{', '}':
		return token{kind: tokenValue, value: Keyword(data[offset : offset+1]), end: offset + 1}, nil
	case '(':
		value, end, err := literalStringParse(data, offset)
		return token{kind: tokenValue, value: value, end: end}, err
	case '<':
		if offset+1 < len(data) && data[offset+1] == '<' {
			return token{kind: tokenDictionaryOpen, end: offset + 2}, nil
		}
		value, end, err := hexadecimalStringParse(data, offset)
		return token{kind: tokenValue, value: value, end: end}, err
	case '>':
		if offset+1 < len(data) && data[offset+1] == '>' {
			return token{kind: tokenDictionaryClose, end: offset + 2}, nil
		}
		return token{}, errDelimiter
	case '/':
		value, end := nameParse(data, offset)
		return token{kind: tokenValue, value: value, end: end}, nil
	case ')':
		return token{}, errDelimiter
	}
	value, end := wordParse(data, offset)
	assert.That(end > offset, "a word has at least one byte")
	return token{kind: tokenValue, value: value, end: end}, nil
}

func wordEnd(data []byte, offset int) int {
	end := offset
	for ; end < len(data); end++ {
		if isWhitespace(data[end]) || isDelimiter(data[end]) {
			break
		}
	}
	return end
}

func wordParse(data []byte, offset int) (Object, int) {
	end := wordEnd(data, offset)
	word := string(data[offset:end])
	switch word {
	case "true":
		return Boolean(true), end
	case "false":
		return Boolean(false), end
	case "null":
		return Null{}, end
	}
	if number, ok := numberParse(word); ok {
		return number, end
	}
	return Keyword(word), end
}

func numberParse(word string) (Object, bool) {
	digits := 0
	dots := 0
	for index := range len(word) {
		character := word[index]
		switch {
		case character >= '0' && character <= '9':
			digits++
		case character == '.':
			dots++
		case (character == '-' || character == '+') && index == 0:
		default:
			return nil, false
		}
	}
	if digits == 0 || dots > 1 {
		return nil, false
	}
	if dots == 0 {
		integer, err := strconv.ParseInt(word, 10, 64)
		if err == nil {
			return Integer(integer), true
		}
	}
	real, err := strconv.ParseFloat(word, 64)
	if err != nil {
		return nil, false
	}
	return Real(real), true
}

func nameParse(data []byte, offset int) (Name, int) {
	assert.That(data[offset] == '/', "a name starts with a solidus")
	end := wordEnd(data, offset+1)
	raw := data[offset+1 : end]
	decoded := make([]byte, 0, len(raw))
	index := 0
	for steps := 0; steps < len(raw) && index < len(raw); steps++ {
		if raw[index] == '#' && index+2 < len(raw) {
			value, err := strconv.ParseUint(string(raw[index+1:index+3]), 16, 8)
			if err == nil {
				decoded = append(decoded, byte(value))
				index += 3
				continue
			}
		}
		decoded = append(decoded, raw[index])
		index++
	}
	assert.That(len(decoded) <= len(raw), "decoding never lengthens a name")
	return Name(decoded), end
}

func hexadecimalStringParse(data []byte, offset int) (String, int, error) {
	assert.That(data[offset] == '<', "a hexadecimal string starts with <")
	decoded := make([]byte, 0, 16)
	high := -1
	for index := offset + 1; index < len(data); index++ {
		character := data[index]
		if character == '>' {
			if high >= 0 {
				decoded = append(decoded, byte(high<<4))
			}
			return String{Bytes: decoded, Hex: true}, index + 1, nil
		}
		if isWhitespace(character) {
			continue
		}
		value, ok := hexadecimalDigit(character)
		if !ok {
			return String{}, index, errHexadecimalByte
		}
		if high < 0 {
			high = value
			continue
		}
		decoded = append(decoded, byte(high<<4|value))
		high = -1
	}
	return String{}, len(data), errStringEnd
}

func hexadecimalDigit(character byte) (int, bool) {
	switch {
	case character >= '0' && character <= '9':
		return int(character - '0'), true
	case character >= 'a' && character <= 'f':
		return int(character-'a') + 10, true
	case character >= 'A' && character <= 'F':
		return int(character-'A') + 10, true
	}
	return 0, false
}

func literalStringParse(data []byte, offset int) (String, int, error) {
	assert.That(data[offset] == '(', "a literal string starts with (")
	decoded := make([]byte, 0, 32)
	depth := 1
	index := offset + 1
	for steps := 0; steps < len(data) && index < len(data); steps++ {
		character := data[index]
		switch character {
		case '\\':
			escaped, end := escapeParse(data, index)
			decoded = append(decoded, escaped...)
			index = end
			continue
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return String{Bytes: decoded}, index + 1, nil
			}
		case '\r':
			decoded = append(decoded, '\n')
			if index+1 < len(data) && data[index+1] == '\n' {
				index++
			}
			index++
			continue
		}
		decoded = append(decoded, character)
		index++
	}
	return String{}, len(data), errStringEnd
}

func escapeParse(data []byte, offset int) ([]byte, int) {
	assert.That(data[offset] == '\\', "an escape starts with a backslash")
	if offset+1 >= len(data) {
		return nil, offset + 1
	}
	character := data[offset+1]
	switch character {
	case 'n':
		return []byte{'\n'}, offset + 2
	case 'r':
		return []byte{'\r'}, offset + 2
	case 't':
		return []byte{'\t'}, offset + 2
	case 'b':
		return []byte{'\b'}, offset + 2
	case 'f':
		return []byte{'\f'}, offset + 2
	case '\n':
		return nil, offset + 2
	case '\r':
		if offset+2 < len(data) && data[offset+2] == '\n' {
			return nil, offset + 3
		}
		return nil, offset + 2
	}
	if character >= '0' && character <= '7' {
		return octalParse(data, offset+1)
	}
	return []byte{character}, offset + 2
}

func octalParse(data []byte, offset int) ([]byte, int) {
	value := 0
	end := offset
	for ; end < len(data) && end < offset+3; end++ {
		if data[end] < '0' || data[end] > '7' {
			break
		}
		value = value*8 + int(data[end]-'0')
	}
	assert.That(end > offset, "an octal escape has a digit")
	return []byte{byte(value)}, end
}

func ParseError(err error, offset int) error {
	assert.That(err != nil, "only an error is wrapped")
	return fmt.Errorf("%w (bajt %d)", err, offset)
}
