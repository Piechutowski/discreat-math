package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Piechutowski/volt/assert"
)

const (
	sourceBytesMax     = 1 << 20
	fontBytesMax       = 16 << 20
	targetFileMode     = 0o644
	fontRegularDefault = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
	fontBoldDefault    = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"
)

var (
	errArgumentsUnexpected = errors.New("arguments are not expected, only flags")
	errFileTooLarge        = errors.New("file is larger than its limit")
	errTitleMissing        = errors.New("source has no title heading")
)

type paths struct {
	source      string
	target      string
	fontRegular string
	fontBold    string
}

type documentInputs struct {
	source      []byte
	fontRegular []byte
	fontBold    []byte
}

func main() {
	var options paths
	flag.StringVar(&options.source, "source", "wzory.txt", "markup source to typeset")
	flag.StringVar(&options.target, "target", "../wzory_i_twierdzenia.pdf", "PDF file to write")
	flag.StringVar(&options.fontRegular, "font-regular", fontRegularDefault, "regular TrueType font")
	flag.StringVar(&options.fontBold, "font-bold", fontBoldDefault, "bold TrueType font")
	flag.Parse()
	err := run(options, flag.NArg())
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(options paths, argumentCount int) error {
	assert.That(argumentCount >= 0, "argument count must not be negative")
	if argumentCount > 0 {
		return errArgumentsUnexpected
	}
	source, err := fileRead(options.source, sourceBytesMax)
	if err != nil {
		return err
	}
	fontRegular, err := fileRead(options.fontRegular, fontBytesMax)
	if err != nil {
		return err
	}
	fontBold, err := fileRead(options.fontBold, fontBytesMax)
	if err != nil {
		return err
	}
	document, err := documentBuild(documentInputs{source: source, fontRegular: fontRegular, fontBold: fontBold})
	if err != nil {
		return err
	}
	assert.That(strings.HasPrefix(string(document[:8]), "%PDF-"), "document must start with the PDF header")
	return os.WriteFile(options.target, document, targetFileMode)
}

func fileRead(path string, bytesMax int64) ([]byte, error) {
	assert.That(path != "", "path must not be empty")
	assert.That(bytesMax > 0, "bytesMax must be positive")

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(io.LimitReader(file, bytesMax+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > bytesMax {
		return nil, fmt.Errorf("%s: %w", path, errFileTooLarge)
	}
	return data, nil
}

func documentBuild(inputs documentInputs) ([]byte, error) {
	assert.That(len(inputs.fontRegular) > 0, "regular font must not be empty")
	assert.That(len(inputs.fontBold) > 0, "bold font must not be empty")
	blocks, err := markupParse(inputs.source)
	if err != nil {
		return nil, err
	}
	title, ok := documentTitle(blocks)
	if !ok {
		return nil, errTitleMissing
	}
	regular, err := fontParse(inputs.fontRegular)
	if err != nil {
		return nil, fmt.Errorf("regular font: %w", err)
	}
	bold, err := fontParse(inputs.fontBold)
	if err != nil {
		return nil, fmt.Errorf("bold font: %w", err)
	}
	faces := [faceCount]fontFace{regular, bold}
	pages, err := layoutBuild(blocks, faces)
	if err != nil {
		return nil, err
	}
	return pdfEncode(pages, faces, title)
}

func documentTitle(blocks []block) (string, bool) {
	assert.That(blocks != nil, "blocks must not be nil")
	for _, item := range blocks {
		heading, ok := item.(blockHeading)
		if ok && heading.level == 1 {
			title := spansText(heading.spans)
			assert.That(len(title) >= len(heading.spans), "every span must hold text")
			return title, title != ""
		}
	}
	return "", false
}
