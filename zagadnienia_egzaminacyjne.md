# Matematyka dyskretna (dr Popieluch): zagadnienia na egzamin, od najprostszego do najtrudniejszego

## 0. Skąd to zestawienie

Przeczytane materiały:

* `00__mock_test.pdf` i `00__mock_test_answers.pdf`: kolokwium próbne w dwóch wersjach razem z odręcznymi odpowiedziami prowadzącego.
* `00__exercises_complete_set.pdf`: cały zbiór zadań (39 stron, siedem rozdziałów: KRZ, KRP, rekurencje, metody dowodzenia, kombinatoryka, relacje, asymptotyka, grafy).
* Wykłady: `01a__propositional_calculus.pdf` (KRZ), `01b__predicate_calculus.pdf` (KRP), `01c__proof_methods_and_induction.pdf`, `02__recursion.pdf`, `03__combinatorics.pdf`, `04__relations.pdf`.
* Zbiór zadań ma rozdziały o asymptotyce i grafach, a w obecnym zestawie wykładów nie ma dla nich wykładu. Teorię do tych dwóch działów wziąłem z notatek z poprzedniego roku w folderze `2025/` (wykłady 06, 07a, 07b, 12, 13a, 13b, 14a, 15) i uzupełniłem standardowymi twierdzeniami tam, gdzie notatki milczą.

Oznaczenia priorytetu przy każdym zagadnieniu:

* **A**: takie zadanie było na kolokwium próbnym. Pewny typ pytania.
* **B**: jest na wykładzie i w zbiorze zadań, ale nie było na kolokwium próbnym.
* **C**: jest tylko w zbiorze zadań, bez wykładu w obecnym kursie (grafy, asymptotyka, część kombinatoryki).

Poziom trudności (od 1 do 5) mówi, ile kroków i ile własnego pomysłu wymaga typowe zadanie.

## 1. Najważniejsze wnioski

1. Kolokwium próbne ma 5 pytań na wersję. Każde pytanie odpowiada dokładnie jednemu wykładowi: KRZ, KRP, relacje, kombinatoryka, rekurencje. Zakres egzaminu najpewniej pokrywa się z wykładami 01a do 04.
2. Zadania rachunkowe (tabela prawdy, wartości zdań z kwantyfikatorami, tłumaczenie na KRP, kolejne wyrazy ciągu, permutacje) są warte 3 lub 4 punkty. Dowody i rozumowania ogólne (relacja euklidesowa, zbiór spójny i tautologia) są warte 2 punkty. Najpierw opanuj rzeczy mechaniczne, bo dają większość punktów.
3. Wykłady zawierają sporo materiału, którego zadania nie wymagają (filozofia logiki, procedura Ajdukiewicza, indukcja strukturalna, dziel i zwyciężaj, porządki). Z drugiej strony zadania wymagają kilku rzeczy, których na wykładach nie ma (prawa rozdzielności kwantyfikatorów, liczebniki w KRP, gwiazdki i kreski z ograniczeniami, liczby relacji o danej własności). Te braki są wypisane w rozdziale 3 i trzeba je dopisać na kartę wzorów.
4. Grafy i asymptotyka nie mają wykładu, ale w zbiorze zadań jest zadanie o liczbie krawędzi grafu pełnego K_n opisane jako "przykład do kolokwium próbnego". Traktuj je jako możliwe, ale mniej pewne.
5. Karta wzorów i definicji załatwia pamięć, ale nie umiejętności. Na egzaminie trzeba umieć: liczyć tabelę prawdy, tłumaczyć zdania na formuły, wybierać model kombinatoryczny, rozwiązywać rekurencję i zapisać krótki dowód z definicji. Propozycja zawartości karty jest w rozdziale 5.

## 2. Mapa kolokwium próbnego

Wersja 1:

* Pytanie 1 (3 pkt): czy (p → (p ∧ q)) ≡ ((∼p ∨ ∼q) → ∼q) jest tautologią, uzasadnij tabelką. Zagadnienie Z5.
* Pytanie 2 (4 pkt): wartość ∃n∀m (n = m ∨ n < m) w ℕ i w ℤ. Zagadnienie Z8.
* Pytanie 3 (bez podanej punktacji): własności relacji ≤ na ℤ oraz jej macierz binarna na {0,1,2,3,4}. Zagadnienia Z4 i Z6.
* Pytanie 4 (2 pkt): ile jest liczb 10-cyfrowych z dokładnie czterema zerami. Zagadnienie Z9.
* Pytanie 5 (2 pkt): wzór jawny dla aₙ = 7aₙ₋₁ − 12aₙ₋₂, a₀ = 3, a₁ = 13. Zagadnienie Z10.

Wersja 2:

* Pytanie 1 (3 pkt): liczba permutacji liter słowa KOMPUTER. Zagadnienie Z3.
* Pytanie 2 (4 pkt): a₃ do a₇ dla a₁ = 0, a₂ = 1, aₙ = 2aₙ₋₁ + aₙ₋₂. Zagadnienie Z1.
* Pytanie 3 (4 pkt): "Każdy student lubi pączki", "Niektórzy studenci nie lubią pączków" w języku KRP. Zagadnienie Z7.
* Pytanie 4 (2 pkt): ograniczenie relacji euklidesowej do R[x] jest relacją uniwersalną. Zagadnienie Z27.
* Pytanie 5 (2 pkt): {α₁, ..., αₙ} spójny, {α₁, ..., αₙ, ∼β} niespójny, co wiemy o (α₁ ∧ ... ∧ αₙ) → β. Zagadnienie Z28.

## 3. Porównanie: teoria z wykładów a wymagania zadań

### 3.1. Klasyczny rachunek zdań (wykład 01a, zbiór rozdział 1)

* Potrzebne i jest na wykładzie: tabelki spójników, moc wiązania, wartościowanie i interpretacja, metoda zero-jedynkowa, definicje: spełniona, spełnialna, tautologia, sprzeczna; relacje między formułami: równoważne, sprzeczne, przeciwieństwa, logiczna implikacja; zbiór spójny; wynikanie logiczne ⊨ i kontrprzykład; De Morgan, modus ponens, modus tollens, α → β ≡ ∼α ∨ β; dowód niewprost, że formuła jest tautologią.
* Potrzebne, a nie ma na wykładzie (dopisz na kartę): definicja zbioru niespójnego (brak wartościowania, przy którym wszystkie formuły są prawdziwe); fakty: α tautologia wtedy i tylko wtedy, gdy ∼α sprzeczna; Γ ⊨ β wtedy i tylko wtedy, gdy Γ ∪ {∼β} jest niespójny; prawo kontrapozycji (jest dopiero w wykładzie 01c).
* Jest na wykładzie, ale zadania tego nie wymagają: zdania w sensie logicznym i filozofia prawdy, zdania kategoryczne Arystotelesa w KRZ, procedura Ajdukiewicza i budowa formuły krok po kroku, spójniki intensjonalne, pełność funkcyjna, zadanie z kartami Wasona, diagramy Venna.

### 3.2. Klasyczny rachunek predykatów (wykład 01b, zbiór rozdział 2)

* Potrzebne i jest na wykładzie: język KRP (stałe, zmienne, predykaty, symbole funkcyjne, kwantyfikatory), zmienne wolne i związane, formuła zamknięta (zdanie), dziedzina, interpretacja, model, prawo logiki; cztery zdania kategoryczne (∀ z implikacją, ∃ z koniunkcją); De Morgan dla kwantyfikatorów; prawa przestawiania kwantyfikatorów z kontrprzykładem w ℤ; wartości zdań w ℕ, ℤ, ℚ, ℝ.
* Potrzebne, a nie ma na wykładzie: prawa rozdzielności ∀x(φ ∧ ψ) ≡ ∀xφ ∧ ∀xψ i ∃x(φ ∨ ψ) ≡ ∃xφ ∨ ∃xψ oraz jednostronne (∀xφ ∨ ∀xψ) → ∀x(φ ∨ ψ) i ∃x(φ ∧ ψ) → (∃xφ ∧ ∃xψ) z kontrprzykładami; liczebniki z równością ("co najmniej dwa", "dokładnie jeden", "dokładnie dwa", "co najwyżej dwa"); język arytmetyki {0, s, +, ×, <, =} i język teorii mnogości {∈, =}. Część podpowiedzi jest w samym zbiorze zadań.
* Jest na wykładzie, ale zadania tego nie wymagają: historia (Arystoteles, Frege), zbieżność punktowa i jednostajna, struktury algebraiczne (półpierścień, pierścień, ciało), aksjomaty EI i UI.

### 3.3. Metody dowodzenia i indukcja (wykład 01c, zbiór rozdział 4)

* Potrzebne i jest na wykładzie: dowód wprost, kontrapozycja, sprowadzenie do sprzeczności, zasada indukcji matematycznej, silna indukcja, schemat zapisu dowodu indukcyjnego, przykłady z podzielnością (2²ⁿ − 1, 7ⁿ − 1), nierównościami (n! > 2ⁿ, 2ⁿ > 2n) i sumą 1 + ... + n. Cztery zadania ze zbioru są rozwiązane na wykładzie prawie słowo w słowo.
* Potrzebne, a nie ma na wykładzie: działania na zbiorach (różnica, dopełnienie, prawa De Morgana dla zbiorów), symbol Newtona i wzór Pascala (są w wykładzie 03), iloczyny Π, wieża Hanoi (jest w wykładzie 02).
* Jest na wykładzie, ale zadania tego nie wymagają: twierdzenie o dedukcji jako metatwierdzenie, zasada generalizacji, dowód zasady indukcji z dobrego uporządkowania, pokrywanie planszy trominami, indukcja strukturalna po formułach, nieskończoność liczb pierwszych.

### 3.4. Rekurencje (wykład 02, zbiór rozdział 3)

