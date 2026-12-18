# Matematyka dyskretna (dr Popieluch): zagadnienia na egzamin, od najprostszego do najtrudniejszego

Zakres: KRZ, KRP, metody dowodzenia i indukcja, rekurencje, kombinatoryka, relacje (wykłady 01a do 04). Definicje, twierdzenia i wzory są w `wzory_i_twierdzenia.pdf`. Tutaj są umiejętności, pułapki i zadania do ćwiczenia.

* **A**: takie zadanie było na kolokwium próbnym.
* **B**: jest na wykładzie i w zbiorze zadań.
* **C**: jest tylko w zbiorze zadań.

## 1. Najważniejsze wnioski

1. Kolokwium próbne ma 5 pytań na wersję, po jednym z KRZ, KRP, relacji, kombinatoryki i rekurencji.
2. Zadania rachunkowe (tabela prawdy, wartości zdań z kwantyfikatorami, tłumaczenie na KRP, kolejne wyrazy ciągu, permutacje) są warte 3 lub 4 punkty. Dowody i rozumowania ogólne są warte 2 punkty. Najpierw opanuj rzeczy mechaniczne.
3. Zadania wymagają kilku rzeczy, których nie ma na wykładach (rozdzielność kwantyfikatorów, liczebniki w KRP, działania na zbiorach, gwiazdki i kreski z ograniczeniami, liczby relacji o danej własności). W PDF są oznaczone †.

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
* Pytanie 4 (2 pkt): ograniczenie relacji euklidesowej do R[x] jest relacją uniwersalną. Zagadnienie Z24.
* Pytanie 5 (2 pkt): {α₁, ..., αₙ} spójny, {α₁, ..., αₙ, ∼β} niespójny, co wiemy o (α₁ ∧ ... ∧ αₙ) → β. Zagadnienie Z25.

## 3. Teoria z wykładów a wymagania zadań

### 3.1. Klasyczny rachunek zdań (wykład 01a, zbiór rozdział 1)

* Potrzebne i jest na wykładzie: tabelki spójników, moc wiązania, wartościowanie i interpretacja, metoda zero-jedynkowa, definicje: spełniona, spełnialna, tautologia, sprzeczna; relacje między formułami: równoważne, sprzeczne, przeciwieństwa, logiczna implikacja; zbiór spójny; wynikanie logiczne ⊨ i kontrprzykład; De Morgan, modus ponens, modus tollens, α → β ≡ ∼α ∨ β; dowód niewprost, że formuła jest tautologią.
* Potrzebne, a nie ma na wykładzie: definicja zbioru niespójnego (brak wartościowania, przy którym wszystkie formuły są prawdziwe); fakty: α tautologia wtedy i tylko wtedy, gdy ∼α sprzeczna; Γ ⊨ β wtedy i tylko wtedy, gdy Γ ∪ {∼β} jest niespójny; prawo kontrapozycji (jest dopiero w wykładzie 01c).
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

### 3.7. Błędy w materiałach, na które trzeba uważać

* Wykład 01a: prowadzący upraszcza ∼((s) ∧ (t)) do ∼s ∧ t, a przy przyjętej mocy wiązania to znaczy (∼s) ∧ t. Poprawnie ∼(s ∧ t).
* Wykład 02 (oryginał polski): suma geometryczna ma górną granicę n − 1, nie n; we wzorze na pierwiastki jest −b, nie b; we wzorze Bineta jest minus między potęgami.
* Wykład 01c (oryginał polski): w kroku indukcyjnym dla 2²ⁿ − 1 ma być 2²ᵏ = 3m + 1, nie 3m − 1.
* Zbiór zadań, podziały zbiorów, zadanie 3: 16 drużyn w 8 par to 16! / (8!·(2!)⁸). W zbiorze wydrukowano 15! w liczniku, co nie daje nawet liczby całkowitej.
* Zbiór zadań, metody dowodzenia 2(d): dla n = 0 liczba n² + 3n + 2 = 2 jest pierwsza, więc twierdzenie trzeba czytać dla n ≥ 1.

## 4. Zagadnienia od najprostszego do najtrudniejszego

Przy każdym zagadnieniu: gdzie są wzory w PDF, umiejętność, pułapki i zadania do ćwiczenia ze zbioru. Poziom trudności rośnie od 1 do 5.

