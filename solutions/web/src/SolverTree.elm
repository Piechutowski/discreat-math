module SolverTree exposing (Example, Leaf, Option(..), Question, Step(..), joinPath, root, stepAt)

import Recipe exposing (Recipe, Words, words)


type Step
    = Ask Question
    | Answer Leaf


type alias Question =
    { ask : Words
    , help : Words
    , options : List Option
    }


type Option
    = Option Words Words Step


type alias Leaf =
    { name : Words
    , rule : Words
    , check : Words
    , recipe : Maybe Recipe
    , examples : List Example
    }


type alias Example =
    { exercise : String
    , part : String
    , numbers : List String
    }


stepAt : List Int -> Step
stepAt path =
    List.foldl stepNext root path


stepNext : Int -> Step -> Step
stepNext index step =
    case step of
        Ask question ->
            case List.head (List.drop index question.options) of
                Just (Option _ _ next) ->
                    next

                Nothing ->
                    step

        Answer _ ->
            step


joinPath : List Int
joinPath =
    [ 5 ]


ex : String -> String -> List String -> Example
ex exercise part numbers =
    { exercise = exercise, part = part, numbers = numbers }


none : Words
none =
    words "" ""


root : Step
root =
    Ask
        { ask = words "What does the question ask for?" "O co pyta zadanie?"
        , help = words "Read only the last sentence of the question first." "Najpierw przeczytaj tylko ostatnie zdanie zadania."
        , options =
            [ Option (words "How many ways, how many different ..." "Na ile sposobów, ile jest różnych ...")
                (words "how many numbers, teams, passwords, arrangements" "ile liczb, drużyn, haseł, ustawień")
                shape
            , Option (words "What is certain" "Co jest pewne")
                (words "to be sure, guarantee, must there be, show that two of them"
                    "aby mieć pewność, zagwarantować, czy musi istnieć, wykaż, że pewne dwa"
                )
                pigeonhole
            , Option (words "The number of ways is given, n is missing" "Liczba sposobów jest podana, brakuje n")
                (words "120 games were played, how many players" "rozegrano 120 partii, ilu było graczy")
                solveLeaf
            , Option (words "A probability" "Prawdopodobieństwo") none probabilityLeaf
            , Option (words "A rule for every length n" "Zależność dla każdej długości n")
                (words "words of length n without \"aa\", staircases, dominoes" "słowa długości n bez „aa”, schody, domino")
                recurrenceLeaf
            , Option (words "I have the parts already, how do I join them?" "Mam już części, jak je połączyć?")
                (words "add, multiply, take away or divide" "dodać, pomnożyć, odjąć czy podzielić")
                join
            ]
        }


shape : Step
shape =
    Ask
        { ask = words "What is one finished result?" "Czym jest jeden gotowy wynik?"
        , help = words "Say it in one sentence, for example: a row of ten digits." "Powiedz to jednym zdaniem, na przykład: rząd dziesięciu cyfr."
        , options =
            [ Option (words "Things picked or arranged" "Rzeczy wybrane lub ustawione")
                (words "a number, a password, people on chairs, a team, a set of sweets, objects given to children"
                    "liczba, hasło, ludzie na krzesłach, drużyna, zestaw cukierków, rzeczy rozdane dzieciom"
                )
                swap
            , Option (words "Everybody is put into some group" "Każdy trafia do jakiejś grupy")
                (words "committees, pairs of teams, halves of a set" "komisje, pary drużyn, połowy zbioru")
                groups
            , Option (words "People around a round table" "Ludzie wokół okrągłego stołu")
                (words "turning the table changes nothing" "obrót stołu niczego nie zmienia")
                circleLeaf
            , Option (words "Several different actions" "Kilka różnych czynności")
                (words "toss a coin, then roll a die, or do one of them" "rzuć monetą, potem kostką, albo zrób jedno z nich")
                join
            , Option (words "One thing that has property A or B" "Jedna rzecz, która ma własność A lub B")
                (words "divisible by 3 or 7, plays football or basketball" "podzielna przez 3 lub 7, gra w piłkę lub koszykówkę")
                overlap
            ]
        }


swap : Step
swap =
    Ask
        { ask = words "Swap two different things in the result. Is it a new result?" "Zamień miejscami dwie różne rzeczy w wyniku. Czy to nowy wynik?"
        , help =
            words "When DIFFERENT objects are given out freely, each object picks its receiver, so answer yes: the objects are the places."
                "Gdy RÓŻNE obiekty rozdajesz dowolnie, każdy obiekt wybiera odbiorcę, więc odpowiedz tak: obiekty są miejscami."
        , options =
            [ Option (words "Yes, order matters" "Tak, kolejność ma znaczenie")
                (words "digits of a number, letters of a word, seats, first and second" "cyfry liczby, litery słowa, miejsca, pierwszy i drugi")
                repeat
            , Option (words "No, only the content matters" "Nie, liczy się tylko zawartość")
                (words "a team, a set, a handful, amounts" "drużyna, zbiór, garść, ilości")
                amount
            ]
        }


repeat : Step
repeat =
    Ask
        { ask = words "Can the same thing be used again?" "Czy tej samej rzeczy można użyć znowu?"
        , help = none
        , options =
            [ Option (words "Yes" "Tak") (words "digits, passwords, dice, bits" "cyfry, hasła, kostki, bity") repeatsConditions
            , Option (words "No, each thing at most once" "Nie, każdej najwyżej raz")
                (words "people, seats, different letters" "ludzie, miejsca, różne litery")
                rowConditions
            , Option (words "All are used, and some look identical" "Używamy wszystkich, a niektóre są jednakowe")
                (words "MISSISSIPPI, flags of three colours" "MISSISSIPPI, flagi w trzech kolorach")
                twinsConditions
            ]
        }


amount : Step
amount =
    Ask
        { ask = words "How often can one thing be in the result?" "Ile razy jedna rzecz może być w wyniku?"
        , help = none
        , options =
            [ Option (words "At most once" "Najwyżej raz")
                (words "people in a team, points of a triangle" "ludzie w drużynie, wierzchołki trójkąta")
                teamConditions
            , Option (words "Many times, only the amount of each kind matters" "Wiele razy, liczy się tylko liczba sztuk")
                (words "sweets of 4 kinds, identical chocolates for children, x₁ + x₂ + x₃ = 13"
                    "cukierki 4 rodzajów, jednakowe czekoladki dla dzieci, x₁ + x₂ + x₃ = 13"
                )
                bagConditions
            ]
        }


conditionAsk : List Option -> Step
conditionAsk options =
    Ask
        { ask = words "Which condition does the question add?" "Jaki warunek dodaje zadanie?"
        , help =
            words "Two conditions at once: split the question into parts, solve each part, then join them."
                "Dwa warunki naraz: podziel zadanie na części, rozwiąż każdą, a potem je połącz."
        , options = options
        }


noCondition : Leaf -> Option
noCondition leaf =
    Option (words "None" "Żadnego") none (Answer leaf)


