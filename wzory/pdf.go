package main

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/Piechutowski/volt/assert"
)

const (
	pdfObjectCatalog   = 1
	pdfObjectPages     = 2
	pdfObjectInfo      = 3
	pdfObjectFontFirst = 4
	pdfObjectsPerFont  = 5
	pdfObjectPageFirst = pdfObjectFontFirst + faceCount*pdfObjectsPerFont
	pdfUnicodeChunk    = 100
	pdfHeader          = "%PDF-1.7\n%\xe2\xe3\xcf\xd3\n"
)

var _ = [1]struct{}{}[pdfObjectPageFirst-14]

func pdfEncode(pages []page, faces [faceCount]fontFace, title string) ([]byte, error) {
	assert.That(len(pages) > 0, "pages must not be empty")
	assert.That(title != "", "title must not be empty")
	objects := make([][]byte, pdfObjectPageFirst+2*len(pages))
	objects[pdfObjectCatalog] = pdfObject(
		pdfObjectCatalog, fmt.Appendf(nil, "<< /Type /Catalog /Pages %d 0 R >>", pdfObjectPages),
	)
	objects[pdfObjectPages] = pdfObject(pdfObjectPages, pdfPagesTree(len(pages)))
	objects[pdfObjectInfo] = pdfObject(
		pdfObjectInfo, fmt.Appendf(nil, "<< /Title %s /Producer (wzory) >>", pdfTextString(title)),
	)
	for face := range uint8(faceCount) {
		first := pdfObjectFontFirst + int(face)*pdfObjectsPerFont
		fontObjects, err := pdfFont(faces[face], glyphsUsed(pages, face), first)
		if err != nil {
			return nil, err
		}
		copy(objects[first:first+pdfObjectsPerFont], fontObjects[:])
	}
	for index, item := range pages {
		number := pdfObjectPageFirst + 2*index
		content, err := pdfStream(pdfContent(item), "")
		if err != nil {
			return nil, err
		}
		objects[number] = pdfObject(number, pdfPageDictionary(number+1))
		objects[number+1] = pdfObject(number+1, content)
	}
	return pdfAssemble(objects), nil
}

func pdfAssemble(objects [][]byte) []byte {
	assert.That(len(objects) > pdfObjectPageFirst, "objects must hold a page")
	assert.That(objects[0] == nil, "object zero is the free list head")
	document := []byte(pdfHeader)
	offsets := make([]int, len(objects))
	for number := 1; number < len(objects); number++ {
		assert.That(len(objects[number]) > 0, "every object must be built")
		offsets[number] = len(document)
		document = append(document, objects[number]...)
	}
	start := len(document)
	document = fmt.Appendf(document, "xref\n0 %d\n0000000000 65535 f \n", len(objects))
	for number := 1; number < len(objects); number++ {
		document = fmt.Appendf(document, "%010d 00000 n \n", offsets[number])
	}
	document = fmt.Appendf(
		document, "trailer\n<< /Size %d /Root %d 0 R /Info %d 0 R >>\nstartxref\n%d\n%%%%EOF\n",
		len(objects), pdfObjectCatalog, pdfObjectInfo, start,
	)
	return document
}

func pdfObject(number int, body []byte) []byte {
	assert.That(number > 0, "object numbers start at one")
	assert.That(len(body) > 0, "object body must not be empty")
	object := fmt.Appendf(nil, "%d 0 obj\n", number)
	object = append(object, body...)
	return append(object, "\nendobj\n"...)
}

func pdfStream(data []byte, entries string) ([]byte, error) {
	assert.That(len(data) > 0, "stream data must not be empty")
	assert.That(!strings.Contains(entries, "/Length "), "the stream sets its own length")
	compressed, err := pdfDeflate(data)
	if err != nil {
		return nil, err
	}
	body := fmt.Appendf(nil, "<< /Length %d /Filter /FlateDecode%s >>\nstream\n", len(compressed), entries)
	body = append(body, compressed...)
	return append(body, "\nendstream"...), nil
}

