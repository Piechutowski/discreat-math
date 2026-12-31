package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/Piechutowski/discreat-math/solutions/internal/wordpage"
	"github.com/Piechutowski/volt/assert"
)

const (
	usage = "usage: wordpage --words words/combinatorics.txt --style words/build/style.css " +
		"--html ../combinatorics_words.html"
	inputBytesMax = 1 << 20
)

type paths struct {
	words string
	style string
	html  string
}

func main() {
	files := paths{}
	flag.StringVar(&files.words, "words", "", "questions with the deciding words marked")
	flag.StringVar(&files.style, "style", "", "compiled Tailwind style sheet")
	flag.StringVar(&files.html, "html", "", "HTML page to write")
	flag.Parse()
	if files.words == "" || files.style == "" || files.html == "" {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err := run(files); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(files paths) error {
	assert.That(files.words != "", "the words path is given")
	assert.That(files.html != "", "the HTML path is given")
	words, err := fileRead(files.words)
	if err != nil {
		return err
	}
	style, err := fileRead(files.style)
	if err != nil {
		return err
	}
	page, err := wordpage.PageBuild(wordpage.Input{Words: words, Style: style})
	if err != nil {
		return fmt.Errorf("%s: %w", files.words, err)
	}
	return os.WriteFile(files.html, []byte(page), 0o644)
}

func fileRead(path string) (string, error) {
	assert.That(path != "", "the path is given")
	details, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if details.Size() > inputBytesMax {
		return "", fmt.Errorf("%s is larger than %d bytes", path, inputBytesMax)
	}
	content, err := os.ReadFile(path)
	return string(content), err
}