repeatsConditions : Step
repeatsConditions =
    conditionAsk
        [ noCondition repeatsLeaf
        , Option (words "One place is strict" "Jedno miejsce ma warunek")
            (words "a number cannot start with 0, even, greater than 5000" "liczba nie zaczyna się od 0, parzysta, większa niż 5000")
            (Answer strictLeaf)
        , Option (words "Exactly m of one symbol" "Dokładnie m sztuk jednego symbolu")
            (words "exactly 7 ones, exactly three zeros, 4 steps up" "dokładnie 7 jedynek, dokładnie trzy zera, 4 kroki w górę")
            exactlyAsk
        , Option (words "At least one of the wanted symbols" "Co najmniej jeden szukany symbol")
            (words "at least 1 one, contains a 2 or a 3" "co najmniej 1 jedynka, zawiera 2 lub 3")
            (Answer atLeastOneLeaf)
        , Option (words "At most m of one symbol" "Najwyżej m sztuk jednego symbolu")
            (words "at most 3 ones" "najwyżej 3 jedynki")
            (Answer atMostLeaf)
        , Option (words "Some symbol repeats" "Jakiś symbol się powtarza")
            (words "have some repeated digits" "mają powtarzające się cyfry")
            (Answer repeatedLeaf)
        , Option (words "Every symbol appears" "Każdy symbol występuje")
            (words "at least one of each digit, no drawer is empty, onto" "co najmniej jedna z każdej cyfry, żadna szuflada nie jest pusta, funkcja „na”")
            (Answer ontoLeaf)
        , Option (words "No two of one symbol are adjacent" "Żadne dwa takie symbole nie sąsiadują") none adjacentAsk
        , Option (words "The order is forced" "Kolejność jest wymuszona")
            (words "the digits form a decreasing sequence" "cyfry tworzą ciąg malejący")
            (Answer decreasingLeaf)
        ]


exactlyAsk : Step
exactlyAsk =
    Ask
        { ask = words "Can the counted symbol stand in the first place?" "Czy liczony symbol może stać na pierwszym miejscu?"
        , help = none
        , options =
            [ Option (words "Yes" "Tak") (words "bits, words, paths" "bity, słowa, drogi") (Answer exactlyLeaf)
            , Option (words "No" "Nie") (words "zeros in a number" "zera w liczbie") (Answer exactlyFirstLeaf)
            ]
        }


adjacentAsk : Step
adjacentAsk =
    Ask
        { ask = words "Does the question say how many of them there are?" "Czy zadanie podaje, ile ich jest?"
        , help = none
        , options =
            [ Option (words "Yes" "Tak") (words "exactly k ones, four apples" "dokładnie k jedynek, cztery jabłka") (Answer gapsLeaf)
            , Option (words "No" "Nie") (words "words of length n without \"aa\"" "słowa długości n bez „aa”") recurrenceLeaf
            , Option (words "No, but the row is short" "Nie, ale rząd jest krótki")
                (words "four-digit numbers: list the patterns, solve each, add" "liczby czterocyfrowe: wypisz wzorce, policz każdy, dodaj")
                (Answer casesLeaf)
            ]
        }


rowConditions : Step
rowConditions =
    conditionAsk
        [ noCondition rowLeaf
        , Option (words "Some must stand together" "Niektóre muszą stać razem") none togetherAsk
        , Option (words "Two of them must stay apart" "Dwie nie mogą sąsiadować")
            (words "K and O are not next to each other" "K i O nie stoją obok siebie")
            (Answer twoApartLeaf)
        , Option (words "No two of three or more may touch" "Żadne dwie z trzech lub więcej nie sąsiadują")
            (words "no two of K, O and M are adjacent" "żadne dwie z liter K, O i M nie sąsiadują")
            (Answer apartLeaf)
        , Option (words "In some pairs, one comes before the other" "W pewnych parach jedna stoi przed drugą")
            (words "each lowercase letter before its uppercase letter" "każda mała litera przed swoją wielką")
            (Answer pairsLeaf)
        , Option (words "The whole order is forced" "Cała kolejność jest wymuszona")
            (words "increasing, decreasing, by height" "rosnąco, malejąco, według wzrostu")
            (Answer decreasingLeaf)
        ]


togetherAsk : Step
togetherAsk =
    Ask
        { ask = words "Is the order inside the block fixed?" "Czy kolejność w bloku jest ustalona?"
        , help = none
        , options =
            [ Option (words "Any order" "Dowolna kolejność") (words "K, O, M together in any order" "K, O, M razem w dowolnej kolejności") (Answer glueAnyLeaf)
            , Option (words "Fixed order" "Ustalona kolejność") (words "KOM in this order" "KOM w tej kolejności") (Answer glueFixedLeaf)
            ]
        }


twinsConditions : Step
twinsConditions =
    conditionAsk
        [ noCondition twinsLeaf
        , Option (words "The identical ones of one kind must stay apart" "Jednakowe rzeczy jednego rodzaju nie mogą sąsiadować")
            (words "WIELKOPOLSKA, the letters O are not next to each other" "WIELKOPOLSKA, litery O nie stoją obok siebie")
            (Answer twinsApartLeaf)
        ]


teamConditions : Step
teamConditions =
    conditionAsk
        [ noCondition teamLeaf
        , Option (words "A given number from each of several groups" "Podana liczba z każdej z kilku grup")
            (words "2 women and 3 men" "2 kobiety i 3 mężczyzn")
            (Answer severalLeaf)
        , Option (words "At least one from a special group" "Co najmniej jeden z wyróżnionej grupy")
            (words "at least 1 man" "co najmniej 1 mężczyzna")
            (Answer teamAtLeastLeaf)
        , Option (words "At most m from a special group" "Najwyżej m z wyróżnionej grupy")
            (words "at most 1 man" "najwyżej 1 mężczyzna")
            (Answer teamAtMostLeaf)
        , Option (words "Two of them refuse to be together" "Dwie osoby nie chcą być razem") none (Answer refuseLeaf)
        , Option (words "Two of them come both or neither" "Dwie osoby są razem albo wcale") none (Answer bothLeaf)
        , Option (words "Any size from m up" "Dowolna liczebność od m w górę")
            (words "all polygons on 7 points" "wszystkie wielokąty na 7 punktach")
            (Answer anySizeLeaf)
        ]


bagConditions : Step
bagConditions =
    conditionAsk
        [ noCondition bagLeaf
        , Option (words "Some or all must get at least c" "Niektórzy lub wszyscy dostają co najmniej c")
            (words "each child at least one, x₁ ≥ 5, first digit not 0" "każde dziecko co najmniej jedną, x₁ ≥ 5, pierwsza cyfra różna od 0")
            (Answer giveFirstLeaf)
        , Option (words "Nobody may get more than u" "Nikt nie może dostać więcej niż u")
            (words "no box has more than 7, digits are at most 9" "żadne pudełko nie ma więcej niż 7, cyfry są najwyżej 9")
            (Answer capLeaf)
        , Option (words "One of them, it does not matter who, gets at least c" "Ktoś, obojętnie kto, dostaje co najmniej c")
            (words "one of the boxes has at least 8" "jedno z pudełek ma co najmniej 8")
            (Answer oneBigLeaf)
        , Option (words "Everybody's exact amount is given" "Każdy ma podaną dokładną liczbę")
            (words "identical chocolates, exactly 5 each" "jednakowe czekoladki, każdemu dokładnie 5")
            (Answer exactAmountsLeaf)
        ]


