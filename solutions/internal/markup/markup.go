package markup

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Piechutowski/volt/assert"
)

type Style uint8

const (
	StyleRegular Style = iota
	StyleBold
	StyleItalic
	StyleBoldItalic
)

type Color uint8

const (
	ColorNone Color = iota
	ColorRed
	ColorBlue
	ColorNavy
	ColorGreen
	ColorPurple
	ColorGrey

	ColorCount
)

var colorNames = [ColorCount]string{"", "red", "blue", "navy", "green", "purple", "grey"}

func colorFind(name string) (Color, bool) {
	assert.That(len(colorNames) == int(ColorCount), "every colour has a name")
	for index := ColorRed; index < ColorCount; index++ {
		if colorNames[index] == name {
			return index, true
		}
	}
	return ColorNone, false
}

type Inline interface{ inline() }

type Text struct {
	Content string
	Style   Style
	Color   Color
}

type MathInline struct {
	Math  Math
	Color Color
}

func (Text) inline()       {}
func (MathInline) inline() {}

type Block interface{ block() }

type Paragraph struct {
	Inlines []Inline
}

type Item struct {
	Inlines []Inline
}

type Display struct {
	Math Math
}

type Table struct {
	Rows [][][]Inline
}

type Heading struct {
	Inlines []Inline
	Label   string
}

func (Paragraph) block() {}
func (Item) block()      {}
func (Display) block()   {}
func (Table) block()     {}
func (Figure) block()    {}
func (Heading) block()   {}

type Exercise struct {
	Section   string
	Title     []Inline
	Label     string
	Statement []Block
	Hint      []Block
	Solution  []Block
	Line      int
}

type Chapter struct {
	Title     string
	Intro     []Block
	Exercises []Exercise
}

type Document struct {
	Chapters []Chapter
}

const (
	lineCountMax     = 200000
	tableColumnsMax  = 16
	exerciseCountMax = 2000
)

type lineKind uint8

const (
	lineBlank lineKind = iota
	lineText
	lineChapter
	lineSection
	lineExercise
	lineHint
	lineSolution
	lineItem
	lineDisplay
	lineTable
	lineFigureStart
	lineFigureBody
	lineFigureEnd
	lineSubheading

	lineKindCount
)

type sourceLine struct {
	kind   lineKind
	text   string
	number int
}

type rawBlock struct {
	kind  lineKind
	lines []sourceLine
}

type part uint8

const (
	partStatement part = iota
	partHint
	partSolution
)

var errLinesTooMany = errors.New("za dużo wierszy w źródle")

func Parse(source string) (Document, error) {
	lines, err := linesClassify(source)
	if err != nil {
		return Document{}, err
	}
	document, err := documentBuild(blocksGroup(lines))
	if err != nil {
		return Document{}, err
	}
	assert.That(len(document.Chapters) > 0, "a parsed document must have a chapter")
	return document, nil
}

func ParseTheory(source string) (Document, error) {
	lines, err := linesClassify(source)
	if err != nil {
		return Document{}, err
	}
	for _, line := range lines {
		switch line.kind {
		case lineExercise, lineSection, lineHint, lineSolution:
			return Document{}, fmt.Errorf("wiersz %d: teoria nie ma zadań, sekcji ani znaczników ? i !", line.number)
		}
	}
	document, err := documentBuild(blocksGroup(lines))
	if err != nil {
		return Document{}, err
	}
	for _, chapter := range document.Chapters {
		assert.That(len(chapter.Exercises) == 0, "a theory chapter has no exercises")
	}
	assert.That(len(document.Chapters) > 0, "a parsed theory must have a chapter")
	return document, nil
}