* Potrzebne i jest na wykładzie: definicja rekurencyjna, warunki początkowe, rząd rekurencji, metoda iteracji (na wieży Hanoi), równanie charakterystyczne z dwoma przypadkami (dwa różne pierwiastki, jeden pierwiastek), sprawdzanie wzoru indukcją, myślenie rekurencyjne (słowa bez aa, słowa z parzystą liczbą liter a).
* Potrzebne, a nie ma na wykładzie: suma 1 + 2 + ... + n = n(n+1)/2 (jest w "Przydatnych wzorach" w zbiorze), ogólny wzór dla aₖ = c·aₖ₋₁ + d, zadania z dominem, schodami, krzywą Kocha, podziałami zbioru.
* Jest na wykładzie, ale zadania tego nie wymagają: dziel i zwyciężaj (wyszukiwanie binarne, sortowanie przez scalanie), wzór Bineta dla Fibonacciego, rekurencyjna definicja zbioru formuł, funkcje tworzące (tylko w spisie treści).

### 3.5. Kombinatoryka (wykład 03, zbiór rozdział "4. Kombinatoryka")

* Potrzebne i jest na wykładzie: reguła mnożenia, permutacje, wariacje z powtórzeniami i bez, permutacje z powtórzeniami (współczynnik wielomianowy), kombinacje i symbol Newtona, symetria i wzór Pascala, ΣC(n,k) = 2ⁿ, dopełnienie, zasada włączeń i wyłączeń dla 2 i 3 zbiorów, sklejanie liter w blok, metoda luk, gwiazdki i kreski, podziały uporządkowane i nieuporządkowane, zasada szufladkowa Dirichleta w trzech postaciach.
* Potrzebne, a nie ma na wykładzie: reguła dodawania, dwumian Newtona, liczba wszystkich funkcji i funkcji różnowartościowych nazwana wprost, funkcje "na" (suriekcje), ustawienia na okręgu (n − 1)!, najkrótsze ścieżki w kratce, gwiazdki i kreski z dolnym ograniczeniem (podstawienie) i górnym ograniczeniem (dopełnienie), zasada włączeń i wyłączeń dla n zbiorów.
* Jest na wykładzie, ale zadania tego nie wymagają: indukcyjny dowód P(n) = n!, permutacja jako bijekcja, funkcja charakterystyczna zbioru, dowody tożsamości dwumianowych, Σk·C(n,k) = n·2ⁿ⁻¹, prawdopodobieństwo.

### 3.6. Relacje (wykład 04, zbiór rozdział 5)

* Potrzebne i jest na wykładzie: iloczyn kartezjański, relacja binarna, macierz binarna, graf relacji, własności: zwrotna, przeciwzwrotna, symetryczna, antysymetryczna, przechodnia, seryjna, euklidesowa; domknięcie przechodnie (definicja); relacja równoważności, klasy abstrakcji, zbiór ilorazowy, kongruencja modulo n; twierdzenie: podział wyznacza relację równoważności.
* Potrzebne, a nie ma na wykładzie: R[x] (obraz elementu), ograniczenie relacji, relacja uniwersalna (pełna) i pusta, jak własności widać w macierzy (na wykładzie tylko jako pytania otwarte), liczby relacji zwrotnych, symetrycznych, antysymetrycznych, liczba relacji równoważności (liczby Bella), obliczanie domknięcia na konkretnej relacji, relacja indukowana przez język.
* Jest na wykładzie, ale zadania tego nie wymagają: relacje n-argumentowe, dziedzina lewostronna i prawostronna, twierdzenie Zermelo, porządek częściowy i liniowy (szary fragment; przydaje się tylko do pytania o ≤).

### 3.7. Asymptotyka i grafy (brak wykładu, zbiór rozdziały 6 i 7)

* Asymptotyka: notatki 2025 mają O, Θ, o (przez granicę), hierarchię wzrostu i metodę wielomianów. Brakuje Ω, ω i kryterium granicy równej ∞. Trzeba je dopisać na kartę.
* Grafy: notatki 2025 mają graf jako (V, E, γ), stopień, lemat o uściskach dłoni, K_n, izomorfizm, spójność, twierdzenia Eulera, Diraca i Orego, drzewa. Brakuje macierzy sąsiedztwa i liczenia dróg, dopełnienia grafu, grafów dwudzielnych i K_{n,m}, kostki Q_k, obwodu (girth), kodów Graya.
* Uwaga terminologiczna: w tym kursie "droga" to dowolny ciąg kolejnych krawędzi (wierzchołki i krawędzie mogą się powtarzać), a "droga prosta" to droga o różnych krawędziach.

### 3.8. Błędy w materiałach, na które trzeba uważać

* Wykład 01a: prowadzący upraszcza ∼((s) ∧ (t)) do ∼s ∧ t, a przy przyjętej mocy wiązania to znaczy (∼s) ∧ t. Poprawnie ∼(s ∧ t).
* Wykład 02 (oryginał polski): suma geometryczna ma górną granicę n − 1, nie n; we wzorze na pierwiastki jest −b, nie b; we wzorze Bineta jest minus między potęgami.
* Wykład 01c (oryginał polski): w kroku indukcyjnym dla 2²ⁿ − 1 ma być 2²ᵏ = 3m + 1, nie 3m − 1.
* Zbiór zadań, podziały zbiorów, zadanie 3: 16 drużyn w 8 par to 16! / (8!·(2!)⁸). W zbiorze wydrukowano 15! w liczniku, co nie daje nawet liczby całkowitej.
* Zbiór zadań, metody dowodzenia 2(d): dla n = 0 liczba n² + 3n + 2 = 2 jest pierwsza, więc twierdzenie trzeba czytać dla n ≥ 1.

## 4. Zagadnienia od najprostszego do najtrudniejszego

Przy każdym zagadnieniu: teoria, którą trzeba znać (to idzie na kartę), umiejętność, którą trzeba mieć (tego karta nie zastąpi), pułapki oraz zadania do ćwiczenia ze zbioru.

### Poziom 1: rachunek mechaniczny

#### Z1. Kolejne wyrazy ciągu rekurencyjnego (A)

* Kolokwium: wersja 2, pytanie 2, 4 punkty. Dla a₁ = 0, a₂ = 1, aₙ = 2aₙ₋₁ + aₙ₋₂ wychodzi a₃ = 2, a₄ = 5, a₅ = 12, a₆ = 29, a₇ = 70.
* Teoria: definicja rekurencyjna to warunki początkowe plus reguła wyznaczania kolejnego wyrazu z poprzednich. Rekurencja rzędu k potrzebuje k warunków początkowych.
* Umiejętność: podstawiać po kolei i zapisywać każdy krok (prowadzący zapisuje a₃ = 2·1 + 0 = 2 i tak dalej).
* Pułapki: indeksy mogą zaczynać się od a₁, a nie od a₀; pilnuj, który współczynnik stoi przy aₙ₋₁, a który przy aₙ₋₂.
* Ćwicz: pierwsze wyrazy każdej rekurencji z rozdziału 3 zbioru; przykład z wykładu 02: aₙ = 2aₙ₋₁ + 3n, a₀ = 1 daje a₁ = 5, a₂ = 16.

#### Z2. Wartość formuły KRZ dla danego wartościowania (B)

* Teoria: tabelki spójników. ∼α prawdziwa wtedy i tylko wtedy, gdy α fałszywa. α ∧ β prawdziwa tylko dla 1 i 1. α ∨ β fałszywa tylko dla 0 i 0. α → β fałszywa tylko dla 1 → 0. α ≡ β prawdziwa, gdy obie mają tę samą wartość. Wartościowanie v: P → {0,1} rozszerza się jednoznacznie na wszystkie formuły (interpretacja).
* Moc wiązania według prowadzącego: ∼ najsilniej, potem ∧ i ∨ z równą mocą (decyduje kolejność od lewej), potem →, najsłabiej ≡.
* Umiejętność: znaleźć spójnik główny, liczyć od najmniejszych podformuł do całości.
* Pułapka: ∧ i ∨ mają tu równą moc i czyta się je od lewej, więc p ∨ q ∧ r znaczy (p ∨ q) ∧ r. W wielu książkach jest inaczej. Gdy masz wątpliwość, dopisz nawiasy.
* Ćwicz: rozdział 1, zadanie 1; lista formuł z wykładu 01a, strona 20.

#### Z3. Reguła mnożenia, permutacje, wariacje (A)

* Kolokwium: wersja 2, pytanie 1, 3 punkty. KOMPUTER ma 8 różnych liter, więc 8!. Prowadzący prosi o wyrażenie, nie o liczbę.
* Teoria:
  * reguła mnożenia: n₁·n₂·...·nₖ, gdy liczba sposobów w każdym kroku nie zależy od wcześniejszych wyborów;
  * reguła dodawania: przypadki rozłączne dodajemy (nie ma jej na wykładzie);
  * permutacje n elementów: n!;
  * wariacje bez powtórzeń (k z n, kolejność ważna): n!/(n − k)!;
  * wariacje z powtórzeniami: nᵏ;
  * funkcje ze zbioru k-elementowego w n-elementowy: nᵏ, w tym różnowartościowe: n!/(n − k)!.
* Umiejętność: zadać sobie dwa pytania: czy kolejność jest ważna, czy elementy mogą się powtarzać.
* Pułapki: pierwsza cyfra liczby nie może być zerem (liczb 5-cyfrowych jest 9·10⁴); "funkcja z X w Y" znaczy, że każdy element X dostaje wartość z Y (zbiór zadań, zadanie 5: z 3-elementowego w 8-elementowy jest 8³ funkcji i 8·7·6 różnowartościowych).
* Ćwicz: kombinatoryka 1(a) do 1(e), 3, 4, 5, 6.

#### Z4. Relacja jako zbiór par, macierz binarna, graf relacji (A)

