package exercisemap

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestCatalogPassesItsOwnCheck(t *testing.T) {
	exercises := catalogBuild(stages)
	index, err := catalogCheck(exercises)
	if err != nil {
		t.Fatalf("the catalog fails its check: %v", err)
	}
	if len(index) != len(exercises) {
		t.Fatalf("the index has %d entries for %d exercises", len(index), len(exercises))
	}
}

func TestCatalogCheckRejectsBrokenCatalogs(t *testing.T) {
	valid := exercise{id: "a", name: "Ex 1", title: "Title", lecture: "01a p.1", section: sectionPropositional}
	cases := map[string][]exercise{
		"empty catalog":        {},
		"duplicate id":         {valid, valid},
		"need not yet seen":    {withNeeds(valid, "b"), withID(valid, "b")},
		"need on itself":       {withNeeds(valid, "a")},
		"need named twice":     {valid, withNeeds(withID(valid, "b"), "a", "a")},
		"too many needs":       {valid, withNeeds(withID(valid, "b"), "a", "a", "a", "a", "a")},
		"empty title":          {withTitle(valid, "")},
		"title too long":       {withTitle(valid, strings.Repeat("x", titleRunesMax+1))},
		"en dash in the title": {withTitle(valid, "one \u2013 two")},
		"em dash in the title": {withTitle(valid, "one \u2014 two")},
		"outside without need": {withMissing(valid, "something")},
		"unknown section":      {withSection(valid, sectionCount)},
	}
	for name, catalog := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := catalogCheck(catalog); err == nil {
				t.Fatalf("the check accepts a catalog with %s", name)
			}
		})
	}
}

func TestEveryGraphPlacesBoxesWithoutOverlapAndEdgesDownwards(t *testing.T) {
	exercises := catalogBuild(stages)
	index, err := catalogCheck(exercises)
	if err != nil {
		t.Fatalf("the catalog fails its check: %v", err)
	}
	for which := range sectionCount {
		drawing := graphBuild(exercises, index, which)
		for first, one := range drawing.nodes {
			if one.x < 0 || one.x+nodeWidth > canvasWidth || one.y+nodeHeight > drawing.height {
				t.Fatalf("%s: box %s leaves the canvas", which.title(), exercises[one.exercise].id)
			}
			for _, other := range drawing.nodes[first+1:] {
				apart := one.x+nodeWidth <= other.x || other.x+nodeWidth <= one.x
				if !apart && one.y == other.y {
					t.Fatalf("%s: boxes %s and %s overlap", which.title(),
						exercises[one.exercise].id, exercises[other.exercise].id)
				}
			}
		}
		for _, line := range drawing.edges {
			if drawing.nodes[line.from].y >= drawing.nodes[line.to].y {
				t.Fatalf("%s: an edge runs upwards", which.title())
			}
		}
	}
}

func contentFilesRead(t *testing.T, language string) []ContentFile {
	t.Helper()
	files := []ContentFile{}
	for _, folder := range []string{"../../content/" + language, "../../mock/" + language} {
		paths, err := filepath.Glob(filepath.Join(folder, "*.txt"))
		if err != nil || len(paths) == 0 {
			t.Fatalf("%s holds no exercise files: %v", folder, err)
		}
		sort.Strings(paths)
		for _, path := range paths {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("%s cannot be read: %v", path, err)
			}
			name := strings.TrimSuffix(filepath.Base(path), ".txt")
			files = append(files, ContentFile{Name: name, Text: string(data)})
		}
	}
	return files
}

func testInput(t *testing.T, progress string) Input {
	t.Helper()
	return Input{
		Progress: progress, Content: contentFilesRead(t, "en"), ContentPolish: contentFilesRead(t, "pl"),
		Theory: theoryFilesRead(t, "en"), TheoryPolish: theoryFilesRead(t, "pl"),
		Script: "var Elm = {};", Style: "body {}",
	}
}

func theoryFilesRead(t *testing.T, language string) []ContentFile {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("../../maptheory", language, "*.txt"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("the %s theory folder holds no files: %v", language, err)
	}
	sort.Strings(paths)
	files := []ContentFile{}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s cannot be read: %v", path, err)
		}
		files = append(files, ContentFile{Name: strings.TrimSuffix(filepath.Base(path), ".txt"), Text: string(data)})
	}
	return files
}

