package restyle

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/Piechutowski/discreat-math/solutions/internal/content"
	"github.com/Piechutowski/discreat-math/solutions/internal/fonts"
	"github.com/Piechutowski/discreat-math/solutions/internal/pdffile"
	"github.com/Piechutowski/discreat-math/solutions/internal/pdfobject"
	"github.com/Piechutowski/volt/assert"
)

const (
	formCountMax     = 1 << 14
	contentPartsMax  = 4096
	objectNumberMax  = 1 << 30
	resourceFontsMax = 4096
)

var (
	errResourceName = errors.New("zasób fontu ma nazwę zarezerwowaną dla fontów bezszeryfowych")
	errContents     = errors.New("treść strony PDF jest nieprawidłowa")
)

type Summary struct {
	Pages          int
	Forms          int
	Images         int
	ImagesKept     int
	FontsReplaced  []string
	FontsKept      []string
	Report         Report
	numbersHighest uint32
}

type pageResult struct {
	page   pdfobject.Dictionary
	stream pdfobject.Stream
	forms  []formVisit
	report Report
	fonts  map[uint32]Font
}

type formVisit struct {
	number    uint32
	resources pdfobject.Dictionary
}

func DocumentRestyle(document pdffile.Document) (pdffile.Document, Summary, error) {
	pages, err := document.Pages()
	if err != nil {
		return pdffile.Document{}, Summary{}, err
	}
	objects := maps.Clone(document.Objects)
	generations := maps.Clone(document.Generations)
	summary := Summary{Pages: len(pages), Report: ReportNew()}
	summary.numbersHighest = slices.Max(slices.Collect(maps.Keys(objects)))
	if summary.numbersHighest > objectNumberMax {
		return pdffile.Document{}, Summary{}, errors.New("zbyt duży numer obiektu PDF")
	}
	faceReferences := [fonts.FaceCount]pdfobject.Object{}
	encodingNumber := summary.numbersHighest + 1
	objects[encodingNumber] = sansEncoding()
	for face := range fonts.FaceCount {
		number := encodingNumber + 1 + uint32(face)
		objects[number] = sansFont(face, pdfobject.Reference{Number: encodingNumber})
		faceReferences[face] = pdfobject.Reference{Number: number}
	}
	next := encodingNumber + 1 + uint32(fonts.FaceCount)
	fontCache := map[uint32]Font{}
	forms := []formVisit{}
	for index, page := range pages {
		result, err := pageRestyle(&document, page, faceReferences, fontCache)
		if err != nil {
			return pdffile.Document{}, Summary{}, fmt.Errorf("strona %d: %w", index+1, err)
		}
		objects[next] = result.stream
		objects[page.Number] = result.page.With("Contents", pdfobject.Reference{Number: next})
		next++
		forms = append(forms, result.forms...)
		summary.Report = summary.Report.Merged(result.report)
		maps.Copy(fontCache, result.fonts)
	}
	formObjects, formReport, formFonts, err := formsRestyle(&document, forms, faceReferences, fontCache)
	if err != nil {
		return pdffile.Document{}, Summary{}, err
	}
	maps.Copy(fontCache, formFonts)
	maps.Copy(objects, formObjects)
	summary.Forms = len(formObjects)
	summary.Report = summary.Report.Merged(formReport)
	images, kept := imagesRestyle(&document)
	maps.Copy(objects, images)
	summary.Images, summary.ImagesKept = len(images), kept
	summary.FontsReplaced, summary.FontsKept = fontsListed(fontCache)
	for number := range objects {
		if _, ok := generations[number]; !ok {
			generations[number] = 0
		}
	}
	restyled := pdffile.Prune(pdffile.Document{Objects: objects, Generations: generations, Trailer: document.Trailer})
	assert.That(len(restyled.Objects) > 0, "a restyled document has objects")
	return restyled, summary, nil
}

