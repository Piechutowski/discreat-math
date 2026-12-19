package main

import (
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/Piechutowski/discreat-math/solutions/internal/pdffile"
	"github.com/Piechutowski/discreat-math/solutions/internal/restyle"
	"github.com/Piechutowski/volt/assert"
)

const (
	usage         = "użycie: darkpdf --input plik.pdf --output plik_dark.pdf"
	inputBytesMax = 1 << 28
	missingShown  = 40
)

func main() {
	input := flag.String("input", "", "ścieżka jasnego pliku PDF")
	output := flag.String("output", "", "ścieżka wynikowego, ciemnego pliku PDF")
	flag.Parse()
	if *input == "" || *output == "" {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	summary, err := run(*input, *output)
	if err != nil {
		fmt.Fprintln(os.Stderr, *input+":", err)
		os.Exit(1)
	}
	fmt.Println(summaryText(*input, summary))
}

func run(input string, output string) (restyle.Summary, error) {
	info, err := os.Stat(input)
	if err != nil {
		return restyle.Summary{}, err
	}
	if info.Size() > inputBytesMax {
		return restyle.Summary{}, fmt.Errorf("plik ma %d bajtów, więcej niż %d", info.Size(), inputBytesMax)
	}
	data, err := os.ReadFile(input)
	if err != nil {
		return restyle.Summary{}, err
	}
	document, err := pdffile.Read(data)
	if err != nil {
		return restyle.Summary{}, err
	}
	restyled, summary, err := restyle.DocumentRestyle(document)
	if err != nil {
		return restyle.Summary{}, err
	}
	written := pdffile.Write(restyled)
	assert.That(len(written) > 0, "a written document has bytes")
	if err := os.WriteFile(output, written, 0o644); err != nil {
		return restyle.Summary{}, err
	}
	return summary, nil
}

func summaryText(input string, summary restyle.Summary) string {
	lines := []string{
		fmt.Sprintf("%s: stron %d, formularzy %d, obrazów przekolorowanych %d, pozostawionych %d",
			input, summary.Pages, summary.Forms, summary.Images, summary.ImagesKept),
		fmt.Sprintf("  glify zastąpione %d, pozostawione %d, napisy bez fontu %d",
			summary.Report.GlyphsReplaced, summary.Report.GlyphsKept, summary.Report.ShowsUnknownFont),
		"  fonty zastąpione: " + strings.Join(summary.FontsReplaced, ", "),
		"  fonty pozostawione: " + strings.Join(summary.FontsKept, ", "),
	}
	missing := summary.Report.CharactersMissing
	characters := slices.SortedFunc(maps.Keys(missing), func(left rune, right rune) int {
		return missing[right] - missing[left]
	})
	parts := []string{}
	for _, character := range characters[:min(len(characters), missingShown)] {
		parts = append(parts, fmt.Sprintf("%q U+%04X ×%d", character, character, missing[character]))
	}
	if len(parts) > 0 {
		lines = append(lines, "  znaki bez odpowiednika: "+strings.Join(parts, ", "))
	}
	return strings.Join(lines, "\n")
}
