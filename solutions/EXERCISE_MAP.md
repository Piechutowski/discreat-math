# Exercise map

`exercise_map.html` at the top of the repository is one interactive study map: every exercise of the exercise set and the mock test is a box. A click opens the exercise, and its hint and solution stay hidden until their buttons are pressed. `exercise_map.md` is the same list as text, with the solved exercises ticked.

## How it is built

The page is assembled by a Go program from four inputs:

* the exercise files in `content/en`, `content/pl`, `mock/en` and `mock/pl`, in the format described in `MARKUP.md`. The Polish files must hold the same exercises in the same order as the English ones, because the page pairs them one by one;
* `progress.txt` at the top of the repository, the list of solved exercises, one id per line;
* the Elm program in `web/src`, compiled to `web/build/elm.js`;
* the Tailwind style sheet, compiled from `web/style.css` to `web/build/style.css`.

The map itself, the boxes, what each one builds on and which exercise file each box shows, is in `internal/exercisemap/catalog*.go`. The program checks that every box has its text, that every exercise of the files has a box, and that every box comes after the boxes it builds on.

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
go run ./cmd/exercisemap --content content --mock mock --progress ../progress.txt --script web/build/elm.js --style web/build/style.css --html ../exercise_map.html --markdown ../exercise_map.md
```

## Progress

Ticks on the page are saved in the browser (`localStorage`, and a cookie when the page is served over the web). **Export progress** shows the ids of the solved exercises, one per line, and copies them. Pasting them into `progress.txt` and running the last command above stores them in the repository: the boxes then come ticked in the page, and ticked in `exercise_map.md`. **Reset to repository** in the page brings back the ticks stored in `progress.txt`.

The **EN** and **PL** buttons at the bottom right switch the whole page, the exercises, hints and solutions included, between English and Polish. The choice is saved the same way as the ticks. The Polish box titles are in `internal/exercisemap/catalog_polish_titles.go`.

A link such as `exercise_map.html#comb.p8` opens that exercise, and `exercise_map.html#comb.p8/solution` opens it with its hint and solution shown.
