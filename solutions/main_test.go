package main

import (
	"strings"
	"testing"
)

func TestDocumentParseMergesAChapterSplitAcrossFiles(t *testing.T) {
	texts := []sourceText{
		{name: "a.txt", text: "= R\nWstęp.\n+ Z1\nt\n?\np\n!\nr\n"},
		{name: "b.txt", text: "= R\n+ Z2\nt\n?\np\n!\nr\n"},
		{name: "c.txt", text: "= S\n+ Z3\nt\n?\np\n!\nr\n"},
	}
	document, err := documentParse(texts)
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
			_, err := documentParse(testCase.texts)
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("error %v does not name %q", err, testCase.want)
			}
		})
	}
}
