package restyle_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/Piechutowski/discreat-math/solutions/internal/content"
	"github.com/Piechutowski/discreat-math/solutions/internal/fonts"
	"github.com/Piechutowski/discreat-math/solutions/internal/pdffile"
	"github.com/Piechutowski/discreat-math/solutions/internal/pdfobject"
	"github.com/Piechutowski/discreat-math/solutions/internal/restyle"
	"github.com/Piechutowski/discreat-math/solutions/internal/truetype"
)

const sampleContent = "BT /F1 10 Tf 1 0 0 1 20 50 Tm [(Ala) -500 (ma kota)] TJ ET\n0 0 1 rg 10 10 50 20 re f\n"

func sampleWidths() string {
	widths := []string{}
	for code := 32; code <= 122; code++ {
		if code == ' ' {
			widths = append(widths, "250")
			continue
		}
		widths = append(widths, "500")
	}
	return strings.Join(widths, " ")
}

func sampleDocument() []byte {
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 100] /Resources << /Font << /F1 4 0 R >> >> " +
			"/Contents 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Times-Roman /Encoding /WinAnsiEncoding " +
			"/FirstChar 32 /LastChar 122 /Widths [" + sampleWidths() + "] >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(sampleContent), sampleContent),
	}
	buffer := []byte("%PDF-1.7\n")
	offsets := []int{}
	for index, body := range objects {
		offsets = append(offsets, len(buffer))
		buffer = fmt.Appendf(buffer, "%d 0 obj\n%s\nendobj\n", index+1, body)
	}
	xref := len(buffer)
	buffer = fmt.Appendf(buffer, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, offset := range offsets {
		buffer = fmt.Appendf(buffer, "%010d 00000 n \n", offset)
	}
	return fmt.Appendf(buffer, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
}

func restyledOperations(t *testing.T) ([]content.Operation, pdffile.Page, restyle.Summary) {
	t.Helper()
	document, err := pdffile.Read(sampleDocument())
	if err != nil {
		t.Fatalf("the sample does not read: %v", err)
	}
	restyled, summary, err := restyle.DocumentRestyle(document)
	if err != nil {
		t.Fatalf("the sample does not restyle: %v", err)
	}
	reread, err := pdffile.Read(pdffile.Write(restyled))
	if err != nil {
		t.Fatalf("the written sample does not read back: %v", err)
	}
	pages, err := reread.Pages()
	if err != nil || len(pages) != 1 {
		t.Fatalf("the written sample has %d pages, error %v", len(pages), err)
	}
	contents, _ := pages[0].Dictionary.Get("Contents")
	stream, ok := reread.Resolve(contents).(pdfobject.Stream)
	if !ok {
		t.Fatalf("the written page has no content stream")
	}
	data, err := pdffile.StreamDecode(stream)
	if err != nil {
		t.Fatalf("the written content does not decode: %v", err)
	}
	operations, err := content.Parse(data)
	if err != nil {
		t.Fatalf("the written content does not parse: %v", err)
	}
	return operations, pages[0], summary
}

func numbers(t *testing.T, operation content.Operation) []float64 {
	t.Helper()
	values := []float64{}
	for _, operand := range operation.Operands {
		value, ok := pdfobject.NumberOf(operand)
		if !ok {
			t.Fatalf("%s has an operand that is not a number", operation.Operator)
		}
		values = append(values, value)
	}
	return values
}

func naturalWidth(word string, size float64) float64 {
	width := 0.0
	for _, character := range strings.TrimSpace(word) {
		glyph, _ := fonts.GlyphFind(fonts.FaceRegular, character)
		width += glyph.Width * size
	}
	return width
}

func TestRestyleSetsPoppinsAtNaturalWidthOnTheOriginalLine(t *testing.T) {
	operations, page, summary := restyledOperations(t)
	if summary.Report.GlyphsReplaced != 10 || summary.Report.GlyphsKept != 0 {
		t.Fatalf("replaced %d and kept %d glyphs, want 10 and 0",
			summary.Report.GlyphsReplaced, summary.Report.GlyphsKept)
	}
	starts, sizes := []float64{}, []float64{}
	shown := []string{}
	for _, operation := range operations {
		switch operation.Operator {
		case "Tm":
			values := numbers(t, operation)
			starts = append(starts, values[4])
			if values[5] != 50 {
				t.Fatalf("a word moved to the baseline %v, want 50", values[5])
			}
		case "Tf":
			sizes = append(sizes, numbers(t, content.Operation{Operands: operation.Operands[1:]})[0])
		case "Tz":
			if scale := numbers(t, operation)[0]; scale != 100 {
				t.Fatalf("a word is scaled horizontally to %v percent, want 100", scale)
			}
		case "TJ":
			for _, item := range operation.Operands[0].(pdfobject.Array) {
				if text, ok := item.(pdfobject.String); ok {
					shown = append(shown, string(text.Bytes))
				}
			}
		}
	}
	plain := []string{"Ala", "ma ", "kota"}
	if len(starts) != 3 || len(sizes) != 3 || starts[0] != 20 {
		t.Fatalf("the words start at %v with sizes %v, want three words from 20", starts, sizes)
	}
	gaps := []float64{}
	for index := range 2 {
		gaps = append(gaps, starts[index+1]-starts[index]-naturalWidth(plain[index], sizes[index]))
	}
	end := starts[2] + naturalWidth(plain[2], sizes[2])
	if math.Abs(gaps[0]-gaps[1]) > 1e-3 || math.Abs(end-72.5) > 1e-3 {
		t.Fatalf("the gaps are %v and the line ends at %v, want equal gaps and the end 72.5", gaps, end)
	}
	words := []string{}
	for _, word := range plain {
		encoded := []byte{}
		for _, character := range word {
			glyph, _ := fonts.GlyphFind(fonts.FaceRegular, character)
			encoded = append(encoded, glyph.Bytes()...)
		}
		words = append(words, string(encoded))
	}
	if strings.Join(shown, "|") != strings.Join(words, "|") {
		t.Fatalf("the shown text is %q, want %q", strings.Join(shown, "|"), strings.Join(words, "|"))
	}
	resources, _ := page.Resources.Get("Font")
	if dictionary, ok := resources.(pdfobject.Dictionary); !ok || slices.Index(dictionary.Keys(), "SansRegular") < 0 {
		t.Fatalf("the page resources lack the sans font: %v", resources)
	}
}

func TestRestyleEmbedsASubsetOfPoppins(t *testing.T) {
	document, err := pdffile.Read(sampleDocument())
	if err != nil {
		t.Fatalf("the sample does not read: %v", err)
	}
	restyled, _, err := restyle.DocumentRestyle(document)
	if err != nil {
		t.Fatalf("the sample does not restyle: %v", err)
	}
	programs := 0
	for _, object := range restyled.Objects {
		stream, ok := object.(pdfobject.Stream)
		if _, embedded := stream.Dictionary.Get("Length1"); !ok || !embedded {
			continue
		}
		data, err := pdffile.StreamDecode(stream)
		if err != nil {
			t.Fatalf("the font program does not decode: %v", err)
		}
		font, err := truetype.Parse(data)
		if err != nil {
			t.Fatalf("the font program does not parse: %v", err)
		}
		for _, character := range "Alamkot" {
			if _, ok := font.GlyphOf(character); !ok {
				t.Fatalf("the font program lacks %q", character)
			}
		}
		programs++
	}
	if programs != 1 {
		t.Fatalf("the document embeds %d font programs, want one", programs)
	}
}

func FuzzRestyle(f *testing.F) {
	f.Add(sampleDocument())
	f.Fuzz(func(t *testing.T, data []byte) {
		document, err := pdffile.Read(data)
		if err != nil {
			return
		}
		restyled, _, err := restyle.DocumentRestyle(document)
		if err != nil {
			return
		}
		if _, err := pdffile.Read(pdffile.Write(restyled)); err != nil {
			t.Fatalf("a restyled document does not read back: %v", err)
		}
	})
}

func TestRestylePaintsTheBackgroundFirstAndRecoloursFills(t *testing.T) {
	operations, _, _ := restyledOperations(t)
	operators := []string{}
	for _, operation := range operations[:min(len(operations), 5)] {
		operators = append(operators, operation.Operator)
	}
	if !slices.Equal(operators, []string{"q", "rg", "re", "f", "Q"}) {
		t.Fatalf("the stream starts with %v, want the background rectangle", operators)
	}
	background := numbers(t, operations[1])
	page := []float64{restyle.PageColor.Red, restyle.PageColor.Green, restyle.PageColor.Blue}
	for index := range page {
		if math.Abs(background[index]-page[index]) > 1e-3 {
			t.Fatalf("the background is %v, want %v", background, page)
		}
	}
	fills := 0
	for _, operation := range operations[5:] {
		if operation.Operator != "rg" {
			continue
		}
		fills++
		if slices.Equal(numbers(t, operation), []float64{0, 0, 1}) {
			t.Fatalf("a fill kept its light theme colour")
		}
	}
	if fills == 0 {
		t.Fatalf("the restyled stream sets no fill colour")
	}
}
