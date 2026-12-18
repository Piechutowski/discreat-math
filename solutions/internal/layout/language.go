package layout

import (
	"errors"

	"github.com/Piechutowski/volt/assert"
)

type Language struct {
	code              string
	bookTitle         string
	coverTitle        string
	coverSubtitle     string
	coverParagraphs   []string
	contents          string
	contentsTasks     string
	contentsSolutions string
	partTasks         string
	partSolutions     string
	labelHint         string
	labelSolution     string
	labelStatement    string
	linkToSolution    string
	linkToTask        string
	theoryBookTitle   string
	theoryTitle       string
	theorySubtitle    string
	theoryParagraphs  []string
	theoryLabel       string
	theoryPage        string
}

func Polish() Language {
	language := Language{
		code:          "pl",
		bookTitle:     "Matematyka dyskretna: rozwiązania zadań z podpowiedziami",
		coverTitle:    "Matematyka dyskretna",
		coverSubtitle: "Rozwiązania zadań z podpowiedziami",
		coverParagraphs: []string{
			"Opracowanie obejmuje zadania z polskiej wersji zestawu ćwiczeń z matematyki dyskretnej, od logiki do " +
				"relacji. Każdy rozdział ma dwie części.",
			"Część „Zadania i podpowiedzi” podaje treść każdego zadania oraz ramkę z podpowiedzią: jakie definicje, " +
				"twierdzenia i wzory warto przywołać. Warto spróbować rozwiązać zadanie samodzielnie, zanim zajrzy " +
				"się dalej.",
			"Część „Rozwiązania” przypomina treść i podaje pełne rozwiązanie. Napis „rozwiązanie →” przy zadaniu " +
				"prowadzi do rozwiązania, a „← treść i podpowiedź” z powrotem. Zakładki pliku PDF prowadzą do " +
				"każdego rozdziału i każdego zadania.",
			"Oznaczenia jak na zajęciach: ∼ to negacja, ∧ koniunkcja, ∨ alternatywa, → implikacja, ≡ równoważność, " +
				"a v(p) to wartość logiczna zdania p.",
		},
		contents:          "Spis treści",
		contentsTasks:     "zadania, s. ",
		contentsSolutions: "rozwiązania, s. ",
		partTasks:         "Zadania i podpowiedzi",
		partSolutions:     "Rozwiązania",
		labelHint:         "Podpowiedź",
		labelSolution:     "Rozwiązanie",
		labelStatement:    "Treść",
		linkToSolution:    "rozwiązanie →",
		linkToTask:        "← treść i podpowiedź",
		theoryBookTitle:   "Matematyka dyskretna: teoria potrzebna do rozwiązywania zadań",
		theoryTitle:       "Matematyka dyskretna",
		theorySubtitle:    "Teoria potrzebna do rozwiązywania zadań",
		theoryParagraphs: []string{
			"Zwięzłe zestawienie definicji, twierdzeń i wzorów z wykładów, których wymagają zadania z zestawu " +
				"ćwiczeń. Rozdziały idą w tej samej kolejności co zestaw zadań.",
			"Zakładki pliku PDF prowadzą do każdego rozdziału i każdego śródtytułu.",
		},
		theoryLabel: "Teoria",
		theoryPage:  "s. ",
	}
	languageCheck(language)
	return language
}

func English() Language {
	language := Language{
		code:          "en",
		bookTitle:     "Discrete Mathematics: solutions to the exercises, with hints",
		coverTitle:    "Discrete Mathematics",
		coverSubtitle: "Solutions to the exercises, with hints",
		coverParagraphs: []string{
			"This booklet covers the exercises of the English version of the discrete mathematics exercise set, " +
				"from logic to relations. Every chapter has two parts.",
			"The part “Exercises and hints” gives the statement of every exercise and a box with a hint: the " +
				"definitions, theorems and formulas worth recalling. Try to solve the exercise on your own before " +
				"reading further.",
			"The part “Solutions” repeats the statement and gives a full solution. The label “solution →” next to " +
				"an exercise leads to its solution, and “← statement and hint” leads back. The bookmarks of the PDF " +
				"file lead to every chapter and every exercise.",
			"Notation as in class: ∼ is negation, ∧ conjunction, ∨ disjunction, → implication, ≡ equivalence, and " +
				"v(p) is the truth value of the proposition p.",
		},
		contents:          "Contents",
		contentsTasks:     "exercises, p. ",
		contentsSolutions: "solutions, p. ",
		partTasks:         "Exercises and hints",
		partSolutions:     "Solutions",
		labelHint:         "Hint",
		labelSolution:     "Solution",
		labelStatement:    "Statement",
		linkToSolution:    "solution →",
		linkToTask:        "← statement and hint",
		theoryBookTitle:   "Discrete Mathematics: theory needed for the exercises",
		theoryTitle:       "Discrete Mathematics",
		theorySubtitle:    "Theory needed for the exercises",
		theoryParagraphs: []string{
			"A compact summary of the definitions, theorems and formulas from the lectures that the exercises " +
				"need. The chapters follow the order of the exercise set.",
			"The bookmarks of the PDF file lead to every chapter and every subheading.",
		},
		theoryLabel: "Theory",
		theoryPage:  "p. ",
	}
	languageCheck(language)
	return language
}

func LanguageFind(code string) (Language, error) {
	for _, language := range []Language{Polish(), English()} {
		if language.code == code {
			assert.That(language.code != "", "a found language has a code")
			return language, nil
		}
	}
	return Language{}, errors.New("nieznany język " + code + ", dostępne: pl, en")
}

func languageCheck(language Language) {
	assert.That(len(language.code) == 2, "a language code has two letters")
	assert.That(len(language.coverParagraphs) > 0, "a cover explains the book")
	assert.That(len(language.theoryParagraphs) > 0, "a theory cover explains the theory")
	for _, text := range []string{
		language.bookTitle, language.coverTitle, language.coverSubtitle, language.contents,
		language.contentsTasks, language.contentsSolutions, language.partTasks, language.partSolutions,
		language.labelHint, language.labelSolution, language.labelStatement, language.linkToSolution,
		language.linkToTask, language.theoryBookTitle, language.theoryTitle, language.theorySubtitle,
		language.theoryLabel, language.theoryPage,
	} {
		assert.That(text != "", "every interface text is set")
	}
	assert.That(language.partTasks != language.partSolutions, "the two parts have different names")
}
