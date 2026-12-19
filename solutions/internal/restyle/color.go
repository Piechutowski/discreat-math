package restyle

import (
	"math"

	"github.com/Piechutowski/discreat-math/solutions/internal/draw"
	"github.com/Piechutowski/volt/assert"
)

const (
	chromaThreshold        = 0.04
	fillChromaLightnessMin = 0.36
	textChromaLightnessMin = 0.78
	textGreyLightnessMin   = 0.6
	gamutSteps             = 24
	gamutEpsilon           = 1e-6
)

type Color struct {
	Red   float64
	Green float64
	Blue  float64
}

type lab struct {
	lightness float64
	a         float64
	b         float64
}

type Role uint8

const (
	RoleImage Role = iota
	RoleFill
	RoleText

	RoleCount
)

var (
	PageColor = themeColor(draw.RolePage)
	TextColor = themeColor(draw.RoleText)
	pageLab   = labFromColor(PageColor)
	textLab   = labFromColor(TextColor)
)

func themeColor(role draw.Role) Color {
	color := draw.ThemeDark().Colors[role]
	converted := Color{
		Red:   float64(color.Red) / 255,
		Green: float64(color.Green) / 255,
		Blue:  float64(color.Blue) / 255,
	}
	assert.That(converted.valid(), "a theme colour is a valid colour")
	return converted
}

func (color Color) valid() bool {
	inside := func(channel float64) bool { return channel >= 0 && channel <= 1 }
	return inside(color.Red) && inside(color.Green) && inside(color.Blue)
}

func ColorMap(color Color, role Role) Color {
	assert.That(role < RoleCount, "a colour role is known")
	original := labFromColor(colorClamp(color))
	darkness := min(max(1-original.lightness, 0), 1)
	mapped := lab{
		lightness: pageLab.lightness + darkness*(textLab.lightness-pageLab.lightness),
		a:         original.a + pageLab.a + darkness*(textLab.a-pageLab.a),
		b:         original.b + pageLab.b + darkness*(textLab.b-pageLab.b),
	}
	chromatic := math.Hypot(original.a, original.b) > chromaThreshold
	switch role {
	case RoleFill:
		if chromatic {
			mapped.lightness = max(mapped.lightness, fillChromaLightnessMin)
		}
	case RoleText:
		if chromatic {
			mapped.lightness = max(mapped.lightness, textChromaLightnessMin)
		} else {
			mapped.lightness = max(mapped.lightness, textGreyLightnessMin)
		}
	case RoleImage:
	}
	result := colorRound(colorFromLab(mapped))
	assert.That(result.valid(), "a mapped colour is a valid colour")
	return result
}

func colorClamp(color Color) Color {
	clamp := func(channel float64) float64 {
		if math.IsNaN(channel) {
			return 0
		}
		return min(max(channel, 0), 1)
	}
	return Color{Red: clamp(color.Red), Green: clamp(color.Green), Blue: clamp(color.Blue)}
}

func colorRound(color Color) Color {
	round := func(channel float64) float64 { return math.Round(channel*1000) / 1000 }
	return colorClamp(Color{Red: round(color.Red), Green: round(color.Green), Blue: round(color.Blue)})
}

func linearFromGamma(channel float64) float64 {
	if channel <= 0.04045 {
		return channel / 12.92
	}
	return math.Pow((channel+0.055)/1.055, 2.4)
}

func gammaFromLinear(channel float64) float64 {
	if channel <= 0.0031308 {
		return 12.92 * channel
	}
	return 1.055*math.Pow(channel, 1/2.4) - 0.055
}

func labFromColor(color Color) lab {
	red := linearFromGamma(color.Red)
	green := linearFromGamma(color.Green)
	blue := linearFromGamma(color.Blue)
	long := math.Cbrt(0.4122214708*red + 0.5363325363*green + 0.0514459929*blue)
	medium := math.Cbrt(0.2119034982*red + 0.6806995451*green + 0.1073969566*blue)
	short := math.Cbrt(0.0883024619*red + 0.2817188376*green + 0.6299787005*blue)
	return lab{
		lightness: 0.2104542553*long + 0.7936177850*medium - 0.0040720468*short,
		a:         1.9779984951*long - 2.4285922050*medium + 0.4505937099*short,
		b:         0.0259040371*long + 0.7827717662*medium - 0.8086757660*short,
	}
}

func linearFromLab(value lab) (float64, float64, float64) {
	long := value.lightness + 0.3963377774*value.a + 0.2158037573*value.b
	medium := value.lightness - 0.1055613458*value.a - 0.0638541728*value.b
	short := value.lightness - 0.0894841775*value.a - 1.2914855480*value.b
	long, medium, short = long*long*long, medium*medium*medium, short*short*short
	red := 4.0767416621*long - 3.3077115913*medium + 0.2309699292*short
	green := -1.2684380046*long + 2.6097574011*medium - 0.3413193965*short
	blue := -0.0041960863*long - 0.7034186147*medium + 1.7076147010*short
	return red, green, blue
}

func inGamut(value lab) bool {
	red, green, blue := linearFromLab(value)
	inside := func(channel float64) bool { return channel >= -gamutEpsilon && channel <= 1+gamutEpsilon }
	return inside(red) && inside(green) && inside(blue)
}

func colorFromLab(value lab) Color {
	value.lightness = min(max(value.lightness, 0), 1)
	if !inGamut(value) {
		low, high := 0.0, 1.0
		for range gamutSteps {
			middle := (low + high) / 2
			if inGamut(lab{lightness: value.lightness, a: value.a * middle, b: value.b * middle}) {
				low = middle
			} else {
				high = middle
			}
		}
		value = lab{lightness: value.lightness, a: value.a * low, b: value.b * low}
	}
	red, green, blue := linearFromLab(value)
	converted := colorClamp(Color{
		Red:   gammaFromLinear(max(red, 0)),
		Green: gammaFromLinear(max(green, 0)),
		Blue:  gammaFromLinear(max(blue, 0)),
	})
	assert.That(converted.valid(), "a converted colour is valid")
	return converted
}
