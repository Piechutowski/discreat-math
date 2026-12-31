module Texts exposing (Language(..), Texts, fromCode, toCode, texts)


type Language
    = English
    | Polish


type alias Texts =
    { title : String
    , intro : String
    , hover : String
    , hoverText : String
    , click : String
    , clickText : String
    , tick : String
    , tickText : String
    , export : String
    , exportText : String
    , legendLecture : String
    , legendMixed : String
    , legendOutside : String
    , legendExternal : String
    , order : String
    , countsLine : Int -> Int -> Int -> String
    , done : Int -> Int -> String
    , reset : String
    , close : String
    , solveFirst : String
    , leadsTo : String
    , nothing : String
    , missing : String
    , lecture : String
    , solved : String
    , showHint : String
    , hideHint : String
    , showSolution : String
    , hideSolution : String
    , hint : String
    , solution : String
    , step : String
    , exportTitle : String
    , exportNote : String
    , copy : String
    , copied : String
    , copyBlocked : String
    , nothingSolved : String
    , resetQuestion : String
    , resetYes : String
    , resetNo : String
    , kinds : List String
    , theory : String
    , theoryNeeded : String
    , theoryOf : String
    , showAll : String
    , hideAll : String
    , press : String
    , pressText : String
    , languageKey : String
    , solver : String
    , solverText : String
    , solverTitle : String
    , solverReset : String
    }


toCode : Language -> String
toCode language =
    case language of
        English ->
            "en"

        Polish ->
            "pl"


fromCode : String -> Language
fromCode code =
    if code == "pl" then
        Polish

    else
        English


texts : Language -> Texts
texts language =
    case language of
        English ->
            english

        Polish ->
            polish


english : Texts
english =
    { title = "Discrete mathematics: exercise map"
    , intro = "Every exercise of the exercise set and the mock test is one box. A line joins an exercise to an exercise that builds on it: solve the upper one first. The small number in a box is its step in the overall practice order."
    , hover = "Hover"
    , hoverText = " over a box to light up everything it builds on and everything that builds on it."
    , click = "Click"
    , clickText = " a box to open the exercise. Its hint and solution stay hidden until you press their buttons."
    , tick = "Tick"
    , tickText = " the checkbox in a box when you have solved it. Your ticks are saved in this browser."
    , export = "Export progress"
    , exportText = " copies the list of solved exercises, so you can give it to Claude to store it in the repository."
    , legendLecture = "Lecture only: "
    , legendMixed = "Builds on exercises: "
    , legendOutside = "Needs more than the lectures: "
    , legendExternal = "Exercise from another section to solve first"
    , order = "Order of the sections when you follow the steps:"
    , countsLine =
        \lecture mixed outside ->
            "Lecture only: "
                ++ String.fromInt lecture
                ++ ". Builds on exercises: "
                ++ String.fromInt mixed
                ++ ". Needs more than the lectures: "
                ++ String.fromInt outside
                ++ "."
    , done = \count total -> "Done: " ++ String.fromInt count ++ " of " ++ String.fromInt total
    , reset = "Reset to repository"
    , close = "Close"
    , solveFirst = "Solve first"
    , leadsTo = "Leads to"
    , nothing = "nothing"
    , missing = "Missing from the lectures: "
    , lecture = "Lecture: "
    , solved = "Solved"
    , showHint = "Show hint"
    , hideHint = "Hide hint"
    , showSolution = "Show solution"
    , hideSolution = "Hide solution"
    , hint = "Hint"
    , solution = "Solution"
    , step = "Step "
    , exportTitle = "Export progress"
    , exportNote = "Paste this text to Claude to store your progress in the repository."
    , copy = "Copy to clipboard"
    , copied = "Copied."
    , copyBlocked = "Copying was blocked: select the text and copy it."
    , nothingSolved = "Nothing is marked as solved yet."
    , resetQuestion = "Replace your ticks in this browser with the progress stored in the repository?"
    , resetYes = "Replace my ticks"
    , resetNo = "Keep my ticks"
    , kinds = [ "Lecture only", "Builds on exercises", "Needs more than the lectures" ]
    , theory = "Theory"
    , theoryNeeded = "Theory you need"
    , theoryOf = "Theory: "
    , showAll = "Open all"
    , hideAll = "Close all"
    , press = "Press L"
    , pressText = " anywhere, also in an open exercise, to switch between English and Polish. Escape closes a window."
    , languageKey = "Switch the language (key L)"
    , solver = "Solver"
    , solverText = " finds the pattern of a combinatorics question. Click an answer or press its number, Backspace goes back."
    , solverTitle = "Combinatorics solver"
    , solverReset = "Start again"
    }


