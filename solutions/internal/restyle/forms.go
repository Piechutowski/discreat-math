package restyle

import (
	"fmt"
	"maps"
	"slices"

	"github.com/Piechutowski/discreat-math/solutions/internal/content"
	"github.com/Piechutowski/discreat-math/solutions/internal/fonts"
	"github.com/Piechutowski/discreat-math/solutions/internal/pdffile"
	"github.com/Piechutowski/discreat-math/solutions/internal/pdfobject"
	"github.com/Piechutowski/volt/assert"
)

func formsRestyle(
	document *pdffile.Document, visits []formVisit, faces [fonts.FaceCount]pdfobject.Object, cache map[uint32]Font,
) (map[uint32]pdfobject.Object, Report, map[uint32]Font, error) {
	objects := map[uint32]pdfobject.Object{}
	report := ReportNew()
	known := maps.Clone(cache)
	loadedAll := map[uint32]Font{}
	pending := slices.Clone(visits)
	for steps := 0; steps < formCountMax && len(pending) > 0; steps++ {
		visit := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if _, done := objects[visit.number]; done {
			continue
		}
		stream, ok := document.Resolve(pdfobject.Reference{Number: visit.number}).(pdfobject.Stream)
		assert.That(ok, "a form visit names a stream")
		resources, loaded, err := resourcesBuild(document, visit.resources, known)
		if err != nil {
			return nil, Report{}, nil, fmt.Errorf("formularz %d: %w", visit.number, err)
		}
		maps.Copy(known, loaded)
		maps.Copy(loadedAll, loaded)
		restyled, formReport, err := formRestyle(document, stream, resources, visit.resources, faces)
		if err != nil {
			return nil, Report{}, nil, fmt.Errorf("formularz %d: %w", visit.number, err)
		}
		objects[visit.number] = restyled
		report = report.Merged(formReport)
		pending = append(pending, formsOf(document, visit.resources, visit.resources)...)
	}
	if len(pending) > 0 {
		return nil, Report{}, nil, fmt.Errorf("zbyt wiele formularzy: ponad %d", formCountMax)
	}
	return objects, report, loadedAll, nil
}

func formRestyle(
	document *pdffile.Document, stream pdfobject.Stream, resources Resources,
	resourcesOriginal pdfobject.Dictionary, faces [fonts.FaceCount]pdfobject.Object,
) (pdfobject.Stream, Report, error) {
	data, err := pdffile.StreamDecode(stream)
	if err != nil {
		return pdfobject.Stream{}, Report{}, err
	}
	operations, err := content.Parse(data)
	if err != nil {
		return pdfobject.Stream{}, Report{}, err
	}
	transformed, report, err := StreamTransform(operations, resources)
	if err != nil {
		return pdfobject.Stream{}, Report{}, err
	}
	dictionary := stream.Dictionary.Without("DecodeParms").
		With("Filter", pdfobject.Name("FlateDecode")).
		With("Resources", resourcesRestyled(document, resourcesOriginal, report, faces))
	restyled := pdfobject.Stream{Dictionary: dictionary, Data: pdffile.Deflate(content.Append(nil, transformed))}
	assert.That(len(restyled.Data) > 0, "a restyled form has bytes")
	return restyled, report, nil
}

func imagesRestyle(document *pdffile.Document) (map[uint32]pdfobject.Object, int) {
	masks := map[uint32]bool{}
	images := []uint32{}
	for number, object := range document.Objects {
		stream, ok := object.(pdfobject.Stream)
		if !ok {
			continue
		}
		subtype, _ := pdfobject.NameOf(document.DictionaryGet(stream.Dictionary, "Subtype"))
		if subtype != "Image" {
			continue
		}
		images = append(images, number)
		for _, key := range []string{"SMask", "Mask"} {
			if reference, ok := stream.Dictionary.Get(key); ok {
				if typed, isReference := reference.(pdfobject.Reference); isReference {
					masks[typed.Number] = true
				}
			}
		}
	}
	restyled := map[uint32]pdfobject.Object{}
	kept := 0
	for _, number := range images {
		if masks[number] {
			continue
		}
		result, changed := ImageRestyle(document, document.Objects[number].(pdfobject.Stream))
		if !changed {
			kept++
			continue
		}
		restyled[number] = result
	}
	assert.That(len(restyled)+kept <= len(images), "every restyled image is an image")
	return restyled, kept
}
