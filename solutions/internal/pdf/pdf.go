package pdf

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/Piechutowski/discreat-math/solutions/internal/draw"
	"github.com/Piechutowski/discreat-math/solutions/internal/fonts"
	"github.com/Piechutowski/volt/assert"
)

const (
	objectCatalog   = 1
	objectPages     = 2
	objectFontBase  = 3
	objectInfo      = objectFontBase + int(fonts.FaceCount)
	objectOutlines  = objectInfo + 1
	objectFontParts = objectOutlines + 1
	fontPartCount   = 4
	objectFirstRow  = objectFontParts + fontPartCount*int(fonts.FaceSymbol)

	pageCountMax    = 5000
	outlineCountMax = 20000
	outlineLevelMax = 8
)

type layoutObjects struct {
	outlineFirst int
	pageFirst    int
	total        int
}

func objectsPlan(book draw.Book) layoutObjects {
	assert.That(len(book.Pages) > 0, "a book has pages")
	assert.That(len(book.Pages) <= pageCountMax, "a book has a bounded page count")
	plan := layoutObjects{outlineFirst: objectFirstRow}
	plan.pageFirst = plan.outlineFirst + len(book.Outline)
	plan.total = plan.pageFirst + 2*len(book.Pages)
	return plan
}

func (plan layoutObjects) pageObject(page int) int {
	assert.That(page >= 0, "a page index is not negative")
	assert.That(plan.pageFirst+2*page < plan.total, "a page object is planned")
	return plan.pageFirst + 2*page
}

func Render(book draw.Book, theme draw.Theme) ([]byte, error) {
	if len(book.Outline) > outlineCountMax {
		return nil, fmt.Errorf("za dużo zakładek: %d", len(book.Outline))
	}
	plan := objectsPlan(book)
	objects := make([][]byte, plan.total)
	objects[objectCatalog] = []byte(catalogObject(len(book.Outline) > 0))
	objects[objectPages] = []byte(pagesObject(plan, len(book.Pages), book))
	objects[objectFontBase+int(fonts.FaceSymbol)] = []byte(symbolFontObject())
	used := glyphsUsed(book)
	for face := range fonts.FaceSymbol {
		parts, err := embeddedFontObjects(face, used[face])
		if err != nil {
			return nil, err
		}
		objects[objectFontBase+int(face)] = parts[0]
		for index, part := range parts[1:] {
			objects[fontPart(face, index)] = part
		}
	}
	objects[objectInfo] = []byte("<< /Title " + textString(book.Title) + " >>")
	outlines, err := outlineObjects(book.Outline, plan)
	if err != nil {
		return nil, err
	}
	objects[objectOutlines] = []byte(outlines[0])
	for index, outline := range outlines[1:] {
		objects[plan.outlineFirst+index] = []byte(outline)
	}
	for index, page := range book.Pages {
		content, err := contentStream(page, theme, book)
		if err != nil {
			return nil, err
		}
		objects[plan.pageObject(index)] = []byte(pageObject(plan, index, page))
		objects[plan.pageObject(index)+1] = content
	}
	return documentAssemble(objects), nil
}

func documentAssemble(objects [][]byte) []byte {
	assert.That(len(objects) > objectFirstRow, "a document has its fixed objects")
	var buffer bytes.Buffer
	buffer.WriteString("%PDF-1.7\n%\xe2\xe3\xcf\xd3\n")
	offsets := make([]int, len(objects))
	for number := 1; number < len(objects); number++ {
		assert.That(len(objects[number]) > 0, "every planned object is written")
		offsets[number] = buffer.Len()
		buffer.WriteString(strconv.Itoa(number) + " 0 obj\n")
		buffer.Write(objects[number])
		buffer.WriteString("\nendobj\n")
	}
	start := buffer.Len()
	buffer.WriteString("xref\n0 " + strconv.Itoa(len(objects)) + "\n0000000000 65535 f \n")
	for number := 1; number < len(objects); number++ {
		buffer.WriteString(fmt.Sprintf("%010d 00000 n \n", offsets[number]))
	}
	buffer.WriteString("trailer\n<< /Size " + strconv.Itoa(len(objects)))
	buffer.WriteString(" /Root " + reference(objectCatalog) + " /Info " + reference(objectInfo) + " >>\n")
	buffer.WriteString("startxref\n" + strconv.Itoa(start) + "\n%%EOF\n")
	return buffer.Bytes()
}

func reference(number int) string {
	assert.That(number > 0, "an object number is positive")
	return strconv.Itoa(number) + " 0 R"
}

