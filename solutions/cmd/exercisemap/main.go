package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Piechutowski/discreat-math/solutions/internal/exercisemap"
	"github.com/Piechutowski/volt/assert"
)

const (
	usage = "usage: exercisemap --content content --mock mock --theory maptheory --progress ../progress.txt " +
		"--script web/build/elm.js --style web/build/style.css " +
		"--html ../exercise_map.html --markdown ../exercise_map.md"
	inputBytesMax  = 8 << 20
	sourceFilesMax = 32
)

type paths struct {
	content  string
	mock     string
	theory   string
	progress string
	script   string
	style    string
	html     string
	markdown string
}

func main() {
	files := paths{}
	flag.StringVar(&files.content, "content", "", "folder with en and pl folders of exercise files")
	flag.StringVar(&files.mock, "mock", "", "folder with en and pl folders of the mock test")
	flag.StringVar(&files.theory, "theory", "", "folder with en and pl folders of the theory notes")
	flag.StringVar(&files.progress, "progress", "", "list of solved exercises to read")
	flag.StringVar(&files.script, "script", "", "compiled Elm program")
	flag.StringVar(&files.style, "style", "", "compiled Tailwind style sheet")
	flag.StringVar(&files.html, "html", "", "HTML map to write")
	flag.StringVar(&files.markdown, "markdown", "", "Markdown list to write")
	flag.Parse()
	for _, value := range []string{files.content, files.mock, files.theory, files.progress, files.script, files.style,
		files.html, files.markdown} {
		if value == "" {
			fmt.Fprintln(os.Stderr, usage)
			os.Exit(2)
		}
	}
	if err := run(files); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(files paths) error {
	assert.That(files.html != "", "the HTML path is given")
	assert.That(files.markdown != "", "the Markdown path is given")
	progress, err := fileRead(files.progress)
	if err != nil {
		return err
	}
	script, err := fileRead(files.script)
	if err != nil {
		return err
	}
	style, err := fileRead(files.style)
	if err != nil {
		return err
	}
	english, err := languageRead(files, "en")
	if err != nil {
		return err
	}
	polish, err := languageRead(files, "pl")
	if err != nil {
		return err
	}
	theory, err := contentRead(filepath.Join(files.theory, "en"))
	if err != nil {
		return err
	}
	theoryPolish, err := contentRead(filepath.Join(files.theory, "pl"))
	if err != nil {
		return err
	}
	input := exercisemap.Input{
		Progress: progress, Content: english, ContentPolish: polish, Theory: theory, TheoryPolish: theoryPolish,
		Script: script, Style: style,
	}
	pages, err := exercisemap.PagesBuild(input)
	if err != nil {
		return err
	}
	if err := os.WriteFile(files.html, []byte(pages.HTML), 0o644); err != nil {
		return err
	}
	return os.WriteFile(files.markdown, []byte(pages.Markdown), 0o644)
}

func languageRead(files paths, language string) ([]exercisemap.ContentFile, error) {
	assert.That(language == "en" || language == "pl", "the language is English or Polish")
	assert.That(files.content != "", "the exercise folder is given")
	found := []exercisemap.ContentFile{}
	for _, folder := range []string{files.content, files.mock} {
		next, err := contentRead(filepath.Join(folder, language))
		if err != nil {
			return nil, err
		}
		found = append(found, next...)
	}
	return found, nil
}

func fileRead(path string) (string, error) {
	assert.That(path != "", "a path is given")
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if len(data) > inputBytesMax {
		return "", fmt.Errorf("%s has %d bytes, more than %d", path, len(data), inputBytesMax)
	}
	return string(data), nil
}

func contentRead(folder string) ([]exercisemap.ContentFile, error) {
	assert.That(folder != "", "a folder is given")
	paths, err := filepath.Glob(filepath.Join(folder, "*.txt"))
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 || len(paths) > sourceFilesMax {
		return nil, fmt.Errorf("%s holds %d exercise files", folder, len(paths))
	}
	sort.Strings(paths)
	files := []exercisemap.ContentFile{}
	for _, path := range paths {
		text, err := fileRead(path)
		if err != nil {
			return nil, err
		}
		name := strings.TrimSuffix(filepath.Base(path), ".txt")
		files = append(files, exercisemap.ContentFile{Name: name, Text: text})
	}
	return files, nil
}
