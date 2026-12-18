# wzory

Program w Go, który składa plik `../wzory_i_twierdzenia.pdf` z pliku `wzory.txt`. Czcionki DejaVu Sans i DejaVu Sans
Bold są osadzane w PDF w całości.

```
go run .
go test ./...
```

Flagi: `--source`, `--target`, `--font-regular`, `--font-bold`.

## Składnia `wzory.txt`

```ebnf
document        = { line , newline } , line ;
line            = blank | heading | bullet | display | row | paragraph ;
blank           = { " " } ;
heading         = ( "# " | "## " | "### " ) , inline ;
bullet          = ( "* " | "  * " ) , inline ;
display         = "> " , inline ;
row             = "|" , cell , "|" , { cell , "|" } ;
cell            = { escape | ? any character except "|" and "\" ? } ;
paragraph       = inline ;
inline          = { escape | bold | script | plain } ;
escape          = "\" , ? any character ? ;
bold            = "**" ;
script          = ( "^" | "_" ) , ( single | group ) ;
single          = ? any character except " ", "{", "}", "\", "^" and "_" ? ;
group           = "{" , { escape | ? any character except "{", "}", "\", "^" and "_" ? } , "}" ;
plain           = ? any character except "\", "^" and "_" ? ;
```

* `^` to indeks górny, `_` to indeks dolny. Indeks dolny, po którym od razu stoi górny, jest składany jeden nad drugim.
* Pogrubienie musi się zamknąć w tej samej linii. Grupy `{…}` nie zagnieżdżają się.
* Kolejne linie `row` tworzą tabelę, a jej pierwszy wiersz jest pogrubiony. Treść komórki jest dalej czytana jak
  `inline`. Tabela, która mieści się na stronie, nie dzieli się między strony.
* Nagłówek oraz linia kończąca się dwukropkiem trzymają się następnego bloku.
* Pierwszy nagłówek `# ` jest tytułem dokumentu.
* Limity: 8192 linie, 2048 znaków w linii, 8 kolumn, 64 wiersze tabeli, 64 strony.
