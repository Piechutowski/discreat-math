port module Main exposing (main)

import Array exposing (Array)
import Browser
import Browser.Dom
import Browser.Events
import Data exposing (Data, Edge, Entry, Exercise, NodeBox, Section, Topic)
import Dict exposing (Dict)
import Html exposing (Html, button, div, h1, h2, input, label, li, p, span, text, textarea, ul)
import Html.Attributes exposing (checked, class, id, readonly, rows, style, type_, value)
import Html.Events exposing (onClick, onMouseEnter, onMouseLeave, stopPropagationOn)
import Json.Decode as D
import Render
import Set exposing (Set)
import Solver
import Svg
import Svg.Attributes as SvgA
import Task
import Texts exposing (Language(..), Texts)


port progressSave : String -> Cmd msg


port languageSave : String -> Cmd msg


port textCopy : String -> Cmd msg


port textCopied : (Bool -> msg) -> Sub msg


type Model
    = Failed String
    | Ready State


type alias State =
    { data : Data
    , byId : Dict String Exercise
    , done : Set String
    , language : Language
    , hovered : Maybe String
    , selected : Maybe String
    , revealed : Set String
    , exportOpen : Bool
    , resetAsk : Bool
    , copied : Maybe Bool
    , theorySection : Maybe Int
    , theoryOpen : Set Int
    , solverOpen : Bool
    , solver : Solver.State
    }


type Msg
    = Hover (Maybe String)
    | Open String
    | Close
    | Reveal String
    | DoneToggle String
    | LanguageSet Language
    | ExportOpen
    | ExportClose
    | Copy
    | Copied Bool
    | ResetAsk
    | ResetConfirm
    | ResetCancel
    | KeyPressed String
    | TheoryShow Int
    | TheoryClose
    | TopicToggle Int
    | TopicsSet (Set Int)
    | SolverOpen
    | SolverClose
    | SolverReset
    | SolverGot Solver.Msg
    | Ignore


