# Znaczniki plików z rozwiązaniami

Program `solutions` czyta wszystkie pliki `*.txt` z katalogu podanego w `--source`, w kolejności nazw, i składa z nich jeden dokument. Rozdział o tym samym tytule co poprzedni jest jego dalszym ciągiem: jego zadania dołączają do poprzedniego rozdziału, a sam nie może mieć wstępu. Każde zadanie ma trzy części: treść, podpowiedź i rozwiązanie. Z dokumentu powstaje jeden plik PDF w trybie ciemnym, w którym każdy rozdział ma część z zadaniami i podpowiedziami oraz część z rozwiązaniami. Opcja `--lang` wybiera język napisów, które dodaje sam program (strona tytułowa, spis treści, nazwy części i ramek, odsyłacze): `pl` albo `en`. Treść po polsku leży w `content/pl`, a po angielsku w `content/en`.

Uruchomienie z katalogu `solutions`, wersja polska:

```bash
go run . --source content/pl --lang pl --output ../pdf_pl/00__exercises_solutions_dark.pdf
```

Wersja angielska:

```bash
go run . --source content/en --lang en --output ../00__exercises_solutions_dark.pdf
```

## Wiersze

Plik jest ciągiem wierszy. O rodzaju wiersza decyduje jego początek. Spacje i tabulatory na końcu wiersza są pomijane. Pusty wiersz kończy akapit, punkt i tabelę. Wiersz zwykłego tekstu, który następuje bez pustego wiersza po punkcie listy, dalej należy do tego punktu, dlatego po liście przed akapitem stawia się pusty wiersz. Wnętrze rysunku (między `@rys` a `@`) jest czytane osobno, według gramatyki rysunku.

```ebnf
dokument      = { pusty } , rozdzial , { rozdzial } ;
rozdzial      = "= " , linia , koniec , { blok } , { [ sekcja ] , zadanie } ;
sekcja        = "== " , linia , koniec , { pusty } ;
zadanie       = "+ " , linia , koniec ,
                blok , { blok } ,
                { pusty } , "?" , koniec , blok , { blok } ,
                { pusty } , "!" , koniec , blok , { blok } ;
blok          = { pusty } , ( akapit | punkt | wzor | tabela | rysunek ) ;
akapit        = wiersz_tekstu , { wiersz_tekstu } ;
punkt         = "- " , linia , koniec , { wiersz_tekstu } ;
wzor          = "$$ " , matematyka , [ " $$" ] , koniec ;
tabela        = wiersz_tabeli , { wiersz_tabeli } ;
wiersz_tabeli = "|" , komorka , { "|" , komorka } , [ "|" ] , koniec ;
komorka       = linia ;
wiersz_tekstu = linia , koniec ;
pusty         = koniec ;
koniec        = ? znak nowego wiersza ? ;
```

Wiersz tekstu nie może zaczynać się od żadnego z oznaczeń `= `, `== `, `+ `, `- `, `$$ `, `@rys `, `|`, ani być samym znakiem `?` lub `!`. Pierwszy wiersz tabeli jest jej nagłówkiem, a każdy wiersz tabeli ma tyle samo komórek.

## Tekst w wierszu

```ebnf
linia     = { fragment } ;
fragment  = zwykly
          | "**" , linia , "**"
          | "__" , linia , "__"
          | "$" , matematyka , "$"
          | ucieczka ;
ucieczka  = "\$" | "\*" | "\_" ;
zwykly    = ? dowolne znaki poza $ oraz parami ** i __ ? ;
```

`**tekst**` to pogrubienie, `__tekst__` kursywa, a `$...$` wzór w tekście. Ucieczka `\$`, `\*` lub `\_` wstawia sam znak, np. tytuł `Zadanie 24\*\*` daje „Zadanie 24**”. Tytuł zadania musi zawierać widoczny tekst, bo trafia do zakładek pliku PDF.

## Wzory

```ebnf
matematyka = { element } ;
element    = atom , [ indeksy ] ;
indeksy    = "^" , argument , [ "_" , argument ]
           | "_" , argument , [ "^" , argument ] ;
argument   = grupa | znak | polecenie ;
atom       = znak
           | polecenie
           | grupa
           | "\frac" , grupa , grupa
           | "\binom" , grupa , grupa
           | "\sqrt" , grupa
           | "\text" , "{" , zwykly , "}" ;
grupa      = "{" , matematyka , "}" ;
polecenie  = "\" , litera , { litera }
           | "\" , ( "," | ":" | ";" | "!" | "{" | "}" | "|" ) ;
znak       = ? litera, cyfra lub symbol z listy poniżej ? ;
```

Indeks górny i dolny mogą wystąpić przy atomie najwyżej po razie. Przy `\sum` i `\prod` we wzorze wyświetlanym symbol jest powiększony, a indeksy stoją nad nim i pod nim; w pozostałych przypadkach, także przy `\lim`, stoją z prawej strony.

Dostępne polecenia:

| grupa | polecenia |
| --- | --- |
| odstępy | `\,` `\:` `\;` `\!` `\quad` `\qquad` |
| strzałki | `\to` `\rightarrow` `\leftarrow` `\leftrightarrow` `\iff` `\Leftrightarrow` `\implies` `\Rightarrow` `\Leftarrow` `\rightsquigarrow` |
| relacje | `\equiv` `\le` `\leq` `\ge` `\geq` `\ne` `\neq` `\approx` `\in` `\notin` `\subset` `\subseteq` `\supset` `\supseteq` `\nsubseteq` `\mid` `\cong` `\perp` `\models` `\sim` |
| działania | `\land` `\wedge` `\lor` `\vee` `\ast` `\cup` `\cap` `\times` `\cdot` `\setminus` `\oplus` `\pm` `\div` `\mod` `\neg` `\lnot` |
| logika i zbiory | `\forall` `\exists` `\emptyset` `\infty` `\wp` `\N` `\Z` `\Q` `\R` |
| kropki i prim | `\dots` `\ldots` `\cdots` `\prime` |
| nawiasy | `\{` `\}` `\|` `\langle` `\rangle` `\lfloor` `\rfloor` `\lceil` `\rceil` |
| operatory | `\sum` `\prod` `\log` `\ln` `\lim` `\max` `\min` `\deg` `\exp` `\gcd` (NWD) `\lcm` (NWW) |
| litery greckie | `\alpha` do `\omega`, `\varepsilon`, `\varphi`, `\Gamma` `\Delta` `\Theta` `\Lambda` `\Xi` `\Pi` `\Sigma` `\Phi` `\Psi` `\Omega` |
| konstrukcje | `\frac{a}{b}` `\binom{n}{k}` `\sqrt{x}` `\text{słowo}` |

Uwaga: `\neg` rysuje znak ∼, jak na zajęciach, a `\lnot` znak ¬. Nie ma `\left`, `\right`, `\Big`, `\tfrac`, `\mapsto`, `\pmod`, `\overline`.

## Rysunki

Rysunek ma szerokość i wysokość w punktach (najwyżej 480, a w praktyce nie szerzej niż szerokość tekstu, 447 punktów). Oś `y` rośnie w górę. Wierzchołek trzeba zdefiniować przed krawędzią lub pętlą, która go używa.

```ebnf
rysunek     = "@rys " , liczba , " " , liczba , koniec ,
              { [ ksztalt ] , koniec } ,
              "@" , koniec ;
ksztalt     = wierzcholek | krawedz | petla | napis | odcinek | okrag ;
wierzcholek = "w" , nazwa , liczba , liczba , kierunek , [ linia ] ;
krawedz     = ( "k" | "kh" | "s" | "sh" ) , nazwa , nazwa , liczba , [ linia ] ;
petla       = ( "p" | "ps" ) , nazwa , liczba , [ linia ] ;
napis       = "t" , liczba , liczba , linia ;
odcinek     = ( "l" | "lh" ) , liczba , liczba , liczba , liczba ;
okrag       = "o" , liczba , liczba , liczba ;
kierunek    = "c" | "n" | "s" | "e" | "w" | "ne" | "nw" | "se" | "sw" ;
nazwa       = ? ciąg znaków bez spacji ? ;
liczba      = ? liczba dziesiętna z przedziału od -480 do 480 ? ;
```

Pola w wierszu kształtu oddziela spacja.

- `w a x y kierunek etykieta`: wierzchołek `a` w punkcie `(x, y)`, etykieta po stronie wskazanej kierunkiem (`c` bez przesunięcia).
- `k a b wygięcie etykieta`: krawędź. `s` rysuje strzałkę od `a` do `b`, a końcówka `h` wyróżnia krawędź kolorem. Wygięcie 0 daje odcinek, liczba dodatnia wygina krawędź w lewo (patrząc od `a` do `b`), ujemna w prawo; środek łuku odsuwa się o połowę tej liczby. Dwie krawędzie równoległe to zwykle wygięcia `10` i `-10`.
- `p a kąt etykieta`: pętla przy `a` skierowana pod kątem w stopniach (0 w prawo, 90 w górę); `ps` dodaje strzałkę.
- `t x y napis`: napis wyśrodkowany w punkcie.
- `l x1 y1 x2 y2`: odcinek, `lh` wyróżniony.
- `o x y r`: okrąg.

## Ograniczenia

| co | ile najwyżej |
| --- | --- |
| wierszy w pliku | 200 000 |
| plików źródłowych | 64 |
| zadań w dokumencie | 2000 |
| kolumn tabeli | 16 |
| kształtów w rysunku | 512 |
| rozmiar rysunku | 480 punktów |

Błąd w pliku zatrzymuje program z nazwą pliku, numerem wiersza i powodem, np. `05b_kombinatoryka.txt: wiersz 135: niezamknięte **`. Tak samo kończy się element, który nie mieści się w szerokości tekstu, i znak, którego nie ma w fontach wbudowanych.

## Sprawdzanie

```bash
go vet ./...
```

```bash
go test ./...
```

```bash
go test ./internal/markup -run '^$' -fuzz FuzzParse -fuzztime 120s
```

Testy obejmują poprawne i błędne źródła na granicach ograniczeń, tabelę odsyłaczy pliku PDF, powtarzalność wyniku, glify polskich liter, łączenie rozdziałów z wielu plików oraz bramkę stylu: każda funkcja ma najwyżej 70 wierszy, żaden wiersz kodu nie jest szerszy niż 120 kolumn, a kod nie zawiera komentarzy.
