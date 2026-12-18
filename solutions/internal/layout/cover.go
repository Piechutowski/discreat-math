package layout

import (
	"errors"
	"strconv"

	"github.com/Piechutowski/discreat-math/solutions/internal/draw"
	"github.com/Piechutowski/discreat-math/solutions/internal/fonts"
	"github.com/Piechutowski/discreat-math/solutions/internal/markup"
	"github.com/Piechutowski/volt/assert"
)

const (
	coverTitle    = "Matematyka dyskretna"
	coverSubtitle = "Rozwiązania zadań z podpowiedziami"
	coverContents = "Spis treści"
	contentsSize  = 10.0
)

var coverParagraphs = []string{
	"Opracowanie obejmuje zadania z polskiej wersji zestawu ćwiczeń z matematyki dyskretnej, od logiki do " +
		"relacji. Każdy rozdział ma dwie części.",
	"Część „Zadania i podpowiedzi” podaje treść każdego zadania oraz ramkę z podpowiedzią: jakie definicje, " +
		"twierdzenia i wzory warto przywołać. Warto spróbować rozwiązać zadanie samodzielnie, zanim zajrzy się dalej.",
	"Część „Rozwiązania” przypomina treść i podaje pełne rozwiązanie. Napis „rozwiązanie →” przy zadaniu " +
		"prowadzi do rozwiązania, a „← treść i podpowiedź” z powrotem. Zakładki pliku PDF prowadzą do każdego " +
		"rozdziału i każdego zadania.",
	"Oznaczenia jak na zajęciach: ∼ to negacja, ∧ koniunkcja, ∨ alternatywa, → implikacja, ≡ równoważność, a " +
		"v(p) to wartość logiczna zdania p.",
}

func coverPage(
	document markup.Document,
	planned []chapterAnchors,
	positions map[int]anchorPosition,
) (draw.Page, error) {
	assert.That(len(planned) == len(document.Chapters), "every chapter has anchors")
	body := flowBody(header{})
	rows := []row{body.rowNew(40, 0, 0, nil)}
	for _, line := range []struct {
		text string
		face fonts.Face
		size float64
		role draw.Role
	}{
		{coverTitle, fonts.FaceBold, titleSizeMain, draw.RoleHeading},
		{coverSubtitle, fonts.FaceRegular, titleSizeSecond, draw.RoleMuted},
	} {
		lineBox, err := textBox(line.text, line.face, line.size, line.role)
		if err != nil {
			return draw.Page{}, err
		}
		rows = append(rows, body.rowNew(line.size, line.size*0.4, 8, draw.OpsTranslate(lineBox.ops, marginLeft, 0)))
	}
	rows = append(rows, body.rowNew(12, 0, 0, nil))
	for _, paragraph := range coverParagraphs {
		paragraphRowsList, err := paragraphRows([]markup.Inline{markup.Text{Content: paragraph}}, body, 0, 6)
		if err != nil {
			return draw.Page{}, err
		}
		rows = append(rows, paragraphRowsList...)
	}
	contentsRows, err := tableOfContentsRows(document, planned, positions, body)
	if err != nil {
		return draw.Page{}, err
	}
	rows = append(rows, contentsRows...)
	cover, err := rowsPaginate(rows)
	if err != nil {
		return draw.Page{}, err
	}
	if len(cover.pages) != 1 {
		return draw.Page{}, errors.New("strona tytułowa nie mieści się na jednej stronie")
	}
	page := draw.Page{Ops: cover.pages[0]}
	for _, pending := range cover.links {
		target, ok := positions[pending.target]
		assert.That(ok, "a contents link points at a placed anchor")
		link := pending.link
		link.TargetPage = target.page + 1
		link.TargetY = target.y
		page.Links = append(page.Links, link)
	}
	return page, nil
}

func tableOfContentsRows(
	document markup.Document,
	planned []chapterAnchors,
	positions map[int]anchorPosition,
	body flow,
) ([]row, error) {
	assert.That(len(planned) == len(document.Chapters), "every chapter has anchors")
	headingBox, err := textBox(coverContents, fonts.FaceBold, partSize, draw.RoleHeading)
	if err != nil {
		return nil, err
	}
	rows := []row{body.rowNew(partSize, partSize*0.5, 22, draw.OpsTranslate(headingBox.ops, marginLeft, 0))}
	for index, chapter := range document.Chapters {
		titleBox, err := textBox(chapter.Title, fonts.FaceRegular, contentsSize, draw.RoleText)
		if err != nil {
			return nil, err
		}
		tasks := positions[planned[index].tasks].page + 2
		solutions := positions[planned[index].solutions].page + 2
		tasksBox, errTasks := textBox(
			"zadania, s. "+strconv.Itoa(tasks),
			fonts.FaceRegular,
			contentsSize,
			draw.RoleLink,
		)
		solutionsBox, errSolutions := textBox(
			"rozwiązania, s. "+strconv.Itoa(solutions),
			fonts.FaceRegular,
			contentsSize,
			draw.RoleLink,
		)
		if errTasks != nil || errSolutions != nil {
			return nil, errors.New("spis treści zawiera znak bez glifu")
		}
		if titleBox.width > tableOfContentsX-marginLeft-6 {
			return nil, errors.New("tytuł rozdziału nie mieści się w spisie treści")
		}
		solutionsX := marginLeft + textWidth - solutionsBox.width
		ops := draw.OpsTranslate(titleBox.ops, marginLeft, 0)
		ops = append(ops, draw.OpsTranslate(tasksBox.ops, tableOfContentsX, 0)...)
		ops = append(ops, draw.OpsTranslate(solutionsBox.ops, solutionsX, 0)...)
		contentsRow := body.rowNew(contentsSize*1.1, contentsSize*0.5, 3, ops)
		contentsRow.links = []rowLink{
			{x: marginLeft, width: titleBox.width, ascent: contentsSize, descent: 3, target: planned[index].tasks},
			{
				x:       tableOfContentsX,
				width:   tasksBox.width,
				ascent:  contentsSize,
				descent: 3,
				target:  planned[index].tasks,
			},
			{
				x:       solutionsX,
				width:   solutionsBox.width,
				ascent:  contentsSize,
				descent: 3,
				target:  planned[index].solutions,
			},
		}
		rows = append(rows, contentsRow)
	}
	assert.That(len(rows) == len(document.Chapters)+1, "contents list every chapter")
	return rows, nil
}
