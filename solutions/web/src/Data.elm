module Data exposing
    ( Block
    , Data
    , Edge
    , Entry
    , Exercise
    , Figure
    , Inline
    , Label
    , MathData
    , MathNode
    , NodeBox
    , Path
    , Section
    , Topic
    , decoder
    )

import Array exposing (Array)
import Json.Decode as D


type alias Inline =
    { kind : String
    , text : String
    , style : Int
    , color : Int
    , math : Maybe MathData
    }


type alias MathData =
    { display : Bool
    , root : Int
    , nodes : Array MathNode
    }


type alias MathNode =
    { kind : Int
    , cls : Int
    , variant : Int
    , drawn : Int
    , large : Bool
    , level : Int
    , mu : Int
    , color : Int
    , text : String
    , children : List Int
    , first : Int
    , second : Int
    , third : Int
    }


type alias Block =
    { kind : String
    , inlines : List Inline
    , math : Maybe MathData
    , rows : List (List (List Inline))
    , figure : Maybe Figure
    }


type alias Figure =
    { width : Float
    , height : Float
    , paths : List Path
    , labels : List Label
    }


type alias Path =
    { d : String
    , width : Float
    , color : Int
    , fill : Bool
    , strong : Bool
    }


type alias Label =
    { x : Float
    , y : Float
    , shiftX : Int
    , shiftY : Int
    , inlines : List Inline
    }


type alias Entry =
    { title : List Inline
    , statement : List Block
    , hint : List Block
    , solution : List Block
    }


type alias Exercise =
    { id : String
    , step : Int
    , section : Int
    , name : String
    , title : String
    , kind : Int
    , lecture : String
    , needs : List String
    , missing : String
    , up : List String
    , down : List String
    , done : Bool
    , entries : List Int
    , labels : List String
    , namePl : String
    , titlePl : String
    , missingPl : String
    , labelsPl : List String
    , topics : List Int
    }


type alias Topic =
    { section : Int
    , title : String
    , titlePl : String
    , body : List Block
    , bodyPl : List Block
    }


type alias NodeBox =
    { id : String
    , x : Int
    , y : Int
    , external : Bool
    }


type alias Edge =
    { from : Int
    , to : Int
    }


type alias Section =
    { title : String
    , short : String
    , titlePl : String
    , shortPl : String
    , counts : List Int
    , width : Int
    , height : Int
    , nodes : List NodeBox
    , edges : List Edge
    }


type alias Data =
    { exercises : List Exercise
    , entries : Array Entry
    , entriesPl : Array Entry
    , topics : Array Topic
    , sections : List Section
    , stages : List String
    , stagesPl : List String
    , counts : List Int
    , nodeWidth : Int
    , nodeHeight : Int
    }


andMap : D.Decoder a -> D.Decoder (a -> b) -> D.Decoder b
andMap =
    D.map2 (|>)


optional : String -> D.Decoder a -> a -> D.Decoder a
optional name inner fallback =
    D.maybe (D.field name inner) |> D.map (Maybe.withDefault fallback)


decoder : D.Decoder Data
decoder =
    D.succeed Data
        |> andMap (D.field "exercises" (D.list exerciseDecoder))
        |> andMap (D.field "entries" (D.array entryDecoder))
        |> andMap (D.field "entriesPl" (D.array entryDecoder))
        |> andMap (D.field "topics" (D.array topicDecoder))
        |> andMap (D.field "sections" (D.list sectionDecoder))
        |> andMap (D.field "stages" (D.list D.string))
        |> andMap (D.field "stagesPl" (D.list D.string))
        |> andMap (D.field "counts" (D.list D.int))
        |> andMap (D.field "nodeWidth" D.int)
        |> andMap (D.field "nodeHeight" D.int)


exerciseDecoder : D.Decoder Exercise
exerciseDecoder =
    D.succeed Exercise
        |> andMap (D.field "id" D.string)
        |> andMap (D.field "step" D.int)
        |> andMap (D.field "sec" D.int)
        |> andMap (D.field "name" D.string)
        |> andMap (D.field "title" D.string)
        |> andMap (D.field "kind" D.int)
        |> andMap (D.field "lecture" D.string)
        |> andMap (D.field "needs" (D.list D.string))
        |> andMap (D.field "missing" D.string)
        |> andMap (D.field "up" (D.list D.string))
        |> andMap (D.field "down" (D.list D.string))
        |> andMap (D.field "done" D.bool)
        |> andMap (D.field "entries" (D.list D.int))
        |> andMap (D.field "labels" (D.list D.string))
        |> andMap (D.field "namePl" D.string)
        |> andMap (D.field "titlePl" D.string)
        |> andMap (D.field "missingPl" D.string)
        |> andMap (D.field "labelsPl" (D.list D.string))
        |> andMap (D.field "topics" (D.list D.int))


