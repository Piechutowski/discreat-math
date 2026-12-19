port module Main exposing (main)

import Array
import Browser
import Browser.Events
import Data exposing (Data, Edge, Exercise, NodeBox, Section)
import Dict exposing (Dict)
import Html exposing (Html, button, div, h1, h2, input, label, li, p, span, text, textarea, ul)
import Html.Attributes exposing (checked, class, readonly, rows, style, type_, value)
import Html.Events exposing (onClick, onMouseEnter, onMouseLeave, stopPropagationOn)
import Json.Decode as D
import Render
import Set exposing (Set)
import Svg
import Svg.Attributes as SvgA


port progressSave : String -> Cmd msg


port textCopy : String -> Cmd msg


port textCopied : (Bool -> msg) -> Sub msg


type Model
    = Failed String
    | Ready State


type alias State =
    { data : Data
    , byId : Dict String Exercise
    , done : Set String
    , hovered : Maybe String
    , selected : Maybe String
    , revealed : Set String
    , exportOpen : Bool
    , resetAsk : Bool
    , copied : Maybe Bool
    }


type Msg
    = Hover (Maybe String)
    | Open String
    | Close
    | Reveal String
    | DoneToggle String
    | ExportOpen
    | ExportClose
    | Copy
    | Copied Bool
    | ResetAsk
    | ResetConfirm
    | ResetCancel
    | KeyPressed String
    | Ignore


type alias Flags =
    { data : Data
    , saved : Maybe String
    , opening : String
    }


main : Program D.Value Model Msg
main =
    Browser.element
        { init = init
        , update = update
        , view = view
        , subscriptions = subscriptions
        }


init : D.Value -> ( Model, Cmd Msg )
init value =
    case D.decodeValue flagsDecoder value of
        Err error ->
            ( Failed (D.errorToString error), Cmd.none )

        Ok flags ->
            let
                byId =
                    Dict.fromList (List.map (\item -> ( item.id, item )) flags.data.exercises)

                repository =
                    flags.data.exercises |> List.filter .done |> List.map .id |> Set.fromList

                done =
                    case flags.saved of
                        Just saved ->
                            String.words saved |> List.filter (\id -> Dict.member id byId) |> Set.fromList

                        Nothing ->
                            repository

                ( openId, revealAll ) =
                    case String.split "/" (String.dropLeft 1 flags.opening) of
                        [ id ] ->
                            ( id, False )

                        [ id, "solution" ] ->
                            ( id, True )

                        _ ->
                            ( "", False )

                selected =
                    Dict.get openId byId |> Maybe.map .id

                revealed =
                    if revealAll then
                        Dict.get openId byId
                            |> Maybe.map .entries
                            |> Maybe.withDefault []
                            |> List.concatMap (\index -> [ String.fromInt index ++ ":hint", String.fromInt index ++ ":solution" ])
                            |> Set.fromList

                    else
                        Set.empty
            in
            ( Ready
                { data = flags.data
                , byId = byId
                , done = done
                , hovered = Nothing
                , selected = selected
                , revealed = revealed
                , exportOpen = False
                , resetAsk = False
                , copied = Nothing
                }
            , Cmd.none
            )


flagsDecoder : D.Decoder Flags
flagsDecoder =
    D.map3 Flags
        (D.field "data" Data.decoder)
        (D.field "saved" (D.nullable D.string))
        (D.field "opening" D.string)


subscriptions : Model -> Sub Msg
subscriptions _ =
    Sub.batch
        [ textCopied Copied
        , Browser.Events.onKeyDown (D.map KeyPressed (D.field "key" D.string))
        ]


update : Msg -> Model -> ( Model, Cmd Msg )
update msg model =
    case model of
        Failed _ ->
            ( model, Cmd.none )

        Ready state ->
            let
                ( next, command ) =
                    updateState msg state
            in
            ( Ready next, command )


