package pdfobject

import (
	"math"
	"strconv"

	"github.com/Piechutowski/volt/assert"
)

const (
	writeItemsMax  = 1 << 24
	realRoundedMax = 1e15
)

type writeItem struct {
	object Object
	text   string
}

func Append(buffer []byte, object Object) []byte {
	assert.That(object != nil, "only an object is written")
	pending := []writeItem{{object: object}}
	for steps := 0; steps < writeItemsMax && len(pending) > 0; steps++ {
		item := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if item.object == nil {
			buffer = append(buffer, item.text...)
			continue
		}
		switch typed := item.object.(type) {
		case Array:
			pending = append(pending, writeItem{text: "]"})
			for index := len(typed) - 1; index >= 0; index-- {
				pending = append(pending, writeItem{object: typed[index]}, writeItem{text: " "})
			}
			buffer = append(buffer, '[')
		case Dictionary:
			pending = append(pending, writeItem{text: " >>"})
			keys := typed.Keys()
			for index := len(keys) - 1; index >= 0; index-- {
				pending = append(pending, writeItem{object: typed.entries[keys[index]]}, writeItem{text: " "})
				pending = append(pending, writeItem{object: Name(keys[index])}, writeItem{text: " "})
			}
			buffer = append(buffer, "<<"...)
		default:
			buffer = scalarAppend(buffer, item.object)
		}
	}
	assert.That(len(pending) == 0, "every pending item is written")
	return buffer
}

func scalarAppend(buffer []byte, object Object) []byte {
	switch typed := object.(type) {
	case Null:
		return append(buffer, "null"...)
	case Boolean:
		return strconv.AppendBool(buffer, bool(typed))
	case Integer:
		return strconv.AppendInt(buffer, int64(typed), 10)
	case Real:
		return realAppend(buffer, float64(typed))
	case Name:
		return nameAppend(buffer, string(typed))
	case Keyword:
		assert.That(len(typed) > 0, "a keyword has a spelling")
		return append(buffer, typed...)
	case String:
		if typed.Hex {
			return hexadecimalAppend(buffer, typed.Bytes)
		}
		return literalAppend(buffer, typed.Bytes)
	case Reference:
		buffer = strconv.AppendUint(buffer, uint64(typed.Number), 10)
		buffer = append(buffer, ' ')
		buffer = strconv.AppendUint(buffer, uint64(typed.Generation), 10)
		return append(buffer, " R"...)
	case Stream:
		assert.Fail("a stream is written by the file writer, not inside an object")
	}
	assert.Fail("unknown object %T", object)
	return buffer
}

func realAppend(buffer []byte, value float64) []byte {
	assert.That(!math.IsNaN(value), "a real is a number")
	assert.That(!math.IsInf(value, 0), "a real is finite")
	if math.Abs(value) >= realRoundedMax {
		return strconv.AppendFloat(buffer, value, 'f', -1, 64)
	}
	rounded := math.Round(value*1e6) / 1e6
	if rounded == math.Trunc(rounded) {
		return strconv.AppendInt(buffer, int64(rounded), 10)
	}
	return strconv.AppendFloat(buffer, rounded, 'f', -1, 64)
}

func nameAppend(buffer []byte, name string) []byte {
	const digits = "0123456789ABCDEF"
	buffer = append(buffer, '/')
	for index := range len(name) {
		character := name[index]
		if character < 0x21 || character > 0x7E || character == '#' || isDelimiter(character) {
			buffer = append(buffer, '#', digits[character>>4], digits[character&0x0F])
			continue
		}
		buffer = append(buffer, character)
	}
	return buffer
}

func hexadecimalAppend(buffer []byte, data []byte) []byte {
	const digits = "0123456789ABCDEF"
	buffer = append(buffer, '<')
	for _, character := range data {
		buffer = append(buffer, digits[character>>4], digits[character&0x0F])
	}
	return append(buffer, '>')
}

func literalAppend(buffer []byte, data []byte) []byte {
	buffer = append(buffer, '(')
	for _, character := range data {
		switch {
		case character == '\\' || character == '(' || character == ')':
			buffer = append(buffer, '\\', character)
		case character < 0x20 || character > 0x7E:
			buffer = append(buffer, '\\', '0'+character>>6, '0'+character>>3&7, '0'+character&7)
		default:
			buffer = append(buffer, character)
		}
	}
	return append(buffer, ')')
}
