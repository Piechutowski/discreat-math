# Exercise map

`exercise_map.html` at the top of the repository is one interactive study map: every exercise of the exercise set and the mock test is a box. A click opens the exercise, and its hint and solution stay hidden until their buttons are pressed. `exercise_map.md` is the same list as text, with the solved exercises ticked.

## How it is built

The page is assembled by a Go program from five inputs:

* the exercise files in `content/en`, `content/pl`, `mock/en` and `mock/pl`, in the format described in `MARKUP.md`. The Polish files must hold the same exercises in the same order as the English ones, because the page pairs them one by one;
* the short theory in `maptheory/en` and `maptheory/pl`, one file per section in the section order, with a `heading` for every topic. It keeps only the definitions, properties and methods needed to solve the exercises, without examples. The Polish file of a section must have the same topics in the same order;
* `progress.txt` at the top of the repository, the list of solved exercises, one id per line;
* the Elm program in `web/src`, compiled to `web/build/elm.js`;
* the Tailwind style sheet, compiled from `web/style.css` to `web/build/style.css`.

The map itself, the boxes, what each one builds on and which exercise file each box shows, is in `internal/exercisemap/catalog*.go`. The program checks that every box has its text, that every exercise of the files has a box, and that every box comes after the boxes it builds on. Which theory topics each box needs is in `internal/exercisemap/catalog_theory.go`, and the program checks that every box names at least one topic and that every topic is needed by some box.

Run these from the `solutions` folder, in this order.

Compile the Elm program:

```bash
cd web && elm make src/Main.elm --optimize --output=build/elm.js && cd ..
```

Compile the style sheet with the Tailwind CLI:

```bash
cd web && tailwindcss -i style.css -o build/style.css --minify && cd ..
```

Assemble the page and the list:

```bash
go run ./cmd/exercisemap --content content --mock mock --theory maptheory --progress ../progress.txt --script web/build/elm.js --style web/build/style.css --html ../exercise_map.html --markdown ../exercise_map.md
```

## Progress

Ticks on the page are saved in the browser (`localStorage`, and a cookie when the page is served over the web). **Export progress** shows the ids of the solved exercises, one per line, and copies them. Pasting them into `progress.txt` and running the last command above stores them in the repository: the boxes then come ticked in the page, and ticked in `exercise_map.md`. **Reset to repository** in the page brings back the ticks stored in `progress.txt`.

The **EN** and **PL** buttons at the bottom right switch the whole page, the exercises, hints and solutions included, between English and Polish. The same switch sits at the top of an open exercise and of the theory panel, and the key **L** switches the language anywhere on the page, also while an exercise is open. The key does nothing while Ctrl, Alt or Cmd is held or while you type in a text field. The choice is saved the same way as the ticks. The Polish box titles are in `internal/exercisemap/catalog_polish_titles.go`.

## Theory

Every section has a **Theory** button next to its title. It opens all the theory of that section, with each topic folding open and closed, and **Open all** and **Close all** buttons. Every exercise also shows **Theory you need**: the topics it uses, each one opening in place above the exercise. Escape closes the theory panel.

## Solver

The **Solver** button at the bottom right, and next to the title of the combinatorics section, opens the decision tree of `combinatorics_key.md` as a list of questions. Click an answer or press its number, and Backspace goes one question back. A click on an earlier answer returns to that question. The last step shows the pattern, its formula and one field for each number. The result is exact, however long it is.

Under the formula are the exercises with the same pattern: the name fills in the numbers of the exercise, the arrow opens the exercise. When a question has several parts, solve each part, then press **This is only a part of the question** and join them.

The questions and the answers are in `web/src/SolverTree.elm`, the formulas in `web/src/Recipe.elm`, how a formula is computed and drawn in `web/src/Formula.elm`, and the long numbers in `web/src/Big.elm`. A test checks that the solver names only exercises of the map and that it covers every exercise of the combinatorics section.

## Links

A link such as `exercise_map.html#comb.p8` opens that exercise, and `exercise_map.html#comb.p8/solution` opens it with its theory, hint and solution shown. `exercise_map.html#theory/5` opens the theory of a section with every topic open, where the sections are numbered from 0 in the order of the page. `exercise_map.html#solver` opens the solver.
