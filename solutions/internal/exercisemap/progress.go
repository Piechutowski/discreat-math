package exercisemap

import (
	"fmt"
	"strings"

	"github.com/Piechutowski/volt/assert"
)

const (
	progressLinesMax      = 2 * exercisesMax
	progressLineRunesMax  = 64
	progressLineNumberMin = 1
)

func progressParse(text string, index map[string]int) (map[int]bool, error) {
	assert.That(len(index) > 0, "progress is read against a catalog")
	assert.That(len(index) <= exercisesMax, "the catalog is bounded")
	lines := strings.Split(text, "\n")
	if len(lines) > progressLinesMax {
		return nil, fmt.Errorf("the progress file has %d lines, more than %d", len(lines), progressLinesMax)
	}
	done := map[int]bool{}
	for number, line := range lines {
		id := strings.TrimSpace(line)
		if id == "" {
			continue
		}
		if len([]rune(id)) > progressLineRunesMax {
			return nil, fmt.Errorf("line %d of the progress file is longer than %d characters",
				number+progressLineNumberMin, progressLineRunesMax)
		}
		position, found := index[id]
		if !found {
			return nil, fmt.Errorf("line %d of the progress file names %q, which is no exercise",
				number+progressLineNumberMin, id)
		}
		if done[position] {
			return nil, fmt.Errorf("line %d of the progress file names %q a second time",
				number+progressLineNumberMin, id)
		}
		done[position] = true
	}
	assert.That(len(done) <= len(index), "only exercises of the catalog are done")
	return done, nil
}
