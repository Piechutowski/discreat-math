# Znaczniki plików z rozwiązaniami i teorią

Program `solutions` czyta wszystkie pliki `*.txt` z katalogu podanego w `--source`, w kolejności nazw, i składa z nich jeden dokument. Z dokumentu powstaje jeden plik PDF w trybie ciemnym. Tekst jest złożony krojem Poppins, osadzonym w pliku PDF jako podzbiór użytych glifów. Litery greckie i symbole logiczne, których Poppins nie ma, pochodzą ze standardowego kroju Symbol. Pliki kroju Poppins leżą w `internal/fonts/poppins` razem z jego licencją SIL Open Font License (`OFL.txt`). Cztery opcje są obowiązkowe:

| opcja | znaczenie |
| --- | --- |
| `--kind` | rodzaj dokumentu: `solutions` (zadania z podpowiedziami i rozwiązaniami) albo `theory` (teoria bez zadań) |
| `--source` | katalog z plikami `*.txt` |
| `--lang` | język napisów, które dodaje sam program (strona tytułowa, spis treści, nazwy części i ramek, odsyłacze): `pl` albo `en` |
| `--output` | ścieżka wynikowego pliku PDF |

Brak którejś opcji kończy program kodem 2 i opisem użycia. Nieznany rodzaj dokumentu albo język kończy go kodem 1 z listą dostępnych wartości.

W rodzaju `solutions` rozdział o tym samym tytule co poprzedni jest jego dalszym ciągiem: jego zadania dołączają do poprzedniego rozdziału, a sam nie może mieć wstępu. Każde zadanie ma trzy części: treść, podpowiedź i rozwiązanie. Każdy rozdział ma w pliku PDF część z zadaniami i podpowiedziami oraz część z rozwiązaniami. Treść po polsku leży w `content/pl`, a po angielsku w `content/en`.

W rodzaju `theory` rozdział składa się tylko z bloków, opisanych w części „Teoria”. Teoria po polsku leży w `theory/pl`, a po angielsku w `theory/en`.

Uruchomienie z katalogu `solutions`, rozwiązania po polsku:

```bash
go run . --kind solutions --source content/pl --lang pl --output ../pdf_pl/00__exercises_solutions_dark.pdf
```

Rozwiązania po angielsku:

```bash
go run . --kind solutions --source content/en --lang en --output ../00__exercises_solutions_dark.pdf
```

Teoria po polsku:

```bash
go run . --kind theory --source theory/pl --lang pl --output ../pdf_pl/00__theory_dark.pdf
```

Teoria po angielsku:

```bash
go run . --kind theory --source theory/en --lang en --output ../00__theory_dark.pdf
```

## Ciemne wersje gotowych plików PDF

Program `cmd/darkpdf` przerabia gotowy, jasny plik PDF na wersję ciemną. Układ strony i tekst zostają te same. Strona dostaje ciemne tło, kolory tekstu, wypełnień, linii i obrazów są odwracane w jasności z zachowaniem odcienia, a tekst jest składany na nowo osadzonym krojem Poppins, tym samym co w plikach programu `solutions`. Litery mają naturalne proporcje kroju Poppins, bez ściskania w poziomie, a odstępy między słowami mają naturalną szerokość spacji. Każdy wiersz zostaje na swoim miejscu i zaczyna się tam, gdzie w oryginale. Tekst po dużym odstępie, na przykład po tabulatorze, zaczyna się w swoim oryginalnym miejscu. Wiersz wyjustowany w oryginale jest wyjustowany także po zmianie, a wiersz, który nie mieści się w oryginalnej szerokości, dostaje nieco mniejszy krój, najwyżej o 8 procent. Litery greckie i symbole logiczne pochodzą z kroju Symbol. Znaki, których nie mają ani Poppins, ani Symbol, zostają w oryginalnym kroju. Kroje o stałej szerokości, używane do kodu, zostają bez zmian, żeby kolumny pozostały wyrównane. Obrazy, które już są ciemne, zostają bez zmian. Obie opcje są obowiązkowe:

| opcja | znaczenie |
| --- | --- |
| `--input` | ścieżka jasnego pliku PDF |
| `--output` | ścieżka wynikowego, ciemnego pliku PDF |

Program wypisuje podsumowanie: liczbę stron i obrazów, liczbę glifów zastąpionych i pozostawionych, listę krojów oraz znaki bez odpowiednika. Wersje ciemne mają nazwę oryginału z końcówką `_dark`, na przykład z katalogu `solutions`:

```bash
go run ./cmd/darkpdf --input ../pdf_pl/02__recursion.pdf --output ../pdf_pl/02__recursion_dark.pdf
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
blok          = { pusty } , ( akapit | punkt | wzor | tabela | rysunek | srodtytul ) ;
srodtytul     = "=== " , linia , koniec ;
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

Wiersz tekstu nie może zaczynać się od żadnego z oznaczeń `= `, `== `, `=== `, `+ `, `- `, `$$ `, `@rys `, `|`, ani być samym znakiem `?` lub `!`. Pierwszy wiersz tabeli jest jej nagłówkiem, a każdy wiersz tabeli ma tyle samo komórek.

Śródtytuł `=== tekst` może stać wszędzie tam, gdzie wolno postawić blok: we wstępie rozdziału, w treści zadania, w podpowiedzi i w rozwiązaniu. Jest pogrubiony, nieco większy od tekstu podstawowego, w kolorze nagłówków i nigdy nie zostaje sam na dole strony, bo trzyma się następnego wiersza. Jego tekst to zwykła linia, więc może zawierać wzory, pogrubienie i kolor. Wiersz złożony z samego `===` jest zwykłym tekstem.

## Tekst w wierszu

```ebnf
linia        = { fragment } ;
fragment     = zwykly
             | "**" , linia , "**"
             | "__" , linia , "__"
             | "$" , matematyka , "$"
             | kolor_tekstu
             | ucieczka ;
