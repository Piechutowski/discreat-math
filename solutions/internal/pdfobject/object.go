package pdfobject

import (
	"maps"
	"slices"

	"github.com/Piechutowski/volt/assert"
)

type Object interface {
	object()
}

type Null struct{}

type Boolean bool

type Integer int64

type Real float64

type Name string

type Keyword string

type String struct {
	Bytes []byte
	Hex   bool
}

type Array []Object

type Reference struct {
	Number     uint32
	Generation uint16
}

type Dictionary struct {
	entries map[string]Object
}

type Stream struct {
	Dictionary Dictionary
	Data       []byte
}

func (Null) object()       {}
func (Boolean) object()    {}
func (Integer) object()    {}
func (Real) object()       {}
func (Name) object()       {}
func (Keyword) object()    {}
func (String) object()     {}
func (Array) object()      {}
func (Reference) object()  {}
func (Dictionary) object() {}
func (Stream) object()     {}

func DictionaryNew(entries map[string]Object) Dictionary {
	copied := make(map[string]Object, len(entries))
	for key, value := range entries {
		assert.That(value != nil, "a dictionary value is an object")
		copied[key] = value
	}
	assert.That(len(copied) == len(entries), "every entry is copied")
	return Dictionary{entries: copied}
}

func (dictionary Dictionary) Get(key string) (Object, bool) {
	value, ok := dictionary.entries[key]
	if ok {
		assert.That(value != nil, "a stored value is an object")
	}
	return value, ok
}

func (dictionary Dictionary) With(key string, value Object) Dictionary {
	assert.That(value != nil, "a dictionary value is an object")
	copied := make(map[string]Object, len(dictionary.entries)+1)
	maps.Copy(copied, dictionary.entries)
	copied[key] = value
	assert.That(len(copied) >= len(dictionary.entries), "an entry is never lost")
	return Dictionary{entries: copied}
}

func (dictionary Dictionary) Without(key string) Dictionary {
	copied := make(map[string]Object, len(dictionary.entries))
	maps.Copy(copied, dictionary.entries)
	delete(copied, key)
	assert.That(len(copied) <= len(dictionary.entries), "removing never adds")
	return Dictionary{entries: copied}
}

func (dictionary Dictionary) Keys() []string {
	keys := slices.Sorted(maps.Keys(dictionary.entries))
	assert.That(len(keys) == len(dictionary.entries), "every key is listed")
	return keys
}

func (dictionary Dictionary) Len() int {
	return len(dictionary.entries)
}

func NumberOf(object Object) (float64, bool) {
	switch typed := object.(type) {
	case Integer:
		return float64(typed), true
	case Real:
		return float64(typed), true
	}
	return 0, false
}

func NameOf(object Object) (string, bool) {
	name, ok := object.(Name)
	return string(name), ok
}