type alias Flags =
    { data : Data
    , saved : Maybe String
    , opening : String
    , language : String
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
            ( Ready (stateNew flags), Cmd.none )


stateNew : Flags -> State
stateNew flags =
    let
        byId =
            Dict.fromList (List.map (\item -> ( item.id, item )) flags.data.exercises)

        done =
            case flags.saved of
                Just saved ->
                    String.words saved |> List.filter (\id -> Dict.member id byId) |> Set.fromList

                Nothing ->
                    repositoryDone flags.data

        ( openId, revealAll ) =
            case String.split "/" (String.dropLeft 1 flags.opening) of
                [ id ] ->
                    ( id, False )

                [ id, "solution" ] ->
                    ( id, True )

                _ ->
                    ( "", False )

        theoryOpening =
            case String.split "/" (String.dropLeft 1 flags.opening) of
                [ "theory", index ] ->
                    String.toInt index

                _ ->
                    Nothing

        revealed =
            if revealAll then
                Dict.get openId byId
                    |> Maybe.map .entries
                    |> Maybe.withDefault []
                    |> List.concatMap (\index -> [ String.fromInt index ++ ":hint", String.fromInt index ++ ":solution" ])
                    |> (++)
                        (Dict.get openId byId
                            |> Maybe.map .topics
                            |> Maybe.withDefault []
                            |> List.map (\index -> "topic:" ++ String.fromInt index)
                        )
                    |> Set.fromList

            else
                Set.empty
    in
    { data = flags.data
    , byId = byId
    , done = done
    , language = Texts.fromCode flags.language
    , hovered = Nothing
    , selected = Dict.get openId byId |> Maybe.map .id
    , revealed = revealed
    , exportOpen = False
    , resetAsk = False
    , copied = Nothing
    , theorySection = theoryOpening
    , theoryOpen =
        case theoryOpening of
            Just index ->
                flags.data.topics
                    |> Array.toIndexedList
                    |> List.filter (\( _, found ) -> found.section == index)
                    |> List.map Tuple.first
                    |> Set.fromList

            Nothing ->
                Set.empty
    , solverOpen = flags.opening == "#solver"
    , solver = Solver.new
    }


repositoryDone : Data -> Set String
repositoryDone data =
    data.exercises |> List.filter .done |> List.map .id |> Set.fromList


flagsDecoder : D.Decoder Flags
flagsDecoder =
    D.map4 Flags
        (D.field "data" Data.decoder)
        (D.field "saved" (D.nullable D.string))
        (D.field "opening" D.string)
        (D.field "language" D.string)


subscriptions : Model -> Sub Msg
subscriptions _ =
    Sub.batch
        [ textCopied Copied
        , Browser.Events.onKeyDown keyDecoder
        ]


keyDecoder : D.Decoder Msg
keyDecoder =
    D.map4
        (\key modified tag editable ->
            if modified || editable || tag == "INPUT" || tag == "TEXTAREA" then
                KeyPressed (if key == "Escape" then key else "")

            else
                KeyPressed key
        )
        (D.field "key" D.string)
        (D.map3 (\ctrl meta alt -> ctrl || meta || alt)
            (D.field "ctrlKey" D.bool)
            (D.field "metaKey" D.bool)
            (D.field "altKey" D.bool)
        )
        (D.oneOf [ D.at [ "target", "tagName" ] D.string, D.succeed "" ])
        (D.oneOf [ D.at [ "target", "isContentEditable" ] D.bool, D.succeed False ])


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

        LanguageSet language ->
            ( { state | language = language }, languageSave (Texts.toCode language) )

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
                    repositoryDone state.data
            in
            ( { state | done = repository, resetAsk = False }
            , progressSave (String.join " " (doneIds state.data repository))
            )

        KeyPressed key ->
            if key == "Escape" then
                ( { state
                    | selected = Nothing
                    , exportOpen = False
                    , resetAsk = False
                    , theorySection = Nothing
                    , solverOpen = state.solverOpen && state.selected /= Nothing
                  }
                , Cmd.none
                )

            else if key == "l" || key == "L" then
                updateState (LanguageSet (languageOther state.language)) state

            else if state.solverOpen && state.selected == Nothing then
                case Solver.keyMsg state.solver key of
                    Just inner ->
                        updateState (SolverGot inner) state

                    Nothing ->
                        ( state, Cmd.none )

            else
                ( state, Cmd.none )

        TheoryShow index ->
            ( { state | theorySection = Just index, theoryOpen = Set.empty }, Cmd.none )

        TheoryClose ->
            ( { state | theorySection = Nothing }, Cmd.none )

        TopicToggle index ->
            if Set.member index state.theoryOpen then
                ( { state | theoryOpen = Set.remove index state.theoryOpen }, Cmd.none )

            else
                ( { state | theoryOpen = Set.insert index state.theoryOpen }, Cmd.none )

        TopicsSet open ->
            ( { state | theoryOpen = open }, Cmd.none )

        SolverOpen ->
            ( { state | solverOpen = True }, Cmd.none )

        SolverClose ->
            ( { state | solverOpen = False }, Cmd.none )

        SolverReset ->
            ( { state | solver = Solver.new }, solverScroll )

        SolverGot inner ->
            let
                solver =
                    Solver.update inner state.solver
            in
            ( { state | solver = solver }
            , if solver.path == state.solver.path then
                Cmd.none

              else
                solverScroll
            )

        Ignore ->
            ( state, Cmd.none )


solverPanel : String
solverPanel =
    "solver-panel"


solverScroll : Cmd Msg
solverScroll =
    Task.attempt (\_ -> Ignore) (Browser.Dom.setViewportOf solverPanel 0 0)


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


words : State -> Texts
words state =
    Texts.texts state.language


inPolish : State -> Bool
inPolish state =
    state.language == Polish


exerciseName : State -> Exercise -> String
exerciseName state item =
    if inPolish state then
        item.namePl

    else
        item.name


exerciseTitle : State -> Exercise -> String
exerciseTitle state item =
    if inPolish state then
        item.titlePl

    else
        item.title


exerciseMissing : State -> Exercise -> String
exerciseMissing state item =
    if inPolish state then
        item.missingPl

    else
        item.missing


exerciseLabels : State -> Exercise -> List String
exerciseLabels state item =
    if inPolish state then
        item.labelsPl

    else
        item.labels


entries : State -> Array Entry
entries state =
    if inPolish state then
        state.data.entriesPl

    else
        state.data.entries


sectionAt : State -> Int -> Maybe Section
sectionAt state index =
    state.data.sections |> List.drop index |> List.head


sectionShort : State -> Int -> String
sectionShort state index =
    case sectionAt state index of
        Just section ->
            if inPolish state then
                section.shortPl

            else
                section.short

        Nothing ->
            ""


sectionTitle : State -> Section -> String
sectionTitle state section =
    if inPolish state then
        section.titlePl

    else
        section.title


view : Model -> Html Msg
view model =
    case model of
        Failed error ->
            div [ class "p-8 text-red-300 font-mono whitespace-pre-wrap" ] [ text error ]

        Ready state ->
            div [ class "min-h-screen bg-[#1c1c20] px-10 pt-8 pb-28 font-sans text-[#e4e4ee]" ]
                (introView state
                    :: List.indexedMap (sectionView state) state.data.sections
                    ++ [ toolbarView state, solverView state, overlayView state, theoryView state, exportView state, resetView state ]
                )


introView : State -> Html Msg
introView state =
    let
        t =
            words state

        stages =
            if inPolish state then
                state.data.stagesPl

            else
                state.data.stages
    in
    div [ class "max-w-5xl" ]
        [ h1 [ class "mb-3 text-3xl font-bold" ] [ text t.title ]
        , p [ class "leading-relaxed" ] [ text t.intro ]
        , ul [ class "my-3 list-disc space-y-1 pl-6 leading-relaxed" ]
            [ li [] [ Html.b [] [ text t.hover ], text t.hoverText ]
            , li [] [ Html.b [] [ text t.click ], text t.clickText ]
            , li [] [ Html.b [] [ text t.tick ], text t.tickText ]
            , li [] [ Html.b [] [ text t.export ], text t.exportText ]
            , li [] [ Html.b [] [ text t.press ], text t.pressText ]
            , li [] [ Html.b [] [ text t.solver ], text t.solverText ]
            ]
        , div [ class "my-4 flex flex-wrap gap-4 text-sm" ]
            [ chip "bg-[#4c4f8c]" (t.legendLecture ++ countAt 0 state.data.counts)
            , chip "bg-[#2c6b5d]" (t.legendMixed ++ countAt 1 state.data.counts)
            , chip "bg-[#8a4a2a]" (t.legendOutside ++ countAt 2 state.data.counts)
            , chip "border-2 border-dashed border-[#8a8aa0]" t.legendExternal
            ]
        , p [ class "mt-4" ] [ text t.order ]
        , ul [ class "my-2 list-disc space-y-1 pl-6" ] (List.map (\line -> li [] [ text line ]) stages)
        ]


chip : String -> String -> Html Msg
chip classes content =
    span [ class ("rounded-lg px-3 py-1.5 " ++ classes) ] [ text content ]


countAt : Int -> List Int -> String
countAt index counts =
    counts |> List.drop index |> List.head |> Maybe.withDefault 0 |> String.fromInt


countValue : Int -> List Int -> Int
countValue index counts =
    counts |> List.drop index |> List.head |> Maybe.withDefault 0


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


sectionTopics : State -> Int -> List ( Int, Topic )
sectionTopics state index =
    state.data.topics
        |> Array.toIndexedList
        |> List.filter (\( _, found ) -> found.section == index)


sectionView : State -> Int -> Section -> Html Msg
sectionView state index section =
    let
        focus =
            focusSets state

        t =
            words state
    in
    div [ class "mt-12" ]
        [ div [ class "mb-2 flex items-center gap-4" ]
            [ h2 [ class "text-2xl font-bold text-[#b9bcff]" ] [ text (sectionTitle state section) ]
            , if List.isEmpty (sectionTopics state index) then
                text ""

              else
                button [ class buttonClass, onClick (TheoryShow index) ] [ text t.theory ]
            , if Just index == solverSection state then
                button [ class buttonClass, onClick SolverOpen ] [ text t.solver ]

              else
                text ""
            ]
        , p [ class "mb-3" ]
            [ text (t.countsLine (countValue 0 section.counts) (countValue 1 section.counts) (countValue 2 section.counts)) ]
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


edgeView : Data -> Maybe ( Set String, Set String, String ) -> Array NodeBox -> Edge -> Svg.Svg Msg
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
                        sectionShort state item.section ++ " " ++ exerciseName state item

                    else
                        exerciseName state item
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
                , span [ class "px-2 text-center text-[11px]" ] [ text (exerciseTitle state item) ]
                ]


kindLabel : State -> Int -> String
kindLabel state kind =
    (words state).kinds |> List.drop kind |> List.head |> Maybe.withDefault ""


toolbarView : State -> Html Msg
toolbarView state =
    let
        t =
            words state
    in
    div [ class "fixed bottom-4 right-5 z-30 flex items-center gap-3 rounded-lg border border-[#4a4a58] bg-[#2a2a33] px-3 py-2 text-sm" ]
        [ span [] [ text (t.done (Set.size state.done) (List.length state.data.exercises)) ]
        , button [ class buttonClass, onClick SolverOpen ] [ text t.solver ]
        , button [ class buttonClass, onClick ExportOpen ] [ text t.export ]
        , button [ class buttonClass, onClick ResetAsk ] [ text t.reset ]
        , languageSwitch state
        ]


languageOther : Language -> Language
languageOther language =
    case language of
        English ->
            Polish

        Polish ->
            English


languageSwitch : State -> Html Msg
languageSwitch state =
    div
        [ class "flex shrink-0 overflow-hidden rounded-md border border-[#7477c4] text-sm"
        , Html.Attributes.title (words state).languageKey
        ]
        [ languageButton state English "EN"
        , languageButton state Polish "PL"
        ]


languageButton : State -> Language -> String -> Html Msg
languageButton state language caption =
    button
        [ class
            (if state.language == language then
                "cursor-pointer bg-[#7477c4] px-2.5 py-1 font-bold text-white"

             else
                "cursor-pointer bg-[#2a2a33] px-2.5 py-1 text-[#c8c8d6] hover:bg-[#3a3a48]"
            )
        , onClick (LanguageSet language)
        ]
        [ text caption ]


buttonClass : String
buttonClass =
    "cursor-pointer rounded-md border border-[#7477c4] bg-[#4c4f8c] px-3 py-1 text-sm text-white hover:bg-[#5d60a8]"


linkList : State -> String -> List String -> Exercise -> Html Msg
linkList state heading ids item =
    p [ class "my-1" ]
        (Html.b [] [ text (heading ++ ": ") ]
            :: (if List.isEmpty ids then
                    [ text (words state).nothing ]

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
                        exerciseName state other

                    else
                        sectionShort state other.section ++ " " ++ exerciseName state other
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
                    [ class "my-10 h-fit w-full max-w-[57.6rem] rounded-xl border border-[#4a4a58] bg-[#26262e] p-6 shadow-2xl"
                    , stopPropagationOn "click" (D.succeed ( Ignore, True ))
                    ]
                    (overlayHeader state item
                        :: neededView state item
                        :: List.concat (List.map2 (entryView state) item.entries (exerciseLabels state item))
                    )
                ]


overlayHeader : State -> Exercise -> Html Msg
overlayHeader state item =
    let
        t =
            words state

        missing =
            exerciseMissing state item

        section =
            sectionAt state item.section |> Maybe.map (sectionTitle state) |> Maybe.withDefault ""
    in
    div [ class "mb-4 border-b border-[#4a4a58] pb-4" ]
        [ div [ class "flex items-start justify-between gap-4" ]
            [ div []
                [ p [ class "text-xs text-[#a8a8b8]" ] [ text (t.step ++ String.fromInt item.step ++ ", " ++ section) ]
                , h2 [ class "text-xl font-bold" ] [ text (exerciseName state item ++ ": " ++ exerciseTitle state item) ]
                ]
            , div [ class "flex shrink-0 items-center gap-2" ]
                [ languageSwitch state
                , button [ class buttonClass, onClick Close ] [ text t.close ]
                ]
            ]
        , p [ class "mt-2" ] [ Html.b [] [ text (kindLabel state item.kind) ], text (". " ++ t.lecture ++ item.lecture) ]
        , linkList state t.solveFirst item.needs item
        , linkList state t.leadsTo (leadsTo state item) item
        , if missing == "" then
            text ""

          else
            p [ class "my-1 text-[#ffb38a]" ] [ text (t.missing ++ missing) ]
        , label [ class "mt-2 inline-flex cursor-pointer items-center gap-2" ]
            [ input
                [ type_ "checkbox"
                , checked (Set.member item.id state.done)
                , class "h-4 w-4 accent-[#5fd08a]"
                , stopPropagationOn "click" (D.succeed ( DoneToggle item.id, True ))
                ]
                []
            , text t.solved
            ]
        ]


entryView : State -> Int -> String -> List (Html Msg)
entryView state index heading =
    case Array.get index (entries state) of
        Nothing ->
            []

        Just entry ->
            let
                t =
                    words state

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
                                t.hideHint

                             else
                                t.showHint
                            )
                        ]
                    , button [ class buttonClass, onClick (Reveal solutionKey) ]
                        [ text
                            (if shown solutionKey then
                                t.hideSolution

                             else
                                t.showSolution
                            )
                        ]
                    ]
                , if shown hintKey then
                    div [ class "mt-3 rounded-lg border border-[#7a6a2a] bg-[#2e2a1c] p-4" ]
                        (p [ class "mb-1 text-sm font-bold text-[#f0d27a]" ] [ text t.hint ] :: Render.blocks entry.hint)

                  else
                    text ""
                , if shown solutionKey then
                    div [ class "mt-3 rounded-lg border border-[#2f6f4f] bg-[#1c2e25] p-4" ]
                        (p [ class "mb-1 text-sm font-bold text-[#8fe0b0]" ] [ text t.solution ] :: Render.blocks entry.solution)

                  else
                    text ""
                ]
            ]


