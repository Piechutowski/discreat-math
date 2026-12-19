package exercisemap

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Piechutowski/volt/assert"
)

const (
	exercisesMax  = 256
	needsMax      = 4
	nameRunesMax  = 20
	titleRunesMax = 30
	textRunesMax  = 120
)

var dashesForbidden = []string{"\u2013", "\u2014"}

func catalogBuild(stages []stage) []exercise {
	assert.That(len(stages) > 0, "a catalog is built from at least one stage")
	exercises := []exercise{}
	for _, next := range stages {
		assert.That(next.section < sectionCount, "a stage belongs to a known section")
		assert.That(len(next.entries) > 0, "a stage holds at least one exercise")
		for _, item := range next.entries {
			exercises = append(exercises, exercise{
				id:      item.id,
				name:    item.name,
				title:   item.title,
				lecture: item.lecture,
				needs:   item.needs,
				missing: item.missing,
				section: next.section,
			})
		}
	}
	assert.That(len(exercises) >= len(stages), "every stage adds an exercise")
	return exercises
}

func catalogCheck(exercises []exercise) (map[string]int, error) {
	if len(exercises) == 0 {
		return nil, errors.New("the catalog holds no exercise")
	}
	if len(exercises) > exercisesMax {
		return nil, fmt.Errorf("the catalog holds %d exercises, more than %d", len(exercises), exercisesMax)
	}
	index := map[string]int{}
	for position, item := range exercises {
		if err := exerciseCheck(item); err != nil {
			return nil, err
		}
		if _, seen := index[item.id]; seen {
			return nil, fmt.Errorf("exercise %s appears twice", item.id)
		}
		if err := exerciseNeedsCheck(item, index); err != nil {
			return nil, err
		}
		index[item.id] = position
	}
	assert.That(len(index) == len(exercises), "every exercise has its own id")
	return index, nil
}

func exerciseCheck(item exercise) error {
	assert.That(len(dashesForbidden) > 0, "the forbidden dashes are listed")
	if item.section >= sectionCount {
		return fmt.Errorf("exercise %s has an unknown section", item.id)
	}
	fields := []struct {
		label string
		text  string
		max   int
	}{
		{label: "id", text: item.id, max: textRunesMax},
		{label: "name", text: item.name, max: nameRunesMax},
		{label: "title", text: item.title, max: titleRunesMax},
		{label: "lecture", text: item.lecture, max: textRunesMax},
	}
	for _, field := range fields {
		if field.text == "" {
			return fmt.Errorf("exercise %s has an empty %s", item.id, field.label)
		}
		if utf8.RuneCountInString(field.text) > field.max {
			return fmt.Errorf("exercise %s has a %s longer than %d characters", item.id, field.label, field.max)
		}
	}
	if utf8.RuneCountInString(item.missing) > textRunesMax {
		return fmt.Errorf("exercise %s explains what is missing in more than %d characters", item.id, textRunesMax)
	}
	texts := []string{item.name, item.title, item.lecture, item.missing}
	for _, text := range texts {
		for _, dash := range dashesForbidden {
			if strings.Contains(text, dash) {
				return fmt.Errorf("exercise %s contains a dash in %q", item.id, text)
			}
		}
	}
	return nil
}

func textsCheck(id string, texts []string, limits []int) error {
	assert.That(id != "", "texts are checked for an exercise")
	assert.That(len(texts) == len(limits), "every text has its limit")
	for index, text := range texts {
		if utf8.RuneCountInString(text) > limits[index] {
			return fmt.Errorf("exercise %s has %q, longer than %d characters", id, text, limits[index])
		}
		for _, dash := range dashesForbidden {
			if strings.Contains(text, dash) {
				return fmt.Errorf("exercise %s contains a dash in %q", id, text)
			}
		}
	}
	return nil
}

func exerciseNeedsCheck(item exercise, earlier map[string]int) error {
	assert.That(item.id != "", "the exercise has an id before its needs are checked")
	if len(item.needs) > needsMax {
		return fmt.Errorf("exercise %s needs %d exercises, more than %d", item.id, len(item.needs), needsMax)
	}
	if len(item.needs) == 0 && item.missing != "" {
		return fmt.Errorf("exercise %s needs material outside the lectures but builds on no exercise", item.id)
	}
	needed := map[string]bool{}
	for _, need := range item.needs {
		if _, found := earlier[need]; !found {
			return fmt.Errorf("exercise %s needs %s, which is not an earlier exercise", item.id, need)
		}
		if needed[need] {
			return fmt.Errorf("exercise %s needs %s twice", item.id, need)
		}
		needed[need] = true
	}
	assert.That(len(needed) == len(item.needs), "every need is counted once")
	return nil
}

func (item exercise) origin() origin {
	assert.That(item.id != "", "an exercise with an origin has an id")
	switch {
	case item.missing != "":
		return originOutside
	case len(item.needs) > 0:
		return originMixed
	}
	assert.That(len(item.needs) == 0, "an exercise from the lecture alone needs no exercise")
	return originLecture
}
