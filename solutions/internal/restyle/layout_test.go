package restyle

import (
	"math"
	"testing"
)

func layoutWord(x float64, y float64, glyphWidth float64, originalWidth float64) placedWord {
	return placedWord{
		position: matrix{1, 0, 0, 1, x, y}, ctm: matrix{1, 0, 0, 1, 0, 0}, size: 8.2, sizeOriginal: 10,
		fitted: true, scale: 1, glyphWidth: glyphWidth, originalWidth: originalWidth, spaceWidth: 2,
	}
}

func TestLayoutFlowsWordsWithNaturalSpacesAndKeepsTabStops(t *testing.T) {
	words := []placedWord{
		layoutWord(20, 50, 12, 15),
		layoutWord(40, 50, 8, 10),
		layoutWord(100, 50, 6, 6),
		layoutWord(20, 30, 6, 6),
	}
	placements := wordsPlace(words)
	shifts := []float64{0, -6, 0, 0}
	for index, placement := range placements {
		if math.Abs(placement.shift-shifts[index]) > 1e-9 || placement.ratio != 1 {
			t.Fatalf("word %d moved by %v at size ratio %v, want %v at ratio 1",
				index, placement.shift, placement.ratio, shifts[index])
		}
	}
}

func TestLayoutShrinksTheSizeOfAWordThatOverflowsItsLine(t *testing.T) {
	placements := wordsPlace([]placedWord{layoutWord(20, 10, 10.5, 10)})
	if math.Abs(placements[0].ratio-10/10.5) > 1e-9 || placements[0].shift != 0 {
		t.Fatalf("the word has ratio %v and shift %v, want ratio %v in place",
			placements[0].ratio, placements[0].shift, 10/10.5)
	}
}