### Poziom 1: rachunek mechaniczny

#### Z1. Kolejne wyrazy ciągu rekurencyjnego (A)

* Kolokwium: wersja 2, pytanie 2, 4 punkty. Dla a₁ = 0, a₂ = 1, aₙ = 2aₙ₋₁ + aₙ₋₂ wychodzi a₃ = 2, a₄ = 5, a₅ = 12, a₆ = 29, a₇ = 70.
* Wzory: PDF 4, Pojęcia.
* Umiejętność: podstawiać po kolei i zapisywać każdy krok (prowadzący zapisuje a₃ = 2·1 + 0 = 2 i tak dalej).
* Pułapki: indeksy mogą zaczynać się od a₁, a nie od a₀; pilnuj, który współczynnik stoi przy aₙ₋₁, a który przy aₙ₋₂.
* Ćwicz: pierwsze wyrazy każdej rekurencji z rozdziału 3 zbioru; przykład z wykładu 02: aₙ = 2aₙ₋₁ + 3n, a₀ = 1 daje a₁ = 5, a₂ = 16.

#### Z2. Wartość formuły KRZ dla danego wartościowania (B)

* Wzory: PDF 1, Składnia i Semantyka.
* Umiejętność: znaleźć spójnik główny, liczyć od najmniejszych podformuł do całości.
* Pułapka: ∧ i ∨ mają tu równą moc i czyta się je od lewej, więc p ∨ q ∧ r znaczy (p ∨ q) ∧ r. W wielu książkach jest inaczej. Gdy masz wątpliwość, dopisz nawiasy.
* Ćwicz: rozdział 1, zadanie 1; lista formuł z wykładu 01a, strona 20.

#### Z3. Reguła mnożenia, permutacje, wariacje (A)

* Kolokwium: wersja 2, pytanie 1, 3 punkty. KOMPUTER ma 8 różnych liter, więc 8!. Prowadzący prosi o wyrażenie, nie o liczbę.
* Wzory: PDF 5, Podstawowe zasady (tabela wyboru k z n).
* Umiejętność: zadać sobie dwa pytania: czy kolejność jest ważna, czy elementy mogą się powtarzać.
* Pułapki: pierwsza cyfra liczby nie może być zerem (liczb 5-cyfrowych jest 9·10⁴); "funkcja z X w Y" znaczy, że każdy element X dostaje wartość z Y (zbiór zadań, zadanie 5: z 3-elementowego w 8-elementowy jest 8³ funkcji i 8·7·6 różnowartościowych).
* Ćwicz: kombinatoryka 1(a) do 1(e), 3, 4, 5, 6.

#### Z4. Relacja jako zbiór par, macierz binarna, graf relacji (A)

* Kolokwium: wersja 1, pytanie 3(ii). Macierz relacji ≤ na {0,1,2,3,4} ma jedynki na przekątnej i nad nią, zera pod nią.
* Wzory: PDF 6, Pojęcia.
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
* Wzory: PDF 1, Semantyka i Własności formuł.
* Umiejętność: kolumny dla podformuł od najprostszych do całej formuły, zaznaczenie kolumny spójnika głównego, odpowiedź słowna ("nie jest tautologią, bo w wierszu p = 1, q = 0 ma wartość 0").
* Metoda skrócona (dowód niewprost): załóż v(α) = 0 i pokaż, że to prowadzi do sprzeczności. Szczególnie wygodna dla implikacji: v(α → β) = 0 wymusza v(α) = 1 i v(β) = 0.
* Pułapka: nie myl "spełnialna" z "tautologia"; każda tautologia jest spełnialna, ale nie odwrotnie.
* Ćwicz: rozdział 1, zadanie 2 (pięć formuł); przykłady p ∧ q, p ∨ ∼p, p ∧ ∼p z wykładu.

### Poziom 2: zastosowanie definicji

#### Z6. Własności relacji na konkretnych przykładach (A)

