package exercisemap

import (
	"strconv"
	"strings"

	"github.com/Piechutowski/volt/assert"
)

type Pages struct {
	HTML     string
	Markdown string
}

type atlas struct {
	exercises []exercise
	index     map[string]int
	graphs    []graph
	links     chains
	done      map[int]bool
}

type Input struct {
	Progress      string
	Content       []ContentFile
	ContentPolish []ContentFile
	Theory        []ContentFile
	TheoryPolish  []ContentFile
	Script        string
	Style         string
}

func PagesBuild(input Input) (Pages, error) {
	view, parsed, err := atlasBuild(input)
	if err != nil {
		return Pages{}, err
	}
	links := sourcesAll()
	page, err := pageHTML(dataBuild(view, parsed, links), input.Script, input.Style)
	if err != nil {
		return Pages{}, err
	}
	pages := Pages{HTML: page, Markdown: pageMarkdown(view)}
	assert.That(strings.HasPrefix(pages.HTML, "<!DOCTYPE html>"), "the HTML page starts with its doctype")
	assert.That(strings.HasPrefix(pages.Markdown, "# "), "the Markdown page starts with its title")
	return pages, nil
}

func atlasBuild(input Input) (atlas, texts, error) {
	exercises := catalogBuild(stages)
	index, err := catalogCheck(exercises)
	if err != nil {
		return atlas{}, texts{}, err
	}
	if err := polishCheck(exercises); err != nil {
		return atlas{}, texts{}, err
	}
	done, err := progressParse(input.Progress, index)
	if err != nil {
		return atlas{}, texts{}, err
	}
	parsed, err := textsParse(input)
	if err != nil {
		return atlas{}, texts{}, err
	}
	if err := sourcesCheck(exercises, parsed.english, sourcesAll()); err != nil {
		return atlas{}, texts{}, err
	}
	topicIndex, err := theoryCheck(exercises, parsed.topics, theoryLinksAll())
	if err != nil {
		return atlas{}, texts{}, err
	}
	parsed.topicIndex = topicIndex
	graphs := make([]graph, sectionCount)
	for which := range sectionCount {
		graphs[which] = graphBuild(exercises, index, which)
	}
	view := atlas{exercises: exercises, index: index, graphs: graphs, links: chainsBuild(exercises, index), done: done}
	assert.That(len(view.graphs) == int(sectionCount), "every section has a graph")
	return view, parsed, nil
}

func textsParse(input Input) (texts, error) {
	english, err := contentParse(input.Content)
	if err != nil {
		return texts{}, err
	}
	polish, err := contentParse(input.ContentPolish)
	if err != nil {
		return texts{}, err
	}
	pairs, err := contentPaired(english, polish)
	if err != nil {
		return texts{}, err
	}
	assert.That(len(pairs) == len(english.keys), "every English text has its Polish counterpart")
	topics, err := theoryParse(input.Theory)
	if err != nil {
		return texts{}, err
	}
	topicsPolish, err := theoryParse(input.TheoryPolish)
	if err != nil {
		return texts{}, err
	}
	if err := theoryPaired(topics, topicsPolish); err != nil {
		return texts{}, err
	}
	return texts{english: english, polish: polish, pairs: pairs, topics: topics, topicsPolish: topicsPolish}, nil
}

func (which section) title() string {
	switch which {
	case sectionPropositional:
		return "Propositional calculus"
	case sectionPredicate:
		return "Predicate calculus"
	case sectionProof:
		return "Proof methods and induction"
	case sectionRecurrence:
		return "Recurrences"
	case sectionCombinatorics:
		return "Combinatorics"
	case sectionRelations:
		return "Relations"
	case sectionMock:
		return "Mock test"
	}
	assert.Fail("unknown section %d", which)
	return ""
}

func (which section) short() string {
	switch which {
	case sectionPropositional:
		return "Prop"
	case sectionPredicate:
		return "Pred"
	case sectionProof:
		return "Proof"
	case sectionRecurrence:
		return "Rec"
	case sectionCombinatorics:
		return "Comb"
	case sectionRelations:
		return "Rel"
	case sectionMock:
		return "Mock"
	}
	assert.Fail("unknown section %d", which)
	return ""
}

func (kind origin) label() string {
	switch kind {
	case originLecture:
		return "Lecture only"
	case originMixed:
		return "Builds on exercises"
	case originOutside:
		return "Needs more than the lectures"
	}
	assert.Fail("unknown origin %d", kind)
	return ""
}

func (view atlas) needLabel(need string, which section) string {
	position, found := view.index[need]
	assert.That(found, "a need names an exercise of the catalog")
	assert.That(which < sectionCount, "the label is written for a known section")
	item := view.exercises[position]
	if item.section == which {
		return item.name
	} else {
		return item.section.short() + " " + item.name
	}
}

func (view atlas) needsLabel(item exercise) string {
	assert.That(len(item.needs) <= needsMax, "an exercise has few needs")
	labels := []string{}
	for _, need := range item.needs {
		labels = append(labels, view.needLabel(need, item.section)+" (step "+view.stepOf(need)+")")
	}
	assert.That(len(labels) == len(item.needs), "every need gets a label")
	return strings.Join(labels, ", ")
}

func (view atlas) stepOf(id string) string {
	position, found := view.index[id]
	assert.That(found, "a step is asked for an exercise of the catalog")
	assert.That(position < len(view.exercises), "the position lies in the catalog")
	return strconv.Itoa(position + 1)
}

func (view atlas) originCounts(which section) [3]int {
	assert.That(which <= sectionCount, "the counts are asked for a section or for all of them")
	counts := [3]int{}
	for _, item := range view.exercises {
		if which == sectionCount || item.section == which {
			counts[item.origin()]++
		}
	}
	assert.That(counts[0]+counts[1]+counts[2] <= len(view.exercises), "every exercise is counted once")
	return counts
}
