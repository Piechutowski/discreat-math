package restyle

import (
	"errors"
	"maps"
	"strings"
	"unicode/utf16"

	"github.com/Piechutowski/discreat-math/solutions/internal/content"
	"github.com/Piechutowski/discreat-math/solutions/internal/fonts"
	"github.com/Piechutowski/discreat-math/solutions/internal/pdffile"
	"github.com/Piechutowski/discreat-math/solutions/internal/pdfobject"
	"github.com/Piechutowski/volt/assert"
)

const (
	widthEntriesMax = 1 << 16
	cmapRangeMax    = 1 << 16
	glyphUnitsPerEm = 1000
)

var (
	errFontEncoding = errors.New("nieobsługiwane kodowanie fontu złożonego")
)

type fontKind uint8

const (
	fontSimple fontKind = iota
	fontComposite
	fontType3
)

type Font struct {
	kind         fontKind
	name         string
	widths       map[uint32]float64
	widthDefault float64
	unicode      map[uint32]string
	face         fonts.Face
	replace      bool
	opaque       bool
}

func (font Font) codeBytes() int {
	if font.kind == fontComposite {
		return 2
	}
	return 1
}

func (font Font) width(code uint32) float64 {
	width, ok := font.widths[code]
	if !ok {
		return font.widthDefault
	}
	return width
}

func FontLoad(document *pdffile.Document, dictionary pdfobject.Dictionary) Font {
	subtype, _ := pdfobject.NameOf(document.DictionaryGet(dictionary, "Subtype"))
	baseFont, _ := pdfobject.NameOf(document.DictionaryGet(dictionary, "BaseFont"))
	font := Font{name: baseNameStrip(baseFont), widths: map[uint32]float64{}}
	descriptor, _ := document.DictionaryOf(document.DictionaryGet(dictionary, "FontDescriptor"))
	switch subtype {
	case "Type0":
		font.kind = fontComposite
		encoding, _ := pdfobject.NameOf(document.DictionaryGet(dictionary, "Encoding"))
		font.opaque = encoding != "Identity-H"
		descendants, _ := document.DictionaryGet(dictionary, "DescendantFonts").(pdfobject.Array)
		if len(descendants) > 0 {
			descendant, _ := document.DictionaryOf(descendants[0])
			descriptor, _ = document.DictionaryOf(document.DictionaryGet(descendant, "FontDescriptor"))
			font.widths, font.widthDefault = compositeWidths(document, descendant)
		}
	case "Type3":
		font.kind = fontType3
		scale := 1.0 / glyphUnitsPerEm
		if matrix, ok := document.DictionaryGet(dictionary, "FontMatrix").(pdfobject.Array); ok && len(matrix) == 6 {
			scale, _ = pdfobject.NumberOf(document.Resolve(matrix[0]))
		}
		font.widths = simpleWidths(document, dictionary, scale)
	default:
		font.kind = fontSimple
		font.widths = simpleWidths(document, dictionary, 1.0/glyphUnitsPerEm)
		missing, _ := pdfobject.NumberOf(document.DictionaryGet(descriptor, "MissingWidth"))
		font.widthDefault = missing / glyphUnitsPerEm
	}
	font.unicode = fontUnicode(document, dictionary, font.kind, descriptor)
	font.face = faceDetect(font.name, document, descriptor)
	font.replace = !font.opaque && len(font.unicode) > 0 &&
		!sansNamed(font.name) && !monospaced(font.name, document, descriptor)
	assert.That(font.widths != nil, "a font has a width table")
	return font
}

func baseNameStrip(name string) string {
	if len(name) > 7 && name[6] == '+' && strings.ToUpper(name[:6]) == name[:6] {
		return name[7:]
	}
	return name
}

func simpleWidths(document *pdffile.Document, dictionary pdfobject.Dictionary, scale float64) map[uint32]float64 {
	widths := map[uint32]float64{}
	first, _ := pdfobject.NumberOf(document.DictionaryGet(dictionary, "FirstChar"))
	array, _ := document.DictionaryGet(dictionary, "Widths").(pdfobject.Array)
	if first < 0 || len(array) > 256 {
		return widths
	}
	for index, item := range array {
		width, ok := pdfobject.NumberOf(document.Resolve(item))
		if ok {
			widths[uint32(first)+uint32(index)] = width * scale
		}
	}
	assert.That(len(widths) <= len(array), "a simple font has at most one width per code")
	return widths
}

func compositeWidths(document *pdffile.Document, descendant pdfobject.Dictionary) (map[uint32]float64, float64) {
	widths := map[uint32]float64{}
	defaultWidth := 1.0
	if value, ok := pdfobject.NumberOf(document.DictionaryGet(descendant, "DW")); ok {
		defaultWidth = value / glyphUnitsPerEm
	}
	array, _ := document.DictionaryGet(descendant, "W").(pdfobject.Array)
	index := 0
	for steps := 0; steps < len(array) && index+1 < len(array); steps++ {
		first, ok := pdfobject.NumberOf(document.Resolve(array[index]))
		if !ok || first < 0 {
			break
		}
		if list, ok := document.Resolve(array[index+1]).(pdfobject.Array); ok {
			for offset, item := range list {
				width, _ := pdfobject.NumberOf(document.Resolve(item))
				widths[uint32(first)+uint32(offset)] = width / glyphUnitsPerEm
			}
			index += 2
			continue
		}
		if index+2 >= len(array) {
			break
		}
		last, lastOk := pdfobject.NumberOf(document.Resolve(array[index+1]))
		width, widthOk := pdfobject.NumberOf(document.Resolve(array[index+2]))
		if !lastOk || !widthOk || last < first || last-first > widthEntriesMax || last >= 1<<24 {
			break
		}
		for code := uint32(first); code <= uint32(last); code++ {
			widths[code] = width / glyphUnitsPerEm
		}
		index += 3
	}
	return widths, defaultWidth
}