* Kolokwium: wersja 1, pytanie 3(i). Relacja ≤ na ℤ: zwrotna tak, przeciwzwrotna nie, symetryczna nie, przechodnia tak, antysymetryczna tak (prowadzący dopisał, że zapomniał jej w treści).
* Wzory: PDF 6, Własności relacji (definicje i jak każdą widać w macierzy).
* Umiejętność: dla każdej własności albo krótki argument ogólny, albo jeden konkretny kontrprzykład z liczbami.
* Pułapki:
  * "nie jest symetryczna" to co innego niż "antysymetryczna"; relacja może nie być ani zwrotna, ani przeciwzwrotna, i może nie być ani symetryczna, ani antysymetryczna;
  * relacja pusta na niepustym zbiorze jest przeciwzwrotna, symetryczna, antysymetryczna i przechodnia, ale nie zwrotna;
  * relacja pełna A × A jest zwrotna, symetryczna i przechodnia, a dla |A| ≥ 2 nie jest antysymetryczna;
  * przechodniość obalasz trójką x, y, z, a nie parą.
* Ćwicz: relacje 1, 3, 4, 5.

#### Z7. Tłumaczenie zdań na język KRP (A)

* Kolokwium: wersja 2, pytanie 3, 4 punkty. "Każdy student lubi pączki": ∀x (S(x) → P(x)). "Niektórzy studenci nie lubią pączków": ∃x (S(x) ∧ ∼P(x)).
* Wzory: PDF 2, Tłumaczenie zdań (zdania kategoryczne, kwantyfikatory liczbowe).
* Pułapki:
  * nawiasy: ∀x S(x) → P(x) znaczy (∀x S(x)) → P(x), bo kwantyfikator wiąże silniej niż spójnik; prowadzący pisze w zadaniu "Pamiętaj o nawiasach!";
  * ∀x (S(x) ∧ P(x)) znaczy "wszystko jest studentem lubiącym pączki", a ∃x (S(x) → P(x)) jest prawdziwe nawet wtedy, gdy nie ma żadnego studenta.
* Ćwicz: KRP 1(a) do 1(s).

#### Z8. Wartość logiczna zdań z kwantyfikatorami w danej dziedzinie (A)

* Kolokwium: wersja 1, pytanie 2, 4 punkty. ∃n∀m (n = m ∨ n < m) mówi "istnieje element najmniejszy". W ℕ prawda (świadek n = 0), w ℤ fałsz.
* Wzory: PDF 2, Semantyka i Prawa KRP.
* Umiejętność:
  1. przeczytaj zdanie po polsku ("dla każdego m istnieje n takie, że...");
  2. dla ∃ podaj świadka, dla ∀ podaj argument ogólny;
  3. aby obalić ∀, podaj kontrprzykład; aby obalić ∃, zaneguj zdanie prawem De Morgana i uzasadnij otrzymane zdanie z ∀.
* Pułapki: w tym kursie 0 ∈ ℕ (świadek n = 0 u prowadzącego); ∀x∃y i ∃y∀x to różne zdania; w ℝ zdanie ∀x∃y (xy = 1) jest fałszywe przez x = 0.
* Ćwicz: KRP 2, 3, 10, 11, 12; tabela ℕ i ℤ z wykładu 01b; ∀x∃y (x = y²) w ℕ, ℤ, ℚ i w nieujemnych rzeczywistych.

#### Z9. Kombinacje i symbol Newtona, liczby o zadanych cyfrach (A)

* Kolokwium: wersja 1, pytanie 4, 2 punkty. Pierwsza cyfra nie jest zerem, więc cztery zera stawiamy na 4 z 9 ostatnich miejsc, a pozostałe 6 miejsc dostaje cyfry od 1 do 9: C(9,4)·9⁶.
* Wzory: PDF 5, Symbol Newtona.
* Umiejętność: schemat "najpierw wybierz miejsca dla wyróżnionych elementów, potem wypełnij resztę".
* Przykłady: 16-bitowe ciągi z dokładnie 7 jedynkami C(16,7); z co najwyżej 3 jedynkami C(16,0) + C(16,1) + C(16,2) + C(16,3); z co najmniej jedną jedynką 2¹⁶ − 1; 66 uścisków dłoni to C(n,2) = 66, czyli n = 12; 120 partii szachowych daje n = 16; trójkąty na 7 punktach okręgu C(7,3) = 35; wszystkie wielokąty 2⁷ − 1 − 7 − 21 = 99.
* Pułapka: jeśli warunek dotyczy też pierwszej cyfry, rozpatrz ją osobno. Zadanie 8: pierwsza cyfra nieparzysta (5 sposobów), trzy zera na 3 z 7 pozostałych miejsc, reszta niezerowa: 5·C(7,3)·9⁴.
* Ćwicz: kombinatoryka 1(g), 1(h), 1(i), 1(l), 7, 8, 13, 18 do 23.

