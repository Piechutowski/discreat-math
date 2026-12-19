package restyle

import (
	"math"

	"github.com/Piechutowski/discreat-math/solutions/internal/content"
	"github.com/Piechutowski/discreat-math/solutions/internal/pdfobject"
	"github.com/Piechutowski/volt/assert"
)

const (
	lineDriftMax    = 0.5
	gapBackMax      = 0.5
	gapJoinedMax    = 0.08
	gapSpaceMax     = 0.8
	anchorGapMin    = 0.3
	justifySpaceMin = 0.3
	justifyExtraMax = 1.0
	fitRatioMin     = 0.92
	directionDotMin = 0.999
	lengthMin       = 1e-9
)

type gapKind uint8

const (
	gapJoined gapKind = iota
	gapSpace
	gapAnchor
)

type wordFrame struct {
	along    float64
	across   float64
	unitX    float64
	unitY    float64
	length   float64
	emAlong  float64
	emAcross float64
}

type wordPlacement struct {
	shift float64
	ratio float64
}

func frameOf(word placedWord) wordFrame {
	page := word.position.multiplied(word.ctm)
	length := math.Hypot(page[0], page[1])
	if !(length >= lengthMin) || math.IsInf(length, 0) {
		return wordFrame{}
	}
	unitX, unitY := page[0]/length, page[1]/length
	size := math.Abs(word.sizeOriginal)
	frame := wordFrame{
		along:    page[4]*unitX + page[5]*unitY,
		across:   page[5]*unitX - page[4]*unitY,
		unitX:    unitX,
		unitY:    unitY,
		length:   length,
		emAlong:  size * length,
		emAcross: size * math.Hypot(page[2], page[3]),
	}
	assert.That(frame.length > 0, "a placed frame has a length")
	return frame
}

func originalEnd(word placedWord, frame wordFrame) float64 {
	return frame.along + word.originalWidth*frame.length
}

func gapOf(words []placedWord, frames []wordFrame, index int) (gapKind, float64) {
	assert.That(index > 0 && index < len(words), "a gap lies between two words")
	gap := frames[index].along - originalEnd(words[index-1], frames[index-1])
	em := max(frames[index-1].emAlong, frames[index].emAlong)
	switch {
	case gap < gapJoinedMax*em:
		return gapJoined, gap
	case gap < gapSpaceMax*em:
		return gapSpace, gap
	}
	return gapAnchor, gap
}

func lineEnd(words []placedWord, frames []wordFrame, first int) int {
	assert.That(first < len(words), "a line starts at a word")
	if frames[first].length == 0 {
		return first + 1
	}
	for index := first + 1; index < len(words); index++ {
		previous, current := frames[index-1], frames[index]
		if current.length == 0 || current.unitX*previous.unitX+current.unitY*previous.unitY < directionDotMin {
			return index
		}
		if math.Abs(current.across-frames[first].across) > lineDriftMax*max(frames[first].emAcross, current.emAcross) {
			return index
		}
		gap := current.along - originalEnd(words[index-1], previous)
		if !(gap >= -gapBackMax*max(previous.emAlong, current.emAlong)) {
			return index
		}
	}
	return len(words)
}

func wordsPlace(words []placedWord) []wordPlacement {
	frames := make([]wordFrame, 0, len(words))
	for _, word := range words {
		frames = append(frames, frameOf(word))
	}
	placements := make([]wordPlacement, 0, len(words))
	first := 0
	for steps := 0; steps < len(words) && first < len(words); steps++ {
		last := lineEnd(words, frames, first)
		assert.That(last > first, "a line holds a word")
		placements = append(placements, linePlace(words[first:last], frames[first:last])...)
		first = last
	}
	assert.That(len(placements) == len(words), "every word is placed")
	return placements
}

func spaceAfter(word placedWord, frame wordFrame, ratio float64) float64 {
	if word.fitted {
		return word.spaceWidth * ratio * frame.length
	}
	return word.spaceWidth * frame.length
}

func runEnd(words []placedWord, frames []wordFrame, first int) int {
	for index := first + 1; index < len(words); index++ {
		if kind, _ := gapOf(words, frames, index); kind == gapAnchor {
			return index
		}
	}
	return len(words)
}