* Kolokwium: wersja 1, pytanie 3(ii). Macierz relacji ≤ na {0,1,2,3,4} ma jedynki na przekątnej i nad nią, zera pod nią.
* Teoria: iloczyn kartezjański A × B; relacja binarna to dowolny podzbiór R ⊆ A × B; xRy znaczy (x,y) ∈ R. Macierz: wiersz i, kolumna j, wpis 1 wtedy i tylko wtedy, gdy (i,j) ∈ R. Graf: strzałka od a do b dla (a,b) ∈ R, pętla dla (a,a).
* Umiejętność: wypisać wszystkie pary spełniające warunek, np. m + n = 3 na {0,1,2,3} daje {(0,3), (1,2), (2,1), (3,0)}.
* Pułapka: ustal kolejność elementów i pamiętaj, że wiersz to pierwszy element pary.
* Ćwicz: relacje, zadanie 1.

#### Z5. Tabela prawdy: tautologia, sprzeczność, spełnialność (A)

* Kolokwium: wersja 1, pytanie 1, 3 punkty. Rozwiązanie prowadzącego:

```
p q   p→(p∧q)   (∼p∨∼q)→∼q   całość ≡
1 1      1           1           1
1 0      0           1           0
0 1      1           0           0
0 0      1           1           1
```

  Kolumna spójnika głównego ma 1, 0, 0, 1, więc formuła jest spełnialna, ale nie jest tautologią.
* Teoria: formuła jest spełniona w wierszu, gdy ma tam wartość 1; spełnialna, gdy jest spełniona w co najmniej jednym wierszu; tautologią (⊨ α), gdy we wszystkich; sprzeczna, gdy w żadnym. Przy n zmiennych tabela ma 2ⁿ wierszy.
* Umiejętność: kolumny dla podformuł od najprostszych do całej formuły, zaznaczenie kolumny spójnika głównego, odpowiedź słowna ("nie jest tautologią, bo w wierszu p = 1, q = 0 ma wartość 0").
* Metoda skrócona (dowód niewprost): załóż v(α) = 0 i pokaż, że to prowadzi do sprzeczności. Szczególnie wygodna dla implikacji: v(α → β) = 0 wymusza v(α) = 1 i v(β) = 0.
* Pułapka: nie myl "spełnialna" z "tautologia"; każda tautologia jest spełnialna, ale nie odwrotnie.
* Ćwicz: rozdział 1, zadanie 2 (pięć formuł); przykłady p ∧ q, p ∨ ∼p, p ∧ ∼p z wykładu.

### Poziom 2: zastosowanie definicji

#### Z6. Własności relacji na konkretnych przykładach (A)

* Kolokwium: wersja 1, pytanie 3(i). Relacja ≤ na ℤ: zwrotna tak, przeciwzwrotna nie, symetryczna nie, przechodnia tak, antysymetryczna tak (prowadzący dopisał, że zapomniał jej w treści).
* Teoria (definicje do przepisania na kartę):
  * zwrotna: ∀x (x,x) ∈ R;
  * przeciwzwrotna: ∀x (x,x) ∉ R;
  * symetryczna: ∀x,y ((x,y) ∈ R → (y,x) ∈ R);
  * antysymetryczna: ∀x,y ((x,y) ∈ R ∧ (y,x) ∈ R → x = y);
  * przechodnia: ∀x,y,z ((x,y) ∈ R ∧ (y,z) ∈ R → (x,z) ∈ R);
  * seryjna: ∀x ∃y (x,y) ∈ R;
  * euklidesowa: ∀x,y,z ((x,y) ∈ R ∧ (x,z) ∈ R → (y,z) ∈ R).
* Jak to widać w macierzy i grafie: zwrotna, same jedynki na przekątnej (pętla przy każdym wierzchołku); przeciwzwrotna, same zera na przekątnej; symetryczna, macierz symetryczna względem przekątnej (każda strzałka ma strzałkę powrotną); antysymetryczna, poza przekątną nigdy jedynka jednocześnie w (i,j) i (j,i); przechodnia, każda droga x → y → z ma skrót x → z.
* Umiejętność: dla każdej własności albo krótki argument ogólny, albo jeden konkretny kontrprzykład z liczbami.
* Pułapki:
  * "nie jest symetryczna" to co innego niż "antysymetryczna"; relacja może nie być ani zwrotna, ani przeciwzwrotna, i może nie być ani symetryczna, ani antysymetryczna;
  * relacja pusta na niepustym zbiorze jest przeciwzwrotna, symetryczna, antysymetryczna i przechodnia, ale nie zwrotna;
  * relacja pełna A × A jest zwrotna, symetryczna i przechodnia, a dla |A| ≥ 2 nie jest antysymetryczna;
  * przechodniość obalasz trójką x, y, z, a nie parą.
* Ćwicz: relacje 1, 3, 4, 5.

#### Z7. Tłumaczenie zdań na język KRP (A)

* Kolokwium: wersja 2, pytanie 3, 4 punkty. "Każdy student lubi pączki": ∀x (S(x) → P(x)). "Niektórzy studenci nie lubią pączków": ∃x (S(x) ∧ ∼P(x)).
* Teoria: cztery zdania kategoryczne.
  * Każde S jest P: ∀x (S(x) → P(x)).
  * Niektóre S są P: ∃x (S(x) ∧ P(x)).
  * Żadne S nie jest P: ∀x (S(x) → ∼P(x)).
  * Niektóre S nie są P: ∃x (S(x) ∧ ∼P(x)).
  * Zasada: pod ∀ stoi implikacja, pod ∃ stoi koniunkcja.
* Przykłady z wykładu: "Każdy kogoś lubi": ∀x∃y L(x,y). "Nikt nikogo nie lubi": ∀x∀y ∼L(x,y). "Nie ma największej liczby": ∼∃x∀y (y < x). "Mieszko I jest ojcem Bolesława": m = f(b).
* Liczebniki z równością (nie ma ich na wykładzie, są w zbiorze):
  * co najmniej jeden pączek: ∃x P(x);
  * co najmniej dwa: ∃x∃y (P(x) ∧ P(y) ∧ ∼(x = y));
  * dokładnie jeden: ∃x (P(x) ∧ ∀y (P(y) → y = x));
  * dokładnie dwa: ∃x∃y (P(x) ∧ P(y) ∧ ∼(x = y) ∧ ∀z (P(z) → (z = x ∨ z = y)));
  * co najwyżej dwa: ∀x∀y∀z (P(x) ∧ P(y) ∧ P(z) → (x = y ∨ x = z ∨ y = z)).
* Pułapki:
  * nawiasy: ∀x S(x) → P(x) znaczy (∀x S(x)) → P(x), bo kwantyfikator wiąże silniej niż spójnik; prowadzący pisze w zadaniu "Pamiętaj o nawiasach!";
  * ∀x (S(x) ∧ P(x)) znaczy "wszystko jest studentem lubiącym pączki", a ∃x (S(x) → P(x)) jest prawdziwe nawet wtedy, gdy nie ma żadnego studenta.
* Ćwicz: KRP 1(a) do 1(s).

#### Z8. Wartość logiczna zdań z kwantyfikatorami w danej dziedzinie (A)

* Kolokwium: wersja 1, pytanie 2, 4 punkty. ∃n∀m (n = m ∨ n < m) mówi "istnieje element najmniejszy". W ℕ prawda (świadek n = 0), w ℤ fałsz.
* Teoria: tylko formuła zamknięta (bez zmiennych wolnych) ma wartość logiczną. ∀x φ jest prawdziwe, gdy φ zachodzi dla każdego elementu dziedziny; ∃x φ, gdy istnieje świadek. De Morgan: ∼∀x φ ≡ ∃x ∼φ, ∼∃x φ ≡ ∀x ∼φ. Kolejność kwantyfikatorów ma znaczenie: ∃x∀y φ → ∀y∃x φ jest prawem, odwrotna implikacja nie.
* Umiejętność:
  1. przeczytaj zdanie po polsku ("dla każdego m istnieje n takie, że...");
  2. dla ∃ podaj świadka, dla ∀ podaj argument ogólny;
  3. aby obalić ∀, podaj kontrprzykład; aby obalić ∃, zaneguj zdanie prawem De Morgana i uzasadnij otrzymane zdanie z ∀.
* Pułapki: w tym kursie 0 ∈ ℕ (świadek n = 0 u prowadzącego); ∀x∃y i ∃y∀x to różne zdania; w ℝ zdanie ∀x∃y (xy = 1) jest fałszywe przez x = 0.
* Ćwicz: KRP 2, 3, 10, 11, 12; tabela ℕ i ℤ z wykładu 01b; ∀x∃y (x = y²) w ℕ, ℤ, ℚ i w nieujemnych rzeczywistych.

#### Z9. Kombinacje i symbol Newtona, liczby o zadanych cyfrach (A)

* Kolokwium: wersja 1, pytanie 4, 2 punkty. Pierwsza cyfra nie jest zerem, więc cztery zera stawiamy na 4 z 9 ostatnich miejsc, a pozostałe 6 miejsc dostaje cyfry od 1 do 9: C(9,4)·9⁶.
* Teoria: C(n,k) = n!/(k!(n − k)!) to liczba k-elementowych podzbiorów zbioru n-elementowego, a także liczba ciągów binarnych długości n z dokładnie k jedynkami. C(n,k) = C(n, n − k). Wzór Pascala C(n,k) = C(n − 1, k) + C(n − 1, k − 1). ΣC(n,k) = 2ⁿ. Dwumian Newtona (a + b)ⁿ = Σ C(n,k)·aᵏ·bⁿ⁻ᵏ (nie ma go na wykładzie).
* Umiejętność: schemat "najpierw wybierz miejsca dla wyróżnionych elementów, potem wypełnij resztę".
* Przykłady: 16-bitowe ciągi z dokładnie 7 jedynkami C(16,7); z co najwyżej 3 jedynkami C(16,0) + C(16,1) + C(16,2) + C(16,3); z co najmniej jedną jedynką 2¹⁶ − 1; 66 uścisków dłoni to C(n,2) = 66, czyli n = 12; 120 partii szachowych daje n = 16; trójkąty na 7 punktach okręgu C(7,3) = 35; wszystkie wielokąty 2⁷ − 1 − 7 − 21 = 99.
* Pułapka: jeśli warunek dotyczy też pierwszej cyfry, rozpatrz ją osobno. Zadanie 8: pierwsza cyfra nieparzysta (5 sposobów), trzy zera na 3 z 7 pozostałych miejsc, reszta niezerowa: 5·C(7,3)·9⁴.
* Ćwicz: kombinatoryka 1(g), 1(h), 1(i), 1(l), 7, 8, 13, 18 do 23.