func pdfDeflate(data []byte) ([]byte, error) {
	assert.That(len(data) > 0, "data must not be empty")
	var buffer bytes.Buffer
	writer, err := zlib.NewWriterLevel(&buffer, zlib.BestCompression)
	if err != nil {
		return nil, err
	}
	_, err = writer.Write(data)
	if err != nil {
		return nil, err
	}
	err = writer.Close()
	if err != nil {
		return nil, err
	}
	assert.That(buffer.Len() > 0, "compressed data must not be empty")
	return buffer.Bytes(), nil
}

func pdfPagesTree(pageCount int) []byte {
	assert.That(pageCount > 0, "page count must be positive")
	assert.That(pageCount <= pageCountMax+1, "page count must be bounded")
	tree := []byte("<< /Type /Pages /Kids [")
	for index := range pageCount {
		tree = fmt.Appendf(tree, " %d 0 R", pdfObjectPageFirst+2*index)
	}
	return fmt.Appendf(tree, " ] /Count %d >>", pageCount)
}

func pdfPageDictionary(content int) []byte {
	assert.That(content > pdfObjectPageFirst, "content follows its page")
	return fmt.Appendf(
		nil,
		"<< /Type /Page /Parent %d 0 R /MediaBox [0 0 %s %s] /Resources << /Font << /F0 %d 0 R /F1 %d 0 R >> >> "+
			"/Contents %d 0 R >>",
		pdfObjectPages, pdfNumber(pageWidth), pdfNumber(pageHeight),
		pdfObjectFontFirst, pdfObjectFontFirst+pdfObjectsPerFont, content,
	)
}

func pdfContent(item page) []byte {
	assert.That(len(item.runs) > 0, "a page must have text")
	stream := []byte("0 G 0 g\n")
	for _, line := range item.rules {
		stream = fmt.Appendf(
			stream, "%s w %s %s m %s %s l S\n", pdfNumber(line.width),
			pdfNumber(line.xStart), pdfNumber(line.yStart), pdfNumber(line.xEnd), pdfNumber(line.yEnd),
		)
	}
	stream = append(stream, "BT\n"...)
	for _, run := range item.runs {
		assert.That(len(run.glyphs) > 0, "a run must have glyphs")
		stream = fmt.Appendf(
			stream, "/F%d %s Tf 1 0 0 1 %s %s Tm <", run.face, pdfNumber(run.size), pdfNumber(run.x), pdfNumber(run.y),
		)
		for _, glyph := range run.glyphs {
			stream = fmt.Appendf(stream, "%04X", glyph)
		}
		stream = append(stream, "> Tj\n"...)
	}
	return append(stream, "ET\n"...)
}

func pdfFont(face fontFace, used map[uint16]rune, first int) ([pdfObjectsPerFont][]byte, error) {
	assert.That(first >= pdfObjectFontFirst, "font objects follow the info object")
	assert.That(len(used) > 0, "a font must be used")
	file, err := pdfStream(face.data, fmt.Sprintf(" /Length1 %d", len(face.data)))
	if err != nil {
		return [pdfObjectsPerFont][]byte{}, err
	}
	unicode, err := pdfStream(pdfUnicodeMap(used), "")
	if err != nil {
		return [pdfObjectsPerFont][]byte{}, err
	}
	composite := fmt.Appendf(
		nil, "<< /Type /Font /Subtype /Type0 /BaseFont /%s /Encoding /Identity-H /DescendantFonts [%d 0 R] "+
			"/ToUnicode %d 0 R >>", face.name, first+1, first+4,
	)
	descendant := fmt.Appendf(
		nil, "<< /Type /Font /Subtype /CIDFontType2 /BaseFont /%s /CIDSystemInfo << /Registry (Adobe) "+
			"/Ordering (Identity) /Supplement 0 >> /FontDescriptor %d 0 R /CIDToGIDMap /Identity /DW 1000 /W [%s] >>",
		face.name, first+2, pdfWidths(face, used),
	)
	descriptor := fmt.Appendf(
		nil, "<< /Type /FontDescriptor /FontName /%s /Flags 32 /FontBBox [%d %d %d %d] /ItalicAngle 0 "+
			"/Ascent %d /Descent %d /CapHeight %d /StemV 80 /FontFile2 %d 0 R >>",
		face.name, fontScaled(face, face.box[0]), fontScaled(face, face.box[1]), fontScaled(face, face.box[2]),
		fontScaled(face, face.box[3]), fontScaled(face, face.ascent), fontScaled(face, face.descent),
		fontScaled(face, face.ascent), first+3,
	)
	return [pdfObjectsPerFont][]byte{
		pdfObject(first, composite),
		pdfObject(first+1, descendant),
		pdfObject(first+2, descriptor),
		pdfObject(first+3, file),
		pdfObject(first+4, unicode),
	}, nil
}