func linePlace(words []placedWord, frames []wordFrame) []wordPlacement {
	placements := make([]wordPlacement, 0, len(words))
	cursor := frames[0].along
	first := 0
	for steps := 0; steps < len(words) && first < len(words); steps++ {
		last := runEnd(words, frames, first)
		start := frames[first].along
		if first > 0 {
			start = max(start, cursor+spaceAfter(words[first-1], frames[first-1], placements[first-1].ratio))
		}
		limit := originalEnd(words[last-1], frames[last-1])
		if last < len(words) {
			limit = frames[last].along - anchorGapMin*frames[last].emAlong
		}
		scaled, fixed := runMeasure(words[first:last], frames[first:last])
		ratio := 1.0
		if scaled > 0 {
			ratio = min(max((limit-start-fixed)/scaled, fitRatioMin), 1)
		}
		extra := 0.0
		if last == len(words) {
			extra = justifyExtra(words[first:last], frames[first:last], limit-start-scaled*ratio-fixed)
		}
		run, end := runPlace(words[first:last], frames[first:last], start, ratio, extra)
		placements = append(placements, run...)
		cursor = end
		first = last
	}
	assert.That(len(placements) == len(words), "every word of a line is placed")
	return placements
}

func runMeasure(words []placedWord, frames []wordFrame) (float64, float64) {
	scaled, fixed := 0.0, 0.0
	for index, word := range words {
		scaled += word.glyphWidth * frames[index].length
		fixed += word.fixedWidth * frames[index].length
		if index == 0 {
			continue
		}
		kind, gap := gapOf(words, frames, index)
		switch {
		case kind == gapJoined:
			fixed += min(gap, 0)
		case words[index-1].fitted:
			scaled += spaceAfter(words[index-1], frames[index-1], 1)
		default:
			fixed += spaceAfter(words[index-1], frames[index-1], 1)
		}
	}
	return scaled, fixed
}

func justifyExtra(words []placedWord, frames []wordFrame, leftover float64) float64 {
	spaces, spread := 0, 0.0
	for index := 1; index < len(words); index++ {
		if kind, gap := gapOf(words, frames, index); kind == gapSpace {
			spaces++
			spread += gap / max(frames[index-1].emAlong, lengthMin)
		}
	}
	if spaces == 0 || !(leftover > 0) || spread/float64(spaces) < justifySpaceMin {
		return 0
	}
	extra := min(leftover/float64(spaces), justifyExtraMax*frames[0].emAlong)
	assert.That(extra >= 0, "justification only widens spaces")
	return extra
}

func runPlace(
	words []placedWord, frames []wordFrame, start float64, ratio float64, extra float64,
) ([]wordPlacement, float64) {
	placements := make([]wordPlacement, 0, len(words))
	cursor := start
	for index, word := range words {
		if index > 0 {
			kind, gap := gapOf(words, frames, index)
			if kind == gapJoined {
				cursor += min(gap, 0)
			} else {
				cursor += spaceAfter(words[index-1], frames[index-1], placements[index-1].ratio) + extra
			}
		}
		wordRatio := 1.0
		if word.fitted {
			wordRatio = ratio
		}
		shift := 0.0
		if frames[index].length > 0 {
			shift = (cursor - frames[index].along) / frames[index].length
		}
		placements = append(placements, wordPlacement{shift: shift, ratio: wordRatio})
		cursor += (word.glyphWidth*wordRatio + word.fixedWidth) * frames[index].length
	}
	assert.That(len(placements) == len(words), "every word of a run is placed")
	return placements, cursor
}

func wordsExpand(operations []content.Operation, words []placedWord, placements []wordPlacement) []content.Operation {
	assert.That(len(words) == len(placements), "every word has a placement")
	expanded := make([]content.Operation, 0, len(operations)+7*len(words))
	for _, operation := range operations {
		if operation.Operator != wordOperator {
			expanded = append(expanded, operation)
			continue
		}
		index, ok := operation.Operands[0].(pdfobject.Integer)
		assert.That(ok && index >= 0 && int(index) < len(words), "a word mark names a word")
		word, placement := words[index], placements[index]
		text := textState{size: word.size * placement.ratio, charSpacing: word.charSpacing}
		position := word.position.translated(placement.shift, 0)
		expanded = append(expanded, textSetOperations(position, text, word.font, word.scale, word.wordSpacing,
			word.rise)...)
		expanded = append(expanded, content.Operation{Operator: "TJ", Operands: []pdfobject.Object{word.show}})
	}
	return expanded
}