func fontsListed(cache map[uint32]Font) ([]string, []string) {
	replaced, kept := map[string]bool{}, map[string]bool{}
	for _, font := range cache {
		name := font.name
		if name == "" && font.kind == fontType3 {
			name = "Type3"
		}
		if font.replace {
			replaced[name] = true
		} else {
			kept[name] = true
		}
	}
	return slices.Sorted(maps.Keys(replaced)), slices.Sorted(maps.Keys(kept))
}

func sansEncoding() pdfobject.Dictionary {
	differences := pdfobject.Array{}
	for _, difference := range fonts.Differences() {
		differences = append(differences, pdfobject.Integer(difference.Code), pdfobject.Name(difference.Name))
	}
	assert.That(len(differences) > 0, "the encoding has differences")
	return pdfobject.DictionaryNew(map[string]pdfobject.Object{
		"Type":         pdfobject.Name("Encoding"),
		"BaseEncoding": pdfobject.Name("WinAnsiEncoding"),
		"Differences":  differences,
	})
}

func sansFont(face fonts.Face, encoding pdfobject.Reference) pdfobject.Dictionary {
	widths := pdfobject.Array{}
	for _, width := range fonts.Widths(face) {
		widths = append(widths, pdfobject.Integer(width))
	}
	assert.That(len(widths) == fonts.CodeCount, "every code has a width")
	entries := map[string]pdfobject.Object{
		"Type":      pdfobject.Name("Font"),
		"Subtype":   pdfobject.Name("Type1"),
		"BaseFont":  pdfobject.Name(fonts.FaceName(face)),
		"FirstChar": pdfobject.Integer(fonts.CodeFirst),
		"LastChar":  pdfobject.Integer(fonts.CodeLast),
		"Widths":    widths,
	}
	if face != fonts.FaceSymbol {
		entries["Encoding"] = encoding
	}
	return pdfobject.DictionaryNew(entries)
}

func pageRestyle(
	document *pdffile.Document, page pdffile.Page, faces [fonts.FaceCount]pdfobject.Object, cache map[uint32]Font,
) (pageResult, error) {
	resources, loaded, err := resourcesBuild(document, page.Resources, cache)
	if err != nil {
		return pageResult{}, err
	}
	data, err := contentsData(document, page.Dictionary)
	if err != nil {
		return pageResult{}, err
	}
	operations, err := content.Parse(data)
	if err != nil {
		return pageResult{}, err
	}
	transformed, report, err := StreamTransform(operations, resources)
	if err != nil {
		return pageResult{}, err
	}
	output := content.Append(backgroundData(page.MediaBox), transformed)
	stream := pdfobject.Stream{
		Dictionary: pdfobject.DictionaryNew(map[string]pdfobject.Object{"Filter": pdfobject.Name("FlateDecode")}),
		Data:       pdffile.Deflate(output),
	}
	pageResources := resourcesRestyled(document, page.Resources, report, faces)
	result := pageResult{
		page:   page.Dictionary.With("Resources", pageResources),
		stream: stream,
		forms:  formsOf(document, page.Resources, page.Resources),
		report: report,
		fonts:  loaded,
	}
	assert.That(len(stream.Data) > 0, "a page stream has bytes")
	return result, nil
}

func backgroundData(box [4]float64) []byte {
	color := ColorMap(Color{Red: 1, Green: 1, Blue: 1}, RoleFill)
	values := []float64{color.Red, color.Green, color.Blue}
	parts := make([]string, 0, 8)
	for _, value := range values {
		parts = append(parts, strconv.FormatFloat(value, 'f', -1, 64))
	}
	parts = append(parts, "rg")
	for _, value := range []float64{box[0], box[1], box[2] - box[0], box[3] - box[1]} {
		parts = append(parts, strconv.FormatFloat(value, 'f', -1, 64))
	}
	return []byte("q " + strings.Join(parts, " ") + " re f Q\n")
}

