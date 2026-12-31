module Recipe exposing
    ( Field
    , Outcome(..)
    , Recipe
    , Words
    , anySize
    , apart
    , atLeastOne
    , atLeastSpecial
    , atMost
    , atMostSpecial
    , bag
    , bagCap
    , bagExact
    , bagGiveFirst
    , bagOneBig
    , bothOrNeither
    , boxes
    , cases
    , circle
    , decreasing
    , divisibleByAny
    , divisibleByNone
    , exactly
    , exactlyNotFirst
    , firstStrict
    , fullestBox
    , gaps
    , glueAnyOrder
    , glueFixedOrder
    , groupsNamed
    , groupsUnnamed
    , limits
    , onto
    , outcome
    , pairsOrdered
    , refuse
    , row
    , rowRepeats
    , sameCounted
    , severalTeams
    , solveForN
    , someRepeated
    , steps
    , takeAway
    , team
    , twins
    , twinsApart
    , twoApart
    , twoGroups
    , words
    , worstOther
    , worstSame
    )

import Big exposing (Big)
import Formula exposing (Expr(..), Problem(..), minus, plus, product, total)


type alias Words =
    { en : String
    , pl : String
    }


words : String -> String -> Words
words en pl =
    { en = en, pl = pl }


type alias Field =
    { symbol : String
    , label : Words
    , many : Bool
    , limit : Int
    }


type alias Recipe =
    { fields : List Field
    , shown : Expr
    , make : List (List Int) -> Result Words Expr
    , meaning : List (List Int) -> Big -> Maybe Words
    }


type Outcome
    = Waiting
    | Wrong Words
    | Solved Expr Big (Maybe Words)


sizeMax : Int
sizeMax =
    1000


termsMax : Int
termsMax =
    30


countMax : Int
countMax =
    1000000000000


itemsMax : Int
itemsMax =
    40


field : String -> String -> String -> Field
field symbol en pl =
    { symbol = symbol, label = words en pl, many = False, limit = sizeMax }


small : Field -> Field
small found =
    { found | limit = termsMax }


count : Field -> Field
count found =
    { found | limit = countMax }


many : Field -> Field
many found =
    { found | many = True }


outcome : Recipe -> List String -> Outcome
outcome recipe values =
    if List.isEmpty recipe.fields then
        Waiting

    else if List.any (String.trim >> String.isEmpty) values || List.length values /= List.length recipe.fields then
        Waiting

    else
        case List.foldr (Result.map2 (::)) (Ok []) (List.map2 fieldRead recipe.fields values) of
            Err problem ->
                Wrong problem

            Ok numbers ->
                case recipe.make numbers of
                    Err problem ->
                        Wrong problem

                    Ok expr ->
                        case Formula.evaluate expr of
                            Ok result ->
                                Solved expr result (recipe.meaning numbers result)

                            Err problem ->
                                Wrong (problemWords problem)


problemWords : Problem -> Words
problemWords problem =
    case problem of
        NotWhole ->
            words "The result is not a whole number, so this division is wrong."
                "Wynik nie jest liczbą całkowitą, więc to dzielenie jest błędne."

        Negative ->
            words "The result is below zero, so more is taken away than there is."
                "Wynik jest mniejszy od zera, więc odejmujesz więcej, niż jest."

        Broken ->
            words "These numbers do not fit this formula." "Te liczby nie pasują do tego wzoru."


fieldRead : Field -> String -> Result Words (List Int)
fieldRead found text =
    let
        pieces =
            if found.many then
                text |> String.replace "," " " |> String.replace ";" " " |> String.words

            else
                [ text |> String.words |> String.concat ]

        numbers =
            List.filterMap String.toInt pieces
    in
    if List.length numbers /= List.length pieces || List.isEmpty numbers || List.any (\number -> number < 0) numbers then
        if found.many then
            Err
                (words (found.symbol ++ ": write whole numbers with commas between them.")
                    (found.symbol ++ ": wpisz liczby całkowite oddzielone przecinkami.")
                )

        else
            Err (words (found.symbol ++ ": write one whole number.") (found.symbol ++ ": wpisz jedną liczbę całkowitą."))

    else if List.any (\number -> number > found.limit) numbers then
        Err
            (words (found.symbol ++ ": this page counts up to " ++ String.fromInt found.limit ++ ".")
                (found.symbol ++ ": ta strona liczy do " ++ String.fromInt found.limit ++ ".")
            )

    else if List.length numbers > itemsMax then
        Err (words (found.symbol ++ ": too many numbers.") (found.symbol ++ ": za dużo liczb."))

    else
        Ok numbers


unfit : Result Words Expr
unfit =
    Err (problemWords Broken)


require : Bool -> Words -> Result Words Expr -> Result Words Expr
require holds problem next =
    if holds then
        next

    else
        Err problem


notMore : ( String, Int ) -> ( String, Int ) -> Result Words Expr -> Result Words Expr
notMore ( lower, lowerValue ) ( upper, upperValue ) next =
    require (lowerValue <= upperValue)
        (words (lower ++ " cannot be larger than " ++ upper ++ ".") (lower ++ " nie może być większe niż " ++ upper ++ "."))
        next