#### Z10. Rekurencja liniowa jednorodna rzędu 2: równanie charakterystyczne (A)

* Kolokwium: wersja 1, pytanie 5, 2 punkty. x² = 7x − 12, czyli x² − 7x + 12 = (x − 3)(x − 4) = 0. aₙ = α·3ⁿ + β·4ⁿ. Z a₀ = 3 mamy α + β = 3, z a₁ = 13 mamy 3α + 4β = 13. Stąd β = 4, α = −1 i aₙ = 4ⁿ⁺¹ − 3ⁿ.
* Teoria: aₙ = A·aₙ₋₁ + B·aₙ₋₂ z B ≠ 0. Równanie charakterystyczne x² − Ax − B = 0.
  * Dwa różne pierwiastki r₁, r₂: aₙ = c₁·r₁ⁿ + c₂·r₂ⁿ.
  * Jeden (podwójny) pierwiastek r: aₙ = c₁·rⁿ + c₂·n·rⁿ.
  * Pierwiastki równania kwadratowego: x = (−b ± √(b² − 4ac))/(2a).
* Umiejętność:
  1. odczytaj A i B;
  2. napisz równanie i znajdź pierwiastki;
  3. wybierz postać ogólną;
  4. podstaw warunki początkowe, rozwiąż układ dwóch równań;
  5. zapisz wzór i sprawdź go na podanych wyrazach.
* Pułapki: znaki przy przenoszeniu na jedną stronę; jeśli warunki dane są dla a₁ i a₂, podstawiaj n = 1 i n = 2; przy podwójnym pierwiastku nie zapomnij czynnika n.
* Wyniki do sprawdzenia:
  * zadanie 11, bₖ = 7bₖ₋₁ − 10bₖ₋₂, b₀ = b₁ = 2: pierwiastki 2 i 5, bₙ = (8·2ⁿ − 2·5ⁿ)/3;
  * zadanie 12, bₖ = 4bₖ₋₁ − 4bₖ₋₂, b₀ = 1, b₁ = 3: pierwiastek podwójny 2, bₙ = 2ⁿ(1 + n/2);
  * zadanie 13, aₖ = 2aₖ₋₁ + 3aₖ₋₂, a₀ = 1, a₁ = 2: pierwiastki 3 i −1, aₙ = (3ⁿ⁺¹ + (−1)ⁿ)/4;
  * wykład: sₙ = sₙ₋₁ + 2sₙ₋₂, s₀ = s₁ = 3 daje sₙ = 2ⁿ⁺¹ + (−1)ⁿ; sₙ = 6sₙ₋₁ − 9sₙ₋₂, s₀ = 1, s₁ = −3 daje sₙ = 3ⁿ − 2n·3ⁿ.

#### Z11. Metoda iteracji dla rekurencji rzędu 1 (B)

* Teoria: rozpisz kilka wyrazów bez upraszczania potęg, zgadnij ogólną postać, zsumuj ją, a na końcu sprawdź wzór indukcją. Potrzebne sumy:
  * 1 + 2 + ... + n = n(n+1)/2;
  * a + ar + ... + arⁿ⁻¹ = a(1 − rⁿ)/(1 − r) dla r ≠ 1.
* Gotowy wzór dla aₖ = c·aₖ₋₁ + d przy c ≠ 1: aₖ = cᵏ·a₀ + d·(cᵏ − 1)/(c − 1).
* Przykład z wykładu: wieża Hanoi R₁ = 1, Rₙ = 2Rₙ₋₁ + 1, rozpisanie daje 2ⁿ⁻¹ + ... + 2 + 1 = 2ⁿ − 1.
* Wyniki do sprawdzenia (zbiór, rozdział 3):
  * aₖ = aₖ₋₁ + k, a₀ = 4: aₙ = 4 + n(n+1)/2;
  * sₖ = sₖ₋₁ + 2k, s₀ = 3: sₙ = 3 + n(n+1);
  * aₖ = 3aₖ₋₁ + 2, a₀ = 1: aₙ = 2·3ⁿ − 1;
  * aₖ = 5aₖ₋₁ + 3, a₀ = 1: aₙ = (7·5ⁿ − 3)/4;
  * tₙ = tₙ₋₁ + 3ⁿ⁻¹, t₀ = 1: tₙ = (3ⁿ + 1)/2;
  * cₖ = 2cₖ₋₁ − 1, c₀ = 1: cₙ = 1 dla każdego n;
  * zadanie 1 (algorytm): pₙ = 2pₙ₋₁, p₁ = 7: pₙ = 7·2ⁿ⁻¹;
  * krzywa Kocha: K₁ = 3, Kₙ = 4Kₙ₋₁: Kₙ = 3·4ⁿ⁻¹;
  * krawędzie K_n: κ₁ = 0, κₙ = κₙ₋₁ + (n − 1): κₙ = n(n − 1)/2;
  * podziały na dwa niepuste zbiory: p₁ = 0, pₙ = 2pₙ₋₁ + 1: pₙ = 2ⁿ⁻¹ − 1.
* Pułapki: od którego indeksu startujesz; czy suma ma n, czy n − 1 składników; zawsze sprawdź wzór na dwóch pierwszych wyrazach.

#### Z12. Relacje logiczne między dwiema formułami (B)

* Teoria (wykład 01a, strona 22):
  * równoważne: w każdym wierszu ta sama wartość, czyli α ≡ β jest tautologią;
  * sprzeczne: w każdym wierszu przeciwne wartości;
  * przeciwieństwa (przeciwne): nigdy obie prawdziwe, ale mogą być obie fałszywe;
  * α logicznie implikuje β: nie ma wiersza z α = 1 i β = 0, czyli α → β jest tautologią.
* Umiejętność: jedna tabela z kolumnami obu formuł, porównanie wiersz po wierszu, odpowiedź najmocniejszą relacją, jaka zachodzi.
* Przykłady: p → q i ∼q → ∼p są równoważne (kontrapozycja); p ∧ q i ∼p ∨ ∼q są sprzeczne (De Morgan); p ∧ q logicznie implikuje p ∨ q; p ∧ (p → q) i p ∧ ∼q są przeciwieństwami (nigdy obie 1, obie 0 dla p = 0).
* Ćwicz: rozdział 1, zadanie 3; pary formuł z wykładu 01a, strona 26.

#### Z13. Spójność zbioru formuł, wynikanie logiczne, kontrprzykład (B)

* Teoria:
  * zbiór formuł jest spójny, gdy istnieje wartościowanie, przy którym wszystkie jego formuły są prawdziwe; niespójny, gdy takiego wartościowania nie ma;
  * {α₁, ..., αₙ} ⊨ β wtedy i tylko wtedy, gdy ⊨ (α₁ ∧ ... ∧ αₙ) → β;
  * {α₁, ..., αₙ} ⊨ β wtedy i tylko wtedy, gdy {α₁, ..., αₙ, ∼β} jest niespójny (tego nie ma na wykładzie, wynika z definicji);
  * kontrprzykład dla wynikania: wartościowanie, przy którym przesłanki są prawdziwe, a wniosek fałszywy.
* Umiejętność: dla spójności znajdź jeden wiersz z samymi jedynkami albo pokaż, że go nie ma; dla wynikania szukaj wiersza "przesłanki 1, wniosek 0".
* Wyniki do sprawdzenia (rozdział 1, zadanie 6): {p → q, ∼q} ⊨ ∼p zachodzi (modus tollens); {p → r, q → r, p ∨ q} ⊨ r ∧ p nie zachodzi (kontrprzykład p = 0, q = 1, r = 1); {p → q, q → r} ⊨ p → r zachodzi; {p → q, ∼q, (∼p ∨ r) → ∼r} ⊨ ∼r zachodzi.
* Zadanie 5.1 (baza danych): oznacz b, m, s; zbiór {b → s, m → s, b ∨ m, ∼s} jest niespójny.
* Ćwicz: rozdział 1, zadania 4, 5, 5.1, 6.

#### Z14. Grafy: podstawy, stopnie, lemat o uściskach dłoni (C)

* Teoria:
  * graf to wierzchołki V, krawędzie E i funkcja przypisująca krawędzi jej końce; pętla; krawędzie wielokrotne; graf skierowany;
  * macierz sąsiedztwa: wpis (i,j) to liczba krawędzi między vᵢ i vⱼ (na przekątnej liczba pętli); liczba dróg długości k od vᵢ do vⱼ to wpis (i,j) macierzy Aᵏ;
  * stopień wierzchołka: pętla liczy się dwa razy;
  * lemat o uściskach dłoni: Σ deg(v) = 2|E|; wniosek: liczba wierzchołków stopnia nieparzystego jest parzysta;
  * graf regularny stopnia k: k·|V| = 2|E|;
  * K_n ma n(n − 1)/2 krawędzi; K_{n,m} ma n·m krawędzi; kostka Q_k ma 2ᵏ wierzchołków, jest k-regularna i ma k·2ᵏ⁻¹ krawędzi;
  * w grafie prostym stopień nie przekracza n − 1.