groups : Step
groups =
    Ask
        { ask = words "What do you know about the groups?" "Co wiesz o grupach?"
        , help =
            words "Groups have names when swapping their members changes the result: different tasks, different children, different sizes."
                "Grupy mają nazwy, gdy zamiana ich składów zmienia wynik: różne zadania, różne dzieci, różne liczebności."
        , options =
            [ Option (words "Sizes are given, the groups have names" "Liczebności podane, grupy mają nazwy")
                (words "four committees for different matters, 5 different chocolates for each child"
                    "cztery komisje do różnych spraw, po 5 różnych czekoladek dla każdego dziecka"
                )
                (Answer namedLeaf)
            , Option (words "Sizes are given, groups of equal size have no names" "Liczebności podane, równe grupy nie mają nazw")
                (words "16 teams into 8 pairs" "16 drużyn w 8 par")
                (Answer unnamedLeaf)
            , Option (words "One person may be in several groups" "Jedna osoba może być w kilku grupach")
                (words "no restrictions, a committee and its subcommittee" "bez ograniczeń, komisja i jej podkomisja")
                (Answer severalLeaf)
            , Option (words "No sizes, the groups have names, none is empty" "Brak liczebności, grupy mają nazwy, żadna nie jest pusta")
                (words "6 numbered balls, 5 numbered drawers" "6 numerowanych kul, 5 numerowanych szuflad")
                (Answer ontoLeaf)
            , Option (words "No sizes, the groups have names, some may be empty" "Brak liczebności, grupy mają nazwy, mogą być puste")
                (words "every person picks a group" "każda osoba wybiera grupę")
                (Answer repeatsLeaf)
            , Option (words "No sizes and no names" "Brak liczebności i nazw")
                (words "split a set into two non-empty sets" "podziel zbiór na dwa niepuste zbiory")
                recurrenceLeaf
            ]
        }


join : Step
join =
    Ask
        { ask = words "How do the parts belong together?" "Jak części łączą się ze sobą?"
        , help = words "Solve every part with this tree first, then come back with the numbers." "Najpierw rozwiąż każdą część tym drzewem, potem wróć z liczbami."
        , options =
            [ Option (words "One AND THEN the other" "Jedno, A POTEM drugie")
                (words "roll a die and flip a coin" "rzuć kostką i monetą")
                (Answer stepsLeaf)
            , Option (words "One OR the other, never both" "Jedno ALBO drugie, nigdy oba")
                (words "roll a die or flip a coin, separate cases" "rzuć kostką albo monetą, rozłączne przypadki")
                (Answer casesLeaf)
            , Option (words "All, but NOT the bad ones" "Wszystkie, ale BEZ złych")
                (words "at least one, not next to each other" "co najmniej jeden, nie obok siebie")
                (Answer takeAwayLeaf)
            , Option (words "Several of them COUNT AS THE SAME" "Kilka z nich LICZY SIĘ JAKO TO SAMO")
                (words "turning a table, groups without names" "obrót stołu, grupy bez nazw")
                (Answer sameLeaf)
            ]
        }


overlap : Step
overlap =
    Ask
        { ask = words "Which properties are they?" "Jakie to własności?"
        , help = words "One thing can have both, so it must not be counted twice." "Jedna rzecz może mieć obie, więc nie wolno liczyć jej dwa razy."
        , options =
            [ Option (words "Divisible by at least one of some numbers" "Podzielna przez co najmniej jedną z liczb")
                (words "divisible by 3 or by 7" "podzielna przez 3 lub przez 7")
                (Answer divisibleLeaf)
            , Option (words "Divisible by none of them" "Niepodzielna przez żadną z nich")
                (words "not divisible by 2 or 3 or 5" "niepodzielna przez 2 ani 3, ani 5")
                (Answer indivisibleLeaf)
            , Option (words "Two groups with a common part" "Dwie grupy z częścią wspólną")
                (words "4 play football, 5 basketball, 2 both" "4 gra w piłkę, 5 w koszykówkę, 2 w obie")
                (Answer twoGroupsLeaf)
            ]
        }


pigeonhole : Step
pigeonhole =
    Ask
        { ask = words "What must be certain?" "Co ma być pewne?"
        , help = words "You do not count ways here. You name the objects and the boxes." "Tu nie liczysz sposobów. Nazywasz obiekty i szufladki."
        , options =
            [ Option (words "How many must I take to be sure?" "Ile muszę wyjąć, żeby mieć pewność?")
                (words "socks in the dark" "skarpetki po ciemku")
                worstAsk
            , Option (words "Is there a group of at least ..." "Czy istnieje grupa co najmniej ...")
                (words "nine crates of one variety, students of the same age" "dziewięć skrzynek jednej odmiany, studenci w tym samym wieku")
                (Answer fullestLeaf)
            , Option (words "Show that two of them ..." "Wykaż, że pewne dwa ...")
                (words "have a difference divisible by 5, the same sum, the same number of friends"
                    "mają różnicę podzielną przez 5, tę samą sumę, tyle samo znajomych"
                )
                claimAsk
            , Option (words "At least 10 red, or 8 green, or ..." "Co najmniej 10 czerwonych lub 8 zielonych, lub ...")
                (words "several limits and a total" "kilka granic i liczba wszystkich")
                (Answer limitsLeaf)
            ]
        }


worstAsk : Step
worstAsk =
    Ask
        { ask = words "What do you want to have?" "Co chcesz mieć?"
        , help = none
        , options =
            [ Option (words "g things of one kind, any kind" "g sztuk jednego rodzaju, dowolnego")
                (words "a matching pair, four of the same colour" "para do siebie, cztery w tym samym kolorze")
                (Answer worstSameLeaf)
            , Option (words "Something else" "Coś innego")
                (words "two different colours, two pairs" "dwa różne kolory, dwie pary")
                (Answer worstOtherLeaf)
            ]
        }


claimAsk : Step
claimAsk =
    Ask
        { ask = words "What is the claim about?" "Czego dotyczy teza?"
        , help = words "Choose the boxes so that sharing a box proves the claim." "Wybierz szufladki tak, aby wspólna szufladka dowodziła tezy."
        , options =
            [ Option (words "A difference divisible by d" "Różnica podzielna przez d") none (Answer differenceLeaf)
            , Option (words "A sum of neighbouring terms divisible by n" "Suma kolejnych wyrazów podzielna przez n") none (Answer blockLeaf)
            , Option (words "Two numbers with a given sum" "Dwie liczby o podanej sumie") none (Answer pairSumLeaf)
            , Option (words "Two pairs with equal sums" "Dwie pary o równych sumach") none (Answer sumsLeaf)
            , Option (words "The same number of friends, equal degrees" "Tyle samo znajomych, równe stopnie") none (Answer friendsLeaf)
            , Option (words "Another shared property" "Inna wspólna własność")
                (words "the same units digit" "ta sama cyfra jedności")
                (Answer propertyLeaf)
            ]
        }


