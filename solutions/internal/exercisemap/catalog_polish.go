package exercisemap

import (
	"strconv"
	"strings"

	"github.com/Piechutowski/volt/assert"
)

var namesPolish = strings.NewReplacer(
	"Ex ", "Zad. ",
	"Question ", "Pyt. ",
	"Part ", "Podz. ",
	"PH ", "Dir. ",
	"Add ", "Dod. ",
	"Chocolates, one each", "Czekoladki, po 1",
	"Chocolates", "Czekoladki",
	"V1 Q", "W1 Z",
	"V2 Q", "W2 Z",
	" second", " drugie",
	" to ", " do ",
	" socks", " skarpetki",
	" crates", " skrzynki",
	" difference", " różnica",
	" people", " osoby",
	" crayons", " kredki",
	" probability", " prawdop.",
	" sum ", " suma ",
	" urn", " urna",
	" triangles", " trójkąty",
)

var missingPolish = map[string]string{
	"pred.5":   "Definiowanie własności formułą; pokazuje je tylko przykład z zajęć wydrukowany w zestawie",
	"pred.6":   "Język teorii mnogości z ∈ i = nie pojawia się na żadnym wykładzie",
	"proof.2f": "Różnica i dopełnienie zbiorów nie są zdefiniowane na tych wykładach; zob. wykład 2025 o zbiorach",
	"proof.2g": "Różnica i dopełnienie zbiorów nie są zdefiniowane na tych wykładach; zob. wykład 2025 o zbiorach",
	"proof.2h": "Różnica i dopełnienie zbiorów nie są zdefiniowane na tych wykładach; zob. wykład 2025 o zbiorach",
	"rel.14":   "Słowa nad alfabetem, Σ* i indeks relacji nie pojawiają się na żadnym wykładzie",
	"comb.p12": "Ustawienia przy okrągłym stole, (n − 1)!, nie pojawiają się na wykładzie",
	"comb.h81": "Stopnie wierzchołków należą do teorii grafów, której te wykłady nie obejmują",
	"comb.h9s": "Problem znajomych na imprezie, liczba Ramseya R(3, 3) = 6, nie pojawia się na wykładzie",
}

func (which section) titlePolish() string {
	titles := [sectionCount]string{
		"Rachunek zdań", "Rachunek predykatów", "Metody dowodzenia i indukcja", "Rekurencje",
		"Kombinatoryka", "Relacje", "Kolokwium próbne",
	}
	assert.That(which < sectionCount, "the section is known")
	assert.That(titles[which] != "", "every section has a Polish title")
	return titles[which]
}

func (which section) shortPolish() string {
	shorts := [sectionCount]string{"KRZ", "KRP", "Dow.", "Rek.", "Komb.", "Rel.", "Kol."}
	assert.That(which < sectionCount, "the section is known")
	assert.That(shorts[which] != "", "every section has a Polish short name")
	return shorts[which]
}

func exercisesPolish(count int) string {
	assert.That(count > 0, "a stage holds exercises")
	assert.That(count < exercisesMax, "a stage is bounded")
	ones, tens := count%10, count%100
	word := "zadań"
	switch {
	case count == 1:
		word = "zadanie"
	case ones >= 2 && ones <= 4 && (tens < 12 || tens > 14):
		word = "zadania"
	}
	return strconv.Itoa(count) + " " + word
}

func stageLinesPolish() []string {
	assert.That(len(stages) > 0, "there are stages to describe")
	lines := []string{}
	first := 1
	for _, next := range stages {
		last := first + len(next.entries) - 1
		lines = append(lines, "Kroki "+strconv.Itoa(first)+" do "+strconv.Itoa(last)+": "+
			next.section.titlePolish()+", "+exercisesPolish(len(next.entries)))
		first = last + 1
	}
	assert.That(len(lines) == len(stages), "every stage gets a line")
	return lines
}