atLeast : Int -> ( String, Int ) -> Result Words Expr -> Result Words Expr
atLeast least ( name, value ) next =
    require (value >= least)
        (words (name ++ " must be at least " ++ String.fromInt least ++ ".")
            (name ++ " musi wynosić co najmniej " ++ String.fromInt least ++ ".")
        )
        next


one : (Int -> Result Words Expr) -> List (List Int) -> Result Words Expr
one build values =
    case values of
        [ [ a ] ] ->
            build a

        _ ->
            unfit


two : (Int -> Int -> Result Words Expr) -> List (List Int) -> Result Words Expr
two build values =
    case values of
        [ [ a ], [ b ] ] ->
            build a b

        _ ->
            unfit


three : (Int -> Int -> Int -> Result Words Expr) -> List (List Int) -> Result Words Expr
three build values =
    case values of
        [ [ a ], [ b ], [ c ] ] ->
            build a b c

        _ ->
            unfit


four : (Int -> Int -> Int -> Int -> Result Words Expr) -> List (List Int) -> Result Words Expr
four build values =
    case values of
        [ [ a ], [ b ], [ c ], [ d ] ] ->
            build a b c d

        _ ->
            unfit


recipeNew : List Field -> Expr -> (List (List Int) -> Result Words Expr) -> Recipe
recipeNew fields shown make =
    { fields = fields, shown = shown, make = make, meaning = \_ _ -> Nothing }


withMeaning : (List (List Int) -> Big -> Maybe Words) -> Recipe -> Recipe
withMeaning meaning recipe =
    { recipe | meaning = meaning }


n : Expr
n =
    Symbol "n"


k : Expr
k =
    Symbol "k"


m : Expr
m =
    Symbol "m"


ones : List Int -> List Expr
ones values =
    values |> List.filter (\value -> value > 1) |> List.map (Number >> Factorial)


over : Expr -> List Expr -> Expr
over above below =
    case below of
        [] ->
            above

        [ single ] ->
            Over above single

        _ ->
            Over above (Times below)


times : List Expr -> Expr
times factors =
    case List.filter (\factor -> factor /= Number 1) factors of
        [] ->
            Number 1

        [ single ] ->
            single

        rest ->
            Times rest


power : Int -> Int -> Expr
power base exponent =
    if exponent == 0 || base == 1 then
        Number 1

    else if exponent == 1 then
        Number base

    else
        Power (Number base) (Number exponent)


placesField : Field
placesField =
    field "k" "places in the row" "miejsc w rzędzie"


choicesField : Field
choicesField =
    field "n" "choices for one place" "możliwości na jedno miejsce"


rowRepeats : Recipe
rowRepeats =
    recipeNew [ choicesField, placesField ] (Power n k) (two (\a b -> Ok (Power (Number a) (Number b))))


firstStrict : Recipe
firstStrict =
    recipeNew
        [ field "f" "choices for the strict place" "możliwości na miejsce z warunkiem"
        , field "n" "choices for every other place" "możliwości na każde inne miejsce"
        , field "k" "places, the strict one included" "miejsc razem z tym z warunkiem"
        ]
        (Times [ Symbol "f", Power n (minus k (Number 1)) ])
        (three (\f a b -> Ok (Times [ Number f, Power (Number a) (Number (b - 1)) ]) |> atLeast 1 ( "k", b )))


markedField : Field
markedField =
    field "m" "places that hold the counted symbol" "miejsc z liczonym symbolem"


restField : Field
restField =
    field "r" "choices for each of the other places" "możliwości na każde z pozostałych miejsc"


exactly : Recipe
exactly =
    recipeNew [ field "k" "places in total" "miejsc razem", markedField, restField ]
        (Times [ Choose k m, Power (Symbol "r") (minus k m) ])
        (three
            (\places marked rest ->
                Ok (times [ Choose (Number places) (Number marked), power rest (places - marked) ])
                    |> notMore ( "m", marked ) ( "k", places )
            )
        )


exactlyNotFirst : Recipe
exactlyNotFirst =
    recipeNew
        [ field "f" "choices for the first place" "możliwości na pierwsze miejsce"
        , field "k" "places in total" "miejsc razem"
        , markedField
        , restField
        ]
        (Times [ Symbol "f", Choose (minus k (Number 1)) m, Power (Symbol "r") (total [ ( True, k ), ( False, Number 1 ), ( False, m ) ]) ])
        (four
            (\first places marked rest ->
                Ok (times [ Number first, Choose (Number (places - 1)) (Number marked), power rest (places - 1 - marked) ])
                    |> notMore ( "m", marked ) ( "k − 1", places - 1 )
            )
        )