leafNew : Words -> Words -> Words -> Recipe -> List Example -> Leaf
leafNew name rule check recipe examples =
    { name = name, rule = rule, check = check, recipe = Just recipe, examples = examples }


repeatsLeaf : Leaf
repeatsLeaf =
    leafNew (words "Row with repeats" "Rząd z powtórzeniami")
        (words "Every place has the same n choices, so multiply n by itself k times. In the lecture: variation with repetition."
            "Każde miejsce ma te same n możliwości, więc mnożysz n przez siebie k razy. Na wykładzie: wariacja z powtórzeniami."
        )
        (words "Who must get exactly one answer? Their number is the exponent k." "Kto musi dostać dokładnie jedną odpowiedź? Ich liczba to wykładnik k.")
        Recipe.rowRepeats
        [ ex "comb.p1abc" "b" [ "16", "5" ]
        , ex "comb.p1l" "i" [ "3", "10" ]
        , ex "comb.p4" "a" [ "5", "4" ]
        , ex "comb.p5" "c" [ "8", "3" ]
        ]


strictLeaf : Leaf
strictLeaf =
    leafNew (words "Fixed place" "Stałe miejsce")
        (words "Fill the strict place first, then all the others." "Najpierw wypełnij miejsce z warunkiem, potem wszystkie inne.")
        (words "Two strict places, such as first and last: multiply three parts with \"One AND THEN the other\"."
            "Dwa miejsca z warunkiem, na przykład pierwsze i ostatnie: pomnóż trzy części przez „Jedno, A POTEM drugie”."
        )
        Recipe.firstStrict
        [ ex "comb.p1abc" "a" [ "9", "10", "5" ]
        , ex "comb.p4" "c" [ "2", "5", "4" ]
        , ex "comb.p4" "d" [ "3", "5", "4" ]
        ]


exactlyLeaf : Leaf
exactlyLeaf =
    leafNew (words "Exactly m" "Dokładnie m")
        (words "Choose the m places, then fill the rest. A place that is forced has 1 choice."
            "Wybierz m miejsc, potem wypełnij resztę. Miejsce wymuszone ma 1 możliwość."
        )
        (words "A shortest path in a grid is a word of R and U: k is all the steps, m the steps up, r is 1."
            "Najkrótsza droga w siatce to słowo z liter P i G: k to wszystkie kroki, m to kroki w górę, r to 1."
        )
        Recipe.exactly
        [ ex "comb.p1g" "" [ "16", "7", "1" ]
        , ex "comb.p1l" "ii" [ "10", "3", "1" ]
        , ex "comb.p1l" "iv" [ "10", "3", "2" ]
        , ex "comb.p7" "" [ "10", "3", "2" ]
        , ex "comb.p16" "" [ "9", "4", "1" ]
        ]


exactlyFirstLeaf : Leaf
exactlyFirstLeaf =
    leafNew (words "Fixed place, then exactly m" "Stałe miejsce, potem dokładnie m")
        (words "Fill the first place, choose the m places among the others, then fill the rest."
            "Wypełnij pierwsze miejsce, wybierz m miejsc spośród pozostałych, potem wypełnij resztę."
        )
        (words "Choosing from all k places is wrong here, because a zero could then stand first."
            "Wybór spośród wszystkich k miejsc jest tu błędny, bo zero mogłoby stać na początku."
        )
        Recipe.exactlyNotFirst
        [ ex "mock.v1q4" "" [ "9", "10", "4", "9" ], ex "comb.p8" "" [ "5", "8", "3", "9" ] ]


atLeastOneLeaf : Leaf
atLeastOneLeaf =
    leafNew (words "Take away" "Odejmij złe")
        (words "All rows, minus the rows without any wanted symbol." "Wszystkie rzędy minus rzędy bez żadnego szukanego symbolu.")
        (words "Do not place one wanted symbol and fill the rest freely. That counts one row many times."
            "Nie wstawiaj jednego szukanego symbolu i nie wypełniaj reszty dowolnie. To liczy jeden rząd wiele razy."
        )
        Recipe.atLeastOne
        [ ex "comb.p1hi" "i" [ "2", "16", "1" ] ]


atMostLeaf : Leaf
atMostLeaf =
    leafNew (words "Cases" "Przypadki")
        (words "Add the cases with exactly 0, exactly 1, up to exactly m." "Dodaj przypadki: dokładnie 0, dokładnie 1, aż do dokładnie m.")
        (words "\"Fewer than 4\" means at most 3." "„Mniej niż 4” znaczy najwyżej 3.")
        Recipe.atMost
        [ ex "comb.p1hi" "h" [ "16", "3", "1" ] ]


repeatedLeaf : Leaf
repeatedLeaf =
    leafNew (words "Take away" "Odejmij złe")
        (words "All rows, minus the rows where everything is different." "Wszystkie rzędy minus rzędy, w których wszystko jest różne.")
        none
        Recipe.someRepeated
        [ ex "comb.p4" "b" [ "5", "4" ] ]


ontoLeaf : Leaf
ontoLeaf =
    leafNew (words "Overlap, every one is used" "Część wspólna, każdy użyty")
        (words "All rows, minus those that miss one symbol, plus those that miss two, and so on. In the lecture: functions onto."
            "Wszystkie rzędy, minus te bez jednego symbolu, plus te bez dwóch i tak dalej. Na wykładzie: funkcje „na”."
        )
        (words "This is for DIFFERENT objects. Identical objects belong to \"Give first\"." "To dla RÓŻNYCH obiektów. Jednakowe obiekty należą do „Najpierw rozdaj”.")
        Recipe.onto
        [ ex "comb.p1l5" "" [ "3", "10" ], ex "comb.a12" "" [ "5", "6" ] ]


gapsLeaf : Leaf
gapsLeaf =
    leafNew (words "Gaps" "Luki")
        (words "Put down the other things first. They make o + 1 gaps, and each gap takes at most one."
            "Najpierw ustaw pozostałe rzeczy. Tworzą o + 1 luk, a każda luka mieści najwyżej jedną."
        )
        (words "If the things are different, use the row with \"Each thing at most once\"." "Jeśli rzeczy są różne, wybierz rząd z „każdej najwyżej raz”.")
        Recipe.gaps
        [ ex "comb.p10" "" [ "4", "7" ], ex "comb.s24" "n = 11, k = 4" [ "4", "7" ] ]


