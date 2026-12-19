package pdffile

import (
	"errors"

	"github.com/Piechutowski/discreat-math/solutions/internal/pdfobject"
	"github.com/Piechutowski/volt/assert"
)

const (
	pageCountMax  = 20000
	pageTreeNodes = 40000
)

var (
	errPageTree = errors.New("drzewo stron PDF jest nieprawidłowe")
)

type Page struct {
	Number     uint32
	Dictionary pdfobject.Dictionary
	Resources  pdfobject.Dictionary
	MediaBox   [4]float64
}

type pageVisit struct {
	reference pdfobject.Reference
	resources pdfobject.Object
	mediaBox  pdfobject.Object
}

func (document Document) Pages() ([]Page, error) {
	catalog, ok := document.DictionaryOf(document.DictionaryGet(document.Trailer, "Root"))
	if !ok {
		return nil, errPageTree
	}
	rootValue, _ := catalog.Get("Pages")
	root, ok := rootValue.(pdfobject.Reference)
	if !ok {
		return nil, errPageTree
	}
	pages := []Page{}
	visited := map[uint32]bool{}
	pending := []pageVisit{{reference: root}}
	for steps := 0; steps < pageTreeNodes && len(pending) > 0; steps++ {
		visit := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if visited[visit.reference.Number] {
			return nil, errPageTree
		}
		visited[visit.reference.Number] = true
		node, ok := document.DictionaryOf(visit.reference)
		if !ok {
			return nil, errPageTree
		}
		visit = visitInherit(visit, node)
		kids, isTree := document.DictionaryGet(node, "Kids").(pdfobject.Array)
		if !isTree {
			page, err := document.pageBuild(visit, node)
			if err != nil {
				return nil, err
			}
			pages = append(pages, page)
			continue
		}
		for index := len(kids) - 1; index >= 0; index-- {
			kid, ok := kids[index].(pdfobject.Reference)
			if !ok {
				return nil, errPageTree
			}
			pending = append(pending, pageVisit{reference: kid, resources: visit.resources, mediaBox: visit.mediaBox})
		}
	}
	if len(pending) > 0 || len(pages) == 0 || len(pages) > pageCountMax {
		return nil, errPageTree
	}
	return pages, nil
}

func visitInherit(visit pageVisit, node pdfobject.Dictionary) pageVisit {
	inherited := visit
	if value, ok := node.Get("Resources"); ok {
		inherited.resources = value
	}
	if value, ok := node.Get("MediaBox"); ok {
		inherited.mediaBox = value
	}
	assert.That(inherited.reference == visit.reference, "inheriting keeps the node")
	return inherited
}

func (document Document) pageBuild(visit pageVisit, node pdfobject.Dictionary) (Page, error) {
	resources, _ := document.DictionaryOf(visit.resources)
	box, ok := document.Resolve(visit.mediaBox).(pdfobject.Array)
	if !ok || len(box) != 4 {
		return Page{}, errPageTree
	}
	page := Page{Number: visit.reference.Number, Dictionary: node, Resources: resources}
	for index, item := range box {
		value, ok := pdfobject.NumberOf(document.Resolve(item))
		if !ok {
			return Page{}, errPageTree
		}
		page.MediaBox[index] = value
	}
	assert.That(page.Number == visit.reference.Number, "a page keeps its object number")
	return page, nil
}