atLeastOne : Recipe
atLeastOne =
    recipeNew
        [ choicesField
        , placesField
        , field "b" "how many of the choices are the wanted ones" "ile z tych możliwości to te szukane"
        ]
        (Chain [ ( True, Power n k ), ( False, Power (minus n (Symbol "b")) k ) ])
        (three
            (\a b wanted ->
                Ok (Chain [ ( True, Power (Number a) (Number b) ), ( False, Power (Number (a - wanted)) (Number b) ) ])
                    |> notMore ( "b", wanted ) ( "n", a )
            )
        )


someRepeated : Recipe
someRepeated =
    recipeNew [ choicesField, placesField ]
        (Chain [ ( True, Power n k ), ( False, Over (Factorial n) (Factorial (minus n k)) ) ])
        (two (\a b -> Ok (Chain [ ( True, Power (Number a) (Number b) ), ( False, rowOf a b ) ])))


atMost : Recipe
atMost =
    let
        shownTerm index =
            Times [ Choose k index, Power (Symbol "r") (minus k index) ]
    in
    recipeNew
        [ field "k" "places in total" "miejsc razem"
        , small (field "m" "the largest allowed amount" "największa dozwolona liczba")
        , restField
        ]
        (Chain [ ( True, shownTerm (Number 0) ), ( True, shownTerm (Number 1) ), ( True, Dots ), ( True, shownTerm m ) ])
        (three
            (\places largest rest ->
                List.range 0 largest
                    |> List.map (\index -> ( True, times [ Choose (Number places) (Number index), power rest (places - index) ] ))
                    |> Chain
                    |> Ok
                    |> notMore ( "m", largest ) ( "k", places )
            )
        )


signedChain : List Expr -> Expr
signedChain terms =
    Chain (List.indexedMap (\index term -> ( modBy 2 index == 0, term )) terms)


onto : Recipe
onto =
    let
        shownTerm index =
            Times [ Choose n index, Power (minus n index) k ]
    in
    recipeNew
        [ small (field "n" "values or boxes, each must be used" "wartości lub szuflad, każda musi być użyta")
        , field "k" "places or different objects" "miejsc lub różnych obiektów"
        ]
        (Chain [ ( True, Power n k ), ( False, shownTerm (Number 1) ), ( True, shownTerm (Number 2) ), ( False, Dots ) ])
        (two
            (\values objects ->
                List.range 1 (values - 1)
                    |> List.map (\index -> times [ Choose (Number values) (Number index), power (values - index) objects ])
                    |> (::) (power values objects)
                    |> signedChain
                    |> Ok
                    |> atLeast 1 ( "n", values )
                    |> atLeast 1 ( "k", objects )
            )
        )


gaps : Recipe
gaps =
    recipeNew
        [ field "m" "identical things that must stay apart" "jednakowych rzeczy, które nie mogą sąsiadować"
        , field "o" "the other things, also identical" "pozostałych rzeczy, też jednakowych"
        ]
        (Choose (plus (Symbol "o") (Number 1)) m)
        (two (\marked others -> Ok (Choose (Number (others + 1)) (Number marked))))


decreasing : Recipe
decreasing =
    recipeNew
        [ field "n" "different symbols to choose from" "różnych symboli do wyboru"
        , field "k" "places in the row" "miejsc w rzędzie"
        ]
        (Choose n k)
        (two (\a b -> Ok (Choose (Number a) (Number b))))


rowOf : Int -> Int -> Expr
rowOf from taken =
    if taken > from then
        Number 0

    else if from - taken <= 1 then
        Factorial (Number from)

    else
        Over (Factorial (Number from)) (Factorial (Number (from - taken)))


row : Recipe
row =
    recipeNew
        [ field "n" "different things to choose from" "różnych rzeczy do wyboru"
        , field "k" "places in the row" "miejsc w rzędzie"
        ]
        (Over (Factorial n) (Factorial (minus n k)))
        (two (\a b -> Ok (rowOf a b)))
        |> withMeaning
            (\values _ ->
                case values of
                    [ [ a ], [ b ] ] ->
                        if b > a then
                            Just
                                (words "There are more places than things, so there is no way at all."
                                    "Miejsc jest więcej niż rzeczy, więc nie ma żadnego sposobu."
                                )

                        else
                            Nothing

                    _ ->
                        Nothing
            )


blockFields : List Field
blockFields =
    [ field "n" "things in the whole row" "rzeczy w całym rzędzie"
    , field "b" "things that must stand together" "rzeczy, które muszą stać razem"
    ]


blocked : Expr
blocked =
    Factorial (total [ ( True, n ), ( False, Symbol "b" ), ( True, Number 1 ) ])


glueAnyOrder : Recipe
glueAnyOrder =
    recipeNew blockFields
        (Times [ blocked, Factorial (Symbol "b") ])
        (two
            (\a b ->
                Ok (Times [ Factorial (Number (a - b + 1)), Factorial (Number b) ])
                    |> notMore ( "b", b ) ( "n", a )
                    |> atLeast 1 ( "b", b )
            )
        )


