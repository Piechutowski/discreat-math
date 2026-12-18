package main

import (
	"errors"
	"go/ast"
	"go/parser"
	goToken "go/token"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func facesLoad(t testing.TB) [faceCount]fontFace {
	t.Helper()
	faces := [faceCount]fontFace{}
	for index, path := range []string{fontRegularDefault, fontBoldDefault} {
		data, err := fileRead(path, fontBytesMax)
		if err != nil {
			t.Fatalf("reading %s: %v", path, err)
		}
		face, err := fontParse(data)
		if err != nil {
			t.Fatalf("parsing %s: %v", path, err)
		}
		faces[index] = face
	}
	return faces
}

func blockKindsAll() []block {
	return []block{
		blockHeading{level: 1, spans: spansPlain("x")},
		blockParagraph{spans: spansPlain("x")},
		blockBullet{level: 1, spans: spansPlain("x")},
		blockDisplay{spans: spansPlain("x")},
		blockTable{rows: [][][]span{{spansPlain("x")}}},
	}
}

func blockSealedTypes(t *testing.T) []string {
	t.Helper()
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("listing sources: %v", err)
	}
	files := goToken.NewFileSet()
	names := []string{}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(files, path, nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", path, err)
		}
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Recv == nil || function.Name.Name != "blockSealed" {
				continue
			}
			receiver, ok := function.Recv.List[0].Type.(*ast.Ident)
			if !ok {
				t.Fatalf("%s: blockSealed has a receiver that is not a plain type", path)
			}
			names = append(names, receiver.Name)
		}
	}
	slices.Sort(names)
	return names
}

func wordsSplitByUnits(t *testing.T, text string, faces [faceCount]fontFace) []string {
	t.Helper()
	style := blockStyle{size: bodySize}
	words, err := wordsBuild(spansPlain(text), style, faces)
	if err != nil {
		t.Fatalf("wordsBuild(%q): %v", text, err)
	}
	space, err := pieceMake(" ", spanStyle{}, style, faces)
	if err != nil {
		t.Fatalf("pieceMake: %v", err)
	}
	texts := []string{}
	for _, unit := range unitsBuild(words, textWidth, space.width) {
		texts = append(texts, unitText(words, unit))
	}
	return texts
}

func TestBlockSetCoversEverySealedKind(t *testing.T) {
	listed := []string{}
	for _, item := range blockKindsAll() {
		listed = append(listed, reflect.TypeOf(item).Name())
	}
	slices.Sort(listed)
	declared := blockSealedTypes(t)
	if !slices.Equal(listed, declared) {
		t.Fatalf("blockKindsAll lists %v, but the sources seal %v", listed, declared)
	}
	faces := facesLoad(t)
	for _, item := range blockKindsAll() {
		t.Run(reflect.TypeOf(item).Name(), func(t *testing.T) {
			box, err := blockSet(item, faces)
			if err != nil {
				t.Fatalf("blockSet: %v", err)
			}
			if len(box.lines) != 1 {
				t.Fatalf("blockSet made %d lines, want 1", len(box.lines))
			}
			if blockLabel(item) != "x" {
				t.Fatalf("blockLabel = %q, want %q", blockLabel(item), "x")
			}
		})
	}
}

func TestUnitsBuildKeepsFormulasWhole(t *testing.T) {
	faces := facesLoad(t)
	long := "(" + strings.TrimSpace(strings.Repeat("abcdefgh, ", 20)) + ")"
	cases := []struct {
		name  string
		text  string
		units []string
	}{
		{"words joined by operators", "p ∧ q ∨ r jest tautologią", []string{"p ∧ q ∨ r", "jest", "tautologią"}},
		{"words inside brackets", "C(k − 1, n − 1) oraz", []string{"C(k − 1, n − 1)", "oraz"}},
		{"plain words", "ala ma kota", []string{"ala", "ma", "kota"}},
		{"a bracket wider than half the line", long, strings.Fields(long)},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			units := wordsSplitByUnits(t, item.text, faces)
			if !slices.Equal(units, item.units) {
				t.Fatalf("units of %q = %q, want %q", item.text, units, item.units)
			}
		})
	}
}

