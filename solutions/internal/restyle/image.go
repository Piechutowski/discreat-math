package restyle

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"slices"

	"github.com/Piechutowski/discreat-math/solutions/internal/pdffile"
	"github.com/Piechutowski/discreat-math/solutions/internal/pdfobject"
	"github.com/Piechutowski/volt/assert"
)

const (
	imagePixelsMax  = 1 << 26
	pixelCacheMax   = 1 << 18
	jpegQuality     = 90
	paletteEntryMax = 256

	darkImageLuminanceMax = 0.35
)

type imageSpace struct {
	components int
	indexed    bool
	base       int
	highest    int
	lookup     []byte
}

func ImageRestyle(document *pdffile.Document, stream pdfobject.Stream) (pdfobject.Stream, bool) {
	dictionary := stream.Dictionary
	if mask, _ := document.DictionaryGet(dictionary, "ImageMask").(pdfobject.Boolean); mask {
		return stream, false
	}
	if _, ok := dictionary.Get("Decode"); ok {
		return stream, false
	}
	space, ok := imageSpaceOf(document, document.DictionaryGet(dictionary, "ColorSpace"))
	if !ok {
		return stream, false
	}
	if space.indexed {
		return paletteRestyle(stream, space)
	}
	width, widthOk := pdfobject.NumberOf(document.DictionaryGet(dictionary, "Width"))
	height, heightOk := pdfobject.NumberOf(document.DictionaryGet(dictionary, "Height"))
	bits, _ := pdfobject.NumberOf(document.DictionaryGet(dictionary, "BitsPerComponent"))
	if !widthOk || !heightOk || width <= 0 || height <= 0 || width*height > imagePixelsMax {
		return stream, false
	}
	_, softMasked := dictionary.Get("SMask")
	_, masked := dictionary.Get("Mask")
	darkKept := !softMasked && !masked
	filters := pdffile.FilterNames(dictionary)
	if len(filters) == 1 && filters[0] == "DCTDecode" {
		return jpegRestyle(stream, int(width), int(height), darkKept)
	}
	if bits != 8 {
		return stream, false
	}
	data, err := pdffile.StreamDecode(stream)
	if err != nil || len(data) < int(width)*int(height)*space.components {
		return stream, false
	}
	if darkKept && pixelsDark(data[:int(width)*int(height)*space.components], space.components) {
		return stream, false
	}
	pixels := pixelsRestyle(data[:int(width)*int(height)*space.components], space.components)
	restyled := dictionary.Without("DecodeParms").
		With("Filter", pdfobject.Name("FlateDecode")).
		With("ColorSpace", pdfobject.Name("DeviceRGB")).
		With("BitsPerComponent", pdfobject.Integer(8))
	assert.That(len(pixels) == int(width)*int(height)*3, "a restyled image has three bytes per pixel")
	return pdfobject.Stream{Dictionary: restyled, Data: pdffile.Deflate(pixels)}, true
}

func imageSpaceOf(document *pdffile.Document, value pdfobject.Object) (imageSpace, bool) {
	if array, ok := value.(pdfobject.Array); ok && len(array) > 0 {
		kind, _ := pdfobject.NameOf(document.Resolve(array[0]))
		if kind == "Indexed" || kind == "I" {
			return indexedSpaceOf(document, array)
		}
	}
	components, ok := baseComponents(document, value)
	return imageSpace{components: components}, ok
}

func baseComponents(document *pdffile.Document, value pdfobject.Object) (int, bool) {
	name, named := pdfobject.NameOf(value)
	array, listed := value.(pdfobject.Array)
	if listed && len(array) > 0 {
		name, named = pdfobject.NameOf(document.Resolve(array[0]))
	}
	if !named {
		return 0, false
	}
	switch name {
	case "DeviceRGB", "CalRGB", "RGB":
		return 3, true
	case "DeviceGray", "CalGray", "G":
		return 1, true
	case "ICCBased":
		if len(array) < 2 {
			return 0, false
		}
		profile, _ := document.Resolve(array[1]).(pdfobject.Stream)
		count, _ := pdfobject.NumberOf(document.DictionaryGet(profile.Dictionary, "N"))
		if count == 1 || count == 3 {
			return int(count), true
		}
	}
	return 0, false
}

func indexedSpaceOf(document *pdffile.Document, array pdfobject.Array) (imageSpace, bool) {
	if len(array) != 4 {
		return imageSpace{}, false
	}
	baseCount, ok := baseComponents(document, document.Resolve(array[1]))
	base := imageSpace{components: baseCount}
	highest, highestOk := pdfobject.NumberOf(document.Resolve(array[2]))
	if !ok || !highestOk || highest < 0 || highest >= paletteEntryMax {
		return imageSpace{}, false
	}
	lookup := []byte{}
	switch typed := document.Resolve(array[3]).(type) {
	case pdfobject.String:
		lookup = typed.Bytes
	case pdfobject.Stream:
		decoded, err := pdffile.StreamDecode(typed)
		if err != nil {
			return imageSpace{}, false
		}
		lookup = decoded
	}
	if len(lookup) < (int(highest)+1)*base.components {
		return imageSpace{}, false
	}
	space := imageSpace{components: 1, indexed: true, base: base.components, highest: int(highest), lookup: lookup}
	assert.That(space.base == 1 || space.base == 3, "an indexed base is gray or RGB")
	return space, true
}