decreasingLeaf : Leaf
decreasingLeaf =
    leafNew (words "Forced order" "Wymuszona kolejność")
        (words "The order is not a choice, so choose only the set." "Kolejności nie wybierasz, więc wybierz tylko zbiór.")
        (words "For a number, check that 0 cannot come first." "Dla liczby sprawdź, czy 0 nie stoi na początku.")
        Recipe.decreasing
        [ ex "comb.p9" "" [ "10", "8" ] ]


rowLeaf : Leaf
rowLeaf =
    leafNew (words "Row" "Rząd")
        (words "Multiply while the choices run out: n, then n − 1, k times. With k = n this is n!. In the lecture: variation without repetition."
            "Mnóż, gdy możliwości ubywa: n, potem n − 1, k razy. Dla k = n to n!. Na wykładzie: wariacja bez powtórzeń."
        )
        (words "The things are what cannot repeat, the places are what must be filled." "Rzeczy to to, co się nie powtarza, miejsca to to, co trzeba wypełnić.")
        Recipe.row
        [ ex "mock.v2q1" "" [ "8", "8" ]
        , ex "comb.p1de" "d" [ "10", "10" ]
        , ex "comb.p1de" "e" [ "10", "4" ]
        , ex "comb.p3" "" [ "20", "2" ]
        , ex "comb.p5" "a" [ "3", "8" ]
        , ex "comb.p5" "b" [ "8", "3" ]
        , ex "comb.p6" "" [ "25", "2" ]
        ]


glueAnyLeaf : Leaf
glueAnyLeaf =
    leafNew (words "Glue" "Sklej")
        (words "Glue them into one thing, arrange, then multiply by the orders inside the block."
            "Sklej je w jedną rzecz, ustaw, potem pomnóż przez kolejności w bloku."
        )
        none
        Recipe.glueAnyOrder
        [ ex "comb.p2abc" "b" [ "8", "3" ] ]


glueFixedLeaf : Leaf
glueFixedLeaf =
    leafNew (words "Glue" "Sklej")
        (words "Glue them into one thing and arrange. Nothing is left to choose inside the block."
            "Sklej je w jedną rzecz i ustaw. W bloku nie ma już wyboru."
        )
        none
        Recipe.glueFixedOrder
        [ ex "comb.p2abc" "a" [ "8", "3" ] ]


twoApartLeaf : Leaf
twoApartLeaf =
    leafNew (words "Take away the glued ones" "Odejmij sklejone")
        (words "All rows, minus the rows where the two stand together." "Wszystkie rzędy minus rzędy, w których te dwie stoją razem.")
        (words "This works for two things only. For three or more, take the next answer." "To działa tylko dla dwóch rzeczy. Dla trzech lub więcej wybierz następną odpowiedź.")
        Recipe.twoApart
        [ ex "comb.p2abc" "c" [ "8" ] ]


apartLeaf : Leaf
apartLeaf =
    leafNew (words "Gaps" "Luki")
        (words "Arrange the others, choose different gaps, then arrange the separated ones in the chosen gaps."
            "Ustaw pozostałe, wybierz różne luki, potem ustaw rozdzielone rzeczy w wybranych lukach."
        )
        none
        Recipe.apart
        [ ex "comb.p2d" "" [ "3", "5" ], ex "comb.p11" "" [ "3", "5" ] ]


pairsLeaf : Leaf
pairsLeaf =
    leafNew (words "Forced order" "Wymuszona kolejność")
        (words "In every pair exactly half of the rows have the right order, so divide by 2 for each pair."
            "W każdej parze dokładnie połowa rzędów ma dobrą kolejność, więc dziel przez 2 za każdą parę."
        )
        none
        Recipe.pairsOrdered
        [ ex "comb.a11" "" [ "8", "4" ] ]


twinsLeaf : Leaf
twinsLeaf =
    leafNew (words "Twins" "Bliźniaki")
        (words "Arrange them as if all were different, then divide by the orders of every identical kind. In the lecture: permutation with repetition."
            "Ustaw je tak, jakby wszystkie były różne, potem podziel przez kolejności każdego jednakowego rodzaju. Na wykładzie: permutacja z powtórzeniami."
        )
        (words "The amounts must add up to the length of the word." "Liczby muszą się sumować do długości słowa.")
        Recipe.twins
        [ ex "comb.p1f" "" [ "1, 4, 4, 2" ], ex "comb.p1l" "iii" [ "3, 4, 3" ], ex "comb.s4" "" [ "3, 2, 4" ] ]


twinsApartLeaf : Leaf
twinsApartLeaf =
    leafNew (words "Twins and gaps" "Bliźniaki i luki")
        (words "Arrange all the other letters, then choose different gaps for the separated ones."
            "Ustaw wszystkie inne litery, potem wybierz różne luki dla rozdzielanych."
        )
        (words "For two letters, all arrangements minus those with the two glued together give the same number."
            "Dla dwóch liter wszystkie ustawienia minus te ze sklejoną parą dają tę samą liczbę."
        )
        Recipe.twinsApart
        [ ex "comb.p2.1" "" [ "1, 1, 1, 1, 1, 1, 2, 2", "2" ]
        , ex "comb.p17" "" [ "1, 1, 1, 1, 1", "2" ]
        , ex "comb.p10" "" [ "7", "4" ]
        ]


teamLeaf : Leaf
teamLeaf =
    leafNew (words "Team" "Drużyna")
        (words "Choose k of the n, the order does not matter. In the lecture: combination."
            "Wybierz k z n, kolejność nie ma znaczenia. Na wykładzie: kombinacja."
        )
        (words "A pair, a game or a handshake is a team of 2." "Para, partia lub uścisk dłoni to drużyna 2 osób.")
        Recipe.team
        [ ex "comb.p21" "" [ "12", "7" ], ex "comb.p13" "a" [ "7", "3" ] ]


severalLeaf : Leaf
severalLeaf =
    leafNew (words "Steps of teams" "Kroki z drużyn")
        (words "Choose from every group separately, then multiply." "Wybierz z każdej grupy osobno, potem pomnóż.")
        (words "Write the sizes and the amounts in the same order." "Wpisz liczebności i liczby wybranych w tej samej kolejności.")
        Recipe.severalTeams
        [ ex "comb.p23" "a" [ "7, 5", "2, 3" ]
        , ex "comb.p16" "C" [ "5, 4", "2, 2" ]
        , ex "comb.p25t" "" [ "9, 8", "2, 1" ]
        , ex "comb.s22" "b" [ "15, 15, 15", "3, 4, 5" ]
        , ex "comb.s23" "" [ "20, 10", "10, 3" ]
        ]


teamAtLeastLeaf : Leaf
teamAtLeastLeaf =
    leafNew (words "Take away" "Odejmij złe")
        (words "All teams, minus the teams with nobody from the special group." "Wszystkie drużyny minus drużyny bez nikogo z wyróżnionej grupy.")
        (words "Do not take one of them first and then the rest freely. That counts one team many times."
            "Nie bierz najpierw jednej z nich, a potem reszty dowolnie. To liczy jedną drużynę wiele razy."
        )
        Recipe.atLeastSpecial
        [ ex "comb.p23" "b" [ "12", "5", "5" ] ]