func linesClassify(source string) ([]sourceLine, error) {
	assert.That(lineCountMax > 0, "the line limit must be positive")
	rows := strings.Split(source, "\n")
	if len(rows) > lineCountMax {
		return nil, errLinesTooMany
	}
	lines := make([]sourceLine, 0, len(rows))
	figureOpen := false
	for index, row := range rows {
		text := strings.TrimRight(row, " \t\r")
		line := sourceLine{kind: lineFigureBody, text: text, number: index + 1}
		if figureOpen && text == "@" {
			line.kind = lineFigureEnd
			figureOpen = false
		}
		if !figureOpen && line.kind == lineFigureBody {
			line = lineClassify(text, index+1)
			figureOpen = line.kind == lineFigureStart
		}
		lines = append(lines, line)
	}
	if figureOpen {
		return nil, errors.New("rysunek bez zamykającego wiersza @")
	}
	assert.That(len(lines) == len(rows), "every row must be classified")
	return lines, nil
}

func lineClassify(text string, number int) sourceLine {
	assert.That(number > 0, "line numbers start at one")
	prefixes := []struct {
		prefix string
		kind   lineKind
	}{
		{"=== ", lineSubheading},
		{"== ", lineSection},
		{"= ", lineChapter},
		{"+ ", lineExercise},
		{"- ", lineItem},
		{"$$ ", lineDisplay},
		{"@rys ", lineFigureStart},
		{"|", lineTable},
	}
	switch text {
	case "":
		return sourceLine{kind: lineBlank, number: number}
	case "?":
		return sourceLine{kind: lineHint, number: number}
	case "!":
		return sourceLine{kind: lineSolution, number: number}
	}
	for _, candidate := range prefixes {
		if strings.HasPrefix(text, candidate.prefix) {
			content := strings.TrimSpace(strings.TrimPrefix(text, candidate.prefix))
			if candidate.kind == lineTable {
				content = text
			}
			if candidate.kind == lineDisplay {
				content = strings.TrimSpace(strings.TrimSuffix(content, "$$"))
			}
			return sourceLine{kind: candidate.kind, text: content, number: number}
		}
	}
	return sourceLine{kind: lineText, text: strings.TrimSpace(text), number: number}
}

func blocksGroup(lines []sourceLine) []rawBlock {
	blocks := []rawBlock{}
	current := rawBlock{kind: lineBlank}
	for _, line := range lines {
		if blockContinues(current.kind, line.kind) {
			current.lines = append(current.lines, line)
			continue
		}
		if current.kind != lineBlank {
			blocks = append(blocks, current)
		}
		current = rawBlock{kind: line.kind, lines: []sourceLine{line}}
	}
	if current.kind != lineBlank {
		blocks = append(blocks, current)
	}
	assert.That(len(blocks) <= len(lines), "blocks must not outnumber lines")
	return blocks
}

func blockContinues(current lineKind, next lineKind) bool {
	assert.That(current < lineKindCount, "current kind must be known")
	assert.That(next < lineKindCount, "next kind must be known")
	switch current {
	case lineText, lineItem:
		return next == lineText
	case lineTable:
		return next == lineTable
	case lineFigureStart:
		return next == lineFigureBody || next == lineFigureEnd
	}
	return false
}

func documentBuild(blocks []rawBlock) (Document, error) {
	chapters := []Chapter{}
	exercise := Exercise{}
	exerciseOpen := false
	current := partStatement
	section := ""
	for _, raw := range blocks {
		number := raw.lines[0].number
		switch raw.kind {
		case lineChapter, lineSection, lineExercise:
			if exerciseOpen {
				if err := exerciseComplete(exercise); err != nil {
					return Document{}, err
				}
				last := len(chapters) - 1
				chapters[last].Exercises = append(chapters[last].Exercises, exercise)
				exerciseOpen = false
			}
			opened, err := headingApply(raw, len(chapters))
			if err != nil {
				return Document{}, err
			}
			if raw.kind == lineChapter {
				chapters = append(chapters, Chapter{Title: raw.lines[0].text})
			}
			if raw.kind == lineSection {
				section = raw.lines[0].text
			}
			if raw.kind == lineExercise {
				exercise = opened
				exercise.Section = section
				section = ""
				exerciseOpen = true
				current = partStatement
			}
		case lineHint, lineSolution:
			next, err := partNext(current, raw.kind, exerciseOpen, number)
			if err != nil {
				return Document{}, err
			}
			current = next
		default:
			block, err := blockConvert(raw)
			if err != nil {
				return Document{}, err
			}
			if !exerciseOpen && len(chapters) == 0 {
				return Document{}, fmt.Errorf("wiersz %d: treść przed pierwszym rozdziałem", number)
			}
			if exerciseOpen {
				exercise = exercisePartAppend(exercise, current, block)
			} else {
				last := len(chapters) - 1
				chapters[last].Intro = append(chapters[last].Intro, block)
			}
		}
	}
	return documentFinish(chapters, exercise, exerciseOpen)
}

