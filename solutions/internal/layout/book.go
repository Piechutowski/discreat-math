package layout

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/Piechutowski/discreat-math/solutions/internal/draw"
	"github.com/Piechutowski/discreat-math/solutions/internal/fonts"
	"github.com/Piechutowski/discreat-math/solutions/internal/markup"
	"github.com/Piechutowski/volt/assert"
)

type outlineItem struct {
	title  string
	level  int
	anchor int
}

type anchors struct {
	next int
}

func (counter anchors) take() (int, anchors) {
	assert.That(counter.next >= 0, "anchor ids are not negative")
	return counter.next, anchors{next: counter.next + 1}
}

type chapterAnchors struct {
	tasks     int
	solutions int
	exercises [][2]int
}

func Build(document markup.Document, language Language) (draw.Book, error) {
	assert.That(len(document.Chapters) > 0, "a book has chapters")
	languageCheck(language)
	planned, counter := anchorsPlan(document, anchors{})
	rows, outline, err := documentRows(document, planned, counter.next, language)
	if err != nil {
		return draw.Book{}, err
	}
	content, err := rowsPaginate(rows)
	if err != nil {
		return draw.Book{}, err
	}
	cover, err := coverPage(document, planned, content.anchors, language)
	if err != nil {
		return draw.Book{}, err
	}
	return bookAssemble(language.bookTitle, cover, content, outline), nil
}

func bookAssemble(title string, cover draw.Page, content paged, outline []outlineItem) draw.Book {
	assert.That(title != "", "a book has a title")
	assert.That(len(content.pages) == len(content.headers), "every content page has a header")
	book := draw.Book{Title: title, Width: pageWidth, Height: pageHeight}
	book.Pages = append(book.Pages, cover)
	for index, ops := range content.pages {
		decorated := append(ops[:len(ops):len(ops)], pageDecoration(content.headers[index], index+2)...)
		book.Pages = append(book.Pages, draw.Page{Ops: decorated})
	}
	for _, pending := range content.links {
		target, ok := content.anchors[pending.target]
		assert.That(ok, "every link target is placed")
		link := pending.link
		link.TargetPage = target.page + 1
		link.TargetY = target.y
		book.Pages[pending.page+1].Links = append(book.Pages[pending.page+1].Links, link)
	}
	book.Outline = outlineResolve(outline, content.anchors)
	assert.That(len(book.Pages) == len(content.pages)+1, "the cover comes first")
	return book
}

func anchorsPlan(document markup.Document, counter anchors) ([]chapterAnchors, anchors) {
	planned := make([]chapterAnchors, 0, len(document.Chapters))
	for _, chapter := range document.Chapters {
		current := chapterAnchors{}
		current.tasks, counter = counter.take()
		current.solutions, counter = counter.take()
		for range chapter.Exercises {
			pair := [2]int{}
			pair[0], counter = counter.take()
			pair[1], counter = counter.take()
			current.exercises = append(current.exercises, pair)
		}
		planned = append(planned, current)
	}
	assert.That(len(planned) == len(document.Chapters), "every chapter has anchors")
	return planned, counter
}

func outlineResolve(items []outlineItem, positions map[int]anchorPosition) []draw.OutlineEntry {
	entries := make([]draw.OutlineEntry, 0, len(items))
	for _, item := range items {
		position, ok := positions[item.anchor]
		assert.That(ok, "every outline anchor is placed")
		entries = append(
			entries,
			draw.OutlineEntry{Title: item.title, Level: item.level, Page: position.page + 1, Y: position.y},
		)
	}
	assert.That(len(entries) == len(items), "every item has an entry")
	return entries
}