* Przykłady: graf 6-regularny z 27 krawędziami ma 54/6 = 9 wierzchołków; stopnie 0, 2, 2, 3, 9 dają 16/2 = 8 krawędzi; 15 osób po 5 znajomych daje sumę 75, nieparzystą, więc niemożliwe; zadanie 9(a): 7·1 + 3·2 + 7·3 + 4x = 42, więc x = 2 i graf ma 19 wierzchołków (w 9(b) 25); stopnie 1, 1, 2, 3 mają sumę nieparzystą, więc taki graf nie istnieje.
* Liczba krawędzi K_n jest w zbiorze opisana jako "przykład do kolokwium próbnego". Trzy dowody: z rekurencji κₙ = κₙ₋₁ + n − 1, jako C(n,2), oraz indukcją (zagadnienie Z22).
* Ćwicz: grafy 1 do 10, 8.1, 8.2, 9.1, 19.

### Poziom 3: metody wieloetapowe

#### Z15. Permutacje z powtórzeniami, sąsiedztwo liter, dopełnienie, metoda luk (B)

* Teoria:
  * permutacje z powtórzeniami: n!/(n₁!·n₂!·...·nₘ!);
  * sklejanie: litery, które mają stać razem, traktuj jak jeden symbol; jeśli kolejność w bloku dowolna, pomnóż przez k!;
  * dopełnienie: |A| = |U| − |U \ A|, przydatne przy "nie stoją obok siebie" i "co najmniej jeden";
  * metoda luk: m ustawionych elementów tworzy m + 1 luk; k elementów, które nie mogą sąsiadować, wstawiasz w różne luki na C(m + 1, k) sposobów (razy uporządkowania, jeśli elementy są rozróżnialne).
* Przykłady:
  * MISSISSIPPI: 11!/(4!·4!·2!);
  * KOMPUTER: a) KOM razem w tej kolejności 6!; b) KOM razem w dowolnej kolejności 3!·6!; c) K i O nie obok siebie 8! − 2·7!; d) żadne dwie z K, O, M obok siebie 5!·C(6,3)·3!;
  * WIELKOPOLSKA (12 liter, L, K i O po dwa razy), O nie obok siebie: 12!/(2!·2!·2!) − 11!/(2!·2!);
  * MRĄGOWO, O nie obok siebie: 7!/2! − 6!;
  * 4 jabłka i 7 gruszek, jabłka nie obok siebie: C(8,4); liczby z {1,...,9} bez 8, parzyste nie obok siebie: C(6,3)·3!·5!;
  * zadanie 24**: ciągi binarne długości n z k jedynkami, żadne dwie obok siebie: C(n − k + 1, k).
* Ćwicz: kombinatoryka 1(f), 2, 2.1, 10*, 11*, 17, 24**.

#### Z16. Zasada włączeń i wyłączeń (B)

* Teoria: |A ∪ B| = |A| + |B| − |A ∩ B|; |A ∪ B ∪ C| = |A| + |B| + |C| − |A ∩ B| − |A ∩ C| − |B ∩ C| + |A ∩ B ∩ C|. Liczba wielokrotności d w {1, ..., N} to ⌊N/d⌋. Dla n zbiorów: sumujesz przekroje po k zbiorów ze znakiem (−1)ᵏ⁺¹.
* Przykłady: liczby z {1, ..., 100} podzielne przez 3 lub 7: 33 + 14 − 4 = 43; ciągi długości 10 z cyfr 0, 1, 2 zawierające każdą cyfrę: 3¹⁰ − 3·2¹⁰ + 3·1¹⁰ = 55 980.
* Ćwicz: kombinatoryka 1(j), 1(l)(v*), dodatkowe trudniejsze 12.

#### Z17. Kombinacje z powtórzeniami: gwiazdki i kreski (B)

* Teoria:
  * liczba sposobów wybrania k obiektów z n rodzajów (kolejność nieważna, powtórzenia dozwolone) to C(k + n − 1, n − 1) = C(k + n − 1, k);
  * to samo liczy rozwiązania x₁ + ... + xₙ = k w liczbach całkowitych nieujemnych oraz rozdawanie k identycznych przedmiotów n osobom;
  * dolne ograniczenie xᵢ ≥ aᵢ: podstaw yᵢ = xᵢ − aᵢ (najpierw "rozdaj obowiązkowe");
  * górne ograniczenie: policz przez dopełnienie lub włączenia i wyłączenia.
* Pułapki:
  * na wykładzie litery n i k są zamienione względem wielu książek; zapamiętaj: C(obiekty + rodzaje − 1, rodzaje − 1);
  * rozróżnialne przedmioty do rozróżnialnych pudełek to nie gwiazdki i kreski, tylko nᵏ;
  * 20 różnych czekoladek, po 5 dla czworga dzieci: 20!/(5!)⁴, a identycznych: 1 sposób.
* Wyniki do sprawdzenia:
  * 20 identycznych czekoladek dla 3 dzieci: C(22,2) = 231; dla 4 dzieci: C(23,3) = 1771; każde co najmniej jedną: C(19,3) = 969;
  * 6 ciastek z 3 rodzajów: C(8,2) = 28;
  * x₁ + ... + x₅ = 13: C(17,4) = 2380; każde xᵢ ≥ 1: C(12,4) = 495;
  * 12 listów do 4 skrzynek: C(15,3) = 455; w każdej co najmniej 2: C(7,3) = 35;
  * zbiory liczb na czterech kostkach (4 obiekty, 6 rodzajów): C(9,5) = 126;
  * zadanie 5 (praca domowa): a) C(8,2)·3 = 84, b) C(16,2) − 84 = 36.
* Ćwicz: rozdawanie czekoladek; "Podziały zbioru i kombinacje z powtórzeniami" 1 do 8.

#### Z18. Prawa rachunku kwantyfikatorów i kontrprzykłady (B)

* Teoria:
  * De Morgan: ∼∀x φ ≡ ∃x ∼φ, ∼∃x φ ≡ ∀x ∼φ;
  * przestawianie: ∀x∀y ≡ ∀y∀x, ∃x∃y ≡ ∃y∃x, ∃x∀y φ → ∀y∃x φ (tylko w tę stronę);
  * rozdzielność (nie ma na wykładzie): ∀x (φ ∧ ψ) ≡ ∀x φ ∧ ∀x ψ, ∃x (φ ∨ ψ) ≡ ∃x φ ∨ ∃x ψ;
  * tylko w jedną stronę: (∀x φ ∨ ∀x ψ) → ∀x (φ ∨ ψ) oraz ∃x (φ ∧ ψ) → (∃x φ ∧ ∃x ψ).
* Umiejętność: aby pokazać, że implikacja odwrotna nie jest prawem, podaj dziedzinę i znaczenie predykatów, przy których poprzednik jest prawdziwy, a następnik fałszywy.
* Gotowe kontrprzykłady: dziedzina ℕ, P(x) "x parzysta", Q(x) "x nieparzysta": ∀x (P ∨ Q) prawda, a ∀x P ∨ ∀x Q fałsz; ∃x P ∧ ∃x Q prawda, a ∃x (P ∧ Q) fałsz. Dla przestawiania: φ(x,y) to x > y w ℤ.
* Ćwicz: KRP 4.

#### Z19. Relacje równoważności i klasy abstrakcji (B)

* Teoria: relacja równoważności jest zwrotna, symetryczna i przechodnia. Klasa [a] = {b : b R a}. Zbiór ilorazowy to zbiór wszystkich klas. Klasy tworzą podział zbioru, a każdy podział wyznacza relację równoważności. Kongruencja modulo n: a ≡ b (mod n), gdy n | a − b; ma n klas [0], ..., [n − 1].
* Bardzo przydatny trik: relacja postaci "a R b wtedy i tylko wtedy, gdy f(a) = f(b)" jest zawsze równoważnością, a klasy to zbiory elementów o tej samej wartości f.
* Wyniki do sprawdzenia:
  * 4.1 (różnią się na dokładnie jednej pozycji): nie jest zwrotna (słowo różni się od siebie na zera pozycjach), więc nie jest równoważnością; jest przeciwzwrotna i symetryczna, nie jest przechodnia;
  * 4.2 (ta sama liczba jedynek w {0,1}³): 4 klasy według liczby jedynek 0, 1, 2, 3;
  * 4.3 (różnica liczby jedynek podzielna przez 3, {0,1}⁴): klasy według liczby jedynek {0,3}, {1,4}, {2};
  * 4.4 (podzielna przez 2): dwie klasy po 8 słów;
  * 5 (nm ≥ 0 na ℤ): zwrotna i symetryczna, nie przechodnia (1·0 ≥ 0, 0·(−1) ≥ 0, ale 1·(−1) < 0);
  * 6 (wspólny rodzic): nie jest przechodnia (rodzeństwo przyrodnie); 6.1 (ci sami rodzice): jest równoważnością;
  * 8 (|A| = |B| na zbiorze potęgowym): n + 1 klas według liczby elementów;
  * 8.1 (ten sam najmniejszy element): klasy {{1}, {1,2}, {1,3}, {1,2,3}}, {{2}, {2,3}}, {{3}};
  * 11 (k + n = l + m na ℕ²): to samo co k − l = m − n, jedna klasa dla każdej różnicy;
  * 12.3 (5 | m² − n²): kwadraty modulo 5 to 0, 1, 4, więc klasy: liczby ≡ 0, liczby ≡ ±1, liczby ≡ ±2 (mod 5).
* Ćwicz: relacje 4.1 do 12.3, 6, 6.1, 7.

#### Z20. Domknięcie przechodnie (B)

