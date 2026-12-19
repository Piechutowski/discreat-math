package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	functionLinesMax = 70
	lineColumnsMax   = 120
	tabColumns       = 4
	goFilesMax       = 256
)

func goFilesList(t *testing.T) []string {
	t.Helper()
	paths := []string{}
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && (entry.Name() == "testdata" || entry.Name() == "content") {
			return filepath.SkipDir
		}
		if !entry.IsDir() && strings.HasSuffix(path, ".go") {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking the module fails: %v", err)
	}
	if len(paths) == 0 || len(paths) > goFilesMax {
		t.Fatalf("the module has %d Go files", len(paths))
	}
	return paths
}

func TestEveryFunctionFitsInSeventyLinesAndCarriesNoComment(t *testing.T) {
	files := token.NewFileSet()
	for _, path := range goFilesList(t) {
		file, err := parser.ParseFile(files, path, nil, parser.ParseComments)
		if err != nil {
			t.Fatalf("%s does not parse: %v", path, err)
		}
		for _, group := range file.Comments {
			for _, comment := range group.List {
				if !strings.HasPrefix(comment.Text, "//go:embed ") {
					t.Errorf("%s: carries a comment at line %d", path, files.Position(comment.Pos()).Line)
				}
			}
		}
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Body == nil {
				continue
			}
			first := files.Position(function.Pos()).Line
			last := files.Position(function.End()).Line
			if last-first+1 > functionLinesMax {
				t.Errorf("%s: %s has %d lines", path, function.Name.Name, last-first+1)
			}
		}
	}
}

func TestEveryLineFitsInOneHundredTwentyColumns(t *testing.T) {
	for _, path := range goFilesList(t) {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s cannot be read: %v", path, err)
		}
		for index, line := range strings.Split(string(content), "\n") {
			width := len([]rune(line)) + strings.Count(line, "\t")*(tabColumns-1)
			if width > lineColumnsMax {
				t.Errorf("%s:%d is %d columns wide", path, index+1, width)
			}
		}
	}
}