solverSection : State -> Maybe Int
solverSection state =
    Dict.get "comb.p1abc" state.byId |> Maybe.map .section


solverConfig : State -> Solver.Config Msg
solverConfig state =
    { polish = inPolish state
    , exerciseName = \found -> Dict.get found state.byId |> Maybe.map (solverName state)
    , exerciseOpen = Open
    , wrap = SolverGot
    }


solverName : State -> Exercise -> String
solverName state item =
    if Just item.section == solverSection state then
        exerciseName state item

    else
        sectionShort state item.section ++ " " ++ exerciseName state item


solverView : State -> Html Msg
solverView state =
    let
        t =
            words state
    in
    if state.solverOpen then
        div
            [ id solverPanel
            , class "fixed inset-0 z-40 flex justify-center overflow-y-auto bg-black/70 px-4"
            , onClick SolverClose
            ]
            [ div
                [ class "my-10 h-fit w-full max-w-3xl rounded-xl border border-[#4a4a58] bg-[#26262e] p-6 shadow-2xl"
                , stopPropagationOn "click" (D.succeed ( Ignore, True ))
                ]
                [ div [ class "mb-4 flex flex-wrap items-center justify-between gap-3 border-b border-[#4a4a58] pb-4" ]
                    [ h2 [ class "text-lg font-bold text-[#b9bcff]" ] [ text t.solverTitle ]
                    , div [ class "flex shrink-0 items-center gap-2" ]
                        [ languageSwitch state
                        , button [ class buttonClass, onClick SolverReset ] [ text t.solverReset ]
                        , button [ class buttonClass, onClick SolverClose ] [ text t.close ]
                        ]
                    ]
                , Solver.view (solverConfig state) state.solver
                ]
            ]

    else
        text ""


