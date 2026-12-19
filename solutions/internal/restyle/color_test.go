package restyle_test

import (
	"math"
	"testing"

	"github.com/Piechutowski/discreat-math/solutions/internal/restyle"
)

func colorDistance(left restyle.Color, right restyle.Color) float64 {
	return math.Abs(left.Red-right.Red) + math.Abs(left.Green-right.Green) + math.Abs(left.Blue-right.Blue)
}

func luminance(color restyle.Color) float64 {
	return 0.2126*color.Red + 0.7152*color.Green + 0.0722*color.Blue
}

func TestWhiteBecomesThePageAndBlackBecomesTheText(t *testing.T) {
	white := restyle.Color{Red: 1, Green: 1, Blue: 1}
	black := restyle.Color{}
	if distance := colorDistance(restyle.ColorMap(white, restyle.RoleImage), restyle.PageColor); distance > 0.02 {
		t.Fatalf("white maps %v away from the page colour", distance)
	}
	if distance := colorDistance(restyle.ColorMap(black, restyle.RoleText), restyle.TextColor); distance > 0.02 {
		t.Fatalf("black text maps %v away from the text colour", distance)
	}
}

func TestEveryMappedColourStaysInGamutAndTextStaysReadable(t *testing.T) {
	steps := 9
	for red := range steps {
		for green := range steps {
			for blue := range steps {
				color := restyle.Color{
					Red:   float64(red) / float64(steps-1),
					Green: float64(green) / float64(steps-1),
					Blue:  float64(blue) / float64(steps-1),
				}
				for _, role := range []restyle.Role{restyle.RoleImage, restyle.RoleFill, restyle.RoleText} {
					mapped := restyle.ColorMap(color, role)
					for _, channel := range []float64{mapped.Red, mapped.Green, mapped.Blue} {
						if channel < 0 || channel > 1 || math.IsNaN(channel) {
							t.Fatalf("%v in role %d maps out of gamut to %v", color, role, mapped)
						}
					}
				}
				text := restyle.ColorMap(color, restyle.RoleText)
				if luminance(text) < luminance(restyle.PageColor)+0.15 {
					t.Fatalf("%v as text maps to %v, too close to the page", color, text)
				}
			}
		}
	}
}

func TestLighterColoursMapDarker(t *testing.T) {
	previous := math.Inf(1)
	for level := range 11 {
		value := float64(level) / 10
		mapped := restyle.ColorMap(restyle.Color{Red: value, Green: value, Blue: value}, restyle.RoleImage)
		if luminance(mapped) > previous+1e-9 {
			t.Fatalf("grey %v maps lighter than the grey before it", value)
		}
		previous = luminance(mapped)
	}
}