#### Z10. Rekurencja liniowa jednorodna rzędu 2: równanie charakterystyczne (A)

* Kolokwium: wersja 1, pytanie 5, 2 punkty. x² = 7x − 12, czyli x² − 7x + 12 = (x − 3)(x − 4) = 0. aₙ = α·3ⁿ + β·4ⁿ. Z a₀ = 3 mamy α + β = 3, z a₁ = 13 mamy 3α + 4β = 13. Stąd β = 4, α = −1 i aₙ = 4ⁿ⁺¹ − 3ⁿ.
* Wzory: PDF 4, Równanie liniowe jednorodne rzędu 2.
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

* Wzory: PDF 4, Wzory pomocnicze (metoda iteracyjna, sumy, gotowe rozwiązania rzędu 1).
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

* Wzory: PDF 1, Relacje między formułami i wynikanie.
* Umiejętność: jedna tabela z kolumnami obu formuł, porównanie wiersz po wierszu, odpowiedź najmocniejszą relacją, jaka zachodzi.
* Przykłady: p → q i ∼q → ∼p są równoważne (kontrapozycja); p ∧ q i ∼p ∨ ∼q są sprzeczne (De Morgan); p ∧ q logicznie implikuje p ∨ q; p ∧ (p → q) i p ∧ ∼q są przeciwieństwami (nigdy obie 1, obie 0 dla p = 0).
* Ćwicz: rozdział 1, zadanie 3; pary formuł z wykładu 01a, strona 26.

#### Z13. Spójność zbioru formuł, wynikanie logiczne, kontrprzykład (B)

* Wzory: PDF 1, Relacje między formułami i wynikanie.
* Umiejętność: dla spójności znajdź jeden wiersz z samymi jedynkami albo pokaż, że go nie ma; dla wynikania szukaj wiersza "przesłanki 1, wniosek 0".
* Wyniki do sprawdzenia (rozdział 1, zadanie 6): {p → q, ∼q} ⊨ ∼p zachodzi (modus tollens); {p → r, q → r, p ∨ q} ⊨ r ∧ p nie zachodzi (kontrprzykład p = 0, q = 1, r = 1); {p → q, q → r} ⊨ p → r zachodzi; {p → q, ∼q, (∼p ∨ r) → ∼r} ⊨ ∼r zachodzi.
* Zadanie 5.1 (baza danych): oznacz b, m, s; zbiór {b → s, m → s, b ∨ m, ∼s} jest niespójny.
* Ćwicz: rozdział 1, zadania 4, 5, 5.1, 6.

### Poziom 3: metody wieloetapowe

#### Z14. Permutacje z powtórzeniami, sąsiedztwo liter, dopełnienie, metoda luk (B)

* Wzory: PDF 5, Podstawowe zasady i Zliczanie z warunkami (sklejanie, dopełnienie, model luk).
* Przykłady:
  * MISSISSIPPI: 11!/(4!·4!·2!);
  * KOMPUTER: a) KOM razem w tej kolejności 6!; b) KOM razem w dowolnej kolejności 3!·6!; c) K i O nie obok siebie 8! − 2·7!; d) żadne dwie z K, O, M obok siebie 5!·C(6,3)·3!;
  * WIELKOPOLSKA (12 liter, L, K i O po dwa razy), O nie obok siebie: 12!/(2!·2!·2!) − 11!/(2!·2!);
  * MRĄGOWO, O nie obok siebie: 7!/2! − 6!;
  * 4 jabłka i 7 gruszek, jabłka nie obok siebie: C(8,4); liczby z {1,...,9} bez 8, parzyste nie obok siebie: C(6,3)·3!·5!;
  * zadanie 24**: ciągi binarne długości n z k jedynkami, żadne dwie obok siebie: C(n − k + 1, k).
* Ćwicz: kombinatoryka 1(f), 2, 2.1, 10*, 11*, 17, 24**.

#### Z15. Zasada włączeń i wyłączeń (B)

