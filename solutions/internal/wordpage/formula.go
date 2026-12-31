package wordpage

import (
	"html"
	"regexp"
	"strings"

	"github.com/Piechutowski/volt/assert"
)

const (
	chooseHTML = `<span class="inline-flex items-center align-middle">` +
		`<span class="text-[1.7em] font-light">(</span>` +
		`<span class="inline-flex flex-col items-center text-[0.85em] leading-tight">` +
		`<span>$1</span><span>$2</span></span>` +
		`<span class="text-[1.7em] font-light">)</span></span>`
	powerHTML = `<sup class="text-[0.7em]">$1</sup>`
	ceilHTML  = `⌈$1⌉`
	indexHTML = `$1<sub class="text-[0.7em]">$2</sub>`
)

var (
	choosePattern = regexp.MustCompile(`C\(([^,()]+), ([^,()]+)\)`)
	powerPattern  = regexp.MustCompile(`\^([0-9a-z]+)`)
	ceilPattern   = regexp.MustCompile(`ceil\(([^()]+)\)`)
	indexPattern  = regexp.MustCompile(`\b([nx])([0-9m])\b`)
)

func formulaHTML(source string) string {
	assert.That(source != "", "a formula is not empty")
	text := html.EscapeString(source)
	text = strings.ReplaceAll(text, "...", "…")
	text = strings.ReplaceAll(text, " * ", " · ")
	text = strings.ReplaceAll(text, "-", "−")
	text = indexPattern.ReplaceAllString(text, indexHTML)
	text = powerPattern.ReplaceAllString(text, powerHTML)
	text = ceilPattern.ReplaceAllString(text, ceilHTML)
	text = choosePattern.ReplaceAllString(text, chooseHTML)
	assert.That(!strings.Contains(text, "^"), "every power is raised")
	return text
}

func wordsHTML(source string) string {
	assert.That(source != "", "the words are not empty")
	text := html.EscapeString(source)
	text = strings.ReplaceAll(text, " - ", " − ")
	return indexPattern.ReplaceAllString(text, indexHTML)
}