glueFixedOrder : Recipe
glueFixedOrder =
    recipeNew blockFields
        blocked
        (two (\a b -> Ok (Factorial (Number (a - b + 1))) |> notMore ( "b", b ) ( "n", a ) |> atLeast 1 ( "b", b )))


twoApart : Recipe
twoApart =
    recipeNew [ field "n" "different things in the whole row" "różnych rzeczy w całym rzędzie" ]
        (Chain [ ( True, Factorial n ), ( False, Times [ Number 2, Factorial (minus n (Number 1)) ] ) ])
        (one
            (\a ->
                Ok (Chain [ ( True, Factorial (Number a) ), ( False, Times [ Number 2, Factorial (Number (a - 1)) ] ) ])
                    |> atLeast 2 ( "n", a )
            )
        )


apart : Recipe
apart =
    let
        build marked others =
            Times [ Factorial others, Choose (plus others (Number 1)) marked, Factorial marked ]
    in
    recipeNew
        [ field "m" "different things that must stay apart" "różnych rzeczy, które nie mogą sąsiadować"
        , field "o" "the other things, all different" "pozostałych rzeczy, wszystkie różne"
        ]
        (build m (Symbol "o"))
        (two (\marked others -> Ok (build (Number marked) (Number others))))


pairsOrdered : Recipe
pairsOrdered =
    recipeNew
        [ field "n" "different things in the row" "różnych rzeczy w rzędzie"
        , field "p" "separate pairs with a forced order" "osobnych par z wymuszoną kolejnością"
        ]
        (Over (Factorial n) (Power (Number 2) (Symbol "p")))
        (two
            (\a pairs ->
                Ok (Over (Factorial (Number a)) (Power (Number 2) (Number pairs)))
                    |> notMore ( "2p", 2 * pairs ) ( "n", a )
            )
        )


factorialsShown : List Expr
factorialsShown =
    [ Factorial (Symbol "n₁"), Factorial (Symbol "n₂"), Dots, Factorial (Symbol "nₘ") ]


bounded : String -> List Int -> Result Words Expr -> Result Words Expr
bounded name values next =
    require (List.sum values <= sizeMax)
        (words (name ++ ": the sum is above " ++ String.fromInt sizeMax ++ ".")
            (name ++ ": suma jest większa niż " ++ String.fromInt sizeMax ++ ".")
        )
        next


twins : Recipe
twins =
    recipeNew
        [ many (field "n₁, n₂, …" "how many of each kind, singles are 1" "ile jest każdego rodzaju, pojedyncze to 1") ]
        (Over (Factorial n) (Times factorialsShown))
        (\values ->
            case values of
                [ amounts ] ->
                    Ok (over (Factorial (Number (List.sum amounts))) (ones amounts)) |> bounded "n₁, n₂, …" amounts

                _ ->
                    unfit
        )


twinsApart : Recipe
twinsApart =
    recipeNew
        [ many (field "n₁, n₂, …" "how many of each other kind, singles are 1" "ile jest każdego innego rodzaju, pojedyncze to 1")
        , field "m" "identical things that must stay apart" "jednakowych rzeczy, które nie mogą sąsiadować"
        ]
        (Times [ Over (Factorial (Symbol "o")) (Times factorialsShown), Choose (plus (Symbol "o") (Number 1)) m ])
        (\values ->
            case values of
                [ amounts, [ marked ] ] ->
                    let
                        others =
                            List.sum amounts
                    in
                    Ok
                        (Times
                            [ over (Factorial (Number others)) (ones amounts)
                            , Choose (Number (others + 1)) (Number marked)
                            ]
                        )
                        |> bounded "n₁, n₂, …" amounts

                _ ->
                    unfit
        )


peopleField : Field
peopleField =
    field "n" "things to choose from" "rzeczy do wyboru"


teamField : Field
teamField =
    field "k" "things in the team" "rzeczy w drużynie"


team : Recipe
team =
    recipeNew [ peopleField, teamField ] (Choose n k) (two (\a b -> Ok (Choose (Number a) (Number b))))


severalTeams : Recipe
severalTeams =
    recipeNew
        [ many (field "n₁, n₂, …" "size of each group" "liczebność każdej grupy")
        , many (field "k₁, k₂, …" "how many to take from each" "ile wziąć z każdej")
        ]
        (Times
            [ Choose (Symbol "n₁") (Symbol "k₁"), Choose (Symbol "n₂") (Symbol "k₂"), Dots ]
        )
        (\values ->
            case values of
                [ sizes, taken ] ->
                    Ok (Times (List.map2 (\a b -> Choose (Number a) (Number b)) sizes taken))
                        |> require (List.length sizes == List.length taken)
                            (words "Write as many amounts as there are groups." "Wpisz tyle liczb, ile jest grup.")

                _ ->
                    unfit
        )


specialField : Field
specialField =
    field "g" "size of the special group" "liczebność wyróżnionej grupy"