func fontUnicode(
	document *pdffile.Document, dictionary pdfobject.Dictionary, kind fontKind, descriptor pdfobject.Dictionary,
) map[uint32]string {
	if stream, ok := document.DictionaryGet(dictionary, "ToUnicode").(pdfobject.Stream); ok {
		data, err := pdffile.StreamDecode(stream)
		if err == nil {
			return cmapParse(data)
		}
	}
	if kind != fontSimple {
		return map[uint32]string{}
	}
	flags, _ := pdfobject.NumberOf(document.DictionaryGet(descriptor, "Flags"))
	symbolic := int64(flags)&4 != 0
	return encodingUnicode(document, document.DictionaryGet(dictionary, "Encoding"), symbolic)
}

func cmapParse(data []byte) map[uint32]string {
	unicode := map[uint32]string{}
	operations, err := content.Parse(data)
	if err != nil {
		return unicode
	}
	for _, operation := range operations {
		switch operation.Operator {
		case "endbfchar":
			for index := 0; index+1 < len(operation.Operands); index += 2 {
				source, sourceOk := operation.Operands[index].(pdfobject.String)
				target, targetOk := operation.Operands[index+1].(pdfobject.String)
				if sourceOk && targetOk {
					unicode[codeOf(source.Bytes)] = textOfUTF16(target.Bytes)
				}
			}
		case "endbfrange":
			for index := 0; index+2 < len(operation.Operands); index += 3 {
				maps.Copy(unicode, cmapRange(operation.Operands[index:index+3]))
			}
		}
	}
	return unicode
}

func cmapRange(operands []pdfobject.Object) map[uint32]string {
	assert.That(len(operands) == 3, "a range has three operands")
	unicode := map[uint32]string{}
	low, lowOk := operands[0].(pdfobject.String)
	high, highOk := operands[1].(pdfobject.String)
	if !lowOk || !highOk {
		return unicode
	}
	first, last := codeOf(low.Bytes), codeOf(high.Bytes)
	if last < first || last-first > cmapRangeMax || last >= 1<<24 {
		return unicode
	}
	switch target := operands[2].(type) {
	case pdfobject.String:
		units := utf16Units(target.Bytes)
		if len(units) == 0 {
			return unicode
		}
		for code := first; code <= last; code++ {
			shifted := append([]uint16{}, units...)
			shifted[len(shifted)-1] += uint16(code - first)
			unicode[code] = string(utf16.Decode(shifted))
		}
	case pdfobject.Array:
		for offset, item := range target {
			text, ok := item.(pdfobject.String)
			if ok && first+uint32(offset) <= last {
				unicode[first+uint32(offset)] = textOfUTF16(text.Bytes)
			}
		}
	}
	assert.That(len(unicode) <= int(last-first)+1, "a range maps at most its codes")
	return unicode
}

func codeOf(data []byte) uint32 {
	code := uint32(0)
	for _, character := range data[:min(len(data), 4)] {
		code = code<<8 | uint32(character)
	}
	return code
}

func utf16Units(data []byte) []uint16 {
	units := make([]uint16, 0, len(data)/2)
	for index := 0; index+1 < len(data); index += 2 {
		units = append(units, uint16(data[index])<<8|uint16(data[index+1]))
	}
	assert.That(len(units) == len(data)/2, "every byte pair is a unit")
	return units
}

func textOfUTF16(data []byte) string {
	return string(utf16.Decode(utf16Units(data)))
}

func faceDetect(name string, document *pdffile.Document, descriptor pdfobject.Dictionary) fonts.Face {
	lower := strings.ToLower(name)
	weight, _ := pdfobject.NumberOf(document.DictionaryGet(descriptor, "FontWeight"))
	angle, _ := pdfobject.NumberOf(document.DictionaryGet(descriptor, "ItalicAngle"))
	bold := weight >= 600
	for _, marker := range []string{"bold", "black", "heavy", "semibold", "demi"} {
		bold = bold || strings.Contains(lower, marker)
	}
	italic := angle != 0 || strings.Contains(lower, "italic") || strings.Contains(lower, "oblique")
	switch {
	case bold && italic:
		return fonts.FaceBoldItalic
	case bold:
		return fonts.FaceBold
	case italic:
		return fonts.FaceItalic
	}
	return fonts.FaceRegular
}

func sansNamed(name string) bool {
	lower := strings.ToLower(name)
	markers := []string{
		"sans", "arial", "helvetica", "arimo", "calibri", "carlito", "verdana", "tahoma",
		"segoe", "roboto", "lato", "inter", "trebuchet", "candara", "corbel", "aptos",
	}
	for _, marker := range markers {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

func monospaced(name string, document *pdffile.Document, descriptor pdfobject.Dictionary) bool {
	lower := strings.ToLower(name)
	flags, _ := pdfobject.NumberOf(document.DictionaryGet(descriptor, "Flags"))
	if int64(flags)&1 != 0 {
		return true
	}
	return strings.Contains(lower, "mono") || strings.Contains(lower, "courier") || strings.Contains(lower, "consol")
}