topicTitle : State -> Topic -> String
topicTitle state found =
    if inPolish state then
        found.titlePl

    else
        found.title


topicBody : State -> Topic -> List (Html Msg)
topicBody state found =
    if inPolish state then
        Render.blocks found.bodyPl

    else
        Render.blocks found.body


topicBox : State -> Topic -> Html Msg
topicBox state found =
    div [ class "mt-2 rounded-lg border border-[#3f4a7a] bg-[#1e2233] p-4" ]
        (p [ class "mb-1 text-sm font-bold text-[#b9bcff]" ] [ text (topicTitle state found) ] :: topicBody state found)


neededView : State -> Exercise -> Html Msg
neededView state item =
    let
        t =
            words state

        key index =
            "topic:" ++ String.fromInt index

        found =
            List.filterMap (\index -> Array.get index state.data.topics |> Maybe.map (Tuple.pair index)) item.topics

        chipClass index =
            if Set.member (key index) state.revealed then
                "cursor-pointer rounded-md border border-[#7477c4] bg-[#7477c4] px-2.5 py-1 text-sm text-white"

            else
                "cursor-pointer rounded-md border border-[#7477c4] bg-transparent px-2.5 py-1 text-sm text-[#d5d7ff] hover:bg-[#33334a]"
    in
    div [ class "mb-2" ]
        (div [ class "flex flex-wrap items-center gap-2" ]
            (Html.b [ class "mr-1" ] [ text (t.theoryNeeded ++ ":") ]
                :: List.map
                    (\( index, topic ) ->
                        button [ class (chipClass index), onClick (Reveal (key index)) ] [ text (topicTitle state topic) ]
                    )
                    found
            )
            :: List.filterMap
                (\( index, topic ) ->
                    if Set.member (key index) state.revealed then
                        Just (topicBox state topic)

                    else
                        Nothing
                )
                found
        )


