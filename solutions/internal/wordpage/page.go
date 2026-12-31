package wordpage

import (
	"fmt"
	"html"
	"strings"

	"github.com/Piechutowski/volt/assert"
)

const (
	pageTitle = "Combinatorics: which words mean which pattern"
	pageIntro = "Look for the coloured words. Under each pattern are the real questions, " +
		"with the words that give the pattern away. A small label shows a second pattern in the same question."
	cueClass   = "rounded bg-[#2a2a33] px-1.5 py-0.5"
	rowClass   = "grid items-center gap-x-5 gap-y-1 px-4 py-2.5 hover:bg-[#2b2b36] md:grid-cols-[1fr_11rem_12rem]"
	listClass  = "divide-y divide-[#3a3a48] rounded-xl border border-[#3a3a48] bg-[#222227]"
	labelClass = "ml-1.5 text-[0.65em] font-bold tracking-wide opacity-90"
	resultHTML = `<p class="mt-1 flex flex-wrap items-center gap-x-4"><span class="font-bold">`
)

type Input struct {
	Words string
	Style string
}

type tone struct {
	title string
	text  string
	own   string
	other string
}

func toneOf(family string) tone {
	switch family {
	case familyShape:
		return tone{
			title: "What is one result?", text: "text-[#8ab4ff]",
			own: "bg-[#2b55a8] text-white", other: "bg-[#22304d] text-[#b5cfff]",
		}
	case familyCondition:
		return tone{
			title: "What condition is added?", text: "text-[#ffb066]",
			own: "bg-[#a85a12] text-white", other: "bg-[#45301c] text-[#ffcf9e]",
		}
	case familyCertainty:
		return tone{
			title: "What is certain?", text: "text-[#6fdc9c]",
			own: "bg-[#1f7a48] text-white", other: "bg-[#1d3a2b] text-[#aaf0c6]",
		}
	}
	assert.Fail("the family %q has no colours", family)
	return tone{}
}

func PageBuild(input Input) (string, error) {
	if input.Style == "" || strings.Contains(strings.ToLower(input.Style), "</style") {
		return "", fmt.Errorf("the style sheet is empty or closes its own tag")
	}
	parsed, err := sheetParse(input.Words)
	if err != nil {
		return "", err
	}
	families := parsed.families()
	page := strings.Builder{}
	page.WriteString("<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n")
	page.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	page.WriteString("<title>" + pageTitle + "</title>\n<style>\n" + input.Style + "\n</style>\n</head>\n")
	page.WriteString(`<body class="bg-[#1c1c20] font-sans text-[#e4e4ee]">` + "\n")
	page.WriteString(`<main class="mx-auto max-w-5xl px-4 py-8 sm:px-8">` + "\n")
	page.WriteString(`<h1 class="text-3xl font-bold">` + pageTitle + "</h1>\n")
	page.WriteString(`<p class="mt-3 leading-relaxed text-[#c8c8d6]">` + pageIntro + "</p>\n")
	for _, family := range []string{familyShape, familyCondition, familyCertainty} {
		page.WriteString(tableHTML(parsed, family))
	}
	for _, item := range parsed.patterns {
		page.WriteString(item.sectionHTML(families))
	}
	page.WriteString("</main>\n</body>\n</html>\n")
	assert.That(page.Len() > len(input.Style), "the page holds more than its style")
	return page.String(), nil
}

func tableHTML(parsed sheet, family string) string {
	colours := toneOf(family)
	table := strings.Builder{}
	table.WriteString(`<h2 class="mt-8 mb-2 text-xl font-bold ` + colours.text + `">` + colours.title + "</h2>\n")
	table.WriteString(`<div class="` + listClass + `">` + "\n")
	for _, item := range parsed.patterns {
		if item.family == family {
			table.WriteString(item.rowHTML(colours))
		}
	}
	table.WriteString("</div>\n")
	assert.That(table.Len() > 0, "the table is written")
	return table.String()
}

func (pattern pattern) rowHTML(colours tone) string {
	assert.That(len(pattern.cues) > 0, "a pattern has words to look for")
	cues := make([]string, 0, len(pattern.cues))
	for _, cue := range pattern.cues {
		cues = append(cues, `<span class="`+cueClass+`">`+wordsHTML(cue)+"</span>")
	}
	return `<a href="#` + pattern.anchor() + `" class="` + rowClass + `">` +
		`<span class="flex flex-wrap gap-1.5">` + strings.Join(cues, "") + "</span>" +
		`<b class="` + colours.text + `">` + html.EscapeString(pattern.name) + "</b>" +
		"<span>" + formulaHTML(pattern.formula) + "</span></a>\n"
}

func (pattern pattern) anchor() string {
	assert.That(pattern.name != "", "a pattern has a name")
	return strings.ReplaceAll(strings.ToLower(pattern.name), " ", "-")
}

func (pattern pattern) sectionHTML(families map[string]string) string {
	assert.That(len(pattern.questions) > 0, "a pattern has questions")
	colours := toneOf(pattern.family)
	section := strings.Builder{}
	section.WriteString(`<section id="` + pattern.anchor() + `" class="mt-14 scroll-mt-6">` + "\n")
	section.WriteString(`<div class="flex flex-wrap items-center gap-x-5">` +
		`<h2 class="text-2xl font-bold ` + colours.text + `">` + html.EscapeString(pattern.name) +
		`</h2><span class="text-xl">` + formulaHTML(pattern.formula) + "</span></div>\n")
	section.WriteString(`<p class="mt-1 mb-3 text-[#c8c8d6]">` + wordsHTML(pattern.advice) + "</p>\n")
	section.WriteString(`<div class="` + listClass + `">` + "\n")
	for _, asked := range pattern.questions {
		section.WriteString(asked.rowHTML(pattern.name, families))
	}
	section.WriteString("</div>\n</section>\n")
	return section.String()
}

func (question question) rowHTML(own string, families map[string]string) string {
	assert.That(own != "", "the question stands under a pattern")
	assert.That(len(question.text) > 0, "a checked question has a text")
	row := `<div class="px-4 py-3"><p class="text-lg leading-loose">`
	row += piecesHTML(question.text, own, families) + "</p>"
	if len(question.note) > 0 {
		row += `<p class="leading-loose text-[#c8c8d6]">` + piecesHTML(question.note, own, families) + "</p>"
	}
	return row + resultHTML + formulaHTML(question.calculation) + `</span><span class="text-sm text-[#a0a0b0]">` +
		html.EscapeString(question.name) + "</span></p></div>\n"
}

func piecesHTML(pieces []piece, own string, families map[string]string) string {
	assert.That(len(pieces) > 0, "a text has pieces")
	text := strings.Builder{}
	for _, part := range pieces {
		if part.pattern == "" {
			text.WriteString(wordsHTML(part.words))
			continue
		}
		family, found := families[part.pattern]
		assert.That(found, "a checked pattern is known")
		colours, label := toneOf(family).own, ""
		if part.pattern != own {
			colours = toneOf(family).other
			label = `<span class="` + labelClass + `">` + html.EscapeString(part.pattern) + "</span>"
		}
		text.WriteString(`<mark class="rounded box-decoration-clone px-1.5 py-0.5 ` + colours + `">` +
			wordsHTML(part.words) + label + "</mark>")
	}
	return text.String()
}