kolor_tekstu = "\textcolor{" , kolor , "}{" , tresc_koloru , "}" ;
tresc_koloru = { fragment | "{" , tresc_koloru , "}" } ;
kolor        = "red" | "blue" | "navy" | "green" | "purple" | "grey" ;
ucieczka     = "\$" | "\*" | "\_" | "\{" | "\}" ;
zwykly       = ? dowolne znaki poza $, parami ** i __ oraz nawiasami { } wewnątrz koloru ? ;
```

`**tekst**` to pogrubienie, `__tekst__` kursywa, a `$...$` wzór w tekście. Ucieczka `\$`, `\*`, `\_`, `\{` lub `\}` wstawia sam znak, np. tytuł `Zadanie 24\*\*` daje „Zadanie 24**”. Tytuł zadania musi zawierać widoczny tekst, bo trafia do zakładek pliku PDF.

`\textcolor{kolor}{treść}` barwi treść jednym z sześciu kolorów. Treść jest zwykłą linią: może zawierać wzory, pogrubienie, kursywę, ucieczki i kolejne kolory. Kolor działa w akapitach, punktach list, komórkach tabel, tytułach zadań, śródtytułach i etykietach rysunków. Nawiasy klamrowe wewnątrz treści muszą być zrównoważone i pozostają w tekście jako znaki, np. `\textcolor{red}{A = {1, 2}}` daje czerwone „A = {1, 2}”. Pojedynczy nawias wewnątrz koloru zapisuje się jako `\{` albo `\}`. Poza kolorem nawiasy klamrowe są zwykłymi znakami, tak jak dotąd.

Kolory można zagnieżdżać, a wygrywa kolor najbardziej wewnętrzny: w `\textcolor{red}{a \textcolor{blue}{b} c}` litery „a” i „c” są czerwone, a „b” niebieskie. Zakładki i inne etykiety zwykłego tekstu pomijają znaczniki koloru i zostawiają ich treść, więc tytuł `Zadanie \textcolor{red}{13*}` daje zakładkę „Zadanie 13*”.

| nazwa | kolor w trybie ciemnym (RGB) | zastosowanie |
| --- | --- | --- |
| `red` | 255, 112, 112 | wyróżnienie, wynik, błąd |
| `blue` | 64, 196, 255 | wyróżnienie drugiego rodzaju |
| `navy` | 128, 128, 250 | granat z oryginału |
| `green` | 110, 214, 130 | poprawny krok, prawda |
| `purple` | 205, 140, 255 | fioletowe oznaczenia z oryginału |
| `grey` | 146, 152, 164 | uwaga poboczna |

Każdy z tych kolorów jest jasny i czytelny na tle strony oraz na tle każdej ramki (treść, podpowiedź, rozwiązanie, nagłówek tabeli). Kolor obejmuje glify, akcenty polskich liter złożonych, kreski ułamków, znaki pierwiastka i nawiasy symbolu Newtona.

Błędy koloru:

| zapis | błąd |
| --- | --- |
| `\textcolor{pink}{x}` | `nieznany kolor "pink"` |
| `\textcolor{red}{x` | `niezamknięte \textcolor{kolor}{treść}` |
| `\textcolor{red}{a {b}` | `niezamknięte \textcolor{kolor}{treść}` |
| `\textcolor{red} x` | `po \textcolor musi być {kolor}{treść}` |
| więcej niż 16 kolorów jeden w drugim | `za dużo zagnieżdżonych \textcolor` |

Każdy z tych błędów podaje nazwę pliku i numer wiersza.

## Wzory

```ebnf
matematyka     = { element } ;
element        = atom , [ indeksy ] ;
indeksy        = "^" , argument , [ "_" , argument ]
               | "_" , argument , [ "^" , argument ] ;
argument       = grupa | znak | polecenie | kolorowa_grupa ;
atom           = znak
               | polecenie
               | grupa
               | kolorowa_grupa
               | "\frac" , grupa , grupa
               | "\binom" , grupa , grupa
               | "\sqrt" , grupa
               | "\text" , "{" , zwykly , "}" ;
kolorowa_grupa = "\textcolor" , "{" , kolor , "}" , grupa ;
grupa          = "{" , matematyka , "}" ;
polecenie      = "\" , litera , { litera }
               | "\" , ( "," | ":" | ";" | "!" | "{" | "}" | "|" ) ;
znak           = ? litera, cyfra lub symbol z listy poniżej ? ;
```

Indeks górny i dolny mogą wystąpić przy atomie najwyżej po razie. Przy `\sum` i `\prod` we wzorze wyświetlanym symbol jest powiększony, a indeksy stoją nad nim i pod nim; w pozostałych przypadkach, także przy `\lim`, stoją z prawej strony.

`\textcolor{kolor}{wzór}` barwi część wzoru, zarówno w `$...$`, jak i w `$$ ... $$`. Elementy kolorowej grupy zostają w otaczającym wzorze, więc odstępy wokół relacji i działań są takie same jak bez koloru, np. w `a \textcolor{red}{= b}` znak równości ma zwykłe odstępy. Jako argument indeksu kolorowa grupa działa jak zwykła grupa: `x^\textcolor{red}{n+1}` daje czerwony wykładnik. Kolory we wzorach także można zagnieżdżać i wygrywa kolor najbardziej wewnętrzny. Wewnątrz wzoru `\{` i `\}` nadal oznaczają nawiasy zbioru, a kolor wzoru w tekście dziedziczy kolor otaczającego `\textcolor`.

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
| konstrukcje | `\frac{a}{b}` `\binom{n}{k}` `\sqrt{x}` `\text{słowo}` `\textcolor{kolor}{wzór}` |

Uwaga: `\neg` rysuje znak ∼, jak na zajęciach, a `\lnot` znak ¬. Nie ma `\left`, `\right`, `\Big`, `\tfrac`, `\mapsto`, `\pmod`, `\overline`.

## Rysunki

Rysunek ma szerokość i wysokość w punktach (najwyżej 480, a w praktyce nie szerzej niż szerokość tekstu, 447 punktów). Oś `y` rośnie w górę. Wierzchołek trzeba zdefiniować przed krawędzią lub pętlą, która go używa.

```ebnf
rysunek     = "@rys " , liczba , " " , liczba , koniec ,
              { [ ksztalt | barwa ] , koniec } ,
              "@" , koniec ;
barwa       = "c" , ( kolor | "-" ) ;
ksztalt     = wierzcholek | krawedz | petla | napis | odcinek | okrag | prostokat ;
wierzcholek = "w" , nazwa , liczba , liczba , kierunek , [ linia ] ;
krawedz     = ( "k" | "kh" | "s" | "sh" ) , nazwa , nazwa , liczba , [ linia ] ;
petla       = ( "p" | "ps" ) , nazwa , liczba , [ linia ] ;
napis       = "t" , liczba , liczba , linia ;
odcinek     = ( "l" | "lh" ) , liczba , liczba , liczba , liczba ;
okrag       = "o" , liczba , liczba , liczba ;
prostokat   = "r" , liczba , liczba , liczba , liczba ;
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
- `r x1 y1 x2 y2`: wypełniony prostokąt o przeciwległych rogach `(x1, y1)` i `(x2, y2)`. Szerokość i wysokość muszą być dodatnie, inaczej błąd `prostokąt musi mieć dodatnią szerokość i wysokość`. Kształty rysują się w kolejności wierszy, więc linie zapisane po prostokącie leżą na nim. Wyjątkiem są wierzchołki z etykietami, które zawsze leżą na wierzchu.
- `c kolor`: od tego wiersza do końca rysunku albo do następnego `c` kropki wierzchołków, krawędzie, pętle, odcinki, okręgi i prostokąty mają podany kolor (`red`, `blue`, `navy`, `green`, `purple`, `grey`). `c -` wraca do zwykłego koloru rysunku. Kolor nie zmienia grubości, więc `lh` po `c green` daje gruby zielony odcinek. Etykiety i napisy zostają w kolorze rysunku, a barwi się je przez `\textcolor`. Nieznana nazwa daje błąd `nieznany kolor`, a brak nazwy albo dwie nazwy błąd `kolor rysunku to: c nazwa albo c -`.

## Teoria

Rodzaj `theory` składa z plików zwięzłe zestawienie teorii. Rozdział teorii ma tylko bloki: akapity, punkty, wzory, tabele, rysunki i śródtytuły.

```ebnf
teoria          = { pusty } , rozdzial_teorii , { rozdzial_teorii } ;
rozdzial_teorii = "= " , linia , koniec , blok , { blok } ;
```

| zasada | skutek |
| --- | --- |
| wiersz `+ ...`, `== ...`, `?` albo `!` | błąd z nazwą pliku i numerem wiersza: `teoria nie ma zadań, sekcji ani znaczników ? i !` |
| rozdział bez żadnego bloku | błąd z nazwą pliku: `rozdział ... nie ma treści` |
| ten sam tytuł rozdziału w kolejnych plikach | bloki późniejszego pliku dołączają na koniec poprzedniego rozdziału |
| strona tytułowa | tytuł, podtytuł, dwa krótkie akapity i spis treści „tytuł rozdziału . . . s. N” z odsyłaczami |
| rozdział | zaczyna się na nowej stronie od tytułu, napisu „Teoria” i kreski, potem idą jego bloki |
| nagłówek strony | z lewej tytuł rozdziału, z prawej „Teoria” |
| numery stron | jak w rozwiązaniach, strona tytułowa ma numer 1 |
| zakładki pliku PDF | każdy rozdział na pierwszym poziomie, każdy śródtytuł `===` na drugim poziomie pod swoim rozdziałem |

Napisy dodawane przez program:

| napis | `pl` | `en` |
| --- | --- | --- |
| tytuł | Matematyka dyskretna | Discrete Mathematics |
| podtytuł | Teoria potrzebna do rozwiązywania zadań | Theory needed for the exercises |
| nagłówek strony | Teoria | Theory |
| spis treści | Spis treści | Contents |
| przedrostek numeru strony | s. | p. |

## Ograniczenia

| co | ile najwyżej |
| --- | --- |
| wierszy w pliku | 200 000 |
| plików źródłowych | 64 |
| zadań w dokumencie | 2000 |
| kolumn tabeli | 16 |
| kształtów w rysunku | 512 |
| rozmiar rysunku | 480 punktów |
| kolorów `\textcolor` jeden w drugim w tekście | 16 |

Błąd w pliku zatrzymuje program z nazwą pliku, numerem wiersza i powodem, np. `05b_kombinatoryka.txt: wiersz 135: niezamknięte **`. Tak samo kończy się element, który nie mieści się w szerokości tekstu, i znak, którego nie ma w fontach wbudowanych.

## Sprawdzanie

```bash
gofmt -l .
```

```bash
go vet ./...
```

```bash
go test ./...
```

```bash
go test ./internal/markup -run '^$' -fuzz FuzzParse -fuzztime 120s
```

Testy obejmują poprawne i błędne źródła na granicach ograniczeń, kolory w tekście, we wzorach, w tytułach, komórkach tabel i śródtytułach, polecenie `c` w rysunkach i kolor obrysu kształtów, zagnieżdżanie kolorów, nawiasy klamrowe, kolor wypełnienia w strumieniu treści pliku PDF, budowę teorii ze stroną tytułową, stronami rozdziałów i zakładkami śródtytułów, odrzucanie zadań w teorii, obowiązkową opcję `--kind`, tabelę odsyłaczy pliku PDF, powtarzalność wyniku, glify polskich liter, łączenie rozdziałów z wielu plików oraz bramkę stylu: każda funkcja ma najwyżej 70 wierszy, żaden wiersz kodu nie jest szerszy niż 120 kolumn, a kod nie zawiera komentarzy. Fuzzer sprawdza oba rodzaje dokumentów naraz.
