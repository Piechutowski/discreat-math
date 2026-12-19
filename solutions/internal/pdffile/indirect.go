package pdffile

import (
	"bytes"

	"github.com/Piechutowski/discreat-math/solutions/internal/pdfobject"
	"github.com/Piechutowski/volt/assert"
)

func indirectParse(
	data []byte, offset int, entries map[uint32]entry,
) (uint32, uint16, pdfobject.Object, int, error) {
	if offset < 0 || offset >= len(data) {
		return 0, 0, nil, offset, errIndirect
	}
	numberValue, numberEnd, err := pdfobject.Parse(data, offset)
	if err != nil {
		return 0, 0, nil, offset, err
	}
	generationValue, generationEnd, err := pdfobject.Parse(data, numberEnd)
	if err != nil {
		return 0, 0, nil, offset, err
	}
	keyword, keywordEnd, err := pdfobject.Parse(data, generationEnd)
	number, numberOk := numberValue.(pdfobject.Integer)
	generation, generationOk := generationValue.(pdfobject.Integer)
	if err != nil || !numberOk || !generationOk || keyword != pdfobject.Keyword("obj") {
		return 0, 0, nil, offset, errIndirect
	}
	if number < 0 || number > 1<<31 || generation < 0 || generation > 65535 {
		return 0, 0, nil, offset, errIndirect
	}
	object, end, err := pdfobject.Parse(data, keywordEnd)
	if err != nil {
		return 0, 0, nil, offset, err
	}
	after, afterEnd, err := pdfobject.Parse(data, end)
	if err == nil && after == pdfobject.Keyword("stream") {
		dictionary, ok := object.(pdfobject.Dictionary)
		if !ok {
			return 0, 0, nil, offset, errIndirect
		}
		streamData, streamEnd := streamDataRead(data, afterEnd, lengthFind(data, dictionary, entries))
		object = pdfobject.Stream{Dictionary: dictionary, Data: streamData}
		end = streamEnd
	}
	assert.That(end > offset, "an indirect object consumes bytes")
	return uint32(number), uint16(generation), object, end, nil
}

func lengthFind(data []byte, dictionary pdfobject.Dictionary, entries map[uint32]entry) int {
	value, ok := dictionary.Get("Length")
	if !ok {
		return -1
	}
	switch typed := value.(type) {
	case pdfobject.Integer:
		if typed < 0 || int64(typed) > int64(len(data)) {
			return -1
		}
		return int(typed)
	case pdfobject.Reference:
		found, ok := entries[typed.Number]
		if !ok || found.kind != entryOffset {
			return -1
		}
		return lengthObjectRead(data, found.position)
	}
	return -1
}

func lengthObjectRead(data []byte, offset int) int {
	if offset < 0 || offset >= len(data) {
		return -1
	}
	values := [4]pdfobject.Object{}
	for index := range values {
		value, end, err := pdfobject.Parse(data, offset)
		if err != nil {
			return -1
		}
		values[index] = value
		offset = end
	}
	length, ok := values[3].(pdfobject.Integer)
	if values[2] != pdfobject.Keyword("obj") || !ok || length < 0 || int64(length) > int64(len(data)) {
		return -1
	}
	return int(length)
}

func streamDataRead(data []byte, offset int, length int) ([]byte, int) {
	assert.That(offset <= len(data), "a stream starts inside the data")
	start := offset
	if start < len(data) && data[start] == '\r' {
		start++
	}
	if start < len(data) && data[start] == '\n' {
		start++
	}
	if length >= 0 && start+length <= len(data) {
		after := pdfobject.Skip(data, start+length)
		if bytes.HasPrefix(data[after:], []byte("endstream")) {
			return data[start : start+length], streamEnd(data, after+len("endstream"))
		}
	}
	found := bytes.Index(data[start:], []byte("endstream"))
	if found < 0 {
		return data[start:], len(data)
	}
	content := bytes.TrimRight(data[start:start+found], "\r\n")
	return content, streamEnd(data, start+found+len("endstream"))
}

func streamEnd(data []byte, offset int) int {
	after := pdfobject.Skip(data, offset)
	if bytes.HasPrefix(data[after:], []byte("endobj")) {
		return after + len("endobj")
	}
	return offset
}

func (document Document) Resolve(object pdfobject.Object) pdfobject.Object {
	assert.That(document.Objects != nil, "a document has objects")
	for range 8 {
		reference, ok := object.(pdfobject.Reference)
		if !ok {
			return object
		}
		found, ok := document.Objects[reference.Number]
		if !ok {
			return pdfobject.Null{}
		}
		object = found
	}
	return pdfobject.Null{}
}

func (document Document) DictionaryGet(dictionary pdfobject.Dictionary, key string) pdfobject.Object {
	value, ok := dictionary.Get(key)
	if !ok {
		return pdfobject.Null{}
	}
	resolved := document.Resolve(value)
	assert.That(resolved != nil, "resolving yields an object")
	return resolved
}

func (document Document) DictionaryOf(object pdfobject.Object) (pdfobject.Dictionary, bool) {
	switch typed := document.Resolve(object).(type) {
	case pdfobject.Dictionary:
		return typed, true
	case pdfobject.Stream:
		return typed.Dictionary, true
	}
	return pdfobject.Dictionary{}, false
}