theoryView : State -> Html Msg
theoryView state =
    case state.theorySection |> Maybe.andThen (\index -> sectionAt state index |> Maybe.map (Tuple.pair index)) of
        Nothing ->
            text ""

        Just ( index, section ) ->
            let
                t =
                    words state

                topics =
                    sectionTopics state index

                allIndexes =
                    Set.fromList (List.map Tuple.first topics)
            in
            div [ class "fixed inset-0 z-40 flex justify-center overflow-y-auto bg-black/70 px-4", onClick TheoryClose ]
                [ div
                    [ class "my-10 h-fit w-full max-w-[57.6rem] rounded-xl border border-[#4a4a58] bg-[#26262e] p-6 shadow-2xl"
                    , stopPropagationOn "click" (D.succeed ( Ignore, True ))
                    ]
                    (div [ class "mb-4 flex items-start justify-between gap-4 border-b border-[#4a4a58] pb-4" ]
                        [ h2 [ class "text-xl font-bold" ] [ text (t.theoryOf ++ sectionTitle state section) ]
                        , div [ class "flex shrink-0 items-center gap-2" ]
                            [ languageSwitch state
                            , button [ class buttonClass, onClick (TopicsSet allIndexes) ] [ text t.showAll ]
                            , button [ class buttonClass, onClick (TopicsSet Set.empty) ] [ text t.hideAll ]
                            , button [ class buttonClass, onClick TheoryClose ] [ text t.close ]
                            ]
                        ]
                        :: List.map (theoryTopicView state) topics
                    )
                ]