teamAtMostLeaf : Leaf
teamAtMostLeaf =
    leafNew (words "Cases" "Przypadki")
        (words "Add the cases with exactly 0, exactly 1, up to exactly m from the special group."
            "Dodaj przypadki: dokładnie 0, dokładnie 1, aż do dokładnie m z wyróżnionej grupy."
        )
        none
        Recipe.atMostSpecial
        [ ex "comb.p23" "c" [ "12", "5", "5", "1" ] ]


refuseLeaf : Leaf
refuseLeaf =
    leafNew (words "Take away" "Odejmij złe")
        (words "All teams, minus the teams with both of them." "Wszystkie drużyny minus drużyny z obiema osobami.")
        none
        Recipe.refuse
        [ ex "comb.p22" "a" [ "12", "5" ] ]


bothLeaf : Leaf
bothLeaf =
    leafNew (words "Cases" "Przypadki")
        (words "Teams with both of them, plus teams with neither." "Drużyny z obiema osobami plus drużyny bez żadnej z nich.")
        none
        Recipe.bothOrNeither
        [ ex "comb.p22" "b" [ "12", "5" ] ]


anySizeLeaf : Leaf
anySizeLeaf =
    leafNew (words "Take away" "Odejmij złe")
        (words "All 2ⁿ subsets, minus those that are too small." "Wszystkie 2ⁿ podzbiory minus te za małe.")
        none
        Recipe.anySize
        [ ex "comb.p13" "b" [ "7", "3" ] ]


bagLeaf : Leaf
bagLeaf =
    leafNew (words "Bag" "Worek")
        (words "k stars and n − 1 bars in a row: choose the places of the stars. In the lecture: combination with repetition."
            "k gwiazdek i n − 1 kresek w rzędzie: wybierz miejsca gwiazdek. Na wykładzie: kombinacja z powtórzeniami."
        )
        (words "The objects must be identical. Different objects each pick a receiver, and that is nᵏ."
            "Obiekty muszą być jednakowe. Różne obiekty wybierają odbiorcę każdy z osobna, a to nᵏ."
        )
        Recipe.bag
        [ ex "comb.r1" "" [ "6", "3" ]
        , ex "comb.r2" "a" [ "13", "5" ]
        , ex "comb.r3" "a" [ "12", "4" ]
        , ex "comb.r4" "" [ "10", "4" ]
        , ex "comb.r6" "" [ "6", "6" ]
        , ex "comb.r7" "" [ "6", "4" ]
        , ex "comb.r8" "" [ "4", "6" ]
        , ex "comb.choc" "1" [ "20", "3" ]
        , ex "comb.choc" "4" [ "20", "4" ]
        ]


giveFirstLeaf : Leaf
giveFirstLeaf =
    leafNew (words "Give first" "Najpierw rozdaj")
        (words "Hand out the smallest amounts first, then share what is left freely." "Najpierw rozdaj najmniejsze liczby, potem resztę dowolnie.")
        (words "This is for IDENTICAL objects. Different objects belong to \"Every symbol appears\"."
            "To dla JEDNAKOWYCH obiektów. Różne obiekty należą do „Każdy symbol występuje”."
        )
        Recipe.bagGiveFirst
        [ ex "comb.choc1" "" [ "20", "4", "1", "4" ]
        , ex "comb.r2" "b" [ "13", "5", "1", "5" ]
        , ex "comb.r2" "b, x₁" [ "13", "5", "1", "1" ]
        , ex "comb.r2" "c" [ "13", "5", "5", "1" ]
        , ex "comb.r2" "d" [ "13", "5", "2", "3" ]
        , ex "comb.r3" "b" [ "12", "4", "2", "4" ]
        , ex "comb.a3" "" [ "6", "10", "1", "1" ]
        ]


capLeaf : Leaf
capLeaf =
    leafNew (words "Take away, with a limit" "Odejmij złe, z granicą")
        (words "All ways, minus those where somebody gets u + 1 or more, plus those where two do, and so on."
            "Wszystkie sposoby, minus te, gdzie ktoś ma u + 1 lub więcej, plus te, gdzie dwie osoby tyle mają i tak dalej."
        )
        (words "When the limit cannot be broken at all, only the first term is left." "Gdy granicy w ogóle nie da się przekroczyć, zostaje tylko pierwszy składnik.")
        Recipe.bagCap
        [ ex "comb.r5" "b" [ "14", "3", "7" ], ex "comb.r5" "c" [ "20", "3", "9" ] ]


oneBigLeaf : Leaf
oneBigLeaf =
    leafNew (words "Steps, then give first" "Kroki, potem najpierw rozdaj")
        (words "Choose who gets the big amount, hand it out, then share the rest. Subtract when two of them can have it."
            "Wybierz, kto dostaje dużą liczbę, rozdaj ją, potem resztę dowolnie. Odejmij, gdy mogą ją mieć dwie osoby."
        )
        none
        Recipe.bagOneBig
        [ ex "comb.r5" "a" [ "14", "3", "8" ] ]


exactAmountsLeaf : Leaf
exactAmountsLeaf =
    leafNew (words "Nothing to choose" "Nie ma wyboru")
        (words "The objects are identical and every amount is given, so there is exactly 1 way."
            "Obiekty są jednakowe, a każda liczba jest podana, więc jest dokładnie 1 sposób."
        )
        (words "If the objects are different, choose \"Everybody is put into some group\" instead."
            "Jeśli obiekty są różne, wybierz „Każdy trafia do jakiejś grupy”."
        )
        Recipe.bagExact
        [ ex "comb.choc" "2" [] ]


namedLeaf : Leaf
namedLeaf =
    leafNew (words "Groups" "Grupy")
        (words "Choose the members of the first group, then of the second from the rest, and so on. Together it is one fraction."
            "Wybierz skład pierwszej grupy, potem drugiej z reszty i tak dalej. Razem to jeden ułamek."
        )
        (words "Groups of different sizes always count as named." "Grupy o różnych liczebnościach zawsze liczą się jak nazwane.")
        Recipe.groupsNamed
        [ ex "comb.s2" "" [ "15", "3, 3, 5, 4" ]
        , ex "comb.s22" "a" [ "15", "3, 4, 5" ]
        , ex "comb.choc" "3" [ "20", "5, 5, 5, 5" ]
        , ex "comb.s1" "a" []
        ]


unnamedLeaf : Leaf
unnamedLeaf =
    leafNew (words "Groups without names" "Grupy bez nazw")
        (words "Count them as named groups, then divide by a! for every a groups of equal size."
            "Policz je jak grupy z nazwami, potem podziel przez a! za każde a grup o równej liczebności."
        )
        none
        Recipe.groupsUnnamed
        [ ex "comb.s3" "" [ "16", "2, 2, 2, 2, 2, 2, 2, 2" ], ex "comb.s1" "b" [] ]