func documentRows(
	document markup.Document,
	planned []chapterAnchors,
	containerFirst int,
	language Language,
) ([]row, []outlineItem, error) {
	assert.That(containerFirst >= 0, "container ids are not negative")
	rows := []row{}
	outline := []outlineItem{}
	containerID := containerFirst + 1
	for chapterIndex, chapter := range document.Chapters {
		chapterPlan := planned[chapterIndex]
		outline = append(outline,
			outlineItem{title: chapter.Title, level: 0, anchor: chapterPlan.tasks},
			outlineItem{title: language.partTasks, level: 1, anchor: chapterPlan.tasks},
		)
		taskRows, err := partTasksRows(chapter, chapterPlan, containerID, language)
		if err != nil {
			return nil, nil, fmt.Errorf("rozdział %q: %w", chapter.Title, err)
		}
		rows = append(rows, taskRows...)
		containerID += len(chapter.Exercises) + 1
		for index, exercise := range chapter.Exercises {
			outline = append(
				outline,
				outlineItem{title: exercise.Label, level: 2, anchor: chapterPlan.exercises[index][0]},
			)
		}
		outline = append(outline, outlineItem{title: language.partSolutions, level: 1, anchor: chapterPlan.solutions})
		solutionRows, err := partSolutionsRows(chapter, chapterPlan, containerID, language)
		if err != nil {
			return nil, nil, fmt.Errorf("rozdział %q: %w", chapter.Title, err)
		}
		rows = append(rows, solutionRows...)
		containerID += 2*len(chapter.Exercises) + 1
		for index, exercise := range chapter.Exercises {
			outline = append(
				outline,
				outlineItem{title: exercise.Label, level: 2, anchor: chapterPlan.exercises[index][1]},
			)
		}
	}
	assert.That(len(rows) > 0, "a document has rows")
	return rows, outline, nil
}

func partTasksRows(chapter markup.Chapter, plan chapterAnchors, containerID int, language Language) ([]row, error) {
	assert.That(len(plan.exercises) == len(chapter.Exercises), "every exercise has anchors")
	assert.That(language.partTasks != "", "the tasks part has a name")
	page := header{left: chapter.Title, right: language.partTasks}
	body := flowBody(page)
	rows, err := chapterTitleRows(chapter.Title, language.partTasks, plan.tasks, page)
	if err != nil {
		return nil, err
	}
	intro, err := blocksRows(chapter.Intro, body)
	if err != nil {
		return nil, err
	}
	rows = append(rows, intro...)
	for index, exercise := range chapter.Exercises {
		pair := plan.exercises[index]
		heading, err := exerciseHeadingRows(exercise, pair[0], pair[1], language.linkToSolution, body)
		if err != nil {
			return nil, fmt.Errorf("wiersz %d: %w", exercise.Line, err)
		}
		statement, err := blocksRows(exercise.Statement, body)
		if err != nil {
			return nil, fmt.Errorf("wiersz %d: %w", exercise.Line, err)
		}
		hint, err := containerRows(containerHint, containerID+index, language.labelHint, exercise.Hint, body)
		if err != nil {
			return nil, fmt.Errorf("wiersz %d: %w", exercise.Line, err)
		}
		rows = append(rows, heading...)
		rows = append(rows, statement...)
		rows = append(rows, hint...)
	}
	return rows, nil
}

func partSolutionsRows(chapter markup.Chapter, plan chapterAnchors, containerID int, language Language) ([]row, error) {
	assert.That(len(plan.exercises) == len(chapter.Exercises), "every exercise has anchors")
	assert.That(language.partSolutions != "", "the solutions part has a name")
	page := header{left: chapter.Title, right: language.partSolutions}
	body := flowBody(page)
	compact := body
	compact.size = statementSize
	rows, err := chapterTitleRows(chapter.Title, language.partSolutions, plan.solutions, page)
	if err != nil {
		return nil, err
	}
	for index, exercise := range chapter.Exercises {
		pair := plan.exercises[index]
		heading, err := exerciseHeadingRows(exercise, pair[1], pair[0], language.linkToTask, body)
		if err != nil {
			return nil, fmt.Errorf("wiersz %d: %w", exercise.Line, err)
		}
		statement, err := containerRows(
			containerStatement,
			containerID+2*index,
			language.labelStatement,
			exercise.Statement,
			compact,
		)
		if err != nil {
			return nil, fmt.Errorf("wiersz %d: %w", exercise.Line, err)
		}
		solution, err := containerRows(
			containerSolution,
			containerID+2*index+1,
			language.labelSolution,
			exercise.Solution,
			body,
		)
		if err != nil {
			return nil, fmt.Errorf("wiersz %d: %w", exercise.Line, err)
		}
		rows = append(rows, heading...)
		rows = append(rows, statement...)
		rows = append(rows, solution...)
	}
	return rows, nil
}