func documentFinish(chapters []Chapter, exercise Exercise, exerciseOpen bool) (Document, error) {
	if exerciseOpen {
		if err := exerciseComplete(exercise); err != nil {
			return Document{}, err
		}
		assert.That(len(chapters) > 0, "an open exercise must belong to a chapter")
		last := len(chapters) - 1
		chapters[last].Exercises = append(chapters[last].Exercises, exercise)
	}
	if len(chapters) == 0 {
		return Document{}, errors.New("dokument nie ma żadnego rozdziału")
	}
	count := 0
	for _, chapter := range chapters {
		count += len(chapter.Exercises)
	}
	if count > exerciseCountMax {
		return Document{}, errors.New("za dużo zadań")
	}
	return Document{Chapters: chapters}, nil
}

func headingApply(raw rawBlock, chapterCount int) (Exercise, error) {
	line := raw.lines[0]
	assert.That(len(raw.lines) == 1, "a heading is one line")
	if line.text == "" {
		return Exercise{}, fmt.Errorf("wiersz %d: pusty nagłówek", line.number)
	}
	if raw.kind != lineChapter && chapterCount == 0 {
		return Exercise{}, fmt.Errorf("wiersz %d: nagłówek przed pierwszym rozdziałem", line.number)
	}
	if raw.kind != lineExercise {
		return Exercise{}, nil
	}
	title, err := inlineParse(line.text)
	if err != nil {
		return Exercise{}, fmt.Errorf("wiersz %d: %w", line.number, err)
	}
	label := labelPlain(line.text)
	if label == "" {
		return Exercise{}, fmt.Errorf("wiersz %d: tytuł zadania nie ma widocznego tekstu", line.number)
	}
	return Exercise{Title: title, Label: label, Line: line.number}, nil
}

func partNext(current part, kind lineKind, exerciseOpen bool, number int) (part, error) {
	assert.That(kind == lineHint || kind == lineSolution, "only markers switch parts")
	if !exerciseOpen {
		return current, fmt.Errorf("wiersz %d: znacznik części poza zadaniem", number)
	}
	if kind == lineHint && current != partStatement {
		return current, fmt.Errorf("wiersz %d: podpowiedź musi następować po treści", number)
	}
	if kind == lineSolution && current != partHint {
		return current, fmt.Errorf("wiersz %d: rozwiązanie musi następować po podpowiedzi", number)
	}
	if kind == lineHint {
		return partHint, nil
	}
	return partSolution, nil
}

func exercisePartAppend(exercise Exercise, current part, block Block) Exercise {
	assert.That(block != nil, "block must not be nil")
	switch current {
	case partStatement:
		exercise.Statement = append(exercise.Statement[:len(exercise.Statement):len(exercise.Statement)], block)
	case partHint:
		exercise.Hint = append(exercise.Hint[:len(exercise.Hint):len(exercise.Hint)], block)
	case partSolution:
		exercise.Solution = append(exercise.Solution[:len(exercise.Solution):len(exercise.Solution)], block)
	default:
		assert.Fail("unknown part %d", current)
	}
	return exercise
}

