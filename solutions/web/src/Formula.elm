module Formula exposing (Expr(..), Problem(..), evaluate, minus, plus, product, total, view)

import Big exposing (Big)
import Html exposing (Html, span, text)
import Html.Attributes exposing (class)


type Expr
    = Number Int
    | Symbol String
    | Chain (List ( Bool, Expr ))
    | Times (List Expr)
    | Over Expr Expr
    | Power Expr Expr
    | Factorial Expr
    | Choose Expr Expr
    | Ceiling Expr Expr
    | Dots


type Problem
    = NotWhole
    | Negative
    | Broken


minus : Expr -> Expr -> Expr
minus first second =
    total [ ( True, first ), ( False, second ) ]


plus : Expr -> Expr -> Expr
plus first second =
    total [ ( True, first ), ( True, second ) ]


total : List ( Bool, Expr ) -> Expr
total terms =
    let
        signed ( positive, term ) =
            case term of
                Number value ->
                    if positive then
                        Just value

                    else
                        Just -value

                _ ->
                    Nothing

        values =
            List.filterMap signed terms
    in
    if List.length values == List.length terms then
        Number (List.sum values)

    else
        Chain (List.concatMap termFlat terms)


termFlat : ( Bool, Expr ) -> List ( Bool, Expr )
termFlat ( positive, term ) =
    case term of
        Chain inner ->
            List.map (\( sign, found ) -> ( sign == positive, found )) inner

        _ ->
            [ ( positive, term ) ]


product : Expr -> Expr -> Expr
product first second =
    case ( first, second ) of
        ( Number one, Number other ) ->
            Number (one * other)

        _ ->
            Times [ first, second ]


evaluate : Expr -> Result Problem Big
evaluate expr =
    case expr of
        Number value ->
            if value < 0 then
                Err Negative

            else
                Ok (Big.fromInt value)

        Chain terms ->
            let
                side wanted =
                    terms
                        |> List.filter (\( positive, _ ) -> positive == wanted)
                        |> List.map Tuple.second
                        |> gather Big.add (Big.fromInt 0)
            in
            Result.map2 Big.subtract (side True) (side False)
                |> Result.andThen (Result.fromMaybe Negative)

        Times factors ->
            gather Big.multiply (Big.fromInt 1) factors

        Over above below ->
            case divisors below of
                Just found ->
                    evaluate above
                        |> Result.andThen
                            (\start ->
                                List.foldl (\divisor value -> Maybe.andThen (Big.divide divisor) value) (Just start) found
                                    |> Result.fromMaybe NotWhole
                            )

                Nothing ->
                    Err Broken

        Power (Number base) (Number exponent) ->
            if base < 0 || exponent < 0 then
                Err Broken

            else
                Ok (List.foldl Big.scale (Big.fromInt 1) (List.repeat exponent base))

        Factorial (Number value) ->
            if value < 0 then
                Err Broken

            else
                Ok (List.foldl Big.scale (Big.fromInt 1) (List.range 2 value))

        Choose (Number from) (Number taken) ->
            choose from taken

        Ceiling (Number objects) (Number boxes) ->
            if boxes < 1 then
                Err Broken

            else
                Ok (Big.fromInt (ceiling (toFloat objects / toFloat boxes)))

        _ ->
            Err Broken


gather : (Big -> Big -> Big) -> Big -> List Expr -> Result Problem Big
gather join start items =
    List.foldl (\item value -> Result.map2 join value (evaluate item)) (Ok start) items


choose : Int -> Int -> Result Problem Big
choose from taken =
    if taken < 0 || taken > from then
        Ok (Big.fromInt 0)

    else
        let
            smaller =
                min taken (from - taken)

            step index value =
                value |> Maybe.andThen (Big.scale (from - smaller + index) >> Big.divide index)
        in
        List.foldl step (Just (Big.fromInt 1)) (List.range 1 smaller)
            |> Result.fromMaybe Broken


divisors : Expr -> Maybe (List Int)
divisors expr =
    case expr of
        Number value ->
            Just [ value ]

        Factorial (Number value) ->
            Just (List.range 2 value)

        Power (Number base) (Number exponent) ->
            Just (List.repeat exponent base)

        Times factors ->
            List.foldr (\factor rest -> Maybe.map2 (++) (divisors factor) rest) (Just []) factors

        _ ->
            Nothing


termsShownMax : Int
termsShownMax =
    9


shortened : a -> List a -> List a
shortened dots items =
    if List.length items > termsShownMax then
        List.take 5 items ++ dots :: List.drop (List.length items - 2) items

    else
        items


view : Expr -> Html msg
view expr =
    case expr of
        Number value ->
            if value < 0 then
                text ("−" ++ Big.toString (Big.fromInt -value))

            else
                text (Big.toString (Big.fromInt value))

        Symbol name ->
            span [ class "italic" ] [ text name ]

        Dots ->
            text "…"

        Chain terms ->
            span [] (List.concat (List.indexedMap termView (shortened ( True, Dots ) terms)))

        Times factors ->
            span [] (List.intersperse (text " · ") (List.map tightView (shortened Dots factors)))

        Over above below ->
            fractionView (view above) (view below)

        Power base exponent ->
            span [] [ atomView base, Html.sup [ class "text-[0.7em]" ] [ view exponent ] ]

        Factorial inner ->
            span [] [ atomView inner, text "!" ]

        Choose from taken ->
            span [ class "inline-flex items-center align-middle" ]
                [ span [ class "text-[1.7em] font-light" ] [ text "(" ]
                , span [ class "inline-flex flex-col items-center text-[0.9em] leading-tight" ]
                    [ span [] [ view from ], span [] [ view taken ] ]
                , span [ class "text-[1.7em] font-light" ] [ text ")" ]
                ]

        Ceiling objects boxes ->
            span [ class "whitespace-nowrap" ]
                [ span [ class "text-[1.5em] font-light" ] [ text "⌈" ]
                , fractionView (view objects) (view boxes)
                , span [ class "text-[1.5em] font-light" ] [ text "⌉" ]
                ]


fractionView : Html msg -> Html msg -> Html msg
fractionView above below =
    span [ class "mx-[0.15em] inline-flex flex-col items-center align-middle text-[0.92em]" ]
        [ span [ class "border-b border-current px-[0.3em] pb-0.5 leading-tight" ] [ above ]
        , span [ class "px-[0.3em] pt-0.5 leading-tight" ] [ below ]
        ]


termView : Int -> ( Bool, Expr ) -> List (Html msg)
termView index ( positive, term ) =
    [ text
        (if positive && index == 0 then
            ""

         else if positive then
            " + "

         else
            " − "
        )
    , tightView term
    ]


tightView : Expr -> Html msg
tightView expr =
    case expr of
        Chain _ ->
            bracketed expr

        _ ->
            view expr


atomView : Expr -> Html msg
atomView expr =
    case expr of
        Number _ ->
            view expr

        Symbol _ ->
            view expr

        _ ->
            bracketed expr


bracketed : Expr -> Html msg
bracketed expr =
    span [] [ text "(", view expr, text ")" ]