updateState : Msg -> State -> ( State, Cmd Msg )
updateState msg state =
    case msg of
        Hover id ->
            ( { state | hovered = id }, Cmd.none )

        Open id ->
            ( { state | selected = Just id, revealed = Set.empty, hovered = Nothing }, Cmd.none )

        Close ->
            ( { state | selected = Nothing, revealed = Set.empty }, Cmd.none )

        Reveal key ->
            if Set.member key state.revealed then
                ( { state | revealed = Set.remove key state.revealed }, Cmd.none )

            else
                ( { state | revealed = Set.insert key state.revealed }, Cmd.none )

        DoneToggle id ->
            let
                done =
                    if Set.member id state.done then
                        Set.remove id state.done

                    else
                        Set.insert id state.done
            in
            ( { state | done = done }, progressSave (String.join " " (doneIds state.data done)) )

        ExportOpen ->
            ( { state | exportOpen = True, copied = Nothing }, Cmd.none )

        ExportClose ->
            ( { state | exportOpen = False }, Cmd.none )

        Copy ->
            ( state, textCopy (exportText state) )

        Copied result ->
            ( { state | copied = Just result }, Cmd.none )

        ResetAsk ->
            ( { state | resetAsk = True }, Cmd.none )

        ResetCancel ->
            ( { state | resetAsk = False }, Cmd.none )

        ResetConfirm ->
            let
                repository =
                    state.data.exercises |> List.filter .done |> List.map .id |> Set.fromList
            in
            ( { state | done = repository, resetAsk = False }
            , progressSave (String.join " " (doneIds state.data repository))
            )

        KeyPressed key ->
            if key == "Escape" then
                ( { state | selected = Nothing, exportOpen = False, resetAsk = False }, Cmd.none )

            else
                ( state, Cmd.none )

        Ignore ->
            ( state, Cmd.none )


doneIds : Data -> Set String -> List String
doneIds data done =
    data.exercises |> List.map .id |> List.filter (\id -> Set.member id done)


exportText : State -> String
exportText state =
    case doneIds state.data state.done of
        [] ->
            ""

        ids ->
            String.join "\n" ids ++ "\n"


view : Model -> Html Msg
view model =
    case model of
        Failed error ->
            div [ class "p-8 text-red-300 font-mono whitespace-pre-wrap" ] [ text error ]

        Ready state ->
            div [ class "min-h-screen bg-[#1c1c20] px-10 pt-8 pb-28 font-sans text-[#e4e4ee]" ]
                (introView state
                    :: List.indexedMap (sectionView state) state.data.sections
                    ++ [ toolbarView state, overlayView state, exportView state, resetView state ]
                )


introView : State -> Html Msg
introView state =
    div [ class "max-w-5xl" ]
        [ h1 [ class "mb-3 text-3xl font-bold" ] [ text "Discrete mathematics: exercise map" ]
        , p [ class "leading-relaxed" ]
            [ text "Every exercise of the exercise set and the mock test is one box. A line joins an exercise to an exercise that builds on it: solve the upper one first. The small number in a box is its step in the overall practice order." ]
        , ul [ class "my-3 list-disc space-y-1 pl-6 leading-relaxed" ]
            [ li [] [ Html.b [] [ text "Hover" ], text " over a box to light up everything it builds on and everything that builds on it." ]
            , li [] [ Html.b [] [ text "Click" ], text " a box to open the exercise. Its hint and solution stay hidden until you press their buttons." ]
            , li [] [ Html.b [] [ text "Tick" ], text " the checkbox in a box when you have solved it. Your ticks are saved in this browser." ]
            , li [] [ Html.b [] [ text "Export progress" ], text " copies the list of solved exercises, so you can give it to Claude to store it in the repository." ]
            ]
        , div [ class "my-4 flex flex-wrap gap-4 text-sm" ]
            [ chip "bg-[#4c4f8c]" ("Lecture only: " ++ countAt 0 state.data.counts)
            , chip "bg-[#2c6b5d]" ("Builds on exercises: " ++ countAt 1 state.data.counts)
            , chip "bg-[#8a4a2a]" ("Needs more than the lectures: " ++ countAt 2 state.data.counts)
            , chip "border-2 border-dashed border-[#8a8aa0]" "Exercise from another section to solve first"
            ]
        , p [ class "mt-4" ] [ text "Order of the sections when you follow the steps:" ]
        , ul [ class "my-2 list-disc space-y-1 pl-6" ] (List.map (\line -> li [] [ text line ]) state.data.stages)
        ]


chip : String -> String -> Html Msg
chip classes content =
    span [ class ("rounded-lg px-3 py-1.5 " ++ classes) ] [ text content ]


countAt : Int -> List Int -> String
countAt index counts =
    counts |> List.drop index |> List.head |> Maybe.withDefault 0 |> String.fromInt


focusSets : State -> Maybe ( Set String, Set String, String )
focusSets state =
    let
        focus =
            case state.selected of
                Just id ->
                    Just id

                Nothing ->
                    state.hovered
    in
    focus
        |> Maybe.andThen (\id -> Dict.get id state.byId)
        |> Maybe.map (\item -> ( Set.fromList (item.id :: item.up), Set.fromList (item.id :: item.down), item.id ))


