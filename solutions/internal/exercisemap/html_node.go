package exercisemap

import (
	"strings"

	"github.com/Piechutowski/volt/assert"
)

func dataBuild(view atlas, parsed content, links map[string][]string) jsonData {
	assert.That(len(view.exercises) > 0, "the data holds exercises")
	assert.That(len(parsed.keys) > 0, "the data holds exercise texts")
	entryIndex := map[string]int{}
	entries := make([]jsonEntry, 0, len(parsed.keys))
	for position, key := range parsed.keys {
		entryIndex[key] = position
		entries = append(entries, entryEncode(parsed.entries[key]))
	}
	exercises := make([]jsonExercise, 0, len(view.exercises))
	for position, item := range view.exercises {
		exercises = append(exercises, exerciseData(view, position, links[item.id], entryIndex))
	}
	sections := make([]jsonSection, 0, int(sectionCount))
	for which := range sectionCount {
		sections = append(sections, sectionData(view, which))
	}
	data := jsonData{
		Exercises: exercises, Entries: entries, Sections: sections, Stages: stageLines(),
		Counts: view.originCounts(sectionCount), NodeWidth: nodeWidth, NodeHeight: nodeHeight,
	}
	assert.That(len(data.Exercises) == len(view.exercises), "every exercise is in the data")
	return data
}

func exerciseData(view atlas, position int, keys []string, entryIndex map[string]int) jsonExercise {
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
	entries, labels := []int{}, []string{}
	for _, key := range keys {
		index, found := entryIndex[key]
		assert.That(found, "a source key names a parsed exercise")
		entries = append(entries, index)
		labels = append(labels, strings.SplitN(strings.SplitN(key, "/", 2)[1], "#", 2)[0])
	}
	needs := item.needs
	if needs == nil {
		needs = []string{}
	}
	return jsonExercise{
		ID: item.id, Step: position + 1, Section: int(item.section), Name: item.name, Title: item.title,
		Kind: uint8(item.origin()), Lecture: item.lecture, Needs: needs, Missing: item.missing,
		Up: up, Down: down, Done: view.done[position], Entries: entries, Labels: labels,
	}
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
		Title: which.title(), Short: which.short(), Counts: view.originCounts(which),
		Width: canvasWidth, Height: drawing.height, Nodes: nodes, Edges: edges,
	}
}