func TestLayoutBuildRejectsWhatItCannotSet(t *testing.T) {
	faces := facesLoad(t)
	wide := strings.Repeat("x", 30) + "|"
	cases := []struct {
		name   string
		source string
		err    error
	}{
		{"a word wider than the line", "a " + strings.Repeat("W", 200), errWordTooWide},
		{"a character the font lacks", "中", errGlyphMissing},
		{"markers that hold no text", "****", errBlockEmpty},
		{"a table wider than the text", "|" + strings.Repeat(wide, tableColumnCountMax), errTableTooWide},
		{"a table cell that would wrap", "|" + strings.Repeat("word ", 120) + "|", errTableTooWide},
		{"more pages than pageCountMax", strings.Repeat("* line\n", 6000), errPagesTooMany},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			blocks, err := markupParse([]byte(item.source))
			if err != nil {
				t.Fatalf("markupParse: %v", err)
			}
			_, err = layoutBuild(blocks, faces)
			if !errors.Is(err, item.err) {
				t.Fatalf("layoutBuild error = %v, want %v", err, item.err)
			}
		})
	}
}

func TestPagesBuildBreaksAPageHoldingOnlyRules(t *testing.T) {
	faces := facesLoad(t)
	blocks, err := markupParse([]byte(strings.Repeat("||\n", tableRowCountMax)))
	if err != nil {
		t.Fatalf("markupParse: %v", err)
	}
	pages, err := layoutBuild(blocks, faces)
	if err != nil {
		t.Fatalf("layoutBuild: %v", err)
	}
	if len(pages) != 2 {
		t.Fatalf("a table of %d empty rows fills %d pages, want 2", tableRowCountMax, len(pages))
	}
	for index, item := range pages {
		for _, line := range item.rules {
			if min(line.yStart, line.yEnd) < contentBottom || max(line.yStart, line.yEnd) > contentTop {
				t.Fatalf("page %d has a rule at %v outside the text area", index+1, line)
			}
		}
	}
}

func TestPagesBuildKeepsHeadingsAndTablesWhole(t *testing.T) {
	faces := facesLoad(t)
	filler := strings.Repeat("* line\n", 50)
	table := "|a|b|\n" + strings.Repeat("|1|2|\n", 10)
	blocks, err := markupParse([]byte("# Title\n" + filler + "## Heading\n" + table))
	if err != nil {
		t.Fatalf("markupParse: %v", err)
	}
	pages, err := layoutBuild(blocks, faces)
	if err != nil {
		t.Fatalf("layoutBuild: %v", err)
	}
	if len(pages) != 2 {
		t.Fatalf("layout fills %d pages, want 2", len(pages))
	}
	texts := []string{}
	for _, run := range pages[1].runs {
		texts = append(texts, run.text)
	}
	if texts[0] != "Heading" {
		t.Fatalf("the second page starts with %q, want the heading that leads into the table", texts[0])
	}
	if strings.Count(strings.Join(texts, " "), "1 2") != 10 {
		t.Fatalf("the second page does not hold the whole table: %q", texts)
	}
}

func FuzzMarkupLayout(f *testing.F) {
	faces := facesLoad(f)
	for _, seed := range []string{"# T\n* a: \n  * b\n|h|k|\n|1|2|\n", "||\n||\n", "# ****\n", "> x_{n}^{2}\n"} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, source []byte) {
		blocks, err := markupParse(source)
		if err != nil {
			return
		}
		_, _ = documentTitle(blocks)
		if len(blocks) == 0 {
			return
		}
		pages, err := layoutBuild(blocks, faces)
		if err != nil {
			return
		}
		for _, item := range pages {
			_ = pdfContent(item)
		}
		for face := range uint8(faceCount) {
			_ = glyphsUsed(pages, face)
		}
	})
}
