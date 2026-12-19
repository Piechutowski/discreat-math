package exercisemap

import (
	"fmt"
	"strings"

	"github.com/Piechutowski/volt/assert"
)

func pageMarkdown(view atlas) string {
	assert.That(len(view.exercises) > 0, "the page lists exercises")
	counts := view.originCounts(sectionCount)
	assert.That(counts[0]+counts[1]+counts[2] == len(view.exercises), "every exercise is counted once")
	text := strings.Builder{}
	text.WriteString("# Discrete mathematics: exercise map\n\n")
	text.WriteString("Every exercise of the exercise set except graphs and asymptotics, in practice order. ")
	text.WriteString("The step number is the overall order: solve the steps from 1 upwards, ")
	text.WriteString("and every exercise comes after the exercises it builds on. ")
	text.WriteString("The drawn map is in `exercise_map.html`. ")
	text.WriteString("A ticked line is solved, as stored in `progress.txt`.\n\n")
	text.WriteString(fmt.Sprintf("Solved: %d of %d.\n\n", len(view.done), len(view.exercises)))
	text.WriteString(fmt.Sprintf("* Lecture only: %d\n", counts[originLecture]))
	text.WriteString(fmt.Sprintf("* Builds on exercises: %d\n", counts[originMixed]))
	text.WriteString(fmt.Sprintf("* Needs more than the lectures: %d\n\n", counts[originOutside]))
	text.WriteString("Order of the sections when you follow the steps:\n\n")
	for _, line := range stageLines() {
		text.WriteString("* " + line + "\n")
	}
	for which := range sectionCount {
		text.WriteString(markdownSection(view, which))
	}
	return text.String()
}

func markdownSection(view atlas, which section) string {
	assert.That(which < sectionCount, "the section is known")
	counts := view.originCounts(which)
	text := strings.Builder{}
	text.WriteString("\n## " + which.title() + "\n\n")
	text.WriteString(fmt.Sprintf("Lecture only: %d. Builds on exercises: %d. Needs more than the lectures: %d.\n\n",
		counts[originLecture], counts[originMixed], counts[originOutside]))
	rows := 0
	for position, item := range view.exercises {
		if item.section != which {
			continue
		}
		rows++
		mark := " "
		if view.done[position] {
			mark = "x"
		}
		line := fmt.Sprintf("* [%s] Step %s: **%s**, %s. %s. Lecture: %s.", mark, view.stepOf(item.id),
			markdownEscaped(item.name), markdownEscaped(item.title), item.origin().label(), item.lecture)
		if len(item.needs) > 0 {
			line += " Solve first: " + markdownEscaped(view.needsLabel(item)) + "."
		}
		if item.missing != "" {
			line += " Missing from the lectures: " + markdownEscaped(item.missing) + "."
		}
		text.WriteString(line + "\n")
	}
	assert.That(rows == counts[0]+counts[1]+counts[2], "every exercise of the section is listed")
	return text.String()
}

func markdownEscaped(text string) string {
	escaped := strings.ReplaceAll(text, "*", "\\*")
	assert.That(len(escaped) >= len(text), "escaping never drops a character")
	assert.That(strings.Count(escaped, "\\*") == strings.Count(text, "*"), "every star is escaped")
	return escaped
}

func stageLines() []string {
	assert.That(len(stages) > 0, "there are stages to describe")
	lines := []string{}
	first := 1
	for _, next := range stages {
		last := first + len(next.entries) - 1
		lines = append(lines, fmt.Sprintf("Steps %d to %d: %s, %d exercises",
			first, last, next.section.title(), len(next.entries)))
		first = last + 1
	}
	assert.That(len(lines) == len(stages), "every stage gets a line")
	return lines
}
