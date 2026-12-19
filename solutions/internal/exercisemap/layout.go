package exercisemap

import (
	"slices"
	"sort"

	"github.com/Piechutowski/volt/assert"
)

const (
	nodeWidth    = 210
	nodeHeight   = 54
	columnGap    = 22
	rowGap       = 56
	rowNodesMax  = 6
	canvasMargin = 28
	canvasWidth  = 2*canvasMargin + rowNodesMax*nodeWidth + (rowNodesMax-1)*columnGap
)

type node struct {
	exercise int
	external bool
	x        int
	y        int
}

type edge struct {
	from int
	to   int
}

type graph struct {
	nodes  []node
	edges  []edge
	height int
}

func graphBuild(exercises []exercise, index map[string]int, which section) graph {
	assert.That(which < sectionCount, "the graph is drawn for a known section")
	assert.That(len(index) == len(exercises), "the index covers the catalog")
	members := graphMembers(exercises, which)
	externals := graphExternals(exercises, index, members)
	depths := graphDepths(exercises, index, members)
	layers := graphLayers(members, externals, depths)
	nodes := []node{}
	position := map[int]int{}
	row := 0
	for depth, layer := range layers {
		ordered := layer
		if depth > 0 {
			ordered = layerOrdered(exercises, index, layer, nodes, position)
		}
		placed := layerPlaced(ordered, externals, row)
		for _, next := range placed {
			position[next.exercise] = len(nodes)
			nodes = append(nodes, next)
		}
		row += rowCount(len(layer))
	}
	assert.That(len(nodes) == len(members)+len(externals), "every member and every external is placed once")
	return graph{
		nodes:  nodes,
		edges:  graphEdges(exercises, index, members, position),
		height: 2*canvasMargin + row*nodeHeight + (row-1)*rowGap,
	}
}

func graphMembers(exercises []exercise, which section) []int {
	members := []int{}
	for position, item := range exercises {
		if item.section == which {
			members = append(members, position)
		}
	}
	assert.That(len(members) > 0, "every section holds an exercise")
	assert.That(len(members) <= len(exercises), "members come from the catalog")
	return members
}

func graphExternals(exercises []exercise, index map[string]int, members []int) []int {
	assert.That(len(members) > 0, "externals are found for a section with members")
	which := exercises[members[0]].section
	externals := []int{}
	for _, member := range members {
		for _, need := range exercises[member].needs {
			position := index[need]
			if exercises[position].section != which && !slices.Contains(externals, position) {
				externals = append(externals, position)
			}
		}
	}
	assert.That(len(externals) <= len(exercises), "externals come from the catalog")
	return externals
}

func graphDepths(exercises []exercise, index map[string]int, members []int) map[int]int {
	assert.That(len(members) > 0, "depths are computed for a section with members")
	which := exercises[members[0]].section
	depths := map[int]int{}
	for _, member := range members {
		depth := 0
		for _, need := range exercises[member].needs {
			position := index[need]
			assert.That(position < member, "an exercise needs only earlier exercises")
			if exercises[position].section == which {
				depth = max(depth, depths[position]+1)
			} else {
				depth = max(depth, 1)
			}
		}
		depths[member] = depth
	}
	assert.That(len(depths) == len(members), "every member has a depth")
	return depths
}

func graphLayers(members []int, externals []int, depths map[int]int) [][]int {
	assert.That(len(depths) == len(members), "every member has a depth")
	deepest := 0
	for _, member := range members {
		deepest = max(deepest, depths[member])
	}
	assert.That(deepest < len(members), "a layer is never deeper than the section is long")
	layers := make([][]int, deepest+1)
	for _, member := range members {
		layers[depths[member]] = append(layers[depths[member]], member)
	}
	layers[0] = append(layers[0], externals...)
	return layers
}

func layerOrdered(exercises []exercise, index map[string]int, layer []int, nodes []node, position map[int]int) []int {
	assert.That(len(layer) > 0, "a layer holds an exercise")
	ordered := slices.Clone(layer)
	centre := map[int]float64{}
	for _, member := range layer {
		total := 0.0
		for _, need := range exercises[member].needs {
			placed, found := position[index[need]]
			assert.That(found, "a need is placed before the exercise that needs it")
			total += float64(nodes[placed].x)
		}
		if len(exercises[member].needs) > 0 {
			centre[member] = total / float64(len(exercises[member].needs))
		}
	}
	if len(centre) == len(layer) {
		sort.SliceStable(ordered, func(first int, second int) bool {
			return centre[ordered[first]] < centre[ordered[second]]
		})
	}
	assert.That(len(ordered) == len(layer), "ordering keeps every exercise of the layer")
	return ordered
}

func layerPlaced(ordered []int, externals []int, rowFirst int) []node {
	assert.That(len(ordered) > 0, "a layer holds an exercise")
	assert.That(rowFirst >= 0, "rows are counted from zero")
	placed := []node{}
	for start := 0; start < len(ordered); start += rowNodesMax {
		end := min(start+rowNodesMax, len(ordered))
		count := end - start
		left := (canvasWidth - count*nodeWidth - (count-1)*columnGap) / 2
		row := rowFirst + start/rowNodesMax
		for offset, member := range ordered[start:end] {
			placed = append(placed, node{
				exercise: member,
				external: slices.Contains(externals, member),
				x:        left + offset*(nodeWidth+columnGap),
				y:        canvasMargin + row*(nodeHeight+rowGap),
			})
		}
	}
	assert.That(len(placed) == len(ordered), "every exercise of the layer is placed")
	return placed
}

func rowCount(layerLength int) int {
	assert.That(layerLength > 0, "a layer holds an exercise")
	rows := (layerLength + rowNodesMax - 1) / rowNodesMax
	assert.That(rows*rowNodesMax >= layerLength, "the rows hold the whole layer")
	return rows
}

func graphEdges(exercises []exercise, index map[string]int, members []int, position map[int]int) []edge {
	assert.That(len(members) > 0, "edges are drawn for a section with members")
	edges := []edge{}
	for _, member := range members {
		for _, need := range exercises[member].needs {
			from, found := position[index[need]]
			assert.That(found, "every need is placed")
			edges = append(edges, edge{from: from, to: position[member]})
		}
	}
	assert.That(len(edges) <= len(members)*needsMax, "edges are bounded by the needs")
	return edges
}
