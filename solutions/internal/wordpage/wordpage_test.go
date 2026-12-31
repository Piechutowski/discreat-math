package wordpage

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

const validSheet = "= TEAM | shape | C(n, k) | Choose. | team; pair\n" +
	"+ Ex 1 | C(5, 2) = 10\nHow many [teams of 2](TEAM) are there?\n"

func fileText(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s cannot be read: %v", path, err)
	}
	return string(content)
}

func sheetRead(t *testing.T) sheet {
	t.Helper()
	parsed, err := sheetParse(fileText(t, "../../words/combinatorics.txt"))
	if err != nil {
		t.Fatalf("the sheet does not parse: %v", err)
	}
	return parsed
}

func TestSheetHoldsEveryCombinatoricsExercise(t *testing.T) {
	list := fileText(t, "../../../exercise_map.md")
	_, tail, found := strings.Cut(list, "\n## Combinatorics\n")
	if !found {
		t.Fatal("the exercise list has no combinatorics section")
	}
	section, _, _ := strings.Cut(tail, "\n## ")
	names := regexp.MustCompile(`: \*\*(.+?)\*\*, `).FindAllStringSubmatch(section, -1)
	if len(names) == 0 {
		t.Fatal("the combinatorics section names no exercise")
	}
	asked := map[string]bool{}
	for _, item := range sheetRead(t).patterns {
		for _, one := range item.questions {
			asked[one.name] = true
		}
	}
	for _, match := range names {
		name := strings.ReplaceAll(match[1], `\*`, "*")
		covered := asked[name]
		for one := range asked {
			covered = covered || strings.HasPrefix(one, name+", ")
		}
		if !covered {
			t.Errorf("no question of the sheet comes from %s", name)
		}
	}
}

func TestEveryCalculationIsInTheCombinatoricsKey(t *testing.T) {
	key := fileText(t, "../../../combinatorics_key.md")
	for _, item := range sheetRead(t).patterns {
		for _, asked := range item.questions {
			if !strings.Contains(key, "`"+asked.calculation+"`") && !strings.Contains(key, "| "+asked.calculation) {
				t.Errorf("%s: the key does not hold %s", asked.name, asked.calculation)
			}
		}
	}
}

func TestSheetParseRejectsBrokenSheets(t *testing.T) {
	if _, err := sheetParse(validSheet); err != nil {
		t.Fatalf("the valid sheet is rejected: %v", err)
	}
	cases := map[string]string{
		"nothing":                 "",
		"a question first":        "+ Ex 1 | 1\nWords\n",
		"text before a question":  "= TEAM | shape | C(n, k) | Choose. | team\nWords\n",
		"an unknown family":       strings.Replace(validSheet, "shape", "size", 1),
		"a missing field":         strings.Replace(validSheet, " | team; pair", "", 1),
		"an empty field":          strings.Replace(validSheet, "Choose.", " ", 1),
		"an unknown pattern":      strings.Replace(validSheet, "](TEAM)", "](ROW)", 1),
		"no marked words":         strings.Replace(validSheet, "[teams of 2](TEAM)", "teams", 1),
		"an open mark":            strings.Replace(validSheet, "](TEAM)", "", 1),
		"a question without text": strings.Replace(validSheet, "How many [teams of 2](TEAM) are there?\n", "", 1),
		"two texts":               validSheet + "Another text\n",
		"the same pattern twice":  validSheet + validSheet,
	}
	for name, source := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := sheetParse(source); err == nil {
				t.Fatalf("the parser accepts a sheet with %s", name)
			}
		})
	}
}

func TestPageIsSelfContainedAndUsesNoDash(t *testing.T) {
	page, err := PageBuild(Input{Words: fileText(t, "../../words/combinatorics.txt"), Style: "body {}"})
	if err != nil {
		t.Fatalf("the page is not built: %v", err)
	}
	if strings.ContainsAny(page, "\u2013\u2014") {
		t.Error("the page holds an en dash or an em dash")
	}
	for _, outside := range []string{"<script", "<link", "http:", "https:", "url("} {
		if strings.Contains(page, outside) {
			t.Errorf("the page holds %s", outside)
		}
	}
}

func TestFormulaDrawsPowersAndChoices(t *testing.T) {
	drawn := formulaHTML("C(10, 3) * 2^7 = ceil(35/4)")
	for _, part := range []string{"<span>10</span><span>3</span>", ">7</sup>", "⌈35/4⌉", " · "} {
		if !strings.Contains(drawn, part) {
			t.Errorf("the formula %s misses %s", drawn, part)
		}
	}
}
