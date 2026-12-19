module Render exposing (blocks, inlines)

import Array exposing (Array)
import Data exposing (Block, Figure, Inline, Label, MathData, MathNode, Path)
import Html exposing (Html, div, span, table, td, text, th, tr)
import Html.Attributes exposing (class, style)
import Svg
import Svg.Attributes as SvgA


colorText : Int -> String
colorText color =
    case color of
        1 ->
            "text-[#ff7070]"

        2 ->
            "text-[#40c4ff]"

        3 ->
            "text-[#8080fa]"

        4 ->
            "text-[#6ed682]"

        5 ->
            "text-[#cd8cff]"

        6 ->
            "text-[#9298a4]"

        _ ->
            ""


colorStroke : Int -> Bool -> String
colorStroke color strong =
    case color of
        1 ->
            "#ff7070"

        2 ->
            "#40c4ff"

        3 ->
            "#8080fa"

        4 ->
            "#6ed682"

        5 ->
            "#cd8cff"

        6 ->
            "#9298a4"

        _ ->
            if strong then
                "#ff7a85"

            else
                "#e2e5ec"


styleText : Int -> String
styleText value =
    case value of
        1 ->
            "font-bold"

        2 ->
            "italic"

        3 ->
            "font-bold italic"

        _ ->
            ""


inlines : List Inline -> List (Html msg)
inlines items =
    List.map inline items


inline : Inline -> Html msg
inline item =
    case item.math of
        Just math ->
            span [ class (colorText item.color) ] [ mathView math ]

        Nothing ->
            span [ class (styleText item.style ++ " " ++ colorText item.color) ] [ text item.text ]


blocks : List Block -> List (Html msg)
blocks items =
    blocksGrouped items []
        |> List.reverse


blocksGrouped : List Block -> List (Html msg) -> List (Html msg)
blocksGrouped items done =
    case items of
        [] ->
            done

        first :: rest ->
            if first.kind == "li" then
                let
                    listItems =
                        first :: takeItems rest

                    remaining =
                        List.drop (List.length listItems - 1) rest
                in
                blocksGrouped remaining
                    (Html.ul [ class "list-disc ml-6 my-2 space-y-1" ]
                        (List.map (\entry -> Html.li [ class "leading-relaxed" ] (inlines entry.inlines)) listItems)
                        :: done
                    )

            else
                blocksGrouped rest (block first :: done)


takeItems : List Block -> List Block
takeItems items =
    case items of
        first :: rest ->
            if first.kind == "li" then
                first :: takeItems rest

            else
                []

        [] ->
            []


block : Block -> Html msg
block item =
    case item.kind of
        "p" ->
            Html.p [ class "my-2 leading-relaxed" ] (inlines item.inlines)

        "h" ->
            Html.h4 [ class "mt-4 mb-1 font-bold text-[#b9bcff]" ] (inlines item.inlines)

        "math" ->
            case item.math of
                Just math ->
                    div [ class "my-3 overflow-x-auto text-center text-[1.05em]" ] [ mathView math ]

                Nothing ->
                    text ""

        "table" ->
            tableView item.rows

        "fig" ->
            case item.figure of
                Just figure ->
                    figureView figure

                Nothing ->
                    text ""

        _ ->
            text ""


tableView : List (List (List Inline)) -> Html msg
tableView rows =
    case rows of
        [] ->
            text ""

        header :: body ->
            div [ class "my-3 overflow-x-auto" ]
                [ table [ class "border-collapse text-sm" ]
                    (tr [] (List.map (\cell -> th [ class "border border-[#4a4a58] bg-[#33334a] px-2 py-1" ] (inlines cell)) header)
                        :: List.map (\row -> tr [] (List.map (\cell -> td [ class "border border-[#4a4a58] px-2 py-1 text-center" ] (inlines cell)) row)) body
                    )
                ]


mathView : MathData -> Html msg
mathView math =
    span [ class "math whitespace-nowrap" ] [ mathNode math.nodes math.display math.root ]


mathNode : Array MathNode -> Bool -> Int -> Html msg
mathNode nodes display index =
    case Array.get index nodes of
        Nothing ->
            text ""

        Just node ->
            let
                content =
                    mathNodeContent nodes display node
            in
            if node.color > 0 then
                span [ class (colorText node.color) ] [ content ]

            else
                content


mathChild : Array MathNode -> Bool -> Int -> Html msg
mathChild nodes display reference =
    if reference > 0 then
        mathNode nodes display (reference - 1)

    else
        text ""