atLeastSpecial : Recipe
atLeastSpecial =
    let
        build a g b =
            Chain [ ( True, Choose a b ), ( False, Choose (minus a g) b ) ]
    in
    recipeNew [ peopleField, specialField, teamField ]
        (build n (Symbol "g") k)
        (three (\a g b -> Ok (build (Number a) (Number g) (Number b)) |> notMore ( "g", g ) ( "n", a )))


atMostSpecial : Recipe
atMostSpecial =
    let
        term a g b index =
            ( True, Times [ Choose g index, Choose (minus a g) (minus b index) ] )

        g0 =
            Symbol "g"
    in
    recipeNew
        [ peopleField
        , specialField
        , teamField
        , small (field "m" "the largest allowed amount from the special group" "największa dozwolona liczba z wyróżnionej grupy")
        ]
        (Chain [ term n g0 k (Number 0), term n g0 k (Number 1), ( True, Dots ), term n g0 k m ])
        (four
            (\a g b largest ->
                Ok (Chain (List.map (Number >> term (Number a) (Number g) (Number b)) (List.range 0 (min largest b))))
                    |> notMore ( "g", g ) ( "n", a )
            )
        )


refuse : Recipe
refuse =
    let
        build a b =
            Chain [ ( True, Choose a b ), ( False, Choose (minus a (Number 2)) (minus b (Number 2)) ) ]
    in
    recipeNew [ peopleField, teamField ]
        (build n k)
        (two (\a b -> Ok (build (Number a) (Number b)) |> atLeast 2 ( "n", a )))


bothOrNeither : Recipe
bothOrNeither =
    let
        build a b =
            Chain [ ( True, Choose (minus a (Number 2)) (minus b (Number 2)) ), ( True, Choose (minus a (Number 2)) b ) ]
    in
    recipeNew [ peopleField, teamField ]
        (build n k)
        (two (\a b -> Ok (build (Number a) (Number b)) |> atLeast 2 ( "n", a )))


anySize : Recipe
anySize =
    recipeNew
        [ peopleField, small (field "m" "the smallest allowed size" "najmniejsza dozwolona liczebność") ]
        (Chain
            [ ( True, Power (Number 2) n )
            , ( False, Choose n (Number 0) )
            , ( False, Dots )
            , ( False, Choose n (minus m (Number 1)) )
            ]
        )
        (two
            (\a smallest ->
                Ok
                    (Chain
                        (( True, Power (Number 2) (Number a) )
                            :: List.map (\index -> ( False, Choose (Number a) (Number index) )) (List.range 0 (smallest - 1))
                        )
                    )
            )
        )


objectsField : Field
objectsField =
    field "k" "identical objects, or things to pick" "jednakowych obiektów lub rzeczy do wzięcia"


kindsField : Field
kindsField =
    field "n" "receivers, or kinds" "odbiorców lub rodzajów"


bag : Recipe
bag =
    let
        build objects kinds =
            Choose (total [ ( True, kinds ), ( True, objects ), ( False, Number 1 ) ]) objects
    in
    recipeNew [ objectsField, kindsField ]
        (build k n)
        (two (\objects kinds -> Ok (build (Number objects) (Number kinds)) |> atLeast 1 ( "n", kinds )))


bagOf : Int -> Int -> Expr
bagOf objects kinds =
    if objects < 0 then
        Number 0

    else
        Choose (Number (objects + kinds - 1)) (Number (kinds - 1))


bagGiveFirst : Recipe
bagGiveFirst =
    recipeNew
        [ objectsField
        , kindsField
        , field "c" "the smallest amount to receive" "najmniejsza liczba do otrzymania"
        , field "j" "how many receivers must get it" "ilu odbiorców musi ją dostać"
        ]
        (Choose
            (total [ ( True, k ), ( False, product (Symbol "j") (Symbol "c") ), ( True, n ), ( False, Number 1 ) ])
            (minus n (Number 1))
        )
        (four
            (\objects kinds least receivers ->
                Ok (bagOf (objects - least * receivers) kinds)
                    |> notMore ( "j", receivers ) ( "n", kinds )
                    |> atLeast 1 ( "n", kinds )
            )
        )
        |> withMeaning
            (\values _ ->
                case values of
                    [ [ objects ], _, [ least ], [ receivers ] ] ->
                        let
                            left =
                                String.fromInt (objects - least * receivers)
                        in
                        if objects < least * receivers then
                            Just (words "There are too few objects for that." "Obiektów jest na to za mało.")

                        else
                            Just
                                (words (left ++ " objects are left to give out freely.")
                                    ("Do swobodnego rozdania zostaje obiektów: " ++ left ++ ".")
                                )

                    _ ->
                        Nothing
            )


overfull : Int -> Int -> Int -> List Expr
overfull objects kinds amount =
    List.range 1 kinds
        |> List.filter (\index -> index * amount <= objects)
        |> List.map (\index -> Times [ Choose (Number kinds) (Number index), bagOf (objects - index * amount) kinds ])


overfullShown : Expr -> Int -> Expr
overfullShown amount index =
    let
        taken =
            if index == 1 then
                amount

            else
                Times [ Number index, amount ]
    in
    Times
        [ Choose n (Number index)
        , Choose (total [ ( True, k ), ( False, taken ), ( True, n ), ( False, Number 1 ) ]) (minus n (Number 1))
        ]


