package main

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/Piechutowski/volt/checked"
)

type pdfObjectDecoded struct {
	dictionary string
	stream     []byte
}

func documentInputsLoad(t *testing.T, source []byte) documentInputs {
	t.Helper()
	regular, err := fileRead(fontRegularDefault, fontBytesMax)
	if err != nil {
		t.Fatalf("reading the regular font: %v", err)
	}
	bold, err := fileRead(fontBoldDefault, fontBytesMax)
	if err != nil {
		t.Fatalf("reading the bold font: %v", err)
	}
	return documentInputs{source: source, fontRegular: regular, fontBold: bold}
}

func pdfXrefDecode(t *testing.T, document []byte) []int {
	t.Helper()
	marker := []byte("startxref\n")
	at := bytes.LastIndex(document, marker)
	if at < 0 || !bytes.HasSuffix(document, []byte("\n%%EOF\n")) {
		t.Fatalf("the document does not end with startxref and %%%%EOF")
	}
	start, err := strconv.Atoi(strings.TrimSuffix(string(document[at+len(marker):]), "\n%%EOF\n"))
	if err != nil || start < 0 || start >= at {
		t.Fatalf("startxref is not an offset before it: %v", err)
	}
	lines := strings.Split(string(document[start:at]), "\n")
	if len(lines) < 3 || lines[0] != "xref" || lines[2] != "0000000000 65535 f " {
		t.Fatalf("startxref does not point at a cross-reference table")
	}
	count, err := strconv.Atoi(strings.TrimPrefix(lines[1], "0 "))
	if err != nil || len(lines) < 4+count || lines[2+count] != "trailer" {
		t.Fatalf("the cross-reference table does not hold its %d entries: %v", count, err)
	}
	offsets := make([]int, count)
	for number := 1; number < count; number++ {
		line := lines[2+number]
		if len(line) != len("0000000000 00000 n ") {
			t.Fatalf("cross-reference entry %d has the wrong length: %q", number, line)
		}
		offset, err := strconv.Atoi(line[:10])
		if err != nil || line[10:] != " 00000 n " {
			t.Fatalf("cross-reference entry %d is malformed: %q", number, line)
		}
		offsets[number] = offset
	}
	return offsets
}

func pdfObjectDecode(t *testing.T, document []byte, number int, offset int) pdfObjectDecoded {
	t.Helper()
	header := fmt.Sprintf("%d 0 obj\n", number)
	if offset >= len(document) || !bytes.HasPrefix(document[offset:], []byte(header)) {
		t.Fatalf("object %d: its offset %d does not point at its header", number, offset)
	}
	rest := document[offset+len(header):]
	if !bytes.HasPrefix(rest, []byte("<< /Length ")) {
		end := bytes.Index(rest, []byte("\nendobj\n"))
		if end < 0 {
			t.Fatalf("object %d has no endobj", number)
		}
		return pdfObjectDecoded{dictionary: string(rest[:end])}
	}
	opening := []byte(">>\nstream\n")
	at := bytes.Index(rest, opening)
	length := 0
	_, err := fmt.Sscanf(string(rest), "<< /Length %d", &length)
	if at < 0 || err != nil {
		t.Fatalf("object %d is a stream without a length: %v", number, err)
	}
	data := rest[at+len(opening):]
	if length > len(data) || !bytes.HasPrefix(data[length:], []byte("\nendstream\nendobj\n")) {
		t.Fatalf("object %d: its stream does not end after /Length %d bytes", number, length)
	}
	reader, err := zlib.NewReader(bytes.NewReader(data[:length]))
	if err != nil {
		t.Fatalf("object %d: %v", number, err)
	}
	stream, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("object %d: %v", number, err)
	}
	return pdfObjectDecoded{dictionary: string(rest[:at+2]), stream: stream}
}

func pdfObjectsDecode(t *testing.T, document []byte) []pdfObjectDecoded {
	t.Helper()
	if !bytes.HasPrefix(document, []byte(pdfHeader)) {
		t.Fatalf("the document does not start with the PDF header")
	}
	offsets := pdfXrefDecode(t, document)
	objects := make([]pdfObjectDecoded, len(offsets))
	for number := 1; number < len(offsets); number++ {
		objects[number] = pdfObjectDecode(t, document, number, offsets[number])
	}
	return objects
}

func pdfHexGlyphs(t *testing.T, hex string) []uint16 {
	t.Helper()
	if len(hex)%4 != 0 {
		t.Fatalf("hex string %q is not made of four-digit glyphs", hex)
	}
	glyphs := []uint16{}
	for at := 0; at < len(hex); at += 4 {
		value, err := strconv.ParseUint(hex[at:at+4], 16, 16)
		glyph, ok := checked.Convert[uint16](value)
		if err != nil || !ok {
			t.Fatalf("hex digits %q are not a glyph: %v", hex[at:at+4], err)
		}
		glyphs = append(glyphs, glyph)
	}
	return glyphs
}

func pdfUnicodeMapDecode(t *testing.T, unicodeMap []byte) map[uint16]rune {
	t.Helper()
	glyphs := map[uint16]rune{}
	inside := false
	for _, line := range strings.Split(string(unicodeMap), "\n") {
		switch {
		case strings.HasSuffix(line, " beginbfchar"):
			inside = true
		case line == "endbfchar":
			inside = false
		case inside:
			parts := strings.Split(strings.Trim(line, "<>"), "> <")
			if len(parts) != 2 {
				t.Fatalf("ToUnicode line %q is not a glyph and its text", line)
			}
			glyph := pdfHexGlyphs(t, parts[0])
			text := []rune(string(utf16.Decode(pdfHexGlyphs(t, parts[1]))))
			if len(glyph) != 1 || len(text) != 1 {
				t.Fatalf("ToUnicode line %q does not map one glyph to one character", line)
			}
			glyphs[glyph[0]] = text[0]
		}
	}
	return glyphs
}

