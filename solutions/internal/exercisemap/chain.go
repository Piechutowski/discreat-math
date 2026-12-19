package exercisemap

import (
	"github.com/Piechutowski/volt/assert"
)

type chains struct {
	ancestors   [][]bool
	descendants [][]bool
	dependents  [][]int
}

func chainsBuild(exercises []exercise, index map[string]int) chains {
	assert.That(len(exercises) > 0, "chains are built over a catalog")
	assert.That(len(index) == len(exercises), "the index covers the catalog")
	count := len(exercises)
	ancestors := make([][]bool, count)
	dependents := make([][]int, count)
	for position, item := range exercises {
		ancestors[position] = make([]bool, count)
		for _, need := range item.needs {
			from := index[need]
			assert.That(from < position, "an exercise needs only earlier exercises")
			ancestors[position][from] = true
			for other, isAncestor := range ancestors[from] {
				if isAncestor {
					ancestors[position][other] = true
				}
			}
			dependents[from] = append(dependents[from], position)
		}
	}
	descendants := make([][]bool, count)
	for position := count - 1; position >= 0; position-- {
		descendants[position] = make([]bool, count)
		for _, next := range dependents[position] {
			assert.That(next > position, "an exercise leads only to later exercises")
			descendants[position][next] = true
			for other, isDescendant := range descendants[next] {
				if isDescendant {
					descendants[position][other] = true
				}
			}
		}
	}
	return chains{ancestors: ancestors, descendants: descendants, dependents: dependents}
}

func (links chains) nodeMembers(position int) []int {
	assert.That(position >= 0, "the position is in the catalog")
	assert.That(position < len(links.ancestors), "the position is in the catalog")
	members := []int{}
	for other := range links.ancestors {
		if other == position || links.ancestors[position][other] || links.descendants[position][other] {
			members = append(members, other)
		}
	}
	assert.That(len(members) > 0, "an exercise belongs to its own chain")
	return members
}

func (links chains) edgeMembers(from int, to int) []int {
	assert.That(from < to, "an edge runs from an earlier exercise to a later one")
	assert.That(links.descendants[from][to], "the edge joins an exercise to one that builds on it")
	members := []int{}
	for other := range links.ancestors {
		upstream := other == from || links.ancestors[from][other]
		downstream := other == to || links.descendants[to][other]
		if upstream || downstream {
			members = append(members, other)
		}
	}
	assert.That(len(members) >= 2, "an edge belongs to the chains of both its ends")
	return members
}