sectionView : State -> Int -> Section -> Html Msg
sectionView state index section =
    let
        focus =
            focusSets state
    in
    div [ class "mt-12" ]
        [ h2 [ class "mb-2 text-2xl font-bold text-[#b9bcff]" ] [ text section.title ]
        , p [ class "mb-3" ]
            [ text
                ("Lecture only: "
                    ++ countAt 0 section.counts
                    ++ ". Builds on exercises: "
                    ++ countAt 1 section.counts
                    ++ ". Needs more than the lectures: "
                    ++ countAt 2 section.counts
                    ++ "."
                )
            ]
        , div [ class "overflow-x-auto pb-2" ]
            [ div
                [ class "relative rounded-xl bg-[#222227] bg-[radial-gradient(#3a3a44_1px,transparent_1px)] bg-[length:22px_22px]"
                , style "width" (String.fromInt section.width ++ "px")
                , style "height" (String.fromInt section.height ++ "px")
                ]
                (Svg.svg
                    [ SvgA.width (String.fromInt section.width)
                    , SvgA.height (String.fromInt section.height)
                    , SvgA.class "absolute left-0 top-0"
                    ]
                    (List.map (edgeView state.data focus (Array.fromList section.nodes)) section.edges)
                    :: List.map (nodeView state focus) section.nodes
                )
            ]
        ]


edgeView : Data -> Maybe ( Set String, Set String, String ) -> Array.Array NodeBox -> Edge -> Svg.Svg Msg
edgeView data focus nodes edge =
    case ( Array.get edge.from nodes, Array.get edge.to nodes ) of
        ( Just from, Just to ) ->
            let
                startX =
                    from.x + data.nodeWidth // 2

                startY =
                    from.y + data.nodeHeight

                endX =
                    to.x + data.nodeWidth // 2

                endY =
                    to.y

                middle =
                    (startY + endY) // 2

                path =
                    "M " ++ point startX startY ++ " C " ++ point startX middle ++ ", " ++ point endX middle ++ ", " ++ point endX endY

                ( lit, dim ) =
                    case focus of
                        Nothing ->
                            ( False, False )

                        Just ( up, down, _ ) ->
                            let
                                onChain =
                                    (Set.member from.id up && Set.member to.id up)
                                        || (Set.member from.id down && Set.member to.id down)
                            in
                            ( onChain, not onChain )
            in
            Svg.path
                [ SvgA.d path
                , SvgA.fill "none"
                , SvgA.stroke
                    (if lit then
                        "#d5d7ff"

                     else
                        "#6c6c7c"
                    )
                , SvgA.strokeWidth
                    (if lit then
                        "3"

                     else
                        "2"
                    )
                , SvgA.opacity
                    (if dim then
                        "0.15"

                     else
                        "1"
                    )
                ]
                []

        _ ->
            Svg.g [] []


point : Int -> Int -> String
point x y =
    String.fromInt x ++ " " ++ String.fromInt y


nodeView : State -> Maybe ( Set String, Set String, String ) -> NodeBox -> Html Msg
nodeView state focus box =
    case Dict.get box.id state.byId of
        Nothing ->
            text ""

        Just item ->
            let
                isDone =
                    Set.member item.id state.done

                kindClass =
                    if box.external then
                        "border-2 border-dashed border-[#8a8aa0] bg-[#26262c] text-[#c8c8d6]"

                    else
                        case item.kind of
                            0 ->
                                "border-2 border-[#7477c4] bg-[#4c4f8c]"

                            1 ->
                                "border-2 border-[#4fa38f] bg-[#2c6b5d]"

                            _ ->
                                "border-2 border-[#c8763f] bg-[#8a4a2a]"

                focusClass =
                    case focus of
                        Nothing ->
                            ""

                        Just ( up, down, id ) ->
                            if id == item.id then
                                "ring-2 ring-white ring-offset-2 ring-offset-[#222227]"

                            else if Set.member item.id up || Set.member item.id down then
                                ""

                            else
                                "opacity-20"

                doneClass =
                    if isDone then
                        "shadow-[inset_0_-5px_0_#5fd08a]"

                    else
                        ""

                name =
                    if box.external then
                        sectionShort state item.section ++ " " ++ item.name

                    else
                        item.name
            in
            div
                [ class ("absolute flex cursor-pointer select-none flex-col items-center justify-center gap-0.5 rounded-lg text-white transition-opacity " ++ kindClass ++ " " ++ focusClass ++ " " ++ doneClass)
                , style "left" (String.fromInt box.x ++ "px")
                , style "top" (String.fromInt box.y ++ "px")
                , style "width" (String.fromInt state.data.nodeWidth ++ "px")
                , style "height" (String.fromInt state.data.nodeHeight ++ "px")
                , onClick (Open item.id)
                , onMouseEnter (Hover (Just item.id))
                , onMouseLeave (Hover Nothing)
                ]
                [ span [ class "absolute left-2 top-1 text-[10px] opacity-80" ] [ text (String.fromInt item.step) ]
                , if box.external then
                    span [ class "absolute right-2 top-0.5 text-sm text-[#9ff0b0]" ]
                        [ text
                            (if isDone then
                                "✓"

                             else
                                ""
                            )
                        ]

                  else
                    input
                        [ type_ "checkbox"
                        , checked isDone
                        , class "absolute right-1.5 top-1.5 h-4 w-4 cursor-pointer accent-[#5fd08a]"
                        , stopPropagationOn "click" (D.succeed ( DoneToggle item.id, True ))
                        ]
                        []
                , Html.b [ class "text-sm" ] [ text name ]
                , span [ class "px-2 text-center text-[11px]" ] [ text item.title ]
                ]


