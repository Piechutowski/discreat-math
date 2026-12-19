package exercisemap

type jsonData struct {
	Exercises  []jsonExercise `json:"exercises"`
	Entries    []jsonEntry    `json:"entries"`
	EntriesPl  []jsonEntry    `json:"entriesPl"`
	Topics     []jsonTopic    `json:"topics"`
	Sections   []jsonSection  `json:"sections"`
	Stages     []string       `json:"stages"`
	StagesPl   []string       `json:"stagesPl"`
	Counts     [3]int         `json:"counts"`
	NodeWidth  int            `json:"nodeWidth"`
	NodeHeight int            `json:"nodeHeight"`
}

type jsonExercise struct {
	ID        string   `json:"id"`
	Step      int      `json:"step"`
	Section   int      `json:"sec"`
	Name      string   `json:"name"`
	Title     string   `json:"title"`
	Kind      uint8    `json:"kind"`
	Lecture   string   `json:"lecture"`
	Needs     []string `json:"needs"`
	Missing   string   `json:"missing"`
	Up        []string `json:"up"`
	Down      []string `json:"down"`
	Done      bool     `json:"done"`
	Entries   []int    `json:"entries"`
	Labels    []string `json:"labels"`
	NamePl    string   `json:"namePl"`
	TitlePl   string   `json:"titlePl"`
	MissingPl string   `json:"missingPl"`
	LabelsPl  []string `json:"labelsPl"`
	Topics    []int    `json:"topics"`
}

type jsonSection struct {
	Title   string        `json:"title"`
	Short   string        `json:"short"`
	TitlePl string        `json:"titlePl"`
	ShortPl string        `json:"shortPl"`
	Counts  [3]int        `json:"counts"`
	Width   int           `json:"width"`
	Height  int           `json:"height"`
	Nodes   []jsonNodeBox `json:"nodes"`
	Edges   []jsonEdge    `json:"edges"`
}

type jsonNodeBox struct {
	ID       string `json:"id"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	External bool   `json:"ext"`
}

type jsonEdge struct {
	From int `json:"f"`
	To   int `json:"t"`
}