* Wzory: PDF 5, Zliczanie z warunkami.
* Przykłady: liczby z {1, ..., 100} podzielne przez 3 lub 7: 33 + 14 − 4 = 43; ciągi długości 10 z cyfr 0, 1, 2 zawierające każdą cyfrę: 3¹⁰ − 3·2¹⁰ + 3·1¹⁰ = 55 980.
* Ćwicz: kombinatoryka 1(j), 1(l)(v*), dodatkowe trudniejsze 12.

#### Z16. Kombinacje z powtórzeniami: gwiazdki i kreski (B)

* Wzory: PDF 5, Kombinacje z powtórzeniami.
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

#### Z17. Prawa rachunku kwantyfikatorów i kontrprzykłady (B)

* Wzory: PDF 2, Prawa KRP.
* Umiejętność: aby pokazać, że implikacja odwrotna nie jest prawem, podaj dziedzinę i znaczenie predykatów, przy których poprzednik jest prawdziwy, a następnik fałszywy.
* Gotowe kontrprzykłady: dziedzina ℕ, P(x) "x parzysta", Q(x) "x nieparzysta": ∀x (P ∨ Q) prawda, a ∀x P ∨ ∀x Q fałsz; ∃x P ∧ ∃x Q prawda, a ∃x (P ∧ Q) fałsz. Dla przestawiania: φ(x,y) to x > y w ℤ.
* Ćwicz: KRP 4.

#### Z18. Relacje równoważności i klasy abstrakcji (B)

* Wzory: PDF 6, Relacja równoważności i podziały.
* Trik: relacja postaci "a R b wtedy i tylko wtedy, gdy f(a) = f(b)" jest zawsze równoważnością, a klasy to zbiory elementów o tej samej wartości f.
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

#### Z19. Domknięcie przechodnie (B)

* Wzory: PDF 6, Domknięcie przechodnie.
* Umiejętność: dopisuj parę (a,c), gdy z a do c prowadzi droga po strzałkach R; powtarzaj, aż nie pojawi się nic nowego.
* Przykład: m + n = 3 na {0,1,2,3} daje R = {(0,3), (3,0), (1,2), (2,1)}; domknięcie dopisuje (0,0), (3,3), (1,1), (2,2).
* Pułapka: domknięcie może dodać pętle, nawet jeśli R ich nie ma.
* Ćwicz: relacje 2.1 (dla relacji z zadania 1).

### Poziom 4: dowody i modelowanie

#### Z20. Indukcja matematyczna (B)

* Wzory: PDF 3, Indukcja matematyczna.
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
* Pułapki: baza i zakres k muszą się zgadzać (baza P(1) wymaga k ≥ 1); w 2ⁿ > 2n trzeba uzasadnić 4k ≥ 2(k + 1), a nie tylko napisać; sam krok bez bazy niczego nie dowodzi.
* Ćwicz: metody dowodzenia 1(a) do 1(r); wieża Hanoi 2ⁿ − 1; ΣC(n,k) = 2ⁿ (dowód indukcyjny jest w wykładzie 03).

#### Z21. Dowód wprost, kontrapozycja, sprowadzenie do sprzeczności, tożsamości zbiorów (B)

* Wzory: PDF 3, Metody (z działaniami na zbiorach).
* Przykłady: 3n + 2 parzysta, więc n parzysta: kontrapozycja, n = 2k + 1 daje 3n + 2 = 6k + 5 = 2(3k + 2) + 1; n² + 3n + 2 = (n + 1)(n + 2), dla n ≥ 1 oba czynniki są co najmniej 2; C(n,2) = n(n − 1)/2 i wzór Pascala (dowody kombinatoryczne z wykładu 03).
* Ćwicz: metody dowodzenia 2(a) do 2(h); ćwiczenia z wykładu 01c ("nie ma największej liczby całkowitej", "nie ma liczby jednocześnie parzystej i nieparzystej").

#### Z22. Zasada szufladkowa Dirichleta (B)

