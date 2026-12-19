package exercisemap

import (
	"fmt"
	"strings"

	"github.com/Piechutowski/volt/assert"
)

type texts struct {
	english      content
	polish       content
	pairs        map[string]string
	topics       []topic
	topicsPolish []topic
	topicIndex   map[string]int
}

func dataBuild(view atlas, parsed texts, links map[string][]string) jsonData {
	assert.That(len(view.exercises) > 0, "the data holds exercises")
	assert.That(len(parsed.pairs) == len(parsed.english.keys), "every exercise text has its translation")
	entryIndex := map[string]int{}
	entries := make([]jsonEntry, 0, len(parsed.english.keys))
	entriesPolish := make([]jsonEntry, 0, len(parsed.english.keys))
	for position, key := range parsed.english.keys {
		entryIndex[key] = position
		entries = append(entries, entryEncode(parsed.english.entries[key]))
		entriesPolish = append(entriesPolish, entryEncode(parsed.polish.entries[parsed.pairs[key]]))
	}
	exercises := make([]jsonExercise, 0, len(view.exercises))
	theory := theoryLinksAll()
	for position, item := range view.exercises {
		next := exerciseData(view, position, links[item.id], entryIndex, parsed.pairs)
		for _, key := range theory[item.id] {
			next.Topics = append(next.Topics, parsed.topicIndex[key])
		}
		exercises = append(exercises, next)
	}
	sections := make([]jsonSection, 0, int(sectionCount))
	for which := range sectionCount {
		sections = append(sections, sectionData(view, which))
	}
	data := jsonData{
		Exercises: exercises, Entries: entries, EntriesPl: entriesPolish, Sections: sections,
		Topics: topicsEncode(parsed.topics, parsed.topicsPolish),
		Stages: stageLines(), StagesPl: stageLinesPolish(),
		Counts: view.originCounts(sectionCount), NodeWidth: nodeWidth, NodeHeight: nodeHeight,
	}
	assert.That(len(data.Entries) == len(data.EntriesPl), "both languages hold every exercise text")
	return data
}

func exerciseData(
	view atlas, position int, keys []string, entryIndex map[string]int, pairs map[string]string,
) jsonExercise {
	assert.That(len(keys) > 0, "an exercise has a text")
	item := view.exercises[position]
	up, down := []string{}, []string{}
	for other := range view.exercises {
		if view.links.ancestors[position][other] {
			up = append(up, view.exercises[other].id)
		}
		if view.links.descendants[position][other] {
			down = append(down, view.exercises[other].id)
		}
	}
	entries, labels, labelsPolish := []int{}, []string{}, []string{}
	for _, key := range keys {
		index, found := entryIndex[key]
		assert.That(found, "a source key names a parsed exercise")
		entries = append(entries, index)
		labels = append(labels, keyLabel(key))
		labelsPolish = append(labelsPolish, keyLabel(pairs[key]))
	}
	needs := item.needs
	if needs == nil {
		needs = []string{}
	}
	return jsonExercise{
		ID: item.id, Step: position + 1, Section: int(item.section), Name: item.name, Title: item.title,
		Kind: uint8(item.origin()), Lecture: item.lecture, Needs: needs, Missing: item.missing,
		Up: up, Down: down, Done: view.done[position], Entries: entries, Labels: labels,
		NamePl: namesPolish.Replace(item.name), TitlePl: titlePolish(item.id), MissingPl: missingPolish[item.id],
		LabelsPl: labelsPolish,
	}
}

func keyLabel(key string) string {
	assert.That(strings.Contains(key, "/"), "a key names its file and its exercise")
	label := strings.SplitN(strings.SplitN(key, "/", 2)[1], "#", 2)[0]
	assert.That(label != "", "a key names an exercise")
	return label
}

func titlePolish(id string) string {
	if title, found := titlesPolish[id]; found {
		return title
	}
	title, found := titlesPolishCombinatorics[id]
	assert.That(found, "every exercise has a Polish title")
	return title
}

func sectionData(view atlas, which section) jsonSection {
	drawing := view.graphs[which]
	assert.That(len(drawing.nodes) > 0, "a section has boxes")
	nodes := make([]jsonNodeBox, 0, len(drawing.nodes))
	for _, box := range drawing.nodes {
		nodes = append(nodes, jsonNodeBox{
			ID: view.exercises[box.exercise].id, X: box.x, Y: box.y, External: box.external,
		})
	}
	edges := make([]jsonEdge, 0, len(drawing.edges))
	for _, line := range drawing.edges {
		edges = append(edges, jsonEdge{From: line.from, To: line.to})
	}
	assert.That(len(edges) == len(drawing.edges), "every edge is in the data")
	return jsonSection{
		Title: which.title(), Short: which.short(), TitlePl: which.titlePolish(), ShortPl: which.shortPolish(),
		Counts: view.originCounts(which), Width: canvasWidth, Height: drawing.height, Nodes: nodes, Edges: edges,
	}
}

func polishCheck(exercises []exercise) error {
	assert.That(len(exercises) > 0, "Polish names are checked for a catalog")
	for _, item := range exercises {
		title, found := titlesPolish[item.id]
		if !found {
			title, found = titlesPolishCombinatorics[item.id]
		}
		if !found {
			return fmt.Errorf("exercise %s has no Polish title", item.id)
		}
		texts := []string{title, namesPolish.Replace(item.name), missingPolish[item.id]}
		if err := textsCheck(item.id, texts, []int{titleRunesMax, nameRunesMax, textRunesMax}); err != nil {
			return err
		}
		if (item.missing == "") != (missingPolish[item.id] == "") {
			return fmt.Errorf("exercise %s explains what is missing in only one language", item.id)
		}
	}
	return nil
}
