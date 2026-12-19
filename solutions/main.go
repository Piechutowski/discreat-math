package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Piechutowski/discreat-math/solutions/internal/draw"
	"github.com/Piechutowski/discreat-math/solutions/internal/layout"
	"github.com/Piechutowski/discreat-math/solutions/internal/markup"
	"github.com/Piechutowski/discreat-math/solutions/internal/pdf"
	"github.com/Piechutowski/volt/assert"
)

const (
	sourceFilesMax = 64
	usage          = "użycie: solutions --kind solutions|theory --source katalog --lang pl|en --output plik.pdf"
)

type kind uint8

const (
	kindSolutions kind = iota
	kindTheory
)

func main() {
	kindName := flag.String("kind", "", "rodzaj dokumentu: solutions albo theory")
	source := flag.String("source", "", "katalog z plikami .txt w znacznikach")
	code := flag.String("lang", "", "język napisów w PDF: pl albo en")
	output := flag.String("output", "", "ścieżka wynikowego PDF")
	flag.Parse()
	if *kindName == "" || *source == "" || *code == "" || *output == "" {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err := run(*kindName, *source, *code, *output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func kindFind(name string) (kind, error) {
	switch name {
	case "solutions":
		return kindSolutions, nil
	case "theory":
		return kindTheory, nil
	}
	return kindSolutions, errors.New("nieznany rodzaj dokumentu " + name + ", dostępne: solutions, theory")
}

func run(kindName string, source string, code string, output string) error {
	documentKind, err := kindFind(kindName)
	if err != nil {
		return err
	}
	language, err := layout.LanguageFind(code)
	if err != nil {
		return err
	}
	texts, err := sourcesRead(source)
	if err != nil {
		return err
	}
	document, err := documentParse(texts, documentKind)
	if err != nil {
		return err
	}
	book, err := documentBuild(document, documentKind, language)
	if err != nil {
		return err
	}
	content, err := pdf.Render(book, draw.ThemeDark())
	if err != nil {
		return err
	}
	if err := os.WriteFile(output, content, 0o644); err != nil {
		return err
	}
	fmt.Printf("%s: %d stron, %d bajtów\n", output, len(book.Pages), len(content))
	return nil
}

func documentBuild(document markup.Document, documentKind kind, language layout.Language) (draw.Book, error) {
	assert.That(len(document.Chapters) > 0, "a document to build has chapters")
	if documentKind == kindTheory {
		fmt.Printf("rozdziałów: %d\n", len(document.Chapters))
		return layout.BuildTheory(document, language)
	}
	exercises := 0
	for _, chapter := range document.Chapters {
		exercises += len(chapter.Exercises)
	}
	fmt.Printf("rozdziałów: %d, zadań: %d\n", len(document.Chapters), exercises)
	return layout.Build(document, language)
}

type sourceText struct {
	name string
	text string
}

func sourcesRead(directory string) ([]sourceText, error) {
	paths, err := filepath.Glob(filepath.Join(directory, "*.txt"))
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, errors.New("brak plików .txt w katalogu " + directory)
	}
	if len(paths) > sourceFilesMax {
		return nil, errors.New("za dużo plików źródłowych")
	}
	sort.Strings(paths)
	texts := make([]sourceText, 0, len(paths))
	for _, path := range paths {
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		texts = append(texts, sourceText{name: filepath.Base(path), text: string(content)})
	}
	assert.That(len(texts) == len(paths), "every source file is read")
	return texts, nil
}

func documentParse(texts []sourceText, documentKind kind) (markup.Document, error) {
	assert.That(len(texts) > 0, "there is a source to parse")
	assert.That(documentKind == kindSolutions || documentKind == kindTheory, "the document kind is known")
	document := markup.Document{}
	for _, source := range texts {
		normalized := strings.ReplaceAll(source.text, "\r\n", "\n")
		parse := markup.Parse
		if documentKind == kindTheory {
			parse = markup.ParseTheory
		}
		part, err := parse(normalized)
		if err != nil {
			return markup.Document{}, fmt.Errorf("%s: %w", source.name, err)
		}
		for _, chapter := range part.Chapters {
			if err := chapterAppend(&document, chapter, documentKind); err != nil {
				return markup.Document{}, fmt.Errorf("%s: %w", source.name, err)
			}
		}
	}
	assert.That(len(document.Chapters) > 0, "a parsed document has a chapter")
	return document, nil
}

func chapterAppend(document *markup.Document, chapter markup.Chapter, documentKind kind) error {
	assert.That(document != nil, "a document receives the chapter")
	assert.That(chapter.Title != "", "a parsed chapter has a title")
	if documentKind == kindTheory {
		return theoryChapterAppend(document, chapter)
	}
	if len(chapter.Exercises) == 0 {
		return errors.New("rozdział " + chapter.Title + " nie ma zadań")
	}
	last := len(document.Chapters) - 1
	if last < 0 || document.Chapters[last].Title != chapter.Title {
		document.Chapters = append(document.Chapters, chapter)
		return nil
	}
	if len(chapter.Intro) > 0 {
		return errors.New("dalszy ciąg rozdziału " + chapter.Title + " nie może mieć wstępu")
	}
	document.Chapters[last].Exercises = append(document.Chapters[last].Exercises, chapter.Exercises...)
	return nil
}

func theoryChapterAppend(document *markup.Document, chapter markup.Chapter) error {
	assert.That(document != nil, "a document receives the chapter")
	if len(chapter.Exercises) > 0 {
		return errors.New("rozdział " + chapter.Title + " teorii nie może mieć zadań")
	}
	if len(chapter.Intro) == 0 {
		return errors.New("rozdział " + chapter.Title + " nie ma treści")
	}
	last := len(document.Chapters) - 1
	if last < 0 || document.Chapters[last].Title != chapter.Title {
		document.Chapters = append(document.Chapters, chapter)
		return nil
	}
	intro := document.Chapters[last].Intro
	document.Chapters[last].Intro = append(intro[:len(intro):len(intro)], chapter.Intro...)
	return nil
}