* Wzory: PDF 5, Zasada szufladkowa Dirichleta.
* Umiejętność: nazwać obiekty i szuflady, porównać liczby, sformułować wniosek. Przy "ile trzeba wyjąć, żeby mieć pewność": najgorszy przypadek plus 1.
* Wyniki do sprawdzenia:
  * skarpetki trzech kolorów, para: 4;
  * Vera (5 kolorów po 10): a) 6, b) 11, c) 15, d) 8;
  * tęcza (7 kolorów po 4), cztery tego samego koloru: 3·7 + 1 = 22;
  * 35 skrzynek, 4 odmiany: 35 > 4·8, więc jest 9 skrzynek jednej odmiany;
  * 40 studentów w wieku od 17 do 34 (18 roczników): 40 > 2·18, więc co najmniej 3 w tym samym wieku, n = 3;
  * 6 liczb z {3, ..., 12}: pary o sumie 15 to (3,12), (4,11), (5,10), (6,9), (7,8), czyli 5 szuflad, więc tak;
  * 2024 osoby i liczba znajomych: od 0 do n − 1, ale 0 i n − 1 nie mogą wystąpić jednocześnie, więc tylko n − 1 wartości.
* Ćwicz: cały podrozdział o zasadzie szufladkowej.

#### Z23. Układanie rekurencji z zadań tekstowych (B)

* Metoda: myślenie rekurencyjne. Załóż, że znasz aₙ₋₁ (i aₙ₋₂), rozważ przypadki ze względu na ostatni (albo pierwszy) element, a pierwsze wyrazy policz ręcznie, żeby mieć warunki początkowe i móc sprawdzić wzór.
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

#### Z24. Dowody ogólne z definicji własności relacji (A)

* Kolokwium: wersja 2, pytanie 4, 2 punkty. Dowód:
  * Ustalmy dowolne x ∈ A i dowolne y, z ∈ R[x]. Z definicji R[x] mamy (x,y) ∈ R i (x,z) ∈ R. Z euklidesowości (y,z) ∈ R. Ponieważ y i z były dowolne (także y = z), każda para z R[x] × R[x] należy do R, czyli ograniczenie R do R[x] jest relacją uniwersalną.
  * Prowadzący zapisał to samo niewprost: zakłada (y,z) ∉ R i dostaje sprzeczność z euklidesowością.
* Wzory: PDF 6, Pojęcia (R[x], ograniczenie, relacja uniwersalna) i Własności relacji.
* Umiejętność: rozpisz definicje kwantyfikatorami, weź dowolne elementy, zastosuj założenie, sformułuj wniosek.
* Podobne zadania: relacje 4 (czy antysymetryczna musi być przeciwzwrotna: nie, ≤; czy symetryczna może być antysymetryczna: tak, relacja identycznościowa; czy symetryczna i zwrotna musi być przechodnia: nie, {(1,1),(2,2),(3,3),(1,2),(2,1),(2,3),(3,2)}), 14.1, 14.2.
* Dodatkowe ćwiczenie spoza zbioru, dobre na egzamin: relacja zwrotna i euklidesowa jest równoważnością. Symetria: z (x,y) i (x,x) dostajesz (y,x). Przechodniość: z (x,y) i (y,z) masz (y,x) z symetrii, a z (y,x) i (y,z) dostajesz (x,z).

#### Z25. Rozumowania ogólne w KRZ (A)

* Kolokwium: wersja 2, pytanie 5, 2 punkty (to samo co zadanie 8 z rozdziału 1). Odpowiedź prowadzącego: zbiór {α₁, ..., αₙ, ∼β} jest niespójny, więc nie ma wartościowania, przy którym wszystkie αᵢ mają wartość 1 i jednocześnie v(∼β) = 1. Zatem przy każdym wartościowaniu, przy którym wszystkie αᵢ są prawdziwe, β też jest prawdziwa. Formuła (α₁ ∧ ... ∧ αₙ) → β jest tautologią.
* Uwaga: do samego wniosku założenie o spójności {α₁, ..., αₙ} nie jest potrzebne; gwarantuje tylko, że implikacja nie jest prawdziwa wyłącznie dlatego, że poprzednik jest zawsze fałszywy.
* Wzory: PDF 1, Własności formuł i Relacje między formułami i wynikanie.
* Podobne zadania z rozdziału 1:
  * 4: stwierdzenia o tautologiach i formułach spełnialnych; prawdziwe są (i), (iii) i (iv), fałszywe (ii) (α = p, β = q ∧ ∼q) i (v) (α = p ∧ ∼p, β = q);
  * 7: α₀ = p, αₙ₊₁ = αₙ → p; α₁ = p → p jest tautologią, α₂ ≡ p nie jest; tautologiami są αₙ dla n nieparzystych;
  * 9: tak, np. αᵢ = p₁ ∨ p₂ ∨ ... ∨ pᵢ;
  * 10*: najtrudniejsze, zostaw na koniec.