bagCap : Recipe
bagCap =
    let
        amount =
            Chain [ ( True, Symbol "u" ), ( True, Number 1 ) ]
    in
    recipeNew
        [ objectsField, small kindsField, field "u" "the largest allowed amount" "największa dozwolona liczba" ]
        (Chain
            [ ( True, Choose (total [ ( True, k ), ( True, n ), ( False, Number 1 ) ]) (minus n (Number 1)) )
            , ( False
              , Times
                    [ n
                    , Choose
                        (total [ ( True, k ), ( False, amount ), ( True, n ), ( False, Number 1 ) ])
                        (minus n (Number 1))
                    ]
              )
            , ( True, Dots )
            ]
        )
        (three
            (\objects kinds largest ->
                Ok (signedChain (bagOf objects kinds :: overfull objects kinds (largest + 1)))
                    |> atLeast 1 ( "n", kinds )
            )
        )


bagOneBig : Recipe
bagOneBig =
    recipeNew
        [ objectsField, small kindsField, field "c" "the amount that some receiver must reach" "liczba, którą ktoś musi osiągnąć" ]
        (Chain
            [ ( True, overfullShown (Symbol "c") 1 )
            , ( False, overfullShown (Symbol "c") 2 )
            , ( True, Dots )
            ]
        )
        (three
            (\objects kinds least ->
                Ok
                    (case overfull objects kinds least of
                        [] ->
                            Number 0

                        [ single ] ->
                            single

                        terms ->
                            signedChain terms
                    )
                    |> atLeast 1 ( "n", kinds )
                    |> atLeast 1 ( "c", least )
            )
        )


bagExact : Recipe
bagExact =
    recipeNew [] (Number 1) (\_ -> Ok (Number 1))


sizesField : Field
sizesField =
    many (field "n₁, n₂, …" "size of each group" "liczebność każdej grupy")


groupsWith : (List Int -> List Expr) -> List (List Int) -> Result Words Expr
groupsWith extra values =
    case values of
        [ [ people ], sizes ] ->
            Ok
                (over (Factorial (Number people))
                    (ones sizes ++ ones [ people - List.sum sizes ] ++ extra sizes)
                )
                |> notMore ( "n₁ + n₂ + …", List.sum sizes ) ( "n", people )

        _ ->
            unfit


groupsNamed : Recipe
groupsNamed =
    recipeNew [ field "n" "people or things in total" "osób lub rzeczy razem", sizesField ]
        (Over (Factorial n) (Times factorialsShown))
        (groupsWith (\_ -> []))
        |> withMeaning groupsMeaning


groupsUnnamed : Recipe
groupsUnnamed =
    let
        repeated sizes =
            sizes
                |> List.sort
                |> List.foldl
                    (\size runs ->
                        case runs of
                            ( found, amount ) :: rest ->
                                if found == size then
                                    ( found, amount + 1 ) :: rest

                                else
                                    ( size, 1 ) :: runs

                            [] ->
                                [ ( size, 1 ) ]
                    )
                    []
                |> List.map Tuple.second
    in
    recipeNew [ field "n" "people or things in total" "osób lub rzeczy razem", sizesField ]
        (Over (Factorial n) (Times (factorialsShown ++ [ Factorial (Symbol "a") ])))
        (groupsWith (repeated >> ones))
        |> withMeaning groupsMeaning


groupsMeaning : List (List Int) -> Big -> Maybe Words
groupsMeaning values _ =
    case values of
        [ [ people ], sizes ] ->
            let
                left =
                    people - List.sum sizes
            in
            if left > 0 then
                Just
                    (words (String.fromInt left ++ " stay outside the groups and count as one more group.")
                        ("Poza grupami zostaje: " ++ String.fromInt left ++ ", liczymy ich jako jeszcze jedną grupę.")
                    )

            else
                Nothing

        _ ->
            Nothing


circle : Recipe
circle =
    recipeNew [ field "n" "people around the table" "osób przy stole" ]
        (Over (Factorial n) n)
        (one (\a -> Ok (Over (Factorial (Number a)) (Number a)) |> atLeast 1 ( "n", a )))


partsField : String -> String -> Field
partsField en pl =
    count (many (field "a, b, …" en pl))


steps : Recipe
steps =
    recipeNew [ partsField "ways for each step" "liczba sposobów dla każdego kroku" ]
        (Times [ Symbol "a", Symbol "b", Dots ])
        (\values -> Ok (Times (List.map Number (List.concat values))))


cases : Recipe
cases =
    recipeNew [ partsField "ways for each case" "liczba sposobów dla każdego przypadku" ]
        (Chain [ ( True, Symbol "a" ), ( True, Symbol "b" ), ( True, Dots ) ])
        (\values -> Ok (Chain (List.map (Number >> Tuple.pair True) (List.concat values))))