func contentsData(document *pdffile.Document, page pdfobject.Dictionary) ([]byte, error) {
	value, ok := page.Get("Contents")
	if !ok {
		return nil, nil
	}
	parts := pdfobject.Array{value}
	if array, isArray := document.Resolve(value).(pdfobject.Array); isArray {
		parts = array
	}
	if len(parts) > contentPartsMax {
		return nil, errContents
	}
	data := []byte{}
	for _, part := range parts {
		stream, ok := document.Resolve(part).(pdfobject.Stream)
		if !ok {
			return nil, errContents
		}
		decoded, err := pdffile.StreamDecode(stream)
		if err != nil {
			return nil, err
		}
		data = append(append(data, decoded...), '\n')
	}
	return data, nil
}

func resourcesBuild(
	document *pdffile.Document, resources pdfobject.Dictionary, cache map[uint32]Font,
) (Resources, map[uint32]Font, error) {
	built := Resources{Fonts: map[string]Font{}, ColorSpaces: map[string]colorSpace{}}
	loaded := map[uint32]Font{}
	fontEntries, _ := document.DictionaryOf(document.DictionaryGet(resources, "Font"))
	if fontEntries.Len() > resourceFontsMax {
		return Resources{}, nil, errContents
	}
	for _, name := range fontEntries.Keys() {
		if slices.Contains(FaceResourceNames[:], name) {
			return Resources{}, nil, errResourceName
		}
		value, _ := fontEntries.Get(name)
		reference, isReference := value.(pdfobject.Reference)
		if font, ok := cache[reference.Number]; isReference && ok {
			built.Fonts[name] = font
			continue
		}
		dictionary, ok := document.DictionaryOf(value)
		if !ok {
			continue
		}
		font := FontLoad(document, dictionary)
		if isReference {
			loaded[reference.Number] = font
		}
		built.Fonts[name] = font
	}
	spaces, _ := document.DictionaryOf(document.DictionaryGet(resources, "ColorSpace"))
	for _, name := range spaces.Keys() {
		value, _ := spaces.Get(name)
		components, ok := baseComponents(document, document.Resolve(value))
		built.ColorSpaces[name] = colorSpaceOf(components, ok)
	}
	assert.That(len(loaded) <= len(built.Fonts), "only listed fonts are loaded")
	return built, loaded, nil
}

func colorSpaceOf(components int, known bool) colorSpace {
	if !known {
		return colorSpace{kind: spaceOther}
	}
	if components == 1 {
		return colorSpace{kind: spaceGray, components: 1}
	}
	assert.That(components == 3, "a known base space is gray or RGB")
	return colorSpace{kind: spaceRGB, components: 3}
}

func resourcesRestyled(
	document *pdffile.Document, resources pdfobject.Dictionary, report Report, faces [fonts.FaceCount]pdfobject.Object,
) pdfobject.Dictionary {
	original, _ := document.DictionaryOf(document.DictionaryGet(resources, "Font"))
	entries := map[string]pdfobject.Object{}
	for name := range report.FontsOriginalUsed {
		if value, ok := original.Get(name); ok {
			entries[name] = value
		}
	}
	for face := range fonts.FaceCount {
		if report.FacesUsed[face] {
			entries[FaceResourceNames[face]] = faces[face]
		}
	}
	return resources.With("Font", pdfobject.DictionaryNew(entries))
}

func formsOf(document *pdffile.Document, resources pdfobject.Dictionary, inherited pdfobject.Dictionary) []formVisit {
	objects, _ := document.DictionaryOf(document.DictionaryGet(resources, "XObject"))
	visits := []formVisit{}
	for _, name := range objects.Keys() {
		value, _ := objects.Get(name)
		reference, ok := value.(pdfobject.Reference)
		if !ok {
			continue
		}
		stream, ok := document.Resolve(reference).(pdfobject.Stream)
		if !ok {
			continue
		}
		subtype, _ := pdfobject.NameOf(document.DictionaryGet(stream.Dictionary, "Subtype"))
		if subtype != "Form" {
			continue
		}
		own, hasOwn := document.DictionaryOf(document.DictionaryGet(stream.Dictionary, "Resources"))
		if !hasOwn {
			own = inherited
		}
		visits = append(visits, formVisit{number: reference.Number, resources: own})
	}
	return visits
}
