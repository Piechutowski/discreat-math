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
	usage = "usage: exercisemap --content content/en --mock mock/en --progress ../progress.txt " +
		"--script web/build/elm.js --style web/build/style.css " +
		"--html ../exercise_map.html --markdown ../exercise_map.md"
	inputBytesMax  = 8 << 20
	sourceFilesMax = 32
)

type paths struct {
	content  string
	mock     string
	progress string
	script   string
	style    string
	html     string
	markdown string
}

func main() {
	files := paths{}
	flag.StringVar(&files.content, "content", "", "folder of the exercise files with hints and solutions")
	flag.StringVar(&files.mock, "mock", "", "folder of the mock test file")
	flag.StringVar(&files.progress, "progress", "", "list of solved exercises to read")
	flag.StringVar(&files.script, "script", "", "compiled Elm program")
	flag.StringVar(&files.style, "style", "", "compiled Tailwind style sheet")
	flag.StringVar(&files.html, "html", "", "HTML map to write")
	flag.StringVar(&files.markdown, "markdown", "", "Markdown list to write")
	flag.Parse()
	for _, value := range []string{files.content, files.mock, files.progress, files.script, files.style, files.html,
		files.markdown} {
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
	input := exercisemap.Input{}
	texts := map[string]*string{files.progress: &input.Progress, files.script: &input.Script, files.style: &input.Style}
	for path, target := range texts {
		text, err := fileRead(path)
		if err != nil {
			return err
		}
		*target = text
	}
	for _, folder := range []string{files.content, files.mock} {
		found, err := contentRead(folder)
		if err != nil {
			return err
		}
		input.Content = append(input.Content, found...)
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
