package exercisemap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const solverExampleMark = `ex "`

func solverExercisesRead(t *testing.T) map[string]bool {
	t.Helper()
	source, err := os.ReadFile("../../web/src/SolverTree.elm")
	if err != nil {
		t.Fatalf("the solver tree cannot be read: %v", err)
	}
	named := map[string]bool{}
	for _, piece := range strings.Split(string(source), solverExampleMark)[1:] {
		id, _, closed := strings.Cut(piece, `"`)
		if !closed || id == "" {
			t.Fatalf("the solver tree holds an example without an exercise id")
		}
		named[id] = true
	}
	if len(named) == 0 {
		t.Fatal("the solver tree names no exercise")
	}
	return named
}

func TestSolverNamesOnlyExercisesOfTheMap(t *testing.T) {
	index, err := catalogCheck(catalogBuild(stages))
	if err != nil {
		t.Fatalf("the catalog fails its check: %v", err)
	}
	for id := range solverExercisesRead(t) {
		if _, found := index[id]; !found {
			t.Errorf("the solver names %s, which is not in the catalog", id)
		}
	}
}

func TestSolverCoversEveryCombinatoricsExercise(t *testing.T) {
	named := solverExercisesRead(t)
	count := 0
	for _, item := range catalogBuild(stages) {
		if item.section != sectionCombinatorics {
			continue
		}
		count++
		if !named[item.id] {
			t.Errorf("no answer of the solver names %s, %s", item.id, item.name)
		}
	}
	if count == 0 {
		t.Fatal("the catalog holds no combinatorics exercise")
	}
}

func TestFrontendSourcesUseNoDash(t *testing.T) {
	paths, err := filepath.Glob("../../web/src/*.elm")
	if err != nil || len(paths) == 0 {
		t.Fatalf("the Elm sources cannot be found: %v", err)
	}
	for _, path := range paths {
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s cannot be read: %v", path, err)
		}
		if strings.ContainsAny(string(source), "\u2013\u2014") {
			t.Errorf("%s holds an en dash or an em dash", path)
		}
	}
}