func number(value float64) string {
	assert.That(!math.IsNaN(value), "a number is not NaN")
	assert.That(!math.IsInf(value, 0), "a number is finite")
	rounded := math.Round(value*100) / 100
	if rounded == 0 {
		return "0"
	}
	return strconv.FormatFloat(rounded, 'f', -1, 64)
}

func textString(text string) string {
	units := utf16.Encode([]rune(text))
	var builder strings.Builder
	builder.WriteString("<FEFF")
	for _, unit := range units {
		builder.WriteString(fmt.Sprintf("%04X", unit))
	}
	builder.WriteString(">")
	assert.That(builder.Len() == 6+4*len(units), "every code unit is four hex digits")
	return builder.String()
}

func catalogObject(outline bool) string {
	catalog := "<< /Type /Catalog /Pages " + reference(objectPages) + " /PageLayout /OneColumn"
	catalog += " /ViewerPreferences << /DisplayDocTitle true >>"
	if outline {
		catalog += " /Outlines " + reference(objectOutlines) + " /PageMode /UseOutlines"
	}
	assert.That(strings.HasPrefix(catalog, "<<"), "a catalog is a dictionary")
	return catalog + " >>"
}

func pagesObject(plan layoutObjects, count int, book draw.Book) string {
	assert.That(count > 0, "a page tree has pages")
	assert.That(book.Width > 0 && book.Height > 0, "pages have a size")
	kids := make([]string, 0, count)
	for page := range count {
		kids = append(kids, reference(plan.pageObject(page)))
	}
	box := "[0 0 " + number(book.Width) + " " + number(book.Height) + "]"
	return "<< /Type /Pages /Kids [" + strings.Join(
		kids,
		" ",
	) + "] /Count " + strconv.Itoa(count) + " /MediaBox " + box + " >>"
}

func fontPart(face fonts.Face, index int) int {
	assert.That(face.Embedded(), "only an embedded face has parts")
	assert.That(index >= 0 && index < fontPartCount, "a font part is one of four")
	return objectFontParts + fontPartCount*int(face) + index
}

func symbolFontObject() string {
	widths := fonts.SymbolWidths()
	values := make([]string, 0, len(widths))
	for _, width := range widths {
		values = append(values, strconv.Itoa(int(width)))
	}
	font := "<< /Type /Font /Subtype /Type1 /BaseFont /" + fonts.FaceName(fonts.FaceSymbol)
	font += " /FirstChar " + strconv.Itoa(fonts.CodeFirst) + " /LastChar " + strconv.Itoa(fonts.CodeLast)
	assert.That(len(values) == fonts.CodeCount, "every code has a width")
	return font + " /Widths [" + strings.Join(values, " ") + "] >>"
}

func glyphsUsed(book draw.Book) [fonts.FaceSymbol][]uint16 {
	used := [fonts.FaceSymbol][]uint16{}
	for _, page := range book.Pages {
		for _, op := range page.Ops {
			text, ok := op.(draw.TextOp)
			if !ok || !text.Face.Embedded() {
				continue
			}
			assert.That(len(text.Codes)%2 == 0, "an embedded face has two bytes per glyph")
			for index := 0; index+1 < len(text.Codes); index += 2 {
				used[text.Face] = append(used[text.Face], uint16(text.Codes[index])<<8|uint16(text.Codes[index+1]))
			}
		}
	}
	return used
}

func embeddedFontObjects(face fonts.Face, codes []uint16) ([][]byte, error) {
	program, err := fonts.ProgramBuild(face, codes)
	if err != nil {
		return nil, err
	}
	file, err := deflatedStream(program.Data, " /Length1 "+strconv.Itoa(len(program.Data)))
	if err != nil {
		return nil, err
	}
	unicode, err := deflatedStream(program.Unicode, "")
	if err != nil {
		return nil, err
	}
	widths := []string{}
	for _, width := range program.Widths {
		widths = append(widths, strconv.Itoa(int(width.Code))+" ["+strconv.Itoa(width.Width)+"]")
	}
	box := []string{}
	for _, value := range program.Box {
		box = append(box, strconv.Itoa(value))
	}
	name := "/" + program.Name
	composite := "<< /Type /Font /Subtype /Type0 /BaseFont " + name + " /Encoding /Identity-H" +
		" /DescendantFonts [" + reference(fontPart(face, 0)) + "] /ToUnicode " + reference(fontPart(face, 3)) + " >>"
	descendant := "<< /Type /Font /Subtype /CIDFontType2 /BaseFont " + name +
		" /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /CIDToGIDMap /Identity" +
		" /FontDescriptor " + reference(fontPart(face, 1)) + " /DW 1000 /W [" + strings.Join(widths, " ") + "] >>"
	descriptor := "<< /Type /FontDescriptor /FontName " + name + " /Flags " + strconv.Itoa(program.Flags) +
		" /FontBBox [" + strings.Join(box, " ") + "] /ItalicAngle " + number(program.ItalicAngle) +
		" /Ascent " + strconv.Itoa(program.Ascent) + " /Descent " + strconv.Itoa(program.Descent) +
		" /CapHeight " + strconv.Itoa(program.CapHeight) + " /StemV " + strconv.Itoa(program.StemV) +
		" /FontFile2 " + reference(fontPart(face, 2)) + " >>"
	parts := [][]byte{[]byte(composite), []byte(descendant), []byte(descriptor), file, unicode}
	assert.That(len(parts) == fontPartCount+1, "an embedded face is a font and its four parts")
	return parts, nil
}