circleLeaf : Step
circleLeaf =
    Answer
        (leafNew (words "Circle" "Okrąg")
            (words "Every circle was counted n times in a row, once for each turn, so divide by n. This is (n − 1)!."
                "Każdy okrąg policzono w rzędzie n razy, raz za każdy obrót, więc podziel przez n. To (n − 1)!."
            )
            none
            Recipe.circle
            [ ex "comb.p12" "" [ "10" ] ]
        )


stepsLeaf : Leaf
stepsLeaf =
    leafNew (words "Steps" "Kroki")
        (words "The second step can follow every first step, so multiply. This is a product type."
            "Drugi krok może nastąpić po każdym pierwszym, więc mnożysz. To typ iloczynowy."
        )
        (words "The number of choices of a step must not depend on what was chosen before." "Liczba możliwości w kroku nie może zależeć od wcześniejszych wyborów.")
        Recipe.steps
        [ ex "comb.p1abc" "c" [ "1024, 60466176, 52" ]
        , ex "comb.p15" "" [ "10, 64" ]
        , ex "comb.p16" "C" [ "10, 6" ]
        , ex "comb.a6" "" [ "120, 150" ]
        , ex "comb.r9" "i" [ "1120529256, 17199613200" ]
        , ex "comb.a2" "i" [ "1120529256, 17199613200" ]
        ]


casesLeaf : Leaf
casesLeaf =
    leafNew (words "Cases" "Przypadki")
        (words "The cases cannot happen together, so add. This is a sum type." "Przypadki nie mogą zajść razem, więc dodajesz. To typ sumy.")
        (words "If one result can be in two cases, subtract the common part." "Jeśli jeden wynik może być w dwóch przypadkach, odejmij część wspólną.")
        Recipe.cases
        [ ex "comb.p22" "b" [ "120, 252" ]
        , ex "comb.s25" "" [ "5760, 3840, 3360" ]
        , ex "comb.a1" "" [ "2500, 1875" ]
        , ex "comb.a10" "" [ "180, 360, 60" ]
        ]


takeAwayLeaf : Leaf
takeAwayLeaf =
    leafNew (words "Take away" "Odejmij złe")
        (words "Count without the condition, then subtract the ones that break it." "Policz bez warunku, potem odejmij te, które go łamią.")
        (words "Use it when the bad ones are easier to count, for \"at least one\" or \"not adjacent\"."
            "Używaj, gdy złe łatwiej policzyć, przy „co najmniej jeden” lub „nie obok siebie”."
        )
        Recipe.takeAway
        [ ex "comb.p14" "" [ "36", "8" ]
        , ex "comb.a5" "" [ "55", "1" ]
        , ex "comb.a7" "" [ "18000", "1800" ]
        , ex "comb.a9" "" [ "179200", "5600" ]
        ]


sameLeaf : Leaf
sameLeaf =
    leafNew (words "Count as the same" "To samo")
        (words "Count as if all were different, then divide by how many times each result was counted."
            "Policz tak, jakby wszystkie były różne, potem podziel przez to, ile razy policzono każdy wynik."
        )
        (words "Every result must be counted the same number of times." "Każdy wynik musi być policzony tyle samo razy.")
        Recipe.sameCounted
        [ ex "comb.p12" "" [ "3628800", "10" ] ]


divisibleLeaf : Leaf
divisibleLeaf =
    leafNew (words "Overlap" "Część wspólna")
        (words "Add the multiples of each number, subtract the common multiples of each two, add those of each three."
            "Dodaj wielokrotności każdej liczby, odejmij wspólne wielokrotności każdych dwóch, dodaj wspólne każdych trzech."
        )
        none
        Recipe.divisibleByAny
        [ ex "comb.p1j" "" [ "100", "3, 7" ] ]


indivisibleLeaf : Leaf
indivisibleLeaf =
    leafNew (words "Take away the overlap" "Odejmij sumę zbiorów")
        (words "All numbers, minus those divisible by at least one of the divisors." "Wszystkie liczby minus te podzielne przez co najmniej jeden z dzielników.")
        none
        Recipe.divisibleByNone
        []


twoGroupsLeaf : Leaf
twoGroupsLeaf =
    leafNew (words "Overlap" "Część wspólna")
        (words "Add the two groups, subtract the ones counted twice." "Dodaj obie grupy, odejmij policzonych dwa razy.")
        (words "For \"none of the two\", subtract the result from everybody." "Dla „żadna z dwóch” odejmij wynik od wszystkich.")
        Recipe.twoGroups
        []


solveLeaf : Step
solveLeaf =
    Answer
        (leafNew (words "Solve for n" "Znajdź n")
            (words "Write the formula for the number of ways, set it equal to the given number, then solve. For pairs: n(n − 1) = 2w."
                "Napisz wzór na liczbę sposobów, przyrównaj do podanej liczby, potem rozwiąż. Dla par: n(n − 1) = 2w."
            )
            (words "If there are more steps, divide by the known ones first: 150 ways with 15 pairs of pears leave 10."
                "Jeśli kroków jest więcej, najpierw podziel przez znane: 150 sposobów przy 15 parach gruszek daje 10."
            )
            Recipe.solveForN
            [ ex "comb.p18" "" [ "2", "120" ]
            , ex "comb.p19" "" [ "2", "66" ]
            , ex "comb.p20" "" [ "2", "10" ]
            , ex "comb.a4" "" []
            ]
        )


probabilityLeaf : Step
probabilityLeaf =
    Answer
        { name = words "Good over all" "Dobre przez wszystkie"
        , rule =
            words "When all results are equally likely, the probability is the number of good results divided by the number of all results. Count both with this tree."
                "Gdy wszystkie wyniki są jednakowo prawdopodobne, prawdopodobieństwo to liczba dobrych wyników przez liczbę wszystkich. Policz obie tym drzewem."
        , check =
            words "Count both in the same way: with order, or without order. If the result is certain by the pigeonhole principle, the answer is 1."
                "Licz obie tak samo: z kolejnością albo bez niej. Jeśli wynik jest pewny z zasady szufladkowej, odpowiedź to 1."
        , recipe = Nothing
        , examples = [ ex "comb.h10p" "" [] ]
        }


recurrenceLeaf : Step
recurrenceLeaf =
    Answer
        { name = words "Recurrence" "Rekurencja"
        , rule =
            words "There is no single counting formula here. Look at the last letter, step, tile or element, and write the count for n from the counts for n − 1 and n − 2."
                "Nie ma tu jednego wzoru na liczbę sposobów. Spójrz na ostatnią literę, krok, kostkę lub element i zapisz liczbę dla n za pomocą liczb dla n − 1 i n − 2."
        , check =
            words "Check the first terms by writing out all results." "Sprawdź pierwsze wyrazy, wypisując wszystkie wyniki."
        , recipe = Nothing
        , examples =
            [ ex "rec.16" "" []
            , ex "rec.17" "" []
            , ex "rec.18" "" []
            , ex "rec.19" "" []
            , ex "rec.14" "" []
            , ex "rec.4" "" []
            , ex "rec.5" "" []
            , ex "rec.3.1" "" []
            , ex "rec.3.2" "" []
            ]
        }