topicDecoder : D.Decoder Topic
topicDecoder =
    D.map5 Topic
        (D.field "sec" D.int)
        (D.field "title" D.string)
        (D.field "titlePl" D.string)
        (D.field "body" (D.list blockDecoder))
        (D.field "bodyPl" (D.list blockDecoder))


sectionDecoder : D.Decoder Section
sectionDecoder =
    D.succeed Section
        |> andMap (D.field "title" D.string)
        |> andMap (D.field "short" D.string)
        |> andMap (D.field "titlePl" D.string)
        |> andMap (D.field "shortPl" D.string)
        |> andMap (D.field "counts" (D.list D.int))
        |> andMap (D.field "width" D.int)
        |> andMap (D.field "height" D.int)
        |> andMap (D.field "nodes" (D.list nodeBoxDecoder))
        |> andMap (D.field "edges" (D.list edgeDecoder))


nodeBoxDecoder : D.Decoder NodeBox
nodeBoxDecoder =
    D.map4 NodeBox
        (D.field "id" D.string)
        (D.field "x" D.int)
        (D.field "y" D.int)
        (D.field "ext" D.bool)


edgeDecoder : D.Decoder Edge
edgeDecoder =
    D.map2 Edge (D.field "f" D.int) (D.field "t" D.int)


entryDecoder : D.Decoder Entry
entryDecoder =
    D.map4 Entry
        (D.field "title" (D.list inlineDecoder))
        (D.field "statement" (D.list blockDecoder))
        (D.field "hint" (D.list blockDecoder))
        (D.field "solution" (D.list blockDecoder))


inlineDecoder : D.Decoder Inline
inlineDecoder =
    D.map5 Inline
        (D.field "k" D.string)
        (optional "s" D.string "")
        (optional "st" D.int 0)
        (optional "c" D.int 0)
        (D.maybe (D.field "m" mathDecoder))


mathDecoder : D.Decoder MathData
mathDecoder =
    D.map3 MathData
        (optional "d" D.bool False)
        (D.field "r" D.int)
        (D.field "n" (D.array mathNodeDecoder))


mathNodeDecoder : D.Decoder MathNode
mathNodeDecoder =
    D.succeed MathNode
        |> andMap (optional "k" D.int 0)
        |> andMap (optional "cl" D.int 0)
        |> andMap (optional "v" D.int 0)
        |> andMap (optional "dr" D.int 0)
        |> andMap (optional "lg" D.bool False)
        |> andMap (optional "lv" D.int 0)
        |> andMap (optional "mu" D.int 0)
        |> andMap (optional "c" D.int 0)
        |> andMap (optional "t" D.string "")
        |> andMap (optional "ch" (D.list D.int) [])
        |> andMap (optional "a" D.int 0)
        |> andMap (optional "b" D.int 0)
        |> andMap (optional "d" D.int 0)


blockDecoder : D.Decoder Block
blockDecoder =
    D.map5 Block
        (D.field "k" D.string)
        (optional "in" (D.list inlineDecoder) [])
        (D.maybe (D.field "m" mathDecoder))
        (optional "rows" (D.list (D.list (D.list inlineDecoder))) [])
        (D.maybe (D.field "fig" figureDecoder))


figureDecoder : D.Decoder Figure
figureDecoder =
    D.map4 Figure
        (D.field "w" D.float)
        (D.field "h" D.float)
        (D.field "paths" (D.list pathDecoder))
        (D.field "labels" (D.list labelDecoder))


pathDecoder : D.Decoder Path
pathDecoder =
    D.map5 Path
        (D.field "d" D.string)
        (D.field "w" D.float)
        (optional "c" D.int 0)
        (optional "f" D.bool False)
        (optional "s" D.bool False)


labelDecoder : D.Decoder Label
labelDecoder =
    D.map5 Label
        (D.field "x" D.float)
        (D.field "y" D.float)
        (D.field "tx" D.int)
        (D.field "ty" D.int)
        (D.field "in" (D.list inlineDecoder))
