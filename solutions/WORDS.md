# Combinatorics words

`combinatorics_words.html` at the top of the repository shows which words of a question mean which pattern. It is one page without a script: a table of words and patterns, and under it every combinatorics question with its deciding words in colour. A click on a row of the table goes to the questions of that pattern.

## The sheet

Everything on the page comes from `words/combinatorics.txt`:

```ebnf
sheet       = pattern , { pattern } ;
pattern     = "= " , name , " | " , family , " | " , formula , " | " , advice , " | " , cues , newline ,
              question , { question } ;
family      = "shape" | "condition" | "certain" ;
cues        = words , { "; " , words } ;
question    = "+ " , exercise , " | " , calculation , newline , text , newline , [ "> " , text , newline ] ;
text        = part , { part } ;
part        = words | "[" , words , "](" , name , ")" ;
```

The `name` in a marked part is the name of a pattern. Empty lines are skipped. A question must mark at least one part with the pattern it stands under. In a formula, `C(n, k)`, `n^k` and `ceil(a/b)` are drawn as in the lectures.

A test checks that every combinatorics exercise of `exercise_map.md` is on the sheet, and that every calculation is one of `combinatorics_key.md`.

## How it is built

Run these from the `solutions` folder.

Compile the style sheet with the Tailwind CLI:

```bash
tailwindcss -i words/style.css -o words/build/style.css --minify
```

Write the page:

```bash
go run ./cmd/wordpage --words words/combinatorics.txt --style words/build/style.css --html ../combinatorics_words.html
```