* Teoria: R⁺ to najmniejsza relacja przechodnia zawierająca R. Dodajesz parę (a,c) zawsze, gdy z a do c prowadzi droga po strzałkach R. Równoważnie R⁺ = R ∪ R² ∪ R³ ∪ ... Dla zbioru skończonego powtarzaj dopisywanie, aż nie pojawi się nic nowego.
* Przykład: m + n = 3 na {0,1,2,3} daje R = {(0,3), (3,0), (1,2), (2,1)}; domknięcie dopisuje (0,0), (3,3), (1,1), (2,2).
* Pułapka: domknięcie może dodać pętle, nawet jeśli R ich nie ma.
* Ćwicz: relacje 2.1 (dla relacji z zadania 1).

#### Z21. Asymptotyka: O, o, Θ, Ω, ω (C)

* Teoria:
  * f ∈ O(g): istnieją c > 0 i n₀, że |f(n)| ≤ c·g(n) dla n ≥ n₀;
  * f ∈ Ω(g): istnieją c > 0 i n₀, że f(n) ≥ c·g(n) dla n ≥ n₀;
  * f ∈ Θ(g): f ∈ O(g) i f ∈ Ω(g);
  * f ∈ o(g): lim f/g = 0; f ∈ ω(g): lim f/g = ∞;
  * kryterium granicy: lim f/g = 0 daje o i O; granica skończona dodatnia daje Θ (więc też O i Ω); granica ∞ daje ω i Ω;
  * hierarchia: 1, log n, log² n, √n, n, n log n, n√n, n², n² log³ n, n³, 2ⁿ, 3ⁿ, n!, nⁿ (każda funkcja jest o od każdej dalszej).
* Metoda wielomianów (z definicji): oszacuj każdy składnik najwyższą potęgą. Przykłady: 3n − 2 ≤ 3n dla n ≥ 1, więc O(n) z c = 3; 3n − 2 ≥ n dla n ≥ 1, więc Ω(n); 5n² − 10n + 3 ≥ n² dla n ≥ 3, więc Ω(n²); 1 + ... + n = n(n+1)/2 leży między n²/2 a n² dla n ≥ 1, więc Θ(n²).
* Metoda granic: dziel przez najwyższą potęgę; logᵏ n / n → 0; n!/2ⁿ = (1/2)·(2/2)·(3/2)·...·(n/2) ≥ n/4 → ∞, więc n! ∈ ω(2ⁿ).
* Odpowiedzi prowadzącego do zadania klasyfikacyjnego:
  * O(n): 2 log² n, 3n − 2, 2024;
  * o(n): 2 log² n, 2024;
  * Θ(n): 3n − 2;
  * Ω(n²): 5n² − 10n + 3, 2n³ + n + 1, 3ⁿ + n⁸ − 17, n² + n log n, 2ⁿ + 1, n!, n² log³ n;
  * ω(n²): 2n³ + n + 1, 3ⁿ + n⁸ − 17, 2ⁿ + 1, n!, n² log³ n;
  * n√n nie należy do żadnej z tych klas.
* Pułapka: o(n) zawiera się w O(n), ale wyklucza Θ(n); stała 2024 jest w O(n) i w o(n), ale nie w Θ(n).
* Ćwicz: asymptotyka 1 do 11.

### Poziom 4: dowody i modelowanie

#### Z22. Indukcja matematyczna (B)

* Teoria: zasada indukcji matematycznej (ZIM): jeśli P(n₀) jest prawdziwe i dla każdego k ≥ n₀ z P(k) wynika P(k + 1), to P(n) zachodzi dla każdego n ≥ n₀. Silna indukcja: w kroku zakładasz P(i) dla wszystkich i od n₀ do k.
* Zapis, jakiego oczekuje prowadzący:
  1. nazwij własność P(n);
  2. baza: sprawdź P(n₀), licząc obie strony;
  3. założenie indukcyjne: zapisz jawnie P(k); teza: zapisz jawnie P(k + 1);
  4. dowód kroku: zacznij od lewej strony P(k + 1), użyj założenia, dojdź do prawej strony;
  5. wniosek: na mocy ZIM P(n) zachodzi dla każdego n ≥ n₀.
* Triki z wykładu:
  * sumy: oddziel ostatni składnik, resztę zastąp założeniem, sprowadź do wspólnego mianownika;
  * podzielność: wyraź potęgę z założenia (2²ᵏ = 3m + 1, więc 2²⁽ᵏ⁺¹⁾ − 1 = 4(3m + 1) − 1 = 3(4m + 1)) albo dodaj i odejmij (7ᵏ⁺¹ − 1 = 7ᵏ(7 − 1) + (7ᵏ − 1));
  * nierówności: pomnóż założenie przez czynnik i oszacuj go ((k + 1)·k! > (k + 1)·2ᵏ > 2·2ᵏ);
  * iloczyny: pomnóż obie strony przez kolejny czynnik.
* Dowód liczby krawędzi K_n indukcją: K_n powstaje z K_{n−1} przez dodanie wierzchołka połączonego z n − 1 starymi, więc (n − 1)(n − 2)/2 + (n − 1) = n(n − 1)/2.
* Pułapki: baza i zakres k muszą się zgadzać (baza P(1) wymaga k ≥ 1); w 2ⁿ > 2n trzeba uzasadnić 4k ≥ 2(k + 1), a nie tylko napisać; sam krok bez bazy niczego nie dowodzi.
* Ćwicz: metody dowodzenia 1(a) do 1(r); wieża Hanoi 2ⁿ − 1; ΣC(n,k) = 2ⁿ (dowód indukcyjny jest w wykładzie 03).

#### Z23. Dowód wprost, kontrapozycja, sprowadzenie do sprzeczności, tożsamości zbiorów (B)

* Teoria:
  * dowód wprost: zakładasz założenia, wyprowadzasz tezę;
  * kontrapozycja: (p → q) ≡ (∼q → ∼p), więc zamiast "jeśli H, to K" dowodzisz "jeśli nie K, to nie H";
  * sprowadzenie do sprzeczności: zakładasz ∼A i dochodzisz do zdania zawsze fałszywego;
  * definicje do użycia: n parzysta, gdy n = 2k; nieparzysta, gdy n = 2k + 1; p | a, gdy a = p·k dla pewnego całkowitego k;
  * zbiory: A \ B = {x : x ∈ A ∧ x ∉ B}, dopełnienie Aᶜ = {x : x ∉ A}, prawa De Morgana (A ∪ B)ᶜ = Aᶜ ∩ Bᶜ, (A ∩ B)ᶜ = Aᶜ ∪ Bᶜ.
* Metoda dla tożsamości zbiorów: x ∈ lewa strona wtedy i tylko wtedy, gdy ... (prawa KRZ) ... wtedy i tylko wtedy, gdy x ∈ prawa strona; albo dwie inkluzje.
* Przykłady: 3n + 2 parzysta, więc n parzysta: kontrapozycja, n = 2k + 1 daje 3n + 2 = 6k + 5 = 2(3k + 2) + 1; n² + 3n + 2 = (n + 1)(n + 2), dla n ≥ 1 oba czynniki są co najmniej 2; C(n,2) = n(n − 1)/2 i wzór Pascala (dowody kombinatoryczne z wykładu 03).
* Ćwicz: metody dowodzenia 2(a) do 2(h); ćwiczenia z wykładu 01c ("nie ma największej liczby całkowitej", "nie ma liczby jednocześnie parzystej i nieparzystej").

#### Z24. Zasada szufladkowa Dirichleta (B)

* Teoria: jeśli m > n obiektów trafia do n szuflad, któraś szuflada ma co najmniej 2 obiekty. Postać uogólniona: jeśli m > k·n, któraś ma co najmniej k + 1. Postać funkcyjna: f: A → B przy |A| > |B| nie jest różnowartościowa.
* Typowe szuflady: reszty modulo n, cyfry jedności, kolory, możliwe sumy, możliwe stopnie wierzchołków.
* Umiejętność: nazwać obiekty i szuflady, porównać liczby, sformułować wniosek. Przy "ile trzeba wyjąć, żeby mieć pewność": najgorszy przypadek plus 1.
* Wyniki do sprawdzenia:
  * skarpetki trzech kolorów, para: 4;
  * Vera (5 kolorów po 10): a) 6, b) 11, c) 15, d) 8;
  * tęcza (7 kolorów po 4), cztery tego samego koloru: 3·7 + 1 = 22;
  * 35 skrzynek, 4 odmiany: 35 > 4·8, więc jest 9 skrzynek jednej odmiany;
  * 40 studentów w wieku od 17 do 34 (18 roczników): 40 > 2·18, więc co najmniej 3 w tym samym wieku, n = 3;
  * 6 liczb z {3, ..., 12}: pary o sumie 15 to (3,12), (4,11), (5,10), (6,9), (7,8), czyli 5 szuflad, więc tak;
  * 2024 osoby i liczba znajomych: stopnie od 0 do n − 1, ale 0 i n − 1 nie mogą wystąpić jednocześnie, więc tylko n − 1 wartości.
* Ćwicz: cały podrozdział o zasadzie szufladkowej, 8.1 i 18* z grafów.

#### Z25. Układanie rekurencji z zadań tekstowych (B)

