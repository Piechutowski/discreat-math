package layout

import (
	"fmt"

	"github.com/Piechutowski/discreat-math/solutions/internal/draw"
	"github.com/Piechutowski/volt/assert"
)

const (
	pageCountMax        = 2000
	continuationOverlap = 4.0
)

type pendingLink struct {
	page   int
	link   draw.Link
	target int
}

type fragment struct {
	page   int
	id     int
	kind   containerKind
	top    float64
	bottom float64
}

type anchorPosition struct {
	page int
	y    float64
}

type paged struct {
	pages   [][]draw.Op
	headers []header
	anchors map[int]anchorPosition
	links   []pendingLink
}

func rowsPaginate(rows []row) (paged, error) {
	assert.That(len(rows) > 0, "pagination needs rows")
	contentHeight := pageHeight - marginTop - marginBottom
	result := paged{pages: [][]draw.Op{nil}, headers: []header{rows[0].header}, anchors: map[int]anchorPosition{}}
	fragments := []fragment{}
	cursor := 0.0
	for index, current := range rows {
		height := current.ascent + current.descent
		if height > contentHeight {
			return paged{}, fmt.Errorf("element ma %.0f pt wysokości i nie mieści się na stronie", height)
		}
		spaceBefore := current.spaceBefore
		if cursor == 0 {
			spaceBefore = 0
		}
		overflow := cursor+spaceBefore+chainHeight(rows, index) > contentHeight
		if cursor > 0 && (current.breakBefore || overflow) {
			if len(result.pages) >= pageCountMax {
				return paged{}, fmt.Errorf("dokument przekracza %d stron", pageCountMax)
			}
			result.pages = append(result.pages, nil)
			result.headers = append(result.headers, current.header)
			cursor = 0
			spaceBefore = 0
		}
		page := len(result.pages) - 1
		top := pageHeight - marginTop - cursor - spaceBefore
		baseline := top - current.ascent
		result.pages[page] = append(result.pages[page], draw.OpsTranslate(current.ops, 0, baseline)...)
		result.links = append(result.links, linksPlace(current.links, page, baseline)...)
		if current.anchor != anchorNone {
			result.anchors[current.anchor] = anchorPosition{page: page, y: top + exerciseGap/2}
		}
		if current.container != containerNone {
			fragments = fragmentExtend(fragments, page, current, top, top-height)
		}
		cursor += spaceBefore + height
	}
	for page := range result.pages {
		result.pages[page] = append(fragmentsDraw(fragments, page), result.pages[page]...)
	}
	assert.That(len(result.headers) == len(result.pages), "every page has a header")
	return result, nil
}

func chainHeight(rows []row, index int) float64 {
	assert.That(index >= 0, "a chain starts at a row")
	assert.That(index < len(rows), "a chain starts inside the rows")
	height := rows[index].ascent + rows[index].descent
	next := index + 1
	for step := 0; step < keepChainMax && next < len(rows) && rows[next-1].keepWithNext; step++ {
		height += rows[next].spaceBefore + rows[next].ascent + rows[next].descent
		next++
	}
	return height
}

func linksPlace(links []rowLink, page int, baseline float64) []pendingLink {
	assert.That(page >= 0, "links belong to a page")
	placed := make([]pendingLink, 0, len(links))
	for _, link := range links {
		rect := draw.Link{X: link.x, Y: baseline - link.descent, Width: link.width, Height: link.ascent + link.descent}
		placed = append(placed, pendingLink{page: page, link: rect, target: link.target})
	}
	assert.That(len(placed) == len(links), "every link is placed")
	return placed
}

func fragmentExtend(fragments []fragment, page int, current row, top float64, bottom float64) []fragment {
	assert.That(top > bottom || current.ascent+current.descent == 0, "a row has height")
	assert.That(current.containerID > 0, "a contained row knows its container")
	extended := append(fragments[:len(fragments):len(fragments)], fragment{})
	last := len(fragments) - 1
	if last >= 0 && fragments[last].id == current.containerID && fragments[last].page == page {
		extended = extended[:len(fragments)]
		extended[last].bottom = bottom
		return extended
	}
	continued := last >= 0 && fragments[last].id == current.containerID
	if continued {
		top += continuationOverlap
	}
	extended[len(fragments)] = fragment{
		page:   page,
		id:     current.containerID,
		kind:   current.container,
		top:    top,
		bottom: bottom,
	}
	return extended
}

func fragmentsDraw(fragments []fragment, page int) []draw.Op {
	ops := []draw.Op{}
	for _, part := range fragments {
		if part.page != page {
			continue
		}
		assert.That(part.top >= part.bottom, "a fragment has height")
		background, bar := containerRoles(part.kind)
		height := part.top - part.bottom
		ops = append(ops,
			draw.RectOp{X: marginLeft, Y: part.bottom, Width: textWidth, Height: height, Role: background},
			draw.RectOp{X: marginLeft, Y: part.bottom, Width: containerBar, Height: height, Role: bar},
		)
	}
	return ops
}