func paletteRestyle(stream pdfobject.Stream, space imageSpace) (pdfobject.Stream, bool) {
	assert.That(space.indexed, "only an indexed image has a palette")
	entries := space.highest + 1
	palette := pixelsRestyle(space.lookup[:entries*space.base], space.base)
	colorSpace := pdfobject.Array{
		pdfobject.Name("Indexed"), pdfobject.Name("DeviceRGB"), pdfobject.Integer(space.highest),
		pdfobject.String{Bytes: palette, Hex: true},
	}
	assert.That(len(palette) == entries*3, "a restyled palette has three bytes per entry")
	return pdfobject.Stream{Dictionary: stream.Dictionary.With("ColorSpace", colorSpace), Data: stream.Data}, true
}

func pixelsRestyle(data []byte, components int) []byte {
	assert.That(components == 1 || components == 3, "pixels are gray or RGB")
	assert.That(len(data)%components == 0, "pixel data holds whole pixels")
	restyled := make([]byte, 0, len(data)/components*3)
	cache := map[[3]byte][3]byte{}
	for index := 0; index+components <= len(data); index += components {
		key := [3]byte{data[index], data[index], data[index]}
		if components == 3 {
			key = [3]byte{data[index], data[index+1], data[index+2]}
		}
		mapped, ok := cache[key]
		if !ok {
			mapped = pixelMap(key)
			if len(cache) < pixelCacheMax {
				cache[key] = mapped
			}
		}
		restyled = append(restyled, mapped[0], mapped[1], mapped[2])
	}
	return restyled
}

func pixelsDark(data []byte, components int) bool {
	assert.That(components == 1 || components == 3, "pixels are gray or RGB")
	pixelCount := len(data) / components
	if pixelCount == 0 {
		return false
	}
	total := 0.0
	for index := 0; index+components <= len(data); index += components {
		if components == 1 {
			total += float64(data[index])
			continue
		}
		total += 0.2126*float64(data[index]) + 0.7152*float64(data[index+1]) + 0.0722*float64(data[index+2])
	}
	mean := total / float64(pixelCount) / 255
	assert.That(mean >= 0 && mean <= 1, "a mean luminance lies in the unit range")
	return mean < darkImageLuminanceMax
}

func pixelMap(pixel [3]byte) [3]byte {
	mapped := ColorMap(Color{
		Red:   float64(pixel[0]) / 255,
		Green: float64(pixel[1]) / 255,
		Blue:  float64(pixel[2]) / 255,
	}, RoleImage)
	channel := func(value float64) byte { return byte(min(max(value*255+0.5, 0), 255)) }
	return [3]byte{channel(mapped.Red), channel(mapped.Green), channel(mapped.Blue)}
}

func jpegRestyle(stream pdfobject.Stream, width int, height int, darkKept bool) (pdfobject.Stream, bool) {
	decoded, err := jpeg.Decode(bytes.NewReader(stream.Data))
	if err != nil {
		return stream, false
	}
	if _, cmyk := decoded.(*image.CMYK); cmyk {
		return stream, false
	}
	bounds := decoded.Bounds()
	if bounds.Dx() != width || bounds.Dy() != height {
		return stream, false
	}
	data := make([]byte, 0, width*height*3)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixel := color.RGBAModel.Convert(decoded.At(x, y)).(color.RGBA)
			data = append(data, pixel.R, pixel.G, pixel.B)
		}
	}
	if darkKept && pixelsDark(data, 3) {
		return stream, false
	}
	pixels := pixelsRestyle(data, 3)
	restyled := image.NewRGBA(image.Rect(0, 0, width, height))
	for index := range width * height {
		copy(restyled.Pix[index*4:index*4+3], pixels[index*3:index*3+3])
		restyled.Pix[index*4+3] = 255
	}
	var buffer bytes.Buffer
	if err := jpeg.Encode(&buffer, restyled, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return stream, false
	}
	dictionary := stream.Dictionary.Without("DecodeParms").
		With("ColorSpace", pdfobject.Name("DeviceRGB")).
		With("BitsPerComponent", pdfobject.Integer(8))
	assert.That(buffer.Len() > 0, "an encoded image has bytes")
	return pdfobject.Stream{Dictionary: dictionary, Data: slices.Clone(buffer.Bytes())}, true
}
