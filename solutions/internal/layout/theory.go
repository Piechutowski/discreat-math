package layout

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/Piechutowski/discreat-math/solutions/internal/draw"
	"github.com/Piechutowski/discreat-math/solutions/internal/fonts"
	"github.com/Piechutowski/discreat-math/solutions/internal/markup"
	"github.com/Piechutowski/volt/assert"
)

const (
	leaderUnit = " ."
	leaderGap  = 6.0
)

func BuildTheory(document markup.Document, language Language) (draw.Book, error) {
	assert.That(len(document.Chapters) > 0, "a theory has chapters")
	languageCheck(language)
	rows, outline, chapterAnchorList, err := theoryRows(document, language)
	if err != nil {
		return draw.Book{}, err
	}
	content, err := rowsPaginate(rows)
	if err != nil {
		return draw.Book{}, err
	}
	body := flowBody(header{})
	coverRows, err := coverHeadRows(language.theoryTitle, language.theorySubtitle, language.theoryParagraphs, body)
	if err != nil {
		return draw.Book{}, err
	}
	contentsRows, err := theoryContentsRows(document, chapterAnchorList, content.anchors, body, language)
	if err != nil {
		return draw.Book{}, err
	}
	cover, err := coverAssemble(append(coverRows, contentsRows...), content.anchors)
	if err != nil {
		return draw.Book{}, err
	}
	book := bookAssemble(language.theoryBookTitle, cover, content, outline)
	assert.That(len(book.Outline) >= len(document.Chapters), "every chapter has a bookmark")
	return book, nil
}

func theoryRows(document markup.Document, language Language) ([]row, []outlineItem, []int, error) {
	assert.That(language.theoryLabel != "", "the theory has a label")
	rows := []row{}
	outline := []outlineItem{}
	chapterAnchorList := make([]int, 0, len(document.Chapters))
	counter := anchors{}
	for _, chapter := range document.Chapters {
		if len(chapter.Exercises) > 0 {
			return nil, nil, nil, fmt.Errorf("rozdział %q: teoria nie ma zadań", chapter.Title)
		}
		if len(chapter.Intro) == 0 {
			return nil, nil, nil, fmt.Errorf("rozdział %q nie ma treści", chapter.Title)
		}
		anchor, next := counter.take()
		counter = next
		chapterAnchorList = append(chapterAnchorList, anchor)
		outline = append(outline, outlineItem{title: chapter.Title, level: 0, anchor: anchor})
		page := header{left: chapter.Title, right: language.theoryLabel}
		titleRows, err := chapterTitleRows(chapter.Title, language.theoryLabel, anchor, page)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("rozdział %q: %w", chapter.Title, err)
		}
		rows = append(rows, titleRows...)
		blockRowsList, headings, next, err := theoryBlocksRows(chapter.Intro, flowBody(page), counter)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("rozdział %q: %w", chapter.Title, err)
		}
		counter = next
		rows = append(rows, blockRowsList...)
		outline = append(outline, headings...)
	}
	assert.That(len(chapterAnchorList) == len(document.Chapters), "every chapter has an anchor")
	return rows, outline, chapterAnchorList, nil
}

func theoryBlocksRows(blocks []markup.Block, body flow, counter anchors) ([]row, []outlineItem, anchors, error) {
	assert.That(len(blocks) > 0, "a theory chapter has blocks")
	rows := []row{}
	headings := []outlineItem{}
	for index, block := range blocks {
		blockRowsList, err := blockRows(block, body)
		if err != nil {
			return nil, nil, counter, err
		}
		if len(blockRowsList) == 0 {
			continue
		}
		if index == 0 {
			blockRowsList[0].spaceBefore = min(blockRowsList[0].spaceBefore, 2)
		}
		if heading, ok := block.(markup.Heading); ok {
			anchor, next := counter.take()
			counter = next
			blockRowsList[0].anchor = anchor
			headings = append(headings, outlineItem{title: heading.Label, level: 1, anchor: anchor})
		}
		rows = append(rows, blockRowsList...)
	}
	assert.That(len(headings) <= len(blocks), "a heading block has one bookmark")
	return rows, headings, counter, nil
}

func theoryContentsRows(
	document markup.Document,
	chapterAnchorList []int,
	positions map[int]anchorPosition,
	body flow,
	language Language,
) ([]row, error) {
	assert.That(len(chapterAnchorList) == len(document.Chapters), "every chapter has an anchor")
	headingBox, err := textBox(language.contents, fonts.FaceBold, partSize, draw.RoleHeading)
	if err != nil {
		return nil, err
	}
	rows := []row{body.rowNew(partSize, partSize*0.5, 22, draw.OpsTranslate(headingBox.ops, marginLeft, 0))}
	for index, chapter := range document.Chapters {
		position, ok := positions[chapterAnchorList[index]]
		assert.That(ok, "every chapter anchor is placed")
		contentsRow, err := theoryContentsRow(chapter.Title, language.theoryPage+strconv.Itoa(position.page+2), body)
		if err != nil {
			return nil, err
		}
		target := chapterAnchorList[index]
		for linkIndex := range contentsRow.links {
			contentsRow.links[linkIndex].target = target
		}
		rows = append(rows, contentsRow)
	}
	assert.That(len(rows) == len(document.Chapters)+1, "contents list every chapter")
	return rows, nil
}

func theoryContentsRow(title string, pageText string, body flow) (row, error) {
	assert.That(title != "" && pageText != "", "a contents row has a title and a page")
	titleBox, err := textBox(title, fonts.FaceRegular, contentsSize, draw.RoleText)
	if err != nil {
		return row{}, err
	}
	pageBox, err := textBox(pageText, fonts.FaceRegular, contentsSize, draw.RoleLink)
	if err != nil {
		return row{}, err
	}
	unit, err := textBox(leaderUnit, fonts.FaceRegular, contentsSize, draw.RoleMuted)
	if err != nil {
		return row{}, err
	}
	pageX := marginLeft + textWidth - pageBox.width
	room := pageX - leaderGap - (marginLeft + titleBox.width + leaderGap)
	if room < 0 {
		return row{}, errors.New("tytuł rozdziału nie mieści się w spisie treści")
	}
	assert.That(unit.width > 0, "a leader unit has a width")
	dots := strings.Repeat(leaderUnit, int(room/unit.width))
	leader, err := textBox(dots, fonts.FaceRegular, contentsSize, draw.RoleMuted)
	if err != nil {
		return row{}, err
	}
	ops := draw.OpsTranslate(titleBox.ops, marginLeft, 0)
	ops = append(ops, draw.OpsTranslate(leader.ops, pageX-leaderGap-leader.width, 0)...)
	ops = append(ops, draw.OpsTranslate(pageBox.ops, pageX, 0)...)
	contentsRow := body.rowNew(contentsSize*1.1, contentsSize*0.5, 4, ops)
	contentsRow.links = []rowLink{
		{x: marginLeft, width: titleBox.width, ascent: contentsSize, descent: 3},
		{x: pageX, width: pageBox.width, ascent: contentsSize, descent: 3},
	}
	return contentsRow, nil
}