func fontScaled(face fontFace, value int16) int {
	assert.That(face.unitsPerEm >= fontUnitsPerEmMin, "face must be parsed")
	scaled := math.Round(float64(value) * 1000 / float64(face.unitsPerEm))
	assert.That(math.Abs(scaled) <= 1000*32768/fontUnitsPerEmMin, "a scaled font unit must stay bounded")
	return int(scaled)
}

func pdfWidths(face fontFace, used map[uint16]rune) string {
	assert.That(len(used) > 0, "a font must be used")
	var builder strings.Builder
	for _, glyph := range slices.Sorted(maps.Keys(used)) {
		assert.That(int(glyph) < len(face.advances), "a used glyph must exist")
		width := float64(face.advances[glyph]) * 1000 / float64(face.unitsPerEm)
		builder.WriteString(fmt.Sprintf(" %d [%s]", glyph, pdfNumber(width)))
	}
	return builder.String()
}

func pdfUnicodeMap(used map[uint16]rune) []byte {
	assert.That(len(used) > 0, "a font must be used")
	glyphs := slices.Sorted(maps.Keys(used))
	text := []byte("/CIDInit /ProcSet findresource begin\n12 dict begin\nbegincmap\n" +
		"/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def\n" +
		"/CMapName /Adobe-Identity-UCS def\n/CMapType 2 def\n" +
		"1 begincodespacerange\n<0000> <FFFF>\nendcodespacerange\n")
	for start := 0; start < len(glyphs); start += pdfUnicodeChunk {
		end := min(start+pdfUnicodeChunk, len(glyphs))
		text = fmt.Appendf(text, "%d beginbfchar\n", end-start)
		for _, glyph := range glyphs[start:end] {
			text = fmt.Appendf(text, "<%04X> <", glyph)
			for _, unit := range utf16.Encode([]rune{used[glyph]}) {
				text = fmt.Appendf(text, "%04X", unit)
			}
			text = append(text, ">\n"...)
		}
		text = append(text, "endbfchar\n"...)
	}
	return append(text, "endcmap\nCMapName currentdict /CMap defineresource pop\nend\nend\n"...)
}

func glyphsUsed(pages []page, face uint8) map[uint16]rune {
	assert.That(face < faceCount, "face must be known")
	used := map[uint16]rune{}
	for _, item := range pages {
		for _, run := range item.runs {
			if run.face != face {
				continue
			}
			runes := []rune(run.text)
			assert.That(len(runes) == len(run.glyphs), "every rune must have one glyph")
			for index, glyph := range run.glyphs {
				existing, ok := used[glyph]
				if !ok || runes[index] < existing {
					used[glyph] = runes[index]
				}
			}
		}
	}
	return used
}

func pdfTextString(text string) string {
	assert.That(text != "", "text must not be empty")
	var builder strings.Builder
	builder.WriteString("<FEFF")
	for _, unit := range utf16.Encode([]rune(text)) {
		builder.WriteString(fmt.Sprintf("%04X", unit))
	}
	builder.WriteString(">")
	return builder.String()
}

func pdfNumber(value float64) string {
	assert.That(!math.IsNaN(value), "a PDF number must not be NaN")
	assert.That(!math.IsInf(value, 0), "a PDF number must be finite")
	return strconv.FormatFloat(value, 'f', 2, 64)
}
