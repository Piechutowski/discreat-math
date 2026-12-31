module Big exposing (Big, add, divide, divisorMax, fromInt, multiply, scale, subtract, toString)


type Big
    = Big (List Int)


limbBase : Int
limbBase =
    10000


divisorMax : Int
divisorMax =
    100000


fromInt : Int -> Big
fromInt value =
    Big (limbsOf value [])


limbsOf : Int -> List Int -> List Int
limbsOf value done =
    if value <= 0 then
        List.reverse done

    else
        let
            limb =
                modBy limbBase value
        in
        limbsOf (round (toFloat (value - limb) / toFloat limbBase)) (limb :: done)


trimmed : List Int -> Big
trimmed reversed =
    case reversed of
        0 :: rest ->
            trimmed rest

        _ ->
            Big (List.reverse reversed)


add : Big -> Big -> Big
add (Big first) (Big second) =
    addLimbs first second 0 []


addLimbs : List Int -> List Int -> Int -> List Int -> Big
addLimbs first second carry done =
    if List.isEmpty first && List.isEmpty second then
        trimmed (carry :: done)

    else
        let
            total =
                head first + head second + carry
        in
        addLimbs (List.drop 1 first) (List.drop 1 second) (total // limbBase) (modBy limbBase total :: done)


head : List Int -> Int
head limbs =
    Maybe.withDefault 0 (List.head limbs)


subtract : Big -> Big -> Maybe Big
subtract (Big first) (Big second) =
    subtractLimbs first second 0 []


subtractLimbs : List Int -> List Int -> Int -> List Int -> Maybe Big
subtractLimbs first second borrow done =
    if List.isEmpty first && List.isEmpty second then
        if borrow == 0 then
            Just (trimmed done)

        else
            Nothing

    else
        let
            difference =
                head first - head second - borrow
        in
        if difference < 0 then
            subtractLimbs (List.drop 1 first) (List.drop 1 second) 1 (difference + limbBase :: done)

        else
            subtractLimbs (List.drop 1 first) (List.drop 1 second) 0 (difference :: done)


scale : Int -> Big -> Big
scale factor (Big limbs) =
    let
        ( carried, reversed ) =
            List.foldl
                (\limb ( carry, done ) ->
                    let
                        total =
                            limb * factor + carry
                    in
                    ( total // limbBase, modBy limbBase total :: done )
                )
                ( 0, [] )
                limbs
    in
    trimmed (List.reverse (limbsOf carried []) ++ reversed)


multiply : Big -> Big -> Big
multiply first (Big limbs) =
    List.foldr (\limb (Big total) -> add (scale limb first) (Big (0 :: total))) (Big []) limbs


divide : Int -> Big -> Maybe Big
divide divisor (Big limbs) =
    if divisor < 1 || divisor > divisorMax then
        Nothing

    else
        let
            ( quotient, remainder ) =
                List.foldr
                    (\limb ( done, rest ) ->
                        let
                            current =
                                rest * limbBase + limb
                        in
                        ( current // divisor :: done, modBy divisor current )
                    )
                    ( [], 0 )
                    limbs
        in
        if remainder == 0 then
            Just (trimmed (List.reverse quotient))

        else
            Nothing


toString : Big -> String
toString (Big limbs) =
    case List.reverse limbs of
        [] ->
            "0"

        first :: rest ->
            digitsGrouped
                (String.fromInt first ++ String.concat (List.map (\limb -> String.padLeft 4 '0' (String.fromInt limb)) rest))


digitsGrouped : String -> String
digitsGrouped digits =
    groupsTake digits []
        |> String.join "\u{00A0}"


groupsTake : String -> List String -> List String
groupsTake digits done =
    if String.length digits <= 3 then
        digits :: done

    else
        groupsTake (String.dropRight 3 digits) (String.right 3 digits :: done)
