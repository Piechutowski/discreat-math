package exercisemap

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Piechutowski/discreat-math/solutions/internal/markup"
	"github.com/Piechutowski/volt/assert"
)

const contentFilesMax = 32

type ContentFile struct {
	Name string
	Text string
}

type content struct {
	keys     []string
	entries  map[string]markup.Exercise
	names    []string
	fileKeys [][]string
}

func contentParse(files []ContentFile) (content, error) {
	if len(files) == 0 {
		return content{}, fmt.Errorf("no exercise file is given")
	}
	if len(files) > contentFilesMax {
		return content{}, fmt.Errorf("%d exercise files are given, more than %d", len(files), contentFilesMax)
	}
	parsed := content{keys: []string{}, entries: map[string]markup.Exercise{}}
	for _, file := range files {
		document, err := markup.Parse(file.Text)
		if err != nil {
			return content{}, fmt.Errorf("%s: %w", file.Name, err)
		}
		occurrences := map[string]int{}
		keys := []string{}
		for _, chapter := range document.Chapters {
			for _, item := range chapter.Exercises {
				occurrences[item.Label]++
				key := file.Name + "/" + item.Label
				if occurrences[item.Label] > 1 {
					key += "#" + strconv.Itoa(occurrences[item.Label])
				}
				assert.That(parsed.entries[key].Label == "", "a key names one exercise")
				keys = append(keys, key)
				parsed.entries[key] = item
			}
		}
		parsed.keys = append(parsed.keys, keys...)
		parsed.names = append(parsed.names, file.Name)
		parsed.fileKeys = append(parsed.fileKeys, keys)
	}
	assert.That(len(parsed.keys) == len(parsed.entries), "every key is kept once")
	return parsed, nil
}

func contentPaired(english content, polish content) (map[string]string, error) {
	assert.That(len(english.names) == len(english.fileKeys), "every English file has its keys")
	assert.That(len(polish.names) == len(polish.fileKeys), "every Polish file has its keys")
	if len(english.names) != len(polish.names) {
		return nil, fmt.Errorf("%d English and %d Polish exercise files", len(english.names), len(polish.names))
	}
	pairs := map[string]string{}
	for index, name := range english.names {
		other := polish.names[index]
		if strings.SplitN(name, "_", 2)[0] != strings.SplitN(other, "_", 2)[0] {
			return nil, fmt.Errorf("the English file %s has no Polish counterpart, %s is in its place", name, other)
		}
		if len(english.fileKeys[index]) != len(polish.fileKeys[index]) {
			return nil, fmt.Errorf("%s has %d exercises but %s has %d", name, len(english.fileKeys[index]),
				other, len(polish.fileKeys[index]))
		}
		for position, key := range english.fileKeys[index] {
			pairs[key] = polish.fileKeys[index][position]
		}
	}
	assert.That(len(pairs) == len(english.keys), "every English exercise has a Polish counterpart")
	return pairs, nil
}

func sourcesAll() map[string][]string {
	assert.That(len(sources) > 0, "the sources are listed")
	merged := map[string][]string{}
	for id, keys := range sources {
		merged[id] = keys
	}
	for id, keys := range sourcesCombinatorics {
		_, twice := merged[id]
		assert.That(!twice, "an exercise has its sources listed once")
		merged[id] = keys
	}
	assert.That(len(merged) == len(sources)+len(sourcesCombinatorics), "the source lists do not overlap")
	return merged
}

func sourcesCheck(exercises []exercise, parsed content, links map[string][]string) error {
	assert.That(len(exercises) > 0, "sources are checked for a catalog")
	used := map[string]bool{}
	known := map[string]bool{}
	for _, item := range exercises {
		known[item.id] = true
		keys := links[item.id]
		if len(keys) == 0 {
			return fmt.Errorf("exercise %s has no text in the exercise files", item.id)
		}
		for _, key := range keys {
			if _, found := parsed.entries[key]; !found {
				return fmt.Errorf("exercise %s points to %q, which is not in the exercise files", item.id, key)
			}
			used[key] = true
		}
	}
	for id := range links {
		if !known[id] {
			return fmt.Errorf("the sources name %s, which is not in the catalog", id)
		}
	}
	for _, key := range parsed.keys {
		if !used[key] {
			return fmt.Errorf("%q from the exercise files has no box on the map", key)
		}
	}
	assert.That(len(used) == len(parsed.keys), "every exercise of the files is used")
	return nil
}
