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

const sourceFilesMax = 64

func main() {
	source := flag.String("source", "content", "katalog z plikami .txt w znacznikach rozwiązań")
	light := flag.String("light", "", "ścieżka wynikowego PDF w trybie jasnym")
	dark := flag.String("dark", "", "ścieżka wynikowego PDF w trybie ciemnym")
	flag.Parse()
	if *light == "" || *dark == "" {
		fmt.Fprintln(os.Stderr, "użycie: solutions --source katalog --light jasny.pdf --dark ciemny.pdf")
		os.Exit(2)
	}
	if err := run(*source, *light, *dark); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(source string, light string, dark string) error {
	texts, err := sourcesRead(source)
	if err != nil {
		return err
	}
	document, err := documentParse(texts)
	if err != nil {
		return err
	}
	exercises := 0
	for _, chapter := range document.Chapters {
		exercises += len(chapter.Exercises)
	}
	fmt.Printf("rozdziałów: %d, zadań: %d\n", len(document.Chapters), exercises)
	book, err := layout.Build(document)
	if err != nil {
		return err
	}
	for _, target := range []struct {
		path  string
		theme draw.Theme
	}{{light, draw.ThemeLight()}, {dark, draw.ThemeDark()}} {
		content, err := pdf.Render(book, target.theme)
		if err != nil {
			return err
		}
		if err := os.WriteFile(target.path, content, 0o644); err != nil {
			return err
		}
		fmt.Printf("%s: %d stron, %d bajtów\n", target.path, len(book.Pages), len(content))
	}
	return nil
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

func documentParse(texts []sourceText) (markup.Document, error) {
	assert.That(len(texts) > 0, "there is a source to parse")
	document := markup.Document{}
	for _, source := range texts {
		part, err := markup.Parse(strings.ReplaceAll(source.text, "\r\n", "\n"))
		if err != nil {
			return markup.Document{}, fmt.Errorf("%s: %w", source.name, err)
		}
		for _, chapter := range part.Chapters {
			if err := chapterAppend(&document, chapter); err != nil {
				return markup.Document{}, fmt.Errorf("%s: %w", source.name, err)
			}
		}
	}
	assert.That(len(document.Chapters) > 0, "a parsed document has a chapter")
	return document, nil
}

func chapterAppend(document *markup.Document, chapter markup.Chapter) error {
	assert.That(document != nil, "a document receives the chapter")
	assert.That(chapter.Title != "", "a parsed chapter has a title")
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