func deflatedStream(data []byte, extra string) ([]byte, error) {
	var compressed bytes.Buffer
	writer, err := zlib.NewWriterLevel(&compressed, zlib.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := writer.Write(data); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	stream := "<< /Length " + strconv.Itoa(compressed.Len()) + " /Filter /FlateDecode" + extra + " >>\nstream\n"
	result := append([]byte(stream), compressed.Bytes()...)
	result = append(result, []byte("\nendstream")...)
	assert.That(len(result) > compressed.Len(), "a stream wraps its data")
	return result, nil
}

func pageObject(plan layoutObjects, index int, page draw.Page) string {
	resources := []string{}
	for face := range fonts.FaceCount {
		resources = append(resources, "/F"+strconv.Itoa(int(face))+" "+reference(objectFontBase+int(face)))
	}
	object := "<< /Type /Page /Parent " + reference(objectPages)
	object += " /Resources << /Font << " + strings.Join(resources, " ") + " >> >>"
	object += " /Contents " + reference(plan.pageObject(index)+1)
	annotations := []string{}
	for _, link := range page.Links {
		corners := []float64{link.X, link.Y, link.X + link.Width, link.Y + link.Height}
		parts := []string{}
		for _, corner := range corners {
			parts = append(parts, number(corner))
		}
		rect := "[" + strings.Join(parts, " ") + "]"
		target := reference(plan.pageObject(link.TargetPage))
		destination := "[" + target + " /XYZ null " + number(link.TargetY) + " null]"
		annotations = append(
			annotations,
			"<< /Type /Annot /Subtype /Link /Rect "+rect+" /Border [0 0 0] /Dest "+destination+" >>",
		)
	}
	if len(annotations) > 0 {
		object += " /Annots [" + strings.Join(annotations, " ") + "]"
	}
	assert.That(len(annotations) == len(page.Links), "every link is an annotation")
	return object + " >>"
}

func contentStream(page draw.Page, theme draw.Theme, book draw.Book) ([]byte, error) {
	var content strings.Builder
	content.WriteString(fillColor(theme.Colors[draw.RolePage]))
	content.WriteString("0 0 " + number(book.Width) + " " + number(book.Height) + " re f\n")
	for _, op := range page.Ops {
		content.WriteString(opContent(op, theme))
	}
	return deflatedStream([]byte(content.String()), "")
}

func fillColor(color draw.Color) string {
	return colorValues(color) + " rg\n"
}

func strokeColor(color draw.Color) string {
	return colorValues(color) + " RG\n"
}

func colorValues(color draw.Color) string {
	parts := []string{
		number(float64(color.Red) / 255),
		number(float64(color.Green) / 255),
		number(float64(color.Blue) / 255),
	}
	assert.That(len(parts) == 3, "a color has three channels")
	return strings.Join(parts, " ")
}

func opContent(op draw.Op, theme draw.Theme) string {
	switch typed := op.(type) {
	case draw.TextOp:
		assert.That(len(typed.Codes) > 0, "a text op has codes")
		hex := fmt.Sprintf("%X", typed.Codes)
		font := "/F" + strconv.Itoa(int(typed.Face)) + " " + number(typed.Size) + " Tf "
		position := number(typed.X) + " " + number(typed.Y) + " Td "
		return fillColor(theme.Colors[typed.Role]) + "BT " + font + position + "<" + hex + "> Tj ET\n"
	case draw.RectOp:
		rect := number(typed.X) + " " + number(typed.Y) + " " + number(typed.Width) + " " + number(typed.Height)
		return fillColor(theme.Colors[typed.Role]) + rect + " re f\n"
	case draw.PathOp:
		return pathContent(typed, theme)
	}
	assert.Fail("unknown op %T", op)
	return ""
}

func pathContent(path draw.PathOp, theme draw.Theme) string {
	assert.That(len(path.Segments) > 0, "a path has segments")
	assert.That(path.Segments[0].Kind == draw.SegmentMove, "a path starts with a move")
	var content strings.Builder
	color := theme.Colors[path.Role]
	content.WriteString(strokeColor(color) + fillColor(color) + number(path.Width) + " w 1 J 1 j\n")
	for _, segment := range path.Segments {
		points := segment.Points
		switch segment.Kind {
		case draw.SegmentMove:
			content.WriteString(number(points[0].X) + " " + number(points[0].Y) + " m\n")
		case draw.SegmentLine:
			content.WriteString(number(points[0].X) + " " + number(points[0].Y) + " l\n")
		case draw.SegmentCurve:
			for _, point := range points {
				content.WriteString(number(point.X) + " " + number(point.Y) + " ")
			}
			content.WriteString("c\n")
		}
	}
	if path.Closed {
		content.WriteString("h ")
	}
	if path.Fill {
		content.WriteString("B\n")
	} else {
		content.WriteString("S\n")
	}
	return content.String()
}

func outlineObjects(entries []draw.OutlineEntry, plan layoutObjects) ([]string, error) {
	links, err := outlineTree(entries)
	if err != nil {
		return nil, err
	}
	topLevel := 0
	for _, entry := range entries {
		if entry.Level == 0 {
			topLevel++
		}
	}
	root := "<< /Type /Outlines /Count " + strconv.Itoa(topLevel)
	if len(entries) > 0 {
		root += " /First " + reference(plan.outlineFirst+links.first)
		root += " /Last " + reference(plan.outlineFirst+links.last)
	}
	objects := []string{root + " >>"}
	for index, entry := range entries {
		objects = append(objects, outlineItem(entry, links.items[index], plan))
	}
	assert.That(len(objects) == len(entries)+1, "every entry is an object")
	return objects, nil
}

func outlineItem(entry draw.OutlineEntry, links outlineLinks, plan layoutObjects) string {
	assert.That(entry.Page >= 0, "an outline entry points at a page")
	parent := objectOutlines
	if links.parent >= 0 {
		parent = plan.outlineFirst + links.parent
	}
	item := "<< /Title " + textString(entry.Title) + " /Parent " + reference(parent)
	optional := []struct {
		key   string
		index int
	}{{"/Prev", links.previous}, {"/Next", links.next}, {"/First", links.first}, {"/Last", links.last}}
	for _, field := range optional {
		if field.index >= 0 {
			item += " " + field.key + " " + reference(plan.outlineFirst+field.index)
		}
	}
	if links.children > 0 {
		item += " /Count -" + strconv.Itoa(links.children)
	}
	destination := "[" + reference(plan.pageObject(entry.Page)) + " /XYZ null " + number(entry.Y) + " null]"
	return item + " /Dest " + destination + " >>"
}

type outlineLinks struct {
	parent   int
	previous int
	next     int
	first    int
	last     int
	children int
}

type outlineForest struct {
	items []outlineLinks
	first int
	last  int
}

func outlineTree(entries []draw.OutlineEntry) (outlineForest, error) {
	forest := outlineForest{items: make([]outlineLinks, len(entries)), first: -1, last: -1}
	lastAtLevel := [outlineLevelMax]int{}
	for level := range lastAtLevel {
		lastAtLevel[level] = -1
	}
	for index, entry := range entries {
		if entry.Level < 0 || entry.Level >= outlineLevelMax {
			return outlineForest{}, fmt.Errorf("zły poziom zakładki %d", entry.Level)
		}
		if entry.Level > 0 && lastAtLevel[entry.Level-1] < 0 {
			return outlineForest{}, fmt.Errorf("zakładka %q nie ma rodzica", entry.Title)
		}
		links := outlineLinks{parent: -1, previous: -1, next: -1, first: -1, last: -1}
		if entry.Level > 0 {
			links.parent = lastAtLevel[entry.Level-1]
		}
		sibling := lastAtLevel[entry.Level]
		if sibling >= 0 && forest.items[sibling].parent == links.parent {
			links.previous = sibling
			forest.items[sibling].next = index
		}
		if links.parent >= 0 {
			parent := &forest.items[links.parent]
			if parent.first < 0 {
				parent.first = index
			}
			parent.last = index
			parent.children++
		}
		if entry.Level == 0 && forest.first < 0 {
			forest.first = index
		}
		if entry.Level == 0 {
			forest.last = index
		}
		forest.items[index] = links
		lastAtLevel[entry.Level] = index
		for deeper := entry.Level + 1; deeper < outlineLevelMax; deeper++ {
			lastAtLevel[deeper] = -1
		}
	}
	return forest, nil
}