sectionShort : State -> Int -> String
sectionShort state index =
    state.data.sections |> List.drop index |> List.head |> Maybe.map .short |> Maybe.withDefault ""


sectionTitle : State -> Int -> String
sectionTitle state index =
    state.data.sections |> List.drop index |> List.head |> Maybe.map .title |> Maybe.withDefault ""


kindLabel : Int -> String
kindLabel kind =
    case kind of
        0 ->
            "Lecture only"

        1 ->
            "Builds on exercises"

        _ ->
            "Needs more than the lectures"


toolbarView : State -> Html Msg
toolbarView state =
    div [ class "fixed bottom-4 right-5 z-30 flex items-center gap-3 rounded-lg border border-[#4a4a58] bg-[#2a2a33] px-3 py-2 text-sm" ]
        [ span [] [ text ("Done: " ++ String.fromInt (Set.size state.done) ++ " of " ++ String.fromInt (List.length state.data.exercises)) ]
        , button [ class buttonClass, onClick ExportOpen ] [ text "Export progress" ]
        , button [ class buttonClass, onClick ResetAsk ] [ text "Reset to repository" ]
        ]


buttonClass : String
buttonClass =
    "cursor-pointer rounded-md border border-[#7477c4] bg-[#4c4f8c] px-3 py-1 text-sm text-white hover:bg-[#5d60a8]"


linkList : State -> String -> List String -> Exercise -> Html Msg
linkList state heading ids item =
    p [ class "my-1" ]
        (Html.b [] [ text (heading ++ ": ") ]
            :: (if List.isEmpty ids then
                    [ text "nothing" ]

                else
                    List.map (exerciseLink state item) ids
               )
        )


exerciseLink : State -> Exercise -> String -> Html Msg
exerciseLink state current id =
    case Dict.get id state.byId of
        Just other ->
            let
                name =
                    if other.section == current.section then
                        other.name

                    else
                        sectionShort state other.section ++ " " ++ other.name
            in
            button [ class "mr-3 cursor-pointer text-[#b9bcff] underline", onClick (Open id) ] [ text name ]

        Nothing ->
            text ""


leadsTo : State -> Exercise -> List String
leadsTo state item =
    state.data.exercises
        |> List.filter (\other -> List.member item.id other.needs)
        |> List.map .id


overlayView : State -> Html Msg
overlayView state =
    case state.selected |> Maybe.andThen (\id -> Dict.get id state.byId) of
        Nothing ->
            text ""

        Just item ->
            div
                [ class "fixed inset-0 z-40 flex justify-center overflow-y-auto bg-black/70 px-4"
                , onClick Close
                ]
                [ div
                    [ class "my-10 h-fit w-full max-w-3xl rounded-xl border border-[#4a4a58] bg-[#26262e] p-6 shadow-2xl"
                    , stopPropagationOn "click" (D.succeed ( Ignore, True ))
                    ]
                    (overlayHeader state item
                        :: List.concat (List.map2 (entryView state) item.entries item.labels)
                    )
                ]


overlayHeader : State -> Exercise -> Html Msg
overlayHeader state item =
    div [ class "mb-4 border-b border-[#4a4a58] pb-4" ]
        [ div [ class "flex items-start justify-between gap-4" ]
            [ div []
                [ p [ class "text-xs text-[#a8a8b8]" ] [ text ("Step " ++ String.fromInt item.step ++ ", " ++ sectionTitle state item.section) ]
                , h2 [ class "text-xl font-bold" ] [ text (item.name ++ ": " ++ item.title) ]
                ]
            , button [ class buttonClass, onClick Close ] [ text "Close" ]
            ]
        , p [ class "mt-2" ] [ Html.b [] [ text (kindLabel item.kind) ], text (". Lecture: " ++ item.lecture) ]
        , linkList state "Solve first" item.needs item
        , linkList state "Leads to" (leadsTo state item) item
        , if item.missing == "" then
            text ""

          else
            p [ class "my-1 text-[#ffb38a]" ] [ text ("Missing from the lectures: " ++ item.missing) ]
        , label [ class "mt-2 inline-flex cursor-pointer items-center gap-2" ]
            [ input
                [ type_ "checkbox"
                , checked (Set.member item.id state.done)
                , class "h-4 w-4 accent-[#5fd08a]"
                , stopPropagationOn "click" (D.succeed ( DoneToggle item.id, True ))
                ]
                []
            , text "Solved"
            ]
        ]