func TestEveryTheoryTopicIsNeededAndEveryExerciseNamesItsTheory(t *testing.T) {
	view, parsed, err := atlasBuild(testInput(t, ""))
	if err != nil {
		t.Fatalf("matching the exercises with the theory fails: %v", err)
	}
	if len(parsed.topics) != len(parsed.topicsPolish) {
		t.Fatalf("%d English and %d Polish topics", len(parsed.topics), len(parsed.topicsPolish))
	}
	broken := theoryLinksAll()
	broken["prop.1"] = []string{"01_propositional_calculus/No such topic"}
	if _, err := theoryCheck(view.exercises, parsed.topics, broken); err == nil {
		t.Fatalf("the check accepts an exercise that names a missing topic")
	}
	unused := theoryLinksAll()
	unused["prop.9"] = []string{tRelations}
	unused["proof.2f"] = []string{tSetsEquals}
	unused["proof.2g"] = []string{tSetsEquals}
	unused["proof.2h"] = []string{tSetsEquals}
	if _, err := theoryCheck(view.exercises, parsed.topics, unused); err == nil {
		t.Fatalf("the check accepts a topic that no exercise needs")
	}
	foreign := theoryLinksAll()
	foreign["rec.1"] = []string{tDirect}
	if _, err := theoryCheck(view.exercises, parsed.topics, foreign); err == nil {
		t.Fatalf("the check accepts an exercise with no topic of its own section")
	}
	for _, found := range parsed.topics {
		if strings.HasPrefix(found.key, "03_recurrences/") && found.section != sectionRecurrence {
			t.Fatalf("the topic %s is placed in section %d", found.key, found.section)
		}
	}
}

func TestPolishFilesPairWithEnglishFilesExerciseByExercise(t *testing.T) {
	english, err := contentParse(contentFilesRead(t, "en"))
	if err != nil {
		t.Fatalf("the English files do not parse: %v", err)
	}
	polish, err := contentParse(contentFilesRead(t, "pl"))
	if err != nil {
		t.Fatalf("the Polish files do not parse: %v", err)
	}
	pairs, err := contentPaired(english, polish)
	if err != nil {
		t.Fatalf("the files do not pair: %v", err)
	}
	if pairs["mock_test/Version 2, question 5"] != "mock_test/Wersja 2, zadanie 5" {
		t.Fatalf("the last mock question pairs with %q", pairs["mock_test/Version 2, question 5"])
	}
	shorter := polish
	shorter.fileKeys = append([][]string{}, polish.fileKeys...)
	shorter.fileKeys[0] = shorter.fileKeys[0][1:]
	if _, err := contentPaired(english, shorter); err == nil {
		t.Fatalf("the pairing accepts a Polish file with an exercise missing")
	}
	socks, part := namesPolish.Replace("PH 6 socks"), namesPolish.Replace("Ex 1 a to d")
	if socks != "Dir. 6 skarpetki" || part != "Zad. 1 a do d" {
		t.Fatalf("Polish names are wrong: %q", namesPolish.Replace("PH 6 socks"))
	}
	if exercisesPolish(1) != "1 zadanie" || exercisesPolish(22) != "22 zadania" || exercisesPolish(12) != "12 zadań" {
		t.Fatalf("Polish plurals are wrong")
	}
}

func TestPagesNameEveryExerciseAndUseNoDash(t *testing.T) {
	pages, err := PagesBuild(testInput(t, ""))
	if err != nil {
		t.Fatalf("building the pages fails: %v", err)
	}
	for _, item := range catalogBuild(stages) {
		if !strings.Contains(pages.Markdown, "**"+markdownEscaped(item.name)+"**, "+markdownEscaped(item.title)) {
			t.Fatalf("the Markdown page misses %s", item.id)
		}
	}
	for _, dash := range dashesForbidden {
		if strings.Contains(pages.HTML, dash) || strings.Contains(pages.Markdown, dash) {
			t.Fatalf("a page contains the dash %q", dash)
		}
	}
}

func TestChainsFollowNeedsBothWays(t *testing.T) {
	exercises := catalogBuild(stages)
	index, err := catalogCheck(exercises)
	if err != nil {
		t.Fatalf("the catalog fails its check: %v", err)
	}
	links := chainsBuild(exercises, index)
	cases := []struct {
		earlier string
		later   string
	}{
		{earlier: "prop.5", later: "prop.8"},
		{earlier: "proof.1i", later: "prop.10"},
		{earlier: "rec.14", later: "rec.5"},
		{earlier: "rel.12.2", later: "comb.h12s"},
	}
	for _, pair := range cases {
		first, second := index[pair.earlier], index[pair.later]
		if !links.ancestors[second][first] {
			t.Fatalf("%s is not an ancestor of %s", pair.earlier, pair.later)
		}
		if !links.descendants[first][second] {
			t.Fatalf("%s is not a descendant of %s", pair.later, pair.earlier)
		}
		if links.ancestors[first][second] {
			t.Fatalf("%s is an ancestor of the earlier %s", pair.later, pair.earlier)
		}
	}
}