func exerciseComplete(exercise Exercise) error {
	assert.That(exercise.Line > 0, "an exercise must know its line")
	if len(exercise.Statement) == 0 {
		return fmt.Errorf("wiersz %d: zadanie bez treści", exercise.Line)
	}
	if len(exercise.Hint) == 0 {
		return fmt.Errorf("wiersz %d: zadanie bez podpowiedzi", exercise.Line)
	}
	if len(exercise.Solution) == 0 {
		return fmt.Errorf("wiersz %d: zadanie bez rozwiązania", exercise.Line)
	}
	return nil
}

func labelPlain(text string) string {
	assert.That(text != "", "a label needs text")
	stripped := text
	for index := ColorRed; index < ColorCount; index++ {
		stripped = strings.ReplaceAll(stripped, colorCommand+"{"+colorNames[index]+"}", "")
	}
	replacer := strings.NewReplacer("$", "", "\\", "", "{", "", "}", "", "^", "", "_", "", "**", "", "__", "")
	label := strings.Join(strings.Fields(replacer.Replace(stripped)), " ")
	assert.That(len(label) <= len(text), "a label never grows")
	return label
}

func blockConvert(raw rawBlock) (Block, error) {
	assert.That(len(raw.lines) > 0, "a raw block has lines")
	number := raw.lines[0].number
	switch raw.kind {
	case lineText, lineItem:
		texts := make([]string, 0, len(raw.lines))
		for _, line := range raw.lines {
			texts = append(texts, line.text)
		}
		inlines, err := inlineParse(strings.Join(texts, " "))
		if err != nil {
			return nil, fmt.Errorf("wiersz %d: %w", number, err)
		}
		if raw.kind == lineItem {
			return Item{Inlines: inlines}, nil
		}
		return Paragraph{Inlines: inlines}, nil
	case lineDisplay:
		math, err := mathParse(raw.lines[0].text, true)
		if err != nil {
			return nil, fmt.Errorf("wiersz %d: %w", number, err)
		}
		return Display{Math: math}, nil
	case lineSubheading:
		return headingConvert(raw.lines[0])
	case lineTable:
		return tableParse(raw.lines)
	case lineFigureStart:
		return figureParse(raw.lines)
	}
	return nil, fmt.Errorf("wiersz %d: nieoczekiwany rodzaj bloku", number)
}

func headingConvert(line sourceLine) (Block, error) {
	assert.That(line.kind == lineSubheading, "only a subheading line converts to a heading")
	assert.That(line.number > 0, "a subheading knows its line")
	if line.text == "" {
		return nil, fmt.Errorf("wiersz %d: pusty śródtytuł", line.number)
	}
	inlines, err := inlineParse(line.text)
	if err != nil {
		return nil, fmt.Errorf("wiersz %d: %w", line.number, err)
	}
	label := labelPlain(line.text)
	if label == "" {
		return nil, fmt.Errorf("wiersz %d: śródtytuł nie ma widocznego tekstu", line.number)
	}
	return Heading{Inlines: inlines, Label: label}, nil
}

func tableParse(lines []sourceLine) (Block, error) {
	assert.That(len(lines) > 0, "a table has rows")
	rows := make([][][]Inline, 0, len(lines))
	for _, line := range lines {
		text := strings.TrimSuffix(strings.TrimPrefix(line.text, "|"), "|")
		cells := strings.Split(text, "|")
		if len(cells) > tableColumnsMax {
			return nil, fmt.Errorf("wiersz %d: za dużo kolumn", line.number)
		}
		if len(rows) > 0 && len(cells) != len(rows[0]) {
			return nil, fmt.Errorf("wiersz %d: wiersz tabeli ma inną liczbę kolumn", line.number)
		}
		row := make([][]Inline, 0, len(cells))
		for _, cell := range cells {
			inlines, err := inlineParse(strings.TrimSpace(cell))
			if err != nil {
				return nil, fmt.Errorf("wiersz %d: %w", line.number, err)
			}
			row = append(row, inlines)
		}
		rows = append(rows, row)
	}
	assert.That(len(rows) == len(lines), "every line is a table row")
	return Table{Rows: rows}, nil
}