entryView : State -> Int -> String -> List (Html Msg)
entryView state index heading =
    case Array.get index state.data.entries of
        Nothing ->
            []

        Just entry ->
            let
                hintKey =
                    String.fromInt index ++ ":hint"

                solutionKey =
                    String.fromInt index ++ ":solution"

                shown key =
                    Set.member key state.revealed
            in
            [ div [ class "mt-4" ]
                [ p [ class "mb-1 text-sm font-bold text-[#b9bcff]" ] [ text heading ]
                , div [ class "rounded-lg bg-[#1f1f26] p-4" ] (Render.blocks entry.statement)
                , div [ class "mt-3 flex gap-3" ]
                    [ button [ class buttonClass, onClick (Reveal hintKey) ]
                        [ text
                            (if shown hintKey then
                                "Hide hint"

                             else
                                "Show hint"
                            )
                        ]
                    , button [ class buttonClass, onClick (Reveal solutionKey) ]
                        [ text
                            (if shown solutionKey then
                                "Hide solution"

                             else
                                "Show solution"
                            )
                        ]
                    ]
                , if shown hintKey then
                    div [ class "mt-3 rounded-lg border border-[#7a6a2a] bg-[#2e2a1c] p-4" ]
                        (p [ class "mb-1 text-sm font-bold text-[#f0d27a]" ] [ text "Hint" ] :: Render.blocks entry.hint)

                  else
                    text ""
                , if shown solutionKey then
                    div [ class "mt-3 rounded-lg border border-[#2f6f4f] bg-[#1c2e25] p-4" ]
                        (p [ class "mb-1 text-sm font-bold text-[#8fe0b0]" ] [ text "Solution" ] :: Render.blocks entry.solution)

                  else
                    text ""
                ]
            ]


exportView : State -> Html Msg
exportView state =
    if state.exportOpen then
        modal ExportClose
            [ h2 [ class "mb-2 text-lg font-bold" ] [ text "Export progress" ]
            , p [ class "mb-2 text-sm" ] [ text "Paste this text to Claude to store your progress in the repository." ]
            , textarea
                [ readonly True
                , rows 10
                , value (exportText state)
                , class "w-full rounded-md border border-[#4a4a58] bg-[#1c1c20] p-2 font-mono text-sm"
                ]
                []
            , div [ class "mt-3 flex items-center gap-3" ]
                [ button [ class buttonClass, onClick Copy ] [ text "Copy to clipboard" ]
                , button [ class buttonClass, onClick ExportClose ] [ text "Close" ]
                , span [ class "text-sm" ]
                    [ text
                        (case state.copied of
                            Just True ->
                                "Copied."

                            Just False ->
                                "Copying was blocked: select the text and copy it."

                            Nothing ->
                                if Set.isEmpty state.done then
                                    "Nothing is marked as solved yet."

                                else
                                    ""
                        )
                    ]
                ]
            ]

    else
        text ""


resetView : State -> Html Msg
resetView state =
    if state.resetAsk then
        modal ResetCancel
            [ h2 [ class "mb-2 text-lg font-bold" ] [ text "Reset to repository" ]
            , p [ class "mb-3 text-sm" ] [ text "Replace your ticks in this browser with the progress stored in the repository?" ]
            , div [ class "flex gap-3" ]
                [ button [ class buttonClass, onClick ResetConfirm ] [ text "Replace my ticks" ]
                , button [ class buttonClass, onClick ResetCancel ] [ text "Keep my ticks" ]
                ]
            ]

    else
        text ""


modal : Msg -> List (Html Msg) -> Html Msg
modal closing content =
    div [ class "fixed inset-0 z-50 flex items-center justify-center bg-black/70 px-4", onClick closing ]
        [ div
            [ class "w-full max-w-lg rounded-xl border border-[#4a4a58] bg-[#26262e] p-5 shadow-2xl"
            , stopPropagationOn "click" (D.succeed ( Ignore, True ))
            ]
            content
        ]