func chapterTitleRows(title string, part string, anchor int, page header) ([]row, error) {
	assert.That(title != "", "a chapter has a title")
	assert.That(anchor >= 0, "a chapter title has an anchor")
	body := flowBody(page)
	titleBox, err := textBox(title, fonts.FaceBold, chapterSize, draw.RoleHeading)
	if err != nil {
		return nil, err
	}
	if titleBox.width > textWidth {
		return nil, errors.New("tytuł rozdziału jest za długi")
	}
	partBox, err := textBox(part, fonts.FaceRegular, partSize, draw.RoleMuted)
	if err != nil {
		return nil, err
	}
	titleRow := body.rowNew(chapterSize, chapterSize*0.3, 0, draw.OpsTranslate(titleBox.ops, marginLeft, 0))
	titleRow.breakBefore = true
	titleRow.anchor = anchor
	titleRow.keepWithNext = true
	rule := draw.LineOp(
		draw.Point{X: marginLeft, Y: -partSize * 0.6},
		draw.Point{X: marginLeft + textWidth, Y: -partSize * 0.6},
		ruleWidth,
		draw.RoleRule,
	)
	partRow := body.rowNew(partSize, partSize*0.8, 4, append(draw.OpsTranslate(partBox.ops, marginLeft, 0), rule))
	partRow.keepWithNext = true
	return []row{titleRow, partRow}, nil
}

func exerciseHeadingRows(exercise markup.Exercise, anchor int, target int, linkText string, body flow) ([]row, error) {
	assert.That(anchor != target, "a heading links elsewhere")
	assert.That(len(exercise.Title) > 0, "an exercise has a title")
	rows := []row{}
	if exercise.Section != "" {
		sectionBox, err := textBox(exercise.Section, fonts.FaceBold, sectionSize, draw.RoleMuted)
		if err != nil {
			return nil, err
		}
		sectionRow := body.rowNew(
			sectionSize,
			sectionSize*0.4,
			sectionGap,
			draw.OpsTranslate(sectionBox.ops, marginLeft, 0),
		)
		sectionRow.keepWithNext = true
		rows = append(rows, sectionRow)
	}
	titleBox, err := inlineBox(exercise.Title, fonts.FaceBold, headingSize, draw.RoleHeading)
	if err != nil {
		return nil, err
	}
	linkBox, err := textBox(linkText, fonts.FaceRegular, linkSize, draw.RoleLink)
	if err != nil {
		return nil, err
	}
	linkX := marginLeft + textWidth - linkBox.width
	if titleBox.width > linkX-marginLeft-8 {
		return nil, errors.New("tytuł zadania jest za długi")
	}
	rule := draw.LineOp(
		draw.Point{X: marginLeft, Y: headingSize + 4},
		draw.Point{X: marginLeft + textWidth, Y: headingSize + 4},
		ruleWidth,
		draw.RoleRule,
	)
	ops := append(draw.OpsTranslate(titleBox.ops, marginLeft, 0), draw.OpsTranslate(linkBox.ops, linkX, 0)...)
	heading := body.rowNew(headingSize+5, headingSize*0.35, exerciseGap, append(ops, rule))
	heading.anchor = anchor
	heading.keepWithNext = true
	heading.links = []rowLink{
		{x: marginLeft, width: titleBox.width, ascent: headingSize, descent: headingSize * 0.3, target: target},
		{x: linkX, width: linkBox.width, ascent: headingSize, descent: headingSize * 0.3, target: target},
	}
	return append(rows, heading), nil
}

func pageDecoration(page header, number int) []draw.Op {
	assert.That(number >= 1, "page numbers start at one")
	ops := []draw.Op{}
	left, errLeft := textBox(page.left, fonts.FaceRegular, headerSize, draw.RoleMuted)
	right, errRight := textBox(page.right, fonts.FaceRegular, headerSize, draw.RoleMuted)
	assert.That(errLeft == nil, "a header title must be printable")
	assert.That(errRight == nil, "a header part must be printable")
	top := pageHeight - headerBaseline
	ops = append(ops, draw.OpsTranslate(left.ops, marginLeft, top)...)
	ops = append(ops, draw.OpsTranslate(right.ops, marginLeft+textWidth-right.width, top)...)
	ops = append(
		ops,
		draw.LineOp(
			draw.Point{X: marginLeft, Y: top - 5},
			draw.Point{X: marginLeft + textWidth, Y: top - 5},
			ruleWidth,
			draw.RoleRule,
		),
	)
	footer, err := textBox(strconv.Itoa(number), fonts.FaceRegular, headerSize+1, draw.RoleMuted)
	assert.That(err == nil, "a page number must be printable")
	ops = append(ops, draw.OpsTranslate(footer.ops, (pageWidth-footer.width)/2, footerBaseline)...)
	return ops
}
