package exercisemap

import (
	"fmt"

	"github.com/Piechutowski/discreat-math/solutions/internal/markup"
	"github.com/Piechutowski/volt/assert"
)

const topicsPerFileMax = 32

var theoryFileSections = [sectionMock]section{
	sectionPropositional, sectionPredicate, sectionRecurrence, sectionProof, sectionCombinatorics, sectionRelations,
}

type topic struct {
	key     string
	label   string
	section section
	blocks  []markup.Block
}

type jsonTopic struct {
	Section int         `json:"sec"`
	Title   string      `json:"title"`
	TitlePl string      `json:"titlePl"`
	Body    []jsonBlock `json:"body"`
	BodyPl  []jsonBlock `json:"bodyPl"`
}

func theoryParse(files []ContentFile) ([]topic, error) {
	if len(files) != int(sectionMock) {
		return nil, fmt.Errorf("%d theory files are given, one per section is %d", len(files), int(sectionMock))
	}
	topics := []topic{}
	for index, file := range files {
		document, err := markup.ParseTheory(file.Text)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file.Name, err)
		}
		if len(document.Chapters) != 1 {
			return nil, fmt.Errorf("%s holds %d chapters, one is expected", file.Name, len(document.Chapters))
		}
		found, err := topicsSplit(file.Name, theoryFileSections[index], document.Chapters[0].Intro)
		if err != nil {
			return nil, err
		}
		topics = append(topics, found...)
	}
	assert.That(len(topics) >= len(files), "every theory file has a topic")
	return topics, nil
}

func topicsSplit(name string, which section, blocks []markup.Block) ([]topic, error) {
	assert.That(name != "", "a theory file has a name")
	assert.That(which < sectionMock, "theory belongs to a section with lectures")
	topics := []topic{}
	for _, next := range blocks {
		heading, isHeading := next.(markup.Heading)
		if isHeading {
			topics = append(topics, topic{key: name + "/" + heading.Label, label: heading.Label, section: which})
			continue
		}
		if len(topics) == 0 {
			return nil, fmt.Errorf("%s has text before its first topic heading", name)
		}
		last := len(topics) - 1
		topics[last].blocks = append(topics[last].blocks, next)
	}
	if len(topics) == 0 || len(topics) > topicsPerFileMax {
		return nil, fmt.Errorf("%s holds %d topics", name, len(topics))
	}
	for _, found := range topics {
		if len(found.blocks) == 0 {
			return nil, fmt.Errorf("%s: the topic %q is empty", name, found.label)
		}
	}
	return topics, nil
}

func theoryPaired(english []topic, polish []topic) error {
	assert.That(len(english) > 0, "there is English theory")
	if len(english) != len(polish) {
		return fmt.Errorf("%d English and %d Polish theory topics", len(english), len(polish))
	}
	for index, found := range english {
		if polish[index].section != found.section {
			return fmt.Errorf("the topic %q has no Polish counterpart in its section", found.label)
		}
	}
	return nil
}

func theoryCheck(exercises []exercise, topics []topic, links map[string][]string) (map[string]int, error) {
	assert.That(len(exercises) > 0, "theory is checked for a catalog")
	index := map[string]int{}
	for position, found := range topics {
		if _, twice := index[found.key]; twice {
			return nil, fmt.Errorf("the topic %s appears twice", found.key)
		}
		index[found.key] = position
	}
	used := map[string]bool{}
	for _, item := range exercises {
		keys := links[item.id]
		if len(keys) == 0 {
			return nil, fmt.Errorf("exercise %s names no theory topic", item.id)
		}
		own := item.section == sectionMock
		for _, key := range keys {
			position, found := index[key]
			if !found {
				return nil, fmt.Errorf("exercise %s names the topic %q, which is not in the theory files", item.id, key)
			}
			own = own || topics[position].section == item.section
			used[key] = true
		}
		if !own {
			return nil, fmt.Errorf("exercise %s names no topic of its own section", item.id)
		}
	}
	for _, found := range topics {
		if !used[found.key] {
			return nil, fmt.Errorf("the topic %s is needed by no exercise", found.key)
		}
	}
	assert.That(len(used) == len(topics), "every topic is needed")
	return index, nil
}

func topicsEncode(english []topic, polish []topic) []jsonTopic {
	assert.That(len(english) == len(polish), "both languages hold every topic")
	encoded := make([]jsonTopic, 0, len(english))
	for index, found := range english {
		encoded = append(encoded, jsonTopic{
			Section: int(found.section), Title: found.label, TitlePl: polish[index].label,
			Body: blocksEncode(found.blocks), BodyPl: blocksEncode(polish[index].blocks),
		})
	}
	assert.That(len(encoded) == len(english), "every topic is encoded")
	return encoded
}
