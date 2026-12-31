package wordpage

import (
	"fmt"

	"github.com/Piechutowski/volt/assert"
)

func (sheet sheet) check() error {
	if len(sheet.patterns) == 0 || len(sheet.patterns) > patternsMax {
		return fmt.Errorf("the sheet has %d patterns", len(sheet.patterns))
	}
	families := sheet.families()
	if len(families) != len(sheet.patterns) {
		return fmt.Errorf("two patterns have the same name")
	}
	for _, item := range sheet.patterns {
		if len(item.questions) == 0 {
			return fmt.Errorf("the pattern %s has no question", item.name)
		}
		for _, asked := range item.questions {
			if err := asked.check(families); err != nil {
				return fmt.Errorf("the pattern %s: %w", item.name, err)
			}
			if !asked.marks(item.name) {
				return fmt.Errorf("the question %s marks no words of its pattern %s", asked.name, item.name)
			}
		}
	}
	return nil
}

func (sheet sheet) families() map[string]string {
	assert.That(len(sheet.patterns) <= patternsMax, "the patterns are few")
	families := make(map[string]string, len(sheet.patterns))
	for _, item := range sheet.patterns {
		families[item.name] = item.family
	}
	assert.That(len(families) <= len(sheet.patterns), "every family comes from a pattern")
	return families
}

func (question question) check(families map[string]string) error {
	assert.That(len(families) > 0, "the patterns are known")
	if len(question.text) == 0 {
		return fmt.Errorf("the question %s has no text", question.name)
	}
	for _, part := range question.pieces() {
		if part.pattern == "" {
			continue
		}
		if _, found := families[part.pattern]; !found {
			return fmt.Errorf("the question %s names the unknown pattern %s", question.name, part.pattern)
		}
	}
	return nil
}

func (question question) pieces() []piece {
	all := make([]piece, 0, len(question.text)+len(question.note))
	all = append(all, question.text...)
	all = append(all, question.note...)
	assert.That(len(all) >= len(question.text), "no part of the text is lost")
	return all
}

func (question question) marks(name string) bool {
	assert.That(name != "", "a pattern has a name")
	for _, part := range question.pieces() {
		if part.pattern == name {
			return true
		}
	}
	return false
}
