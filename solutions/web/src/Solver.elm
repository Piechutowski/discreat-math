module Solver exposing (Config, Msg, State, keyMsg, new, update, view)

import Array exposing (Array)
import Big
import Formula
import Html exposing (Html, button, div, h2, input, label, p, span, text)
import Html.Attributes exposing (attribute, class, placeholder, value)
import Html.Events exposing (onClick, onInput)
import Recipe exposing (Field, Outcome(..), Recipe, Words)
import SolverTree exposing (Example, Leaf, Option(..), Question, Step(..))


type alias State =
    { path : List Int
    , values : Array String
    }


type Msg
    = Choose Int
    | BackTo Int
    | JoinParts
    | ValueSet Int String
    | Fill (List String)


type alias Config msg =
    { polish : Bool
    , exerciseName : String -> Maybe String
    , exerciseOpen : String -> msg
    , wrap : Msg -> msg
    }


new : State
new =
    at []


at : List Int -> State
at path =
    let
        fields =
            case SolverTree.stepAt path of
                Answer leaf ->
                    leaf.recipe |> Maybe.map .fields |> Maybe.withDefault []

                Ask _ ->
                    []
    in
    { path = path, values = Array.repeat (List.length fields) "" }


update : Msg -> State -> State
update msg state =
    case msg of
        Choose index ->
            case SolverTree.stepAt state.path of
                Ask question ->
                    if index >= 0 && index < List.length question.options then
                        at (state.path ++ [ index ])

                    else
                        state

                Answer _ ->
                    state

        BackTo depth ->
            at (List.take (max 0 depth) state.path)

        JoinParts ->
            at SolverTree.joinPath

        ValueSet index content ->
            { state | values = Array.set index content state.values }

        Fill numbers ->
            { state | values = Array.fromList numbers }


keyMsg : State -> String -> Maybe Msg
keyMsg state key =
    if key == "Backspace" then
        Just (BackTo (List.length state.path - 1))

    else
        String.toInt key |> Maybe.map (\number -> Choose (number - 1))


said : Config msg -> Words -> String
said config found =
    if config.polish then
        found.pl

    else
        found.en


view : Config msg -> State -> Html msg
view config state =
    div []
        [ trailView config state
        , case SolverTree.stepAt state.path of
            Ask question ->
                questionView config question

            Answer leaf ->
                leafView config leaf state.values
        ]


trailView : Config msg -> State -> Html msg
trailView config state =
    if List.isEmpty state.path then
        text ""

    else
        div [ class "mb-5 flex flex-col gap-1" ]
            (List.indexedMap (trailStep config state.path) state.path)


trailStep : Config msg -> List Int -> Int -> Int -> Html msg
trailStep config path depth index =
    case SolverTree.stepAt (List.take depth path) of
        Ask question ->
            case List.head (List.drop index question.options) of
                Just (Option answer _ _) ->
                    button
                        [ class "flex cursor-pointer flex-wrap gap-x-2 rounded-md px-2 py-1 text-left text-sm hover:bg-[#33334a]"
                        , attribute "data-back" (String.fromInt depth)
                        , onClick (config.wrap (BackTo depth))
                        ]
                        [ span [ class "text-[#a8a8b8]" ] [ text (said config question.ask) ]
                        , span [ class "font-bold text-[#8fe0b0]" ] [ text (said config answer) ]
                        ]

                Nothing ->
                    text ""

        Answer _ ->
            text ""


questionView : Config msg -> Question -> Html msg
questionView config question =
    div []
        [ h2 [ class "text-2xl font-bold" ] [ text (said config question.ask) ]
        , lineView "mt-1 text-[#c8c8d6]" (said config question.help)
        , div [ class "mt-4 flex flex-col gap-2" ] (List.indexedMap (optionView config) question.options)
        ]


lineView : String -> String -> Html msg
lineView classes content =
    if content == "" then
        text ""

    else
        p [ class classes ] [ text content ]


optionView : Config msg -> Int -> Option -> Html msg
optionView config index (Option answer hint _) =
    button
        [ class "flex w-full cursor-pointer items-start gap-3 rounded-lg border border-[#4a4a58] bg-[#1f1f26] px-4 py-3 text-left hover:border-[#7477c4] hover:bg-[#2b2b3a]"
        , attribute "data-option" (String.fromInt index)
        , onClick (config.wrap (Choose index))
        ]
        [ span [ class "mt-0.5 flex h-6 w-6 shrink-0 items-center justify-center rounded-md bg-[#4c4f8c] text-sm font-bold" ]
            [ text (String.fromInt (index + 1)) ]
        , span []
            [ span [ class "block font-bold" ] [ text (said config answer) ]
            , if said config hint == "" then
                text ""

              else
                span [ class "block text-sm text-[#a8a8b8]" ] [ text (said config hint) ]
            ]
        ]