* Teoria: myślenie rekurencyjne. Załóż, że znasz aₙ₋₁ (i aₙ₋₂), rozważ przypadki ze względu na ostatni (albo pierwszy) element, a pierwsze wyrazy policz ręcznie, żeby mieć warunki początkowe i móc sprawdzić wzór.
* Wyniki do sprawdzenia:
  * schody po 1 lub 2 stopnie: sₙ = sₙ₋₁ + sₙ₋₂, s₁ = 1, s₂ = 2;
  * domino 1×2 w pudełku 2×n: kₙ = kₙ₋₁ + kₙ₋₂, k₁ = 1, k₂ = 2;
  * domino 1×2 i płytki 2×2: kₙ = kₙ₋₁ + 2kₙ₋₂, k₁ = 1, k₂ = 3;
  * słowa nad {a,b,c} bez aa: sₙ = 2sₙ₋₁ + 2sₙ₋₂ (s₀ = 1, s₁ = 3, s₂ = 8); nad {a,b,c,d}: sₙ = 3sₙ₋₁ + 3sₙ₋₂;
  * słowa nad {a,b,c} bez ab: sₙ = 3sₙ₋₁ − sₙ₋₂; nad {a,b,c,d}: sₙ = 4sₙ₋₁ − sₙ₋₂;
  * parzysta liczba liter a nad {a,b,c}: tₙ = tₙ₋₁ + 3ⁿ⁻¹ (wykład); nad {a,b}: tₙ = 2ⁿ⁻¹ dla n ≥ 1;
  * słowa nad {1,2,3,4} bez 344: sₙ = 4sₙ₋₁ − sₙ₋₃;
  * podciągi ciągu długości n: pₙ = 2pₙ₋₁, p₀ = 1, więc 2ⁿ;
  * podziały na trzy niepuste zbiory: pₙ = 3pₙ₋₁ + (2ⁿ⁻² − 1) (element n osobno albo dołączony do jednego z trzech bloków).
* Pułapka: zgodność pierwszych kilku wyrazów nie dowodzi, że dwie rekurencje są równe (uwaga z wykładu).
* Ćwicz: rekurencje 1, 2.1, 2.2, 3.1, 3.2, 4, 5, 14 do 19.

#### Z26. Grafy eulerowskie i hamiltonowskie, dwudzielne, dopełnienie, izomorfizm (C)

* Teoria:
  * cykl Eulera przechodzi każdą krawędzią dokładnie raz i wraca; graf spójny ma cykl Eulera wtedy i tylko wtedy, gdy wszystkie stopnie są parzyste; ma ścieżkę Eulera (graf pół-eulerowski) wtedy i tylko wtedy, gdy ma dokładnie dwa wierzchołki nieparzystego stopnia, które są końcami ścieżki;
  * cykl Hamiltona przechodzi każdym wierzchołkiem dokładnie raz; nie ma prostego kryterium, są warunki dostateczne: Dirac (n ≥ 3, deg(v) ≥ n/2 dla każdego v) i Ore (n ≥ 3, deg(v) + deg(w) ≥ n dla każdej pary niesąsiednich v, w);
  * graf dwudzielny to graf bez cykli nieparzystej długości; graf dwudzielny o nieparzystej liczbie wierzchołków nie jest hamiltonowski;
  * K_n: eulerowski dla n nieparzystych, hamiltonowski dla n ≥ 3, cykl Hamiltona ma długość n; K_{2k+1} rozkłada się na k krawędziowo rozłącznych cykli Hamiltona;
  * K_{n,m}: eulerowski, gdy n i m są parzyste; hamiltonowski, gdy n = m ≥ 2; K_{n,n} ma (n!)²·2 cykli Hamiltona liczonych z punktem startu i kierunkiem (odpowiedź prowadzącego);
  * Q_k: eulerowski dla k parzystych, hamiltonowski dla k ≥ 2 (kod Graya to cykl Hamiltona w Q_k);
  * dopełnienie grafu: |E(Ḡ)| = C(n,2) − |E(G)|; jeśli G jest niespójny, to Ḡ jest spójny; graf samodopełniający ma n(n − 1)/4 krawędzi, więc n = 4k lub n = 4k + 1;
  * izomorfizm zachowuje liczbę wierzchołków, krawędzi, ciąg stopni, spójność i trójkąty; ten sam ciąg stopni nie gwarantuje izomorfizmu;
  * oznakowanych grafów prostych na n wierzchołkach jest 2^C(n,2), w tym C(C(n,2), m) z dokładnie m krawędziami.
* Przykład: owad na krawędziach sześcianu: Q₃ ma 8 wierzchołków stopnia 3, więc nie ma nawet ścieżki Eulera.
* Ćwicz: grafy 11 do 31, zadania o K_{n,m}, kody Graya 20 i 21.

#### Z27. Dowody ogólne z definicji własności relacji (A)

* Kolokwium: wersja 2, pytanie 4, 2 punkty. Dowód:
  * Ustalmy dowolne x ∈ A i dowolne y, z ∈ R[x]. Z definicji R[x] mamy (x,y) ∈ R i (x,z) ∈ R. Z euklidesowości (y,z) ∈ R. Ponieważ y i z były dowolne (także y = z), każda para z R[x] × R[x] należy do R, czyli ograniczenie R do R[x] jest relacją uniwersalną.
  * Prowadzący zapisał to samo niewprost: zakłada (y,z) ∉ R i dostaje sprzeczność z euklidesowością.
* Teoria: R[x] = {y : (x,y) ∈ R} (obraz elementu x); ograniczenie R do zbioru B to R ∩ (B × B); relacja uniwersalna na B to B × B; definicje własności z Z6.
* Umiejętność: rozpisz definicje kwantyfikatorami, weź dowolne elementy, zastosuj założenie, sformułuj wniosek.
* Podobne zadania: relacje 4 (czy antysymetryczna musi być przeciwzwrotna: nie, ≤; czy symetryczna może być antysymetryczna: tak, relacja identycznościowa; czy symetryczna i zwrotna musi być przechodnia: nie, {(1,1),(2,2),(3,3),(1,2),(2,1),(2,3),(3,2)}), 14.1, 14.2.
* Dodatkowe ćwiczenie spoza zbioru, dobre na egzamin: relacja zwrotna i euklidesowa jest równoważnością. Symetria: z (x,y) i (x,x) dostajesz (y,x). Przechodniość: z (x,y) i (y,z) masz (y,x) z symetrii, a z (y,x) i (y,z) dostajesz (x,z).

#### Z28. Rozumowania ogólne w KRZ (A)

* Kolokwium: wersja 2, pytanie 5, 2 punkty (to samo co zadanie 8 z rozdziału 1). Odpowiedź prowadzącego: zbiór {α₁, ..., αₙ, ∼β} jest niespójny, więc nie ma wartościowania, przy którym wszystkie αᵢ mają wartość 1 i jednocześnie v(∼β) = 1. Zatem przy każdym wartościowaniu, przy którym wszystkie αᵢ są prawdziwe, β też jest prawdziwa. Formuła (α₁ ∧ ... ∧ αₙ) → β jest tautologią.
* Uwaga: do samego wniosku założenie o spójności {α₁, ..., αₙ} nie jest potrzebne; gwarantuje tylko, że implikacja nie jest prawdziwa wyłącznie dlatego, że poprzednik jest zawsze fałszywy.
* Teoria: definicje z Z5 i Z13; fakty: α tautologia wtedy i tylko wtedy, gdy ∼α sprzeczna; zbiór niespójny wynika logicznie dowolną formułę.
* Podobne zadania z rozdziału 1:
  * 4: stwierdzenia o tautologiach i formułach spełnialnych; prawdziwe są (i), (iii) i (iv), fałszywe (ii) (α = p, β = q ∧ ∼q) i (v) (α = p ∧ ∼p, β = q);
  * 7: α₀ = p, αₙ₊₁ = αₙ → p; α₁ = p → p jest tautologią, α₂ ≡ p nie jest; tautologiami są αₙ dla n nieparzystych;
  * 9: tak, np. αᵢ = p₁ ∨ p₂ ∨ ... ∨ pᵢ;
  * 10*: najtrudniejsze, zostaw na koniec.

#### Z29. Wyrażanie własności w języku arytmetyki i teorii mnogości (B)

* Język arytmetyki {0, s, +, ×, <, =}, gdzie s(x) = x + 1:
  * x parzysta: ∃y (x = y + y);
  * x nieparzysta: ∃y (x = s(y + y));
  * x dzieli y: ∃z (y = x × z);
  * x pierwsza: s(0) < x ∧ ∀y∀z (y × z = x → (y = s(0) ∨ z = s(0)));
  * nieskończenie wiele liczb pierwszych: ∀x∃y (x < y ∧ P(y));
  * hipoteza Goldbacha: ∀x ((Q(x) ∧ s(s(0)) < x) → ∃y∃z (P(y) ∧ P(z) ∧ x = y + z)).
* Język teorii mnogości {∈, =}:
  * x jest zbiorem pustym: ∀y ∼(y ∈ x);
  * jest tylko jeden zbiór pusty: ∃x (∀y ∼(y ∈ x) ∧ ∀z (∀y ∼(y ∈ z) → z = x));
  * x ⊆ y: ∀z (z ∈ x → z ∈ y);
  * z = x ∪ y: ∀w (w ∈ z ≡ (w ∈ x ∨ w ∈ y)); z = x ∩ y: to samo z ∧;
  * każdy zbiór ma zbiór potęgowy: ∀x∃p∀z (z ∈ p ≡ ∀w (w ∈ z → w ∈ x)).
* Liczebniki: zobacz Z7.
* Ćwicz: KRP 1(l) do 1(s), 5, 6; przykład z zajęć o liczbie pierwszej.

#### Z30. Podziały zbioru: uporządkowane i nieuporządkowane (B)

* Teoria: podział uporządkowany (bloki rozróżnialne, np. komisje o różnych zadaniach) na bloki rozmiarów n₁, ..., nₘ: n!/(n₁!·...·nₘ!) = C(n,n₁)·C(n − n₁, n₂)·... Podział nieuporządkowany: dodatkowo dziel przez k! dla każdej grupy k bloków tego samego rozmiaru. Podział 2n elementów na pary: (2n)!/(n!·2ⁿ).
* Wyniki do sprawdzenia:
  * 2n elementów na dwa zbiory po n: uporządkowane C(2n,n), nieuporządkowane C(2n,n)/2;
  * 4 komisje 3, 3, 5, 4 osoby z 15: 15!/(3!·3!·5!·4!);
  * 16 drużyn w 8 par: 16!/(8!·2⁸) (w zbiorze błędnie 15!);
  * 9 flag (3 białe, 2 czerwone, 4 niebieskie): 9!/(3!·2!·4!) = 1260;
  * 22: a) C(15,3)·C(12,4)·C(8,5), b) C(15,3)·C(15,4)·C(15,5);
  * 23: C(20,10)·C(10,3);
  * wykład: 19 studentów w 2 zespoły po 5 i 3 zespoły po 3: uporządkowane 19!/((5!)²·(3!)³), nieuporządkowane jeszcze podzielone przez 2!·3!.