theoryTopicView : State -> ( Int, Topic ) -> Html Msg
theoryTopicView state ( index, found ) =
    let
        open =
            Set.member index state.theoryOpen
    in
    div [ class "mb-2" ]
        [ button
            [ class "flex w-full cursor-pointer items-center justify-between rounded-lg bg-[#1f1f26] px-4 py-2 text-left font-bold hover:bg-[#2b2b36]"
            , onClick (TopicToggle index)
            ]
            [ span [] [ text (topicTitle state found) ]
            , span [ class "text-[#a8a8b8]" ]
                [ text
                    (if open then
                        "−"

                     else
                        "+"
                    )
                ]
            ]
        , if open then
            div [ class "px-4 pt-2 pb-3" ] (topicBody state found)

          else
            text ""
        ]


exportView : State -> Html Msg
exportView state =
    let
        t =
            words state
    in
    if state.exportOpen then
        modal ExportClose
            [ h2 [ class "mb-2 text-lg font-bold" ] [ text t.exportTitle ]
            , p [ class "mb-2 text-sm" ] [ text t.exportNote ]
            , textarea
                [ readonly True
                , rows 10
                , value (exportText state)
                , class "w-full rounded-md border border-[#4a4a58] bg-[#1c1c20] p-2 font-mono text-sm"
                ]
                []
            , div [ class "mt-3 flex items-center gap-3" ]
                [ button [ class buttonClass, onClick Copy ] [ text t.copy ]
                , button [ class buttonClass, onClick ExportClose ] [ text t.close ]
                , span [ class "text-sm" ]
                    [ text
                        (case state.copied of
                            Just True ->
                                t.copied

                            Just False ->
                                t.copyBlocked

                            Nothing ->
                                if Set.isEmpty state.done then
                                    t.nothingSolved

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
    let
        t =
            words state
    in
    if state.resetAsk then
        modal ResetCancel
            [ h2 [ class "mb-2 text-lg font-bold" ] [ text t.reset ]
            , p [ class "mb-3 text-sm" ] [ text t.resetQuestion ]
            , div [ class "flex gap-3" ]
                [ button [ class buttonClass, onClick ResetConfirm ] [ text t.resetYes ]
                , button [ class buttonClass, onClick ResetCancel ] [ text t.resetNo ]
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