leafView : Config msg -> Leaf -> Array String -> Html msg
leafView config leaf values =
    div []
        [ h2 [ class "text-2xl font-bold text-[#b9bcff]" ] [ text (said config leaf.name) ]
        , p [ class "mt-2 leading-relaxed" ] [ text (said config leaf.rule) ]
        , case leaf.recipe of
            Just recipe ->
                recipeView config leaf recipe values

            Nothing ->
                text ""
        , if said config leaf.check == "" then
            text ""

          else
            div [ class "mt-4 rounded-lg border border-[#7a6a2a] bg-[#2e2a1c] px-4 py-3" ]
                [ Html.b [ class "text-[#f0d27a]" ] [ text (pick config "Check: " "Sprawdź: ") ], text (said config leaf.check) ]
        , examplesView config leaf.examples
        , button
            [ class "mt-6 cursor-pointer text-sm text-[#b9bcff] underline", onClick (config.wrap JoinParts) ]
            [ text (pick config "This is only a part of the question: join the parts" "To tylko część zadania: połącz części") ]
        ]


pick : Config msg -> String -> String -> String
pick config en pl =
    if config.polish then
        pl

    else
        en


recipeView : Config msg -> Leaf -> Recipe -> Array String -> Html msg
recipeView config leaf recipe values =
    div [ class "mt-4 rounded-lg bg-[#1f1f26] p-5" ]
        [ div [ class "overflow-x-auto pb-1 text-center text-2xl", attribute "data-formula" "" ] [ Formula.view recipe.shown ]
        , if List.isEmpty recipe.fields then
            text ""

          else
            div [ class "mt-5 grid gap-3 sm:grid-cols-2" ]
                (List.indexedMap (fieldView config leaf values) recipe.fields)
        , outcomeView config (Recipe.outcome recipe (Array.toList values))
        ]


fieldView : Config msg -> Leaf -> Array String -> Int -> Field -> Html msg
fieldView config leaf values index field =
    label [ class "block" ]
        [ span [ class "text-sm" ]
            [ span [ class "font-bold italic text-[#b9bcff]" ] [ text field.symbol ]
            , text (", " ++ said config field.label)
            ]
        , input
            [ class "mt-1 block w-full rounded-md border border-[#4a4a58] bg-[#1c1c20] px-3 py-2 text-lg text-white outline-none placeholder:text-[#5c5c6c] focus:border-[#7477c4]"
            , attribute "inputmode"
                (if field.many then
                    "text"

                 else
                    "numeric"
                )
            , attribute "autocomplete" "off"
            , attribute "data-field" (String.fromInt index)
            , placeholder (placeholderOf leaf index)
            , value (Maybe.withDefault "" (Array.get index values))
            , onInput (ValueSet index >> config.wrap)
            ]
            []
        ]


placeholderOf : Leaf -> Int -> String
placeholderOf leaf index =
    leaf.examples
        |> List.head
        |> Maybe.andThen (\example -> List.head (List.drop index example.numbers))
        |> Maybe.withDefault ""


outcomeView : Config msg -> Outcome -> Html msg
outcomeView config outcome =
    case outcome of
        Waiting ->
            text ""

        Wrong problem ->
            p [ class "mt-4 text-[#ffb38a]", attribute "data-problem" "" ] [ text (said config problem) ]

        Solved expr result meaning ->
            div [ class "mt-5 border-t border-[#3a3a48] pt-4" ]
                [ div [ class "overflow-x-auto pb-1 text-center text-lg leading-loose" ] [ Formula.view expr ]
                , div [ class "mt-2 break-words text-center text-3xl font-bold text-[#8fe0b0]", attribute "data-result" "" ]
                    [ text ("= " ++ Big.toString result) ]
                , case meaning of
                    Just found ->
                        p [ class "mt-2 text-center", attribute "data-meaning" "" ] [ text (said config found) ]

                    Nothing ->
                        text ""
                ]


examplesView : Config msg -> List Example -> Html msg
examplesView config examples =
    if List.isEmpty examples then
        text ""

    else
        div [ class "mt-5" ]
            [ p [ class "mb-2 text-sm" ]
                [ Html.b [] [ text (pick config "Exercises with this pattern. " "Zadania z tym wzorcem. ") ]
                , text (pick config "The name fills in the numbers, the arrow opens the exercise." "Nazwa wpisuje liczby, strzałka otwiera zadanie.")
                ]
            , div [ class "flex flex-wrap gap-2" ] (List.map (exampleView config) examples)
            ]


exampleView : Config msg -> Example -> Html msg
exampleView config example =
    case config.exerciseName example.exercise of
        Nothing ->
            text ""

        Just name ->
            let
                caption =
                    if example.part == "" then
                        name

                    else
                        name ++ ": " ++ example.part

                filled =
                    if List.isEmpty example.numbers then
                        span [ class "px-2.5 py-1" ] [ text caption ]

                    else
                        button
                            [ class "cursor-pointer px-2.5 py-1 hover:bg-[#3a3a5a]"
                            , attribute "data-example" (String.join "|" [ example.exercise, example.part ])
                            , onClick (config.wrap (Fill example.numbers))
                            ]
                            [ text caption ]
            in
            div [ class "flex overflow-hidden rounded-md border border-[#7477c4] text-sm text-[#d5d7ff]" ]
                [ filled
                , button
                    [ class "cursor-pointer border-l border-[#7477c4] px-2 py-1 hover:bg-[#4c4f8c]"
                    , attribute "data-open" example.exercise
                    , attribute "aria-label" (pick config "Open " "Otwórz " ++ caption)
                    , onClick (config.exerciseOpen example.exercise)
                    ]
                    [ text "↗" ]
                ]