func TestEveryBoxHasItsTextAndEveryTextHasABox(t *testing.T) {
	view, parsed, err := atlasBuild(testInput(t, ""))
	if err != nil {
		t.Fatalf("matching the boxes with the exercise files fails: %v", err)
	}
	data := dataBuild(view, parsed, sourcesAll())
	for _, item := range data.Exercises {
		for _, entry := range item.Entries {
			if len(data.Entries[entry].Statement) == 0 || len(data.Entries[entry].Solution) == 0 {
				t.Fatalf("%s shows an exercise without a statement or a solution", item.ID)
			}
		}
	}
	broken := sourcesAll()
	broken["prop.1"] = []string{"01_propositional_calculus/Exercise 99"}
	if err := sourcesCheck(view.exercises, parsed.english, broken); err == nil {
		t.Fatalf("the check accepts a box that points to a missing exercise")
	}
}

func TestPageCarriesTheDataAndTheMarkdownTicksSolvedExercises(t *testing.T) {
	pages, err := PagesBuild(testInput(t, "prop.1\n\n  comb.p8  \n"))
	if err != nil {
		t.Fatalf("building the pages fails: %v", err)
	}
	start := strings.Index(pages.HTML, "id=\"exercise-data\">") + len("id=\"exercise-data\">")
	end := strings.Index(pages.HTML[start:], "</script>")
	data := jsonData{}
	if err := json.Unmarshal([]byte(pages.HTML[start:start+end]), &data); err != nil {
		t.Fatalf("the embedded data does not decode: %v", err)
	}
	if len(data.Exercises) != len(catalogBuild(stages)) {
		t.Fatalf("the data holds %d exercises", len(data.Exercises))
	}
	done := 0
	for _, item := range data.Exercises {
		if item.Done {
			done++
		}
	}
	if done != 2 {
		t.Fatalf("the data marks %d exercises as done, want 2", done)
	}
	if !strings.Contains(pages.Markdown, "* [x] Step 1: **Ex 1**") {
		t.Fatalf("the Markdown list does not tick the solved Ex 1")
	}
	if !strings.Contains(pages.Markdown, "Solved: 2 of ") {
		t.Fatalf("the Markdown list does not count the solved exercises")
	}
}

func TestProgressParseRejectsBrokenFiles(t *testing.T) {
	index, err := catalogCheck(catalogBuild(stages))
	if err != nil {
		t.Fatalf("the catalog fails its check: %v", err)
	}
	cases := map[string]string{
		"unknown exercise": "prop.1\nprop.99\n",
		"exercise twice":   "prop.1\nprop.1\n",
		"line too long":    strings.Repeat("x", progressLineRunesMax+1),
		"too many lines":   strings.Repeat("\n", progressLinesMax),
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := progressParse(text, index); err == nil {
				t.Fatalf("the parser accepts a progress file with %s", name)
			}
		})
	}
	done, err := progressParse("\r\nprop.1\r\n\t rel.10 \n", index)
	if err != nil {
		t.Fatalf("the parser rejects a valid file: %v", err)
	}
	if len(done) != 2 || !done[index["prop.1"]] || !done[index["rel.10"]] {
		t.Fatalf("the parser reads the wrong exercises: %v", done)
	}
}

func FuzzProgressParse(f *testing.F) {
	index, err := catalogCheck(catalogBuild(stages))
	if err != nil {
		f.Fatalf("the catalog fails its check: %v", err)
	}
	f.Add("prop.1\ncomb.p8\n")
	f.Add("")
	f.Add("prop.1\nprop.1")
	f.Fuzz(func(t *testing.T, text string) {
		done, err := progressParse(text, index)
		if err != nil {
			return
		}
		for position := range done {
			if position < 0 || position >= len(index) {
				t.Fatalf("the parser marks position %d outside the catalog", position)
			}
		}
	})
}

func withID(item exercise, id string) exercise {
	item.id = id
	return item
}

func withTitle(item exercise, title string) exercise {
	item.title = title
	return item
}

func withMissing(item exercise, missing string) exercise {
	item.missing = missing
	return item
}

func withSection(item exercise, which section) exercise {
	item.section = which
	return item
}

func withNeeds(item exercise, needs ...string) exercise {
	item.needs = needs
	return item
}