worstSameLeaf : Leaf
worstSameLeaf =
    leafNew (words "Worst case" "Najgorszy przypadek")
        (words "With bad luck you hold g − 1 of every kind. The next one must complete a set of g."
            "Przy pechu masz g − 1 sztuk każdego rodzaju. Następna musi dopełnić zestaw g sztuk."
        )
        (words "There must be at least g − 1 things of every kind." "Każdego rodzaju musi być co najmniej g − 1 sztuk.")
        Recipe.worstSame
        [ ex "comb.h1k" "" [ "3", "2" ], ex "comb.h6a" "a" [ "5", "2" ], ex "comb.h12" "" [ "7", "4" ] ]


worstOtherLeaf : Leaf
worstOtherLeaf =
    leafNew (words "Worst case" "Najgorszy przypadek")
        (words "Build the largest selection that still fails and write its amounts. The answer is one more."
            "Zbuduj największy wybór, który jeszcze nie spełnia warunku, i wpisz jego liczby. Odpowiedź to o jeden więcej."
        )
        (words "Check that nothing can be added to your selection without success." "Sprawdź, że do twojego wyboru nie da się nic dodać bez powodzenia.")
        Recipe.worstOther
        [ ex "comb.h6a" "b" [ "10" ], ex "comb.h6a" "c" [ "10, 1, 1, 1, 1" ], ex "comb.h6a" "d" [ "3, 1, 1, 1, 1" ] ]


fullestLeaf : Leaf
fullestLeaf =
    leafNew (words "Fullest box" "Najpełniejsza szufladka")
        (words "Divide the objects by the boxes and round up." "Podziel obiekty przez szufladki i zaokrąglij w górę.")
        (words "Ages 17 to 34 are 18 boxes, because both ends count." "Wiek od 17 do 34 to 18 szufladek, bo liczą się oba końce.")
        Recipe.fullestBox
        [ ex "comb.h6b" "" [ "35", "4" ]
        , ex "comb.h15" "" [ "40", "18" ]
        , ex "comb.h10c" "" [ "82", "9" ]
        , ex "comb.h9s" "" [ "5", "2" ]
        ]


limitsLeaf : Leaf
limitsLeaf =
    leafNew (words "Limits" "Granice")
        (words "Suppose every limit fails, so each kind has at most one less. Add these largest amounts and compare with the total."
            "Załóż, że każdy warunek zawodzi, więc każdego rodzaju jest najwyżej o jeden mniej. Dodaj te największe liczby i porównaj z liczbą wszystkich."
        )
        (words "\"Among any 13 there is a black one\" means that there are at most 12 white ones." "„Wśród dowolnych 13 jest czarna” znaczy, że białych jest najwyżej 12.")
        Recipe.limits
        [ ex "comb.h11" "" [ "10, 8, 8, 7", "30" ]
        , ex "comb.p25u" "" [ "13, 16", "27" ]
        , ex "comb.a8" "" [ "13, 16", "27" ]
        ]


chooseBoxes : Words
chooseBoxes =
    words "Choose the boxes" "Wybierz szufladki"


boxesCheck : Words
boxesCheck =
    words "Say in your answer what the objects are and what the boxes are." "Napisz w odpowiedzi, co jest obiektem, a co szufladką."


differenceLeaf : Leaf
differenceLeaf =
    leafNew chooseBoxes
        (words "The boxes are the remainders 0 to d − 1. Two numbers with the same remainder have a difference divisible by d. If no number is divisible by d, only d − 1 boxes are left."
            "Szufladki to reszty od 0 do d − 1. Dwie liczby o tej samej reszcie mają różnicę podzielną przez d. Jeśli żadna liczba nie dzieli się przez d, zostaje d − 1 szufladek."
        )
        boxesCheck
        Recipe.boxes
        [ ex "comb.h8a" "" [ "6", "5" ], ex "comb.h10p" "" [ "5", "4" ], ex "comb.h16" "" [], ex "comb.h12s" "a" [] ]


blockLeaf : Leaf
blockLeaf =
    leafNew chooseBoxes
        (words "Take the partial sums x₁, x₁ + x₂, x₁ + x₂ + x₃ and so on. If one of them is divisible, you are done. If not, they fall into the n − 1 nonzero remainders, and the difference of two partial sums is a block of neighbours."
            "Weź sumy częściowe x₁, x₁ + x₂, x₁ + x₂ + x₃ i tak dalej. Jeśli któraś jest podzielna, to koniec. Jeśli nie, trafiają do n − 1 niezerowych reszt, a różnica dwóch sum częściowych to blok kolejnych wyrazów."
        )
        boxesCheck
        Recipe.boxes
        [ ex "comb.h9" "" [ "3", "2" ], ex "comb.h13a" "" [ "3", "2" ], ex "comb.h12s" "b" [] ]


pairSumLeaf : Leaf
pairSumLeaf =
    leafNew chooseBoxes
        (words "The boxes are the pairs with that sum, such as {3, 12} and {4, 11}. Two chosen numbers from one box have the wanted sum."
            "Szufladki to pary o tej sumie, na przykład {3, 12} i {4, 11}. Dwie wybrane liczby z jednej szufladki mają szukaną sumę."
        )
        (words "A number without a partner is a box of its own." "Liczba bez pary to osobna szufladka.")
        Recipe.boxes
        [ ex "comb.h13b" "" [ "6", "5" ] ]


sumsLeaf : Leaf
sumsLeaf =
    leafNew chooseBoxes
        (words "The objects are all the pairs, the boxes are all the possible sums, from the smallest to the largest."
            "Obiekty to wszystkie pary, a szufladki to wszystkie możliwe sumy, od najmniejszej do największej."
        )
        (words "The sums from 3 to 299 are 299 − 3 + 1 = 297 boxes." "Sumy od 3 do 299 to 299 − 3 + 1 = 297 szufladek.")
        Recipe.boxes
        [ ex "comb.h7" "" [ "300", "297" ] ]


friendsLeaf : Leaf
friendsLeaf =
    leafNew chooseBoxes
        (words "The boxes are the numbers of friends, 0 to n − 1. But 0 and n − 1 cannot both appear, so only n − 1 boxes are really used."
            "Szufladki to liczby znajomych, od 0 do n − 1. Ale 0 i n − 1 nie mogą wystąpić razem, więc naprawdę używamy tylko n − 1 szufladek."
        )
        boxesCheck
        Recipe.boxes
        [ ex "comb.h8b" "" [ "2024", "2023" ], ex "comb.h81" "" [] ]


propertyLeaf : Leaf
propertyLeaf =
    leafNew chooseBoxes
        (words "The boxes are all the values that the property can have, such as the 10 units digits."
            "Szufladki to wszystkie wartości, jakie może mieć ta własność, na przykład 10 cyfr jedności."
        )
        boxesCheck
        Recipe.boxes
        [ ex "comb.h4" "" [ "11", "10" ] ]
