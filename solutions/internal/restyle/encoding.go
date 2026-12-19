package restyle

import (
	"strconv"
	"strings"

	"github.com/Piechutowski/discreat-math/solutions/internal/pdffile"
	"github.com/Piechutowski/discreat-math/solutions/internal/pdfobject"
	"github.com/Piechutowski/volt/assert"
)

var winAnsiHigh = map[uint32]rune{
	0x80: '€', 0x82: '‚', 0x83: 'ƒ', 0x84: '„', 0x85: '…', 0x86: '†', 0x87: '‡', 0x88: 'ˆ',
	0x89: '‰', 0x8A: 'Š', 0x8B: '‹', 0x8C: 'Œ', 0x8E: 'Ž', 0x91: '‘', 0x92: '’', 0x93: '“',
	0x94: '”', 0x95: '•', 0x96: '–', 0x97: '—', 0x98: '˜', 0x99: '™', 0x9A: 'š', 0x9B: '›',
	0x9C: 'œ', 0x9E: 'ž', 0x9F: 'Ÿ',
}

var glyphNames = map[string]rune{
	"space": ' ', "exclam": '!', "quotedbl": '"', "numbersign": '#', "dollar": '$', "percent": '%',
	"ampersand": '&', "quotesingle": '\'', "parenleft": '(', "parenright": ')', "asterisk": '*',
	"plus": '+', "comma": ',', "hyphen": '-', "period": '.', "slash": '/', "zero": '0', "one": '1',
	"two": '2', "three": '3', "four": '4', "five": '5', "six": '6', "seven": '7', "eight": '8',
	"nine": '9', "colon": ':', "semicolon": ';', "less": '<', "equal": '=', "greater": '>',
	"question": '?', "at": '@', "bracketleft": '[', "backslash": '\\', "bracketright": ']',
	"asciicircum": '^', "underscore": '_', "grave": '`', "braceleft": '{', "bar": '|',
	"braceright": '}', "asciitilde": '~', "quoteleft": '‘', "quoteright": '’', "quotedblleft": '“',
	"quotedblright": '”', "quotedblbase": '„', "endash": '–', "emdash": '—', "bullet": '•',
	"ellipsis": '…', "minus": '−', "multiply": '×', "degree": '°', "aogonek": 'ą', "Aogonek": 'Ą',
	"cacute": 'ć', "Cacute": 'Ć', "eogonek": 'ę', "Eogonek": 'Ę', "lslash": 'ł', "Lslash": 'Ł',
	"nacute": 'ń', "Nacute": 'Ń', "oacute": 'ó', "Oacute": 'Ó', "sacute": 'ś', "Sacute": 'Ś',
	"zacute": 'ź', "Zacute": 'Ź', "zdotaccent": 'ż', "Zdotaccent": 'Ż', "section": '§',
	"plusminus": '±', "periodcentered": '·', "logicalnot": '¬', "fi": 'ﬁ', "fl": 'ﬂ',
}

func encodingUnicode(document *pdffile.Document, encoding pdfobject.Object, symbolic bool) map[uint32]string {
	base := "WinAnsiEncoding"
	differences := pdfobject.Array{}
	switch typed := encoding.(type) {
	case pdfobject.Name:
		base = string(typed)
	case pdfobject.Dictionary:
		if name, ok := pdfobject.NameOf(document.DictionaryGet(typed, "BaseEncoding")); ok {
			base = name
		}
		differences, _ = document.DictionaryGet(typed, "Differences").(pdfobject.Array)
	case pdfobject.Null:
		if symbolic {
			return map[uint32]string{}
		}
	}
	unicode := map[uint32]string{}
	if base == "WinAnsiEncoding" {
		unicode = winAnsiUnicode()
	}
	code := uint32(0)
	for _, item := range differences {
		switch typed := document.Resolve(item).(type) {
		case pdfobject.Integer:
			if typed >= 0 && typed < 256 {
				code = uint32(typed)
			}
		case pdfobject.Name:
			if character, ok := glyphNameRune(string(typed)); ok && code < 256 {
				unicode[code] = string(character)
			} else {
				delete(unicode, code)
			}
			code++
		}
	}
	assert.That(len(unicode) <= 256, "a simple encoding has at most 256 codes")
	return unicode
}

func winAnsiUnicode() map[uint32]string {
	unicode := make(map[uint32]string, 224)
	for code := uint32(0x20); code < 0x7F; code++ {
		unicode[code] = string(rune(code))
	}
	for code, character := range winAnsiHigh {
		unicode[code] = string(character)
	}
	for code := uint32(0xA0); code <= 0xFF; code++ {
		unicode[code] = string(rune(code))
	}
	assert.That(unicode[0x20] == " ", "code 32 is a space")
	return unicode
}

func glyphNameRune(name string) (rune, bool) {
	if character, ok := glyphNames[name]; ok {
		return character, true
	}
	if len(name) == 1 && (name[0] >= 'a' && name[0] <= 'z' || name[0] >= 'A' && name[0] <= 'Z') {
		return rune(name[0]), true
	}
	for _, prefix := range []string{"uni", "u"} {
		digits, found := strings.CutPrefix(name, prefix)
		if !found || len(digits) < 4 || len(digits) > 6 {
			continue
		}
		value, err := strconv.ParseUint(digits, 16, 32)
		if err == nil && value > 0 && value < 0x110000 {
			return rune(value), true
		}
	}
	return 0, false
}