polish : Texts
polish =
    { title = "Matematyka dyskretna: mapa zadań"
    , intro = "Każde zadanie z zestawu i z kolokwium próbnego to jedno pole. Linia łączy zadanie z zadaniem, które na nim bazuje: najpierw rozwiąż to wyższe. Mała liczba w polu to jego krok w kolejności nauki."
    , hover = "Najedź"
    , hoverText = " na pole, aby podświetlić wszystko, na czym bazuje, i wszystko, co bazuje na nim."
    , click = "Kliknij"
    , clickText = " pole, aby otworzyć zadanie. Podpowiedź i rozwiązanie pozostają ukryte, dopóki nie naciśniesz ich przycisków."
    , tick = "Zaznacz"
    , tickText = " pole wyboru, gdy rozwiążesz zadanie. Zaznaczenia zapisują się w tej przeglądarce."
    , export = "Eksportuj postęp"
    , exportText = " kopiuje listę rozwiązanych zadań, którą możesz przekazać Claude'owi, aby zapisał ją w repozytorium."
    , legendLecture = "Tylko wykład: "
    , legendMixed = "Bazuje na zadaniach: "
    , legendOutside = "Wymaga więcej niż wykład: "
    , legendExternal = "Zadanie z innego działu do rozwiązania wcześniej"
    , order = "Kolejność działów przy nauce krok po kroku:"
    , countsLine =
        \lecture mixed outside ->
            "Tylko wykład: "
                ++ String.fromInt lecture
                ++ ". Bazuje na zadaniach: "
                ++ String.fromInt mixed
                ++ ". Wymaga więcej niż wykład: "
                ++ String.fromInt outside
                ++ "."
    , done = \count total -> "Rozwiązane: " ++ String.fromInt count ++ " z " ++ String.fromInt total
    , reset = "Przywróć z repozytorium"
    , close = "Zamknij"
    , solveFirst = "Najpierw rozwiąż"
    , leadsTo = "Prowadzi do"
    , nothing = "nic"
    , missing = "Brakuje na wykładach: "
    , lecture = "Wykład (strony w angielskich PDF): "
    , solved = "Rozwiązane"
    , showHint = "Pokaż podpowiedź"
    , hideHint = "Ukryj podpowiedź"
    , showSolution = "Pokaż rozwiązanie"
    , hideSolution = "Ukryj rozwiązanie"
    , hint = "Podpowiedź"
    , solution = "Rozwiązanie"
    , step = "Krok "
    , exportTitle = "Eksport postępu"
    , exportNote = "Wklej ten tekst Claude'owi, aby zapisał postęp w repozytorium."
    , copy = "Kopiuj do schowka"
    , copied = "Skopiowano."
    , copyBlocked = "Kopiowanie zablokowane: zaznacz tekst i skopiuj go."
    , nothingSolved = "Nic nie jest jeszcze zaznaczone jako rozwiązane."
    , resetQuestion = "Zastąpić zaznaczenia w tej przeglądarce postępem zapisanym w repozytorium?"
    , resetYes = "Zastąp moje zaznaczenia"
    , resetNo = "Zachowaj moje zaznaczenia"
    , kinds = [ "Tylko wykład", "Bazuje na zadaniach", "Wymaga więcej niż wykład" ]
    , theory = "Teoria"
    , theoryNeeded = "Potrzebna teoria"
    , theoryOf = "Teoria: "
    , showAll = "Otwórz wszystko"
    , hideAll = "Zamknij wszystko"
    , press = "Naciśnij L"
    , pressText = " w dowolnym miejscu, także w otwartym zadaniu, aby przełączyć język między polskim a angielskim. Escape zamyka okno."
    , languageKey = "Zmień język (klawisz L)"
    , solver = "Solver"
    , solverText = " znajduje wzorzec zadania z kombinatoryki. Kliknij odpowiedź lub naciśnij jej numer, Backspace cofa."
    , solverTitle = "Solver zadań z kombinatoryki"
    , solverReset = "Od nowa"
    }