takeAway : Recipe
takeAway =
    recipeNew
        [ count (field "a" "all of them, without the condition" "wszystkie, bez warunku")
        , count (field "b" "the bad ones" "te złe")
        ]
        (Chain [ ( True, Symbol "a" ), ( False, Symbol "b" ) ])
        (two (\all bad -> Ok (Chain [ ( True, Number all ), ( False, Number bad ) ])))


sameCounted : Recipe
sameCounted =
    recipeNew
        [ count (field "a" "all of them, counted as if different" "wszystkie, liczone tak, jakby były różne")
        , { symbol = "s"
          , label = words "how many times each one was counted" "ile razy policzono każdy z nich"
          , many = False
          , limit = Big.divisorMax
          }
        ]
        (Over (Symbol "a") (Symbol "s"))
        (two (\all same -> Ok (Over (Number all) (Number same)) |> atLeast 1 ( "s", same )))


multiples : Int -> List Int -> List ( Bool, Expr )
multiples largest divisors =
    subsets divisors
        |> List.filter (List.isEmpty >> not)
        |> List.sortBy List.length
        |> List.map
            (\chosen ->
                ( modBy 2 (List.length chosen) == 1
                , Number (floor (toFloat largest / toFloat (List.foldl common 1 chosen)))
                )
            )


subsets : List a -> List (List a)
subsets items =
    List.foldr (\item found -> List.map ((::) item) found ++ found) [ [] ] items


common : Int -> Int -> Int
common first second =
    first * round (toFloat second / toFloat (divisorGreatest first second))


divisorGreatest : Int -> Int -> Int
divisorGreatest first second =
    if second == 0 then
        first

    else
        divisorGreatest second (modBy second first)


divisorsMax : Int
divisorsMax =
    4


divisibleFields : List Field
divisibleFields =
    [ count (field "N" "the largest number, counting from 1" "największa liczba, licząc od 1")
    , many (field "d₁, d₂, …" "the divisors, at most 4" "dzielniki, najwyżej 4")
    ]


divisibleWith : (Int -> List ( Bool, Expr ) -> List ( Bool, Expr )) -> List (List Int) -> Result Words Expr
divisibleWith build values =
    case values of
        [ [ largest ], divisors ] ->
            if List.member 0 divisors then
                Err (words "A divisor cannot be 0." "Dzielnik nie może być równy 0.")

            else
                require (List.length divisors <= divisorsMax)
                    (words "Write at most 4 divisors." "Wpisz najwyżej 4 dzielniki.")
                    (Ok (Chain (build largest (multiples largest divisors))))

        _ ->
            unfit


floorShown : String -> Expr
floorShown below =
    Symbol ("⌊N/" ++ below ++ "⌋")


divisibleShown : List ( Bool, Expr )
divisibleShown =
    [ ( True, floorShown "d₁" ), ( True, floorShown "d₂" ), ( False, floorShown "lcm(d₁, d₂)" ), ( True, Dots ) ]


divisibleByAny : Recipe
divisibleByAny =
    recipeNew divisibleFields (Chain divisibleShown) (divisibleWith (\_ terms -> terms))


divisibleByNone : Recipe
divisibleByNone =
    recipeNew divisibleFields
        (Chain (( True, Symbol "N" ) :: List.map (Tuple.mapFirst not) divisibleShown))
        (divisibleWith (\largest terms -> ( True, Number largest ) :: List.map (Tuple.mapFirst not) terms))


twoGroups : Recipe
twoGroups =
    recipeNew
        [ count (field "a" "have the first property" "ma pierwszą własność")
        , count (field "b" "have the second property" "ma drugą własność")
        , count (field "c" "have both properties" "ma obie własności")
        ]
        (Chain [ ( True, Symbol "a" ), ( True, Symbol "b" ), ( False, Symbol "c" ) ])
        (three
            (\first second both ->
                Ok (Chain [ ( True, Number first ), ( True, Number second ), ( False, Number both ) ])
                    |> notMore ( "c", both ) ( "a", first )
                    |> notMore ( "c", both ) ( "b", second )
            )
        )


solveForN : Recipe
solveForN =
    recipeNew
        [ { symbol = "k", label = words "things in one team, 2 for a pair" "rzeczy w jednej drużynie, 2 dla pary", many = False, limit = termsMax }
        , { symbol = "w", label = words "the number of ways that is given" "podana liczba sposobów", many = False, limit = 1000000000 }
        ]
        (Symbol "C(n, k) = w,  n = ?")
        (two
            (\taken ways ->
                case solveFrom taken ways taken 1 of
                    Just found ->
                        Ok (Choose (Number found) (Number taken)) |> atLeast 2 ( "k", taken ) |> atLeast 1 ( "w", ways )

                    Nothing ->
                        Err
                            (words "No whole n gives this number of ways. Did you divide by the other steps first?"
                                "Żadne całkowite n nie daje tej liczby sposobów. Czy najpierw podzielono przez pozostałe kroki?"
                            )
                            |> atLeast 2 ( "k", taken )
            )
        )
        |> withMeaning
            (\values _ ->
                case values of
                    [ [ taken ], [ ways ] ] ->
                        solveFrom taken ways taken 1
                            |> Maybe.map (\found -> words ("n = " ++ String.fromInt found) ("n = " ++ String.fromInt found))

                    _ ->
                        Nothing
            )


