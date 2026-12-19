package exercisemap

import (
	"github.com/Piechutowski/discreat-math/solutions/internal/markup"
	"github.com/Piechutowski/volt/assert"
)

type jsonInline struct {
	Kind  string    `json:"k"`
	Text  string    `json:"s,omitempty"`
	Style uint8     `json:"st,omitempty"`
	Color uint8     `json:"c,omitempty"`
	Math  *jsonMath `json:"m,omitempty"`
}

type jsonMath struct {
	Display bool       `json:"d,omitempty"`
	Root    int        `json:"r"`
	Nodes   []jsonNode `json:"n"`
}

type jsonNode struct {
	Kind     uint8   `json:"k,omitempty"`
	Class    uint8   `json:"cl,omitempty"`
	Variant  uint8   `json:"v,omitempty"`
	Drawn    uint8   `json:"dr,omitempty"`
	Large    bool    `json:"lg,omitempty"`
	Level    uint8   `json:"lv,omitempty"`
	Mu       int8    `json:"mu,omitempty"`
	Color    uint8   `json:"c,omitempty"`
	Text     string  `json:"t,omitempty"`
	Children []int32 `json:"ch,omitempty"`
	First    int32   `json:"a,omitempty"`
	Second   int32   `json:"b,omitempty"`
	Third    int32   `json:"d,omitempty"`
}

type jsonBlock struct {
	Kind    string           `json:"k"`
	Inlines []jsonInline     `json:"in,omitempty"`
	Math    *jsonMath        `json:"m,omitempty"`
	Rows    [][][]jsonInline `json:"rows,omitempty"`
	Figure  *jsonFigure      `json:"fig,omitempty"`
}

type jsonEntry struct {
	Title     []jsonInline `json:"title"`
	Statement []jsonBlock  `json:"statement"`
	Hint      []jsonBlock  `json:"hint"`
	Solution  []jsonBlock  `json:"solution"`
}

func entryEncode(item markup.Exercise) jsonEntry {
	assert.That(item.Label != "", "an exercise has a label")
	assert.That(len(item.Statement) > 0, "an exercise has a statement")
	return jsonEntry{
		Title:     inlinesEncode(item.Title),
		Statement: blocksEncode(item.Statement),
		Hint:      blocksEncode(item.Hint),
		Solution:  blocksEncode(item.Solution),
	}
}

func blocksEncode(blocks []markup.Block) []jsonBlock {
	encoded := make([]jsonBlock, 0, len(blocks))
	for _, next := range blocks {
		encoded = append(encoded, blockEncode(next))
	}
	assert.That(len(encoded) == len(blocks), "every block is encoded")
	return encoded
}

func blockEncode(next markup.Block) jsonBlock {
	switch block := next.(type) {
	case markup.Paragraph:
		return jsonBlock{Kind: "p", Inlines: inlinesEncode(block.Inlines)}
	case markup.Item:
		return jsonBlock{Kind: "li", Inlines: inlinesEncode(block.Inlines)}
	case markup.Heading:
		return jsonBlock{Kind: "h", Inlines: inlinesEncode(block.Inlines)}
	case markup.Display:
		math := mathEncode(block.Math)
		return jsonBlock{Kind: "math", Math: &math}
	case markup.Table:
		rows := make([][][]jsonInline, 0, len(block.Rows))
		for _, row := range block.Rows {
			cells := make([][]jsonInline, 0, len(row))
			for _, cell := range row {
				cells = append(cells, inlinesEncode(cell))
			}
			rows = append(rows, cells)
		}
		return jsonBlock{Kind: "table", Rows: rows}
	case markup.Figure:
		figure := figureEncode(block)
		return jsonBlock{Kind: "fig", Figure: &figure}
	}
	assert.Fail("unknown block %T", next)
	return jsonBlock{}
}

func inlinesEncode(inlines []markup.Inline) []jsonInline {
	encoded := make([]jsonInline, 0, len(inlines))
	for _, next := range inlines {
		switch inline := next.(type) {
		case markup.Text:
			encoded = append(encoded, jsonInline{
				Kind: "t", Text: inline.Content, Style: uint8(inline.Style), Color: uint8(inline.Color),
			})
		case markup.MathInline:
			math := mathEncode(inline.Math)
			encoded = append(encoded, jsonInline{Kind: "m", Math: &math, Color: uint8(inline.Color)})
		default:
			assert.Fail("unknown inline %T", next)
		}
	}
	assert.That(len(encoded) == len(inlines), "every inline is encoded")
	return encoded
}

func mathEncode(math markup.Math) jsonMath {
	root := math.Root()
	nodes := make([]jsonNode, 0, len(math.Nodes))
	for _, node := range math.Nodes {
		nodes = append(nodes, jsonNode{
			Kind: uint8(node.Kind), Class: uint8(node.Class), Variant: uint8(node.Variant), Drawn: uint8(node.Drawn),
			Large: node.Large, Level: node.Level, Mu: node.Mu, Color: uint8(node.Color), Text: node.Text,
			Children: node.Children,
			First:    node.First + 1, Second: node.Second + 1, Third: node.Third + 1,
		})
	}
	assert.That(len(nodes) == len(math.Nodes), "every math node is encoded")
	assert.That(int(root) < len(nodes), "the root is a node")
	return jsonMath{Display: math.Display, Root: int(root), Nodes: nodes}
}