* Ćwicz: "Podziały zbiorów" 1 do 4, 22, 23.

### Poziom 5: najtrudniejsze (zadania z gwiazdką)

#### Z31. Zliczanie relacji o danych własnościach, liczba relacji równoważności (B)

* Teoria: na zbiorze n-elementowym jest 2^(n²) relacji. Zwrotnych: 2^(n² − n). Przeciwzwrotnych: 2^(n² − n). Symetrycznych: 2^(n(n+1)/2). Antysymetrycznych: 2ⁿ·3^C(n,2). Relacji równoważności jest tyle, ile podziałów zbioru (liczby Bella: 1, 2, 5, 15, 52 dla n = 1, ..., 5).
* Metoda: patrz na macierz n × n; każde wolne pole to 2 możliwości; dla antysymetrii każda para pól (i,j), (j,i) poza przekątną ma 3 możliwości (brak, jedna strona, druga strona).
* Przykład: relacje równoważności na {0,1,2,3}: typy podziałów 1+1+1+1 (1 sposób), 2+1+1 (6), 2+2 (3), 3+1 (4), 4 (1), razem 15 (odpowiedź prowadzącego).
* Ćwicz: relacje 13*, 10.

#### Z32. Trudniejsze zadania kombinatoryczne (C)

* Funkcje "na" ze zbioru k-elementowego na n-elementowy (włączenia i wyłączenia): Σ (−1)ⁱ·C(n,i)·(n − i)ᵏ dla i od 0 do n. Przykład: 6 kul do 5 szuflad, żadna pusta: 5⁶ − 5·4⁶ + 10·3⁶ − 10·2⁶ + 5 = 1800 = C(6,2)·5!.
* Ustawienia na okręgu: (n − 1)!, np. 10 osób przy okrągłym stole: 9!.
* Najkrótsze ścieżki w kratce a × b: C(a + b, a); przez punkt C: iloczyn liczby ścieżek A → C i C → B.
* Serie: ciągi binarne długości 200 ze 100 zerami w 7 seriach: zera dzielisz na 7 niepustych serii, C(99,6), a 100 jedynek rozkładasz na 8 miejsc, z których 6 wewnętrznych musi być niepustych, C(101,7); razem C(99,6)·C(101,7). Dla ciągów trójkowych jeszcze razy 2¹⁰⁰.
* Suma cyfr: liczby 10-cyfrowe o sumie cyfr 6: pierwsza cyfra co najmniej 1, więc po podstawieniu C(14,9) = 2002. Gdy suma jest duża, odejmij przypadki z cyfrą większą niż 9.
* Problem znajomych na przyjęciu: 6 osób wystarcza, żeby 3 znały się nawzajem albo 3 się nie znały (R(3,3) = 6).
* Ciąg n liczb ma spójny fragment o sumie podzielnej przez n: sumy częściowe a₁, a₁ + a₂, ..., i reszty modulo n (rozwiązanie prowadzącego w zbiorze, zadanie 12*).
* Ćwicz: "Dodatkowe trudniejsze zadania z kombinatoryki" 1 do 12, 9* (serie), 9* (przyjęcie), 12*.

#### Z33. Relacja indukowana przez język i jej indeks (C)

* To materiał z teorii automatów (twierdzenie Myhilla i Nerode'a). Nie ma go w żadnym wykładzie. Najniższy priorytet; zajmij się nim dopiero, gdy wszystko inne jest opanowane.
* Ćwicz: relacje 14(a) do 14(h).

## 5. Karta wzorów i definicji: propozycja zawartości

Na kartę wpisz rzeczy, które trzeba pamiętać dosłownie. Metod nie da się z niej wyczytać, więc te trzeba przećwiczyć.

### KRZ

* Tabelki ∼, ∧, ∨, →, ≡ (po cztery wiersze dla spójników dwuargumentowych).
* Moc wiązania: ∼, potem ∧ i ∨ (od lewej), potem →, potem ≡.
* Spełniona w wierszu, spełnialna, tautologia (⊨ α), sprzeczna.
* Równoważne, sprzeczne, przeciwieństwa, logiczna implikacja (definicje z Z12).
* Zbiór spójny i niespójny; Γ ⊨ β wtedy i tylko wtedy, gdy ⊨ (∧Γ) → β, wtedy i tylko wtedy, gdy Γ ∪ {∼β} niespójny; kontrprzykład.
* Prawa: ∼(p ∨ q) ≡ ∼p ∧ ∼q, ∼(p ∧ q) ≡ ∼p ∨ ∼q, p → q ≡ ∼p ∨ q ≡ ∼(p ∧ ∼q), (p → q) ≡ (∼q → ∼p), modus ponens, modus tollens.

### KRP

* Cztery zdania kategoryczne (Z7) i zasada "∀ z →, ∃ z ∧".
* Liczebniki: co najmniej dwa, dokładnie jeden, dokładnie dwa, co najwyżej dwa (Z7).
* De Morgan dla kwantyfikatorów, przestawianie, rozdzielność i dwie implikacje jednostronne z kontrprzykładami (Z18).
* Zmienna wolna i związana, formuła zamknięta, interpretacja, model, prawo logiki.
* Wzorce w języku arytmetyki i teorii mnogości (Z29).

### Dowody

* Schemat indukcji (pięć kroków z Z22) i silna indukcja.
* Kontrapozycja, sprowadzenie do sprzeczności, definicje: parzysta, nieparzysta, podzielność.
* Prawa De Morgana dla zbiorów, A \ B = A ∩ Bᶜ.

### Rekurencje

* Równanie charakterystyczne i dwie postacie rozwiązania (Z10), wzór na pierwiastki.
* 1 + ... + n = n(n+1)/2; suma geometryczna a(1 − rⁿ)/(1 − r); aₖ = c·aₖ₋₁ + d daje cᵏ·a₀ + d(cᵏ − 1)/(c − 1).
* Hanoi 2ⁿ − 1, Fibonacci, schody i domino (sₙ = sₙ₋₁ + sₙ₋₂).

### Kombinatoryka

* Wybór modelu:
  * kolejność ważna, bez powtórzeń: n!/(n − k)! (k = n: n!);
  * kolejność ważna, z powtórzeniami: nᵏ;
  * kolejność nieważna, bez powtórzeń: C(n,k);
  * kolejność nieważna, z powtórzeniami: C(k + n − 1, n − 1);
  * ustawienie wszystkich, część identyczna: n!/(n₁!·...·nₘ!).
* Symetria, wzór Pascala, ΣC(n,k) = 2ⁿ, dwumian Newtona.
* Dopełnienie, włączenia i wyłączenia dla 2 i 3 zbiorów, ⌊N/d⌋.
* Metoda luk C(m + 1, k), sklejanie w blok.
* Podziały uporządkowane i nieuporządkowane, pary (2n)!/(n!·2ⁿ).
* Funkcje: wszystkie nᵏ, różnowartościowe n!/(n − k)!, "na" przez włączenia i wyłączenia.
* Okrąg (n − 1)!, kratka C(a + b, a).
* Zasada szufladkowa: zwykła, uogólniona (m > k·n), funkcyjna.

### Relacje

* Formuły siedmiu własności (Z6) i jak każdą widać w macierzy.
* R[x], ograniczenie R ∩ (B × B), relacja uniwersalna, pusta i pełna.
* Równoważność, klasa abstrakcji, zbiór ilorazowy, kongruencja mod n, podział zbioru.
* Domknięcie przechodnie R⁺ = R ∪ R² ∪ ...
* Liczby relacji (Z31) i liczby Bella 1, 2, 5, 15, 52.

### Asymptotyka

* Definicje O, Ω, Θ z c i n₀; o i ω przez granice; kryterium granicy (Z21).
* Hierarchia wzrostu.

### Grafy

* Σ deg(v) = 2|E| i wniosek o wierzchołkach nieparzystych.
* K_n: n(n − 1)/2 krawędzi; K_{n,m}: nm; Q_k: 2ᵏ wierzchołków, k·2ᵏ⁻¹ krawędzi.
* Euler (spójny, 0 lub 2 wierzchołki nieparzyste), Dirac, Ore.
* Dwudzielny wtedy i tylko wtedy, gdy nie ma cykli nieparzystych; dopełnienie C(n,2) − |E|; samodopełniający n = 4k lub 4k + 1.
* Liczba dróg długości k: wpis macierzy Aᵏ.

## 6. Kolejność nauki

1. Najpierw wszystkie zagadnienia **A** w kolejności z rozdziału 4: Z1, Z3, Z4, Z5, Z6, Z7, Z8, Z9, Z10, potem Z27 i Z28. Rozwiąż obie wersje kolokwium próbnego bez patrzenia w odpowiedzi i porównaj.
2. Potem zagadnienia **B** z poziomów 2 i 3 (Z2, Z11 do Z13, Z15 do Z20), bo to rozszerzenia tematów z kolokwium.
3. Potem dowody i modelowanie: Z22 do Z25, Z29, Z30.
4. Na końcu zagadnienia **C** (grafy, asymptotyka) i poziom 5.
5. Kartę wzorów pisz równolegle: po każdym przerobionym zagadnieniu dopisz jego część z rozdziału 5 i od razu ćwicz z kartą, tak jak na egzaminie.