solveFrom : Int -> Int -> Int -> Float -> Maybe Int
solveFrom taken ways from value =
    if taken < 2 || value > toFloat ways then
        Nothing

    else if value == toFloat ways then
        Just from

    else
        solveFrom taken ways (from + 1) (toFloat (round (value * toFloat (from + 1) / toFloat (from + 1 - taken))))


worstSame : Recipe
worstSame =
    let
        build kinds wanted =
            Chain [ ( True, Times [ kinds, wanted ] ), ( True, Number 1 ) ]
    in
    recipeNew
        [ field "b" "kinds, for example colours" "rodzajów, na przykład kolorów"
        , field "g" "how many of one kind you want" "ile sztuk jednego rodzaju chcesz mieć"
        ]
        (build (Symbol "b") (Chain [ ( True, Symbol "g" ), ( False, Number 1 ) ]))
        (two (\kinds wanted -> Ok (build (Number kinds) (Number (wanted - 1))) |> atLeast 1 ( "g", wanted ) |> atLeast 1 ( "b", kinds )))


worstOther : Recipe
worstOther =
    recipeNew
        [ many (field "a, b, …" "amounts of each kind in the unlucky selection" "ile sztuk każdego rodzaju jest w pechowym wyborze") ]
        (Chain [ ( True, Symbol "a" ), ( True, Symbol "b" ), ( True, Dots ), ( True, Number 1 ) ])
        (\values -> Ok (Chain (List.map (Number >> Tuple.pair True) (List.concat values) ++ [ ( True, Number 1 ) ])))


boxFields : List Field
boxFields =
    [ count (field "m" "objects" "obiektów"), count (field "b" "boxes" "szufladek") ]


fullestBox : Recipe
fullestBox =
    recipeNew boxFields
        (Ceiling m (Symbol "b"))
        (two (\objects found -> Ok (Ceiling (Number objects) (Number found)) |> atLeast 1 ( "b", found )))
        |> withMeaning
            (\_ result ->
                Just
                    (words ("Some box holds at least " ++ Big.toString result ++ ".")
                        ("W pewnej szufladce jest co najmniej " ++ Big.toString result ++ ".")
                    )
            )


boxes : Recipe
boxes =
    withMeaning
        (\values _ ->
            case values of
                [ [ objects ], [ found ] ] ->
                    if objects > found then
                        Just
                            (words "There are more objects than boxes, so two objects share a box. The claim is proved."
                                "Obiektów jest więcej niż szufladek, więc dwa obiekty są w jednej szufladce. Teza jest udowodniona."
                            )

                    else
                        Just
                            (words "There are not more objects than boxes, so this proves nothing. Look for other boxes."
                                "Obiektów nie jest więcej niż szufladek, więc to niczego nie dowodzi. Poszukaj innych szufladek."
                            )

                _ ->
                    Nothing
        )
        fullestBox


limits : Recipe
limits =
    recipeNew
        [ count (many (field "a, b, …" "the amounts from the question" "liczby z treści zadania"))
        , count (field "t" "how many there are in total" "ile jest ich razem")
        ]
        (Chain
            [ ( True, Chain [ ( True, Symbol "a" ), ( False, Number 1 ) ] )
            , ( True, Chain [ ( True, Symbol "b" ), ( False, Number 1 ) ] )
            , ( True, Dots )
            ]
        )
        (\values ->
            case values of
                [ amounts, [ _ ] ] ->
                    if List.member 0 amounts then
                        Err (words "Every amount must be at least 1." "Każda liczba musi wynosić co najmniej 1.")

                    else
                        Ok (Chain (List.map (\amount -> ( True, Number (amount - 1) )) amounts))

                _ ->
                    unfit
        )
        |> withMeaning limitsMeaning


limitsMeaning : List (List Int) -> Big -> Maybe Words
limitsMeaning values _ =
    case values of
        [ amounts, [ all ] ] ->
            let
                largest =
                    List.sum amounts - List.length amounts
            in
            if largest < all then
                Just
                    (words "This is less than the total, so not all the limits can fail. The claim is proved."
                        "To mniej niż wszystkich, więc nie wszystkie warunki mogą zawieść. Teza jest udowodniona."
                    )

            else if largest == all then
                Just
                    (words "This equals the total, so every amount is exactly the number in the sum above."
                        "To dokładnie tyle, ile jest wszystkich, więc każda liczba jest równa składnikowi z sumy powyżej."
                    )

            else
                Just
                    (words "This is more than the total, so the limits can all fail and nothing is proved."
                        "To więcej niż wszystkich, więc wszystkie warunki mogą zawieść i nic nie jest udowodnione."
                    )

        _ ->
            Nothing