#### Z26. Wyrażanie własności w języku arytmetyki i teorii mnogości (B)

* Wzory: PDF 2, Tłumaczenie zdań (język arytmetyki, język teorii mnogości, kwantyfikatory liczbowe).
* Wynik do sprawdzenia: jest tylko jeden zbiór pusty: ∃x (∀y ∼(y ∈ x) ∧ ∀z (∀y ∼(y ∈ z) → z = x)).
* Ćwicz: KRP 1(l) do 1(s), 5, 6; przykład z zajęć o liczbie pierwszej.

#### Z27. Podziały zbioru: uporządkowane i nieuporządkowane (B)

* Wzory: PDF 5, Podziały zbioru.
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

#### Z28. Zliczanie relacji o danych własnościach, liczba relacji równoważności (B)

* Wzory: PDF 6, Liczba relacji na zbiorze n-elementowym.
* Metoda: patrz na macierz n × n; każde wolne pole to 2 możliwości; dla antysymetrii każda para pól (i,j), (j,i) poza przekątną ma 3 możliwości (brak, jedna strona, druga strona).
* Przykład: relacje równoważności na {0,1,2,3}: typy podziałów 1+1+1+1 (1 sposób), 2+1+1 (6), 2+2 (3), 3+1 (4), 4 (1), razem 15 (odpowiedź prowadzącego).
* Ćwicz: relacje 13*, 10.

#### Z29. Trudniejsze zadania kombinatoryczne (C)

* Wzory: PDF 5, Zliczanie z warunkami (funkcje, okrągły stół, kratka) i Kombinacje z powtórzeniami.
* Funkcje "na": 6 kul do 5 szuflad, żadna pusta: 5⁶ − 5·4⁶ + 10·3⁶ − 10·2⁶ + 5 = 1800 = C(6,2)·5!.
* Okrągły stół: 10 osób, 9!. Kratka: ścieżki przez punkt C to iloczyn liczby ścieżek A → C i C → B.
* Serie: ciągi binarne długości 200 ze 100 zerami w 7 seriach: zera dzielisz na 7 niepustych serii, C(99,6), a 100 jedynek rozkładasz na 8 miejsc, z których 6 wewnętrznych musi być niepustych, C(101,7); razem C(99,6)·C(101,7). Dla ciągów trójkowych jeszcze razy 2¹⁰⁰.
* Suma cyfr: liczby 10-cyfrowe o sumie cyfr 6: pierwsza cyfra co najmniej 1, więc po podstawieniu C(14,9) = 2002. Gdy suma jest duża, odejmij przypadki z cyfrą większą niż 9.
* Problem znajomych na przyjęciu: 6 osób wystarcza, żeby 3 znały się nawzajem albo 3 się nie znały (R(3,3) = 6).
* Ciąg n liczb ma spójny fragment o sumie podzielnej przez n: sumy częściowe a₁, a₁ + a₂, ..., i reszty modulo n (rozwiązanie prowadzącego w zbiorze, zadanie 12*).
* Ćwicz: "Dodatkowe trudniejsze zadania z kombinatoryki" 1 do 12, 9* (serie), 9* (przyjęcie), 12*.

#### Z30. Relacja indukowana przez język i jej indeks (C)

* To materiał z teorii automatów (twierdzenie Myhilla i Nerode'a). Nie ma go w żadnym wykładzie. Najniższy priorytet; zajmij się nim dopiero, gdy wszystko inne jest opanowane.
* Ćwicz: relacje 14(a) do 14(h).

## 5. Kolejność nauki

1. Najpierw zagadnienia **A**: Z1, Z3 do Z10, potem Z24 i Z25. Rozwiąż obie wersje kolokwium próbnego bez patrzenia w odpowiedzi i porównaj.
2. Potem zagadnienia **B** z poziomów 2 i 3: Z2, Z11 do Z19.
3. Potem dowody i modelowanie: Z20 do Z23, Z26, Z27.
4. Na końcu poziom 5: Z28 do Z30.
5. Rozwiązuj zadania z `wzory_i_twierdzenia.pdf` pod ręką, tak jak na egzaminie z kartą.
