package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/Piechutowski/discreat-math/solutions/internal/markup"
)

func TestDocumentParseMergesAChapterSplitAcrossFiles(t *testing.T) {
	texts := []sourceText{
		{name: "a.txt", text: "= R\nWstęp.\n+ Z1\nt\n?\np\n!\nr\n"},
		{name: "b.txt", text: "= R\n+ Z2\nt\n?\np\n!\nr\n"},
		{name: "c.txt", text: "= S\n+ Z3\nt\n?\np\n!\nr\n"},
	}
	document, err := documentParse(texts, kindSolutions)
	if err != nil {
		t.Fatalf("parsing split chapters fails: %v", err)
	}
	if len(document.Chapters) != 2 {
		t.Fatalf("merged shape is wrong: %d chapters", len(document.Chapters))
	}
	first, second := len(document.Chapters[0].Exercises), len(document.Chapters[1].Exercises)
	if first != 2 || second != 1 {
		t.Fatalf("merged exercises are wrong: %d and %d", first, second)
	}
	if document.Chapters[0].Exercises[1].Label != "Z2" {
		t.Fatalf("the continuation is appended out of order")
	}
}

func TestDocumentParseRejectsAContinuationWithAnIntroAndAChapterWithoutExercises(t *testing.T) {
	cases := []struct {
		name  string
		texts []sourceText
		want  string
	}{
		{"continuation with an intro", []sourceText{
			{name: "a.txt", text: "= R\n+ Z1\nt\n?\np\n!\nr\n"},
			{name: "b.txt", text: "= R\nWstęp.\n+ Z2\nt\n?\np\n!\nr\n"},
		}, "nie może mieć wstępu"},
		{"chapter without exercises", []sourceText{
			{name: "a.txt", text: "= R\nWstęp.\n"},
		}, "nie ma zadań"},
		{"error names its file", []sourceText{
			{name: "zly.txt", text: "= R\n+ Z1\n$x\n?\np\n!\nr\n"},
		}, "zly.txt"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := documentParse(testCase.texts, kindSolutions)
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("error %v does not name %q", err, testCase.want)
			}
		})
	}
}

func TestTheoryParseMergesConsecutiveChaptersByAppendingTheirBlocks(t *testing.T) {
	texts := []sourceText{
		{name: "01.txt", text: "= Logika\n=== Spójniki\nAkapit pierwszy.\n"},
		{name: "02.txt", text: "= Logika\nAkapit drugi.\n\n= Relacje\n- punkt\n"},
	}
	document, err := documentParse(texts, kindTheory)
	if err != nil {
		t.Fatalf("parsing a split theory fails: %v", err)
	}
	if len(document.Chapters) != 2 {
		t.Fatalf("theory chapters were not merged: %d", len(document.Chapters))
	}
	intro := document.Chapters[0].Intro
	if len(intro) != 3 {
		t.Fatalf("the merged chapter has %d blocks, want 3", len(intro))
	}
	heading, ok := intro[0].(markup.Heading)
	if !ok || heading.Label != "Spójniki" {
		t.Fatalf("the first block is %#v, want the subheading", intro[0])
	}
	if paragraph, ok := intro[2].(markup.Paragraph); !ok || len(paragraph.Inlines) != 1 {
		t.Fatalf("the continuation is not appended at the end: %#v", intro[2])
	}
}

func TestTheoryRejectsExercisesSectionsAndPartMarkersNamingTheFile(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{"exercise", "= R\nWstęp.\n+ Z1\nt\n?\np\n!\nr\n"},
		{"section", "= R\nWstęp.\n== Sekcja\nDalej.\n"},
		{"hint marker", "= R\nWstęp.\n?\nPodpowiedź.\n"},
		{"empty chapter", "= R\n"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := documentParse([]sourceText{{name: "teoria_zla.txt", text: testCase.text}}, kindTheory)
			if err == nil || !strings.Contains(err.Error(), "teoria_zla.txt") {
				t.Fatalf("error %v does not name the file", err)
			}
		})
	}
	valid := []sourceText{{name: "dobra.txt", text: "= R\nWstęp.\n"}}
	if _, err := documentParse(valid, kindTheory); err != nil {
		t.Fatalf("a valid theory fails: %v", err)
	}
}

func TestMainExitsWithUsageWhenKindIsMissing(t *testing.T) {
	if os.Getenv("SOLUTIONS_MAIN_CHILD") == "1" {
		os.Args = []string{"solutions", "--source", "content/pl", "--lang", "pl", "--output", "nie_powstanie.pdf"}
		main()
		return
	}
	command := exec.Command(os.Args[0], "-test.run=^TestMainExitsWithUsageWhenKindIsMissing$")
	command.Env = append(os.Environ(), "SOLUTIONS_MAIN_CHILD=1")
	output, err := command.CombinedOutput()
	exitError, ok := err.(*exec.ExitError)
	if !ok || exitError.ExitCode() != 2 {
		t.Fatalf("main without --kind ends with %v, output %q", err, output)
	}
	if !strings.Contains(string(output), "--kind solutions|theory") {
		t.Fatalf("the usage does not name --kind: %q", output)
	}
}

func TestKindIsRequiredAndChecked(t *testing.T) {
	for _, name := range []string{"solutions", "theory"} {
		if _, err := kindFind(name); err != nil {
			t.Fatalf("kind %q is rejected: %v", name, err)
		}
	}
	for _, name := range []string{"", "Theory", "solution", "teoria"} {
		if _, err := kindFind(name); err == nil {
			t.Fatalf("kind %q is accepted", name)
		}
	}
	err := run("", "content/pl", "pl", "nie_powstanie.pdf")
	if err == nil || !strings.Contains(err.Error(), "nieznany rodzaj") {
		t.Fatalf("a missing kind gives %v", err)
	}
	err = run("both", "content/pl", "pl", "nie_powstanie.pdf")
	if err == nil || !strings.Contains(err.Error(), "dostępne: solutions, theory") {
		t.Fatalf("an unknown kind gives %v", err)
	}
}