mathNodeContent : Array MathNode -> Bool -> MathNode -> Html msg
mathNodeContent nodes display node =
    case node.kind of
        0 ->
            span [ class (atomClass node) ] [ text node.text ]

        1 ->
            span [] (List.map (mathNode nodes display) node.children)

        2 ->
            scriptsView nodes display node

        3 ->
            span [ class "inline-flex flex-col items-center align-middle mx-[0.15em] text-[0.92em]" ]
                [ span [ class "border-b border-current px-[0.2em] leading-tight" ] [ mathChild nodes display node.first ]
                , span [ class "px-[0.2em] leading-tight" ] [ mathChild nodes display node.second ]
                ]

        4 ->
            span [ class "inline-flex items-center align-middle" ]
                [ span [ class "text-[1.5em] font-light" ] [ text "(" ]
                , span [ class "inline-flex flex-col items-center text-[0.9em] leading-tight" ]
                    [ mathChild nodes display node.first, mathChild nodes display node.second ]
                , span [ class "text-[1.5em] font-light" ] [ text ")" ]
                ]

        5 ->
            span [ class "inline-flex items-start" ]
                [ span [] [ text "√" ]
                , span [ class "border-t border-current px-[0.1em]" ] [ mathChild nodes display node.first ]
                ]

        6 ->
            span [ style "margin-right" (String.fromFloat (toFloat node.mu / 18) ++ "em") ] []

        7 ->
            span [ class "mx-[0.2em]" ] [ text (drawnText node.drawn) ]

        _ ->
            text ""


drawnText : Int -> String
drawnText drawn =
    case drawn of
        1 ->
            "⊨"

        2 ->
            "⌊"

        3 ->
            "⌋"

        4 ->
            "⌈"

        5 ->
            "⌉"

        _ ->
            ""


atomClass : MathNode -> String
atomClass node =
    let
        variant =
            case node.variant of
                1 ->
                    "italic"

                2 ->
                    "font-bold"

                _ ->
                    ""

        spacing =
            case node.cls of
                1 ->
                    "mr-[0.12em]"

                2 ->
                    "mx-[0.22em]"

                3 ->
                    "mx-[0.28em]"

                6 ->
                    "mr-[0.17em]"

                _ ->
                    ""

        size =
            if node.large then
                "text-[1.35em] align-middle"

            else
                ""
    in
    String.join " " [ variant, spacing, size ]


scriptsView : Array MathNode -> Bool -> MathNode -> Html msg
scriptsView nodes display node =
    let
        base =
            mathChild nodes display node.first

        baseLarge =
            case Array.get (node.first - 1) nodes of
                Just baseNode ->
                    baseNode.large

                Nothing ->
                    False

        above =
            mathChild nodes display node.second

        below =
            mathChild nodes display node.third
    in
    if baseLarge && display then
        span [ class "inline-flex flex-col items-center align-middle mx-[0.1em]" ]
            [ span [ class "text-[0.7em] leading-none" ] [ above ]
            , base
            , span [ class "text-[0.7em] leading-none" ] [ below ]
            ]

    else if node.second > 0 && node.third > 0 then
        span []
            [ base
            , span [ class "inline-flex flex-col align-middle text-[0.7em] leading-none ml-[0.05em]" ]
                [ span [] [ above ], span [] [ below ] ]
            ]

    else if node.second > 0 then
        span [] [ base, Html.sup [ class "text-[0.7em]" ] [ above ] ]

    else
        span [] [ base, Html.sub [ class "text-[0.7em]" ] [ below ] ]


figureScale : Float
figureScale =
    1.6


figureView : Figure -> Html msg
figureView figure =
    let
        width =
            figure.width * figureScale

        height =
            figure.height * figureScale
    in
    div [ class "my-4 flex justify-center overflow-x-auto" ]
        [ div
            [ class "relative shrink-0"
            , style "width" (String.fromFloat width ++ "px")
            , style "height" (String.fromFloat height ++ "px")
            ]
            (Svg.svg
                [ SvgA.viewBox ("0 0 " ++ String.fromFloat figure.width ++ " " ++ String.fromFloat figure.height)
                , SvgA.width (String.fromFloat width)
                , SvgA.height (String.fromFloat height)
                , SvgA.class "absolute left-0 top-0"
                ]
                (List.map pathView figure.paths)
                :: List.map (labelView figure) figure.labels
            )
        ]


pathView : Path -> Svg.Svg msg
pathView path =
    let
        color =
            colorStroke path.color path.strong
    in
    Svg.path
        [ SvgA.d path.d
        , SvgA.stroke color
        , SvgA.strokeWidth (String.fromFloat path.width)
        , SvgA.fill
            (if path.fill then
                color

             else
                "none"
            )
        ]
        []


labelView : Figure -> Label -> Html msg
labelView figure label =
    div
        [ class "absolute whitespace-nowrap text-[0.85em] leading-none"
        , style "left" (String.fromFloat (label.x / figure.width * 100) ++ "%")
        , style "top" (String.fromFloat (label.y / figure.height * 100) ++ "%")
        , style "transform" ("translate(" ++ String.fromInt label.shiftX ++ "%, " ++ String.fromInt label.shiftY ++ "%)")
        ]
        (inlines label.inlines)