func pdfContentTexts(t *testing.T, content []byte, unicodeMaps [faceCount]map[uint16]rune) []string {
	t.Helper()
	texts := []string{}
	for _, line := range strings.Split(string(content), "\n") {
		if !strings.HasSuffix(line, "> Tj") {
			continue
		}
		face := slices.Index([]string{"/F0 ", "/F1 "}, line[:min(len(line), 4)])
		start := strings.LastIndex(line, "<")
		if face < 0 || start < 0 {
			t.Fatalf("text line %q names no known font or glyphs", line)
		}
		runes := []rune{}
		for _, glyph := range pdfHexGlyphs(t, line[start+1:len(line)-len("> Tj")]) {
			character, ok := unicodeMaps[face][glyph]
			if !ok {
				t.Fatalf("glyph %d of font %d is not in its ToUnicode map", glyph, face)
			}
			runes = append(runes, character)
		}
		texts = append(texts, string(runes))
	}
	return texts
}

func TestDocumentBuildDecodesBackToItsTextAndFonts(t *testing.T) {
	source, err := fileRead("wzory.txt", sourceBytesMax)
	if err != nil {
		t.Fatalf("reading the source: %v", err)
	}
	inputs := documentInputsLoad(t, source)
	document, err := documentBuild(inputs)
	if err != nil {
		t.Fatalf("documentBuild: %v", err)
	}
	blocks, err := markupParse(source)
	if err != nil {
		t.Fatalf("markupParse: %v", err)
	}
	pages, err := layoutBuild(blocks, facesLoad(t))
	if err != nil {
		t.Fatalf("layoutBuild: %v", err)
	}
	objects := pdfObjectsDecode(t, document)
	if len(objects) != pdfObjectPageFirst+2*len(pages) {
		t.Fatalf("the document holds %d objects for %d pages", len(objects), len(pages))
	}
	if !strings.HasSuffix(objects[pdfObjectPages].dictionary, fmt.Sprintf("/Count %d >>", len(pages))) {
		t.Fatalf("the page tree does not count %d pages: %s", len(pages), objects[pdfObjectPages].dictionary)
	}
	title, _ := documentTitle(blocks)
	if !strings.Contains(objects[pdfObjectInfo].dictionary, pdfTextString(title)) {
		t.Fatalf("the document information does not hold the title %q", title)
	}
	unicodeMaps := [faceCount]map[uint16]rune{}
	for face, data := range [][]byte{inputs.fontRegular, inputs.fontBold} {
		first := pdfObjectFontFirst + face*pdfObjectsPerFont
		if !bytes.Equal(objects[first+3].stream, data) {
			t.Fatalf("font %d does not decompress to the font file it embeds", face)
		}
		unicodeMaps[face] = pdfUnicodeMapDecode(t, objects[first+4].stream)
	}
	for index, item := range pages {
		want := []string{}
		for _, run := range item.runs {
			want = append(want, run.text)
		}
		got := pdfContentTexts(t, objects[pdfObjectPageFirst+2*index+1].stream, unicodeMaps)
		if !slices.Equal(got, want) {
			t.Fatalf("page %d decodes to %q, want %q", index+1, got, want)
		}
	}
}

func TestDocumentBuildRequiresATitleWithText(t *testing.T) {
	inputs := documentInputsLoad(t, nil)
	for _, source := range []string{"", "## Section\n", "# ****\nText\n"} {
		inputs.source = []byte(source)
		_, err := documentBuild(inputs)
		if !errors.Is(err, errTitleMissing) {
			t.Fatalf("documentBuild(%q) error = %v, want %v", source, err, errTitleMissing)
		}
	}
}

func TestRunWritesADocumentAndRejectsArguments(t *testing.T) {
	directory := t.TempDir()
	options := paths{
		source:      filepath.Join(directory, "source.txt"),
		target:      filepath.Join(directory, "target.pdf"),
		fontRegular: fontRegularDefault,
		fontBold:    fontBoldDefault,
	}
	err := os.WriteFile(options.source, []byte("# Tytuł\nTekst x^2 i **pogrubienie**.\n"), 0o600)
	if err != nil {
		t.Fatalf("writing the source: %v", err)
	}
	err = run(options, 1)
	if !errors.Is(err, errArgumentsUnexpected) {
		t.Fatalf("run with an argument: error = %v, want %v", err, errArgumentsUnexpected)
	}
	_, err = os.Stat(options.target)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("run wrote a target although it rejected its arguments: %v", err)
	}
	err = run(options, 0)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	document, err := os.ReadFile(options.target)
	if err != nil {
		t.Fatalf("reading the target: %v", err)
	}
	pdfObjectsDecode(t, document)
}

func TestFileReadHoldsItsLimit(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "eleven.txt")
	err := os.WriteFile(path, []byte("01234567890"), 0o600)
	if err != nil {
		t.Fatalf("writing the file: %v", err)
	}
	data, err := fileRead(path, 11)
	if err != nil || len(data) != 11 {
		t.Fatalf("fileRead at its limit = %d bytes, %v", len(data), err)
	}
	_, err = fileRead(path, 10)
	if !errors.Is(err, errFileTooLarge) {
		t.Fatalf("fileRead past its limit: error = %v, want %v", err, errFileTooLarge)
	}
	_, err = fileRead(filepath.Join(directory, "missing.txt"), 10)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("fileRead of a missing file: error = %v, want %v", err, os.ErrNotExist)
	}
}
