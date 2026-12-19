package markup

import (
	"errors"
	"fmt"
	"unicode"

	"github.com/Piechutowski/volt/assert"
)

type NodeKind uint8

const (
	NodeAtom NodeKind = iota
	NodeRow
	NodeScripts
	NodeFraction
	NodeBinom
	NodeSqrt
	NodeSpace
	NodeDrawn
)

type Class uint8

const (
	ClassOrd Class = iota
	ClassOp
	ClassBin
	ClassRel
	ClassOpen
	ClassClose
	ClassPunct
)

type Variant uint8

const (
	VariantUpright Variant = iota
	VariantItalic
	VariantBold
)

type Drawn uint8

const (
	DrawnNone Drawn = iota
	DrawnModels
	DrawnFloorLeft
	DrawnFloorRight
	DrawnCeilLeft
	DrawnCeilRight
)

const (
	NodeNone int32 = -1
	LevelMax uint8 = 2

	mathNodeCountMax = 4096
	mathNodesPerStep = 2
	mathDepthMax     = 24
)

type Node struct {
	Kind     NodeKind
	Class    Class
	Variant  Variant
	Drawn    Drawn
	Large    bool
	Level    uint8
	Mu       int8
	Color    Color
	Text     string
	Children []int32
	First    int32
	Second   int32
	Third    int32
}

type Math struct {
	Nodes   []Node
	Display bool
}

func (math Math) Root() int32 {
	assert.That(len(math.Nodes) > 0, "math must have a root")
	root := int32(len(math.Nodes) - 1)
	assert.That(math.Nodes[root].Kind == NodeRow, "the math root must be a row")
	return root
}

type tokenKind uint8

const (
	tokenSkip tokenKind = iota
	tokenRune
	tokenCommand
	tokenText
	tokenOpen
	tokenClose
	tokenSup
	tokenSub
	tokenColor
)

type mathToken struct {
	kind      tokenKind
	value     string
	character rune
}

var (
	errMathBackslash = errors.New("samotny \\ na końcu wzoru")
	errMathTextBrace = errors.New("po \\text musi być {...}")
	errMathColor     = errors.New("po \\textcolor musi być {kolor}{wzór}")
	errMathTooLarge  = errors.New("wzór ma za dużo elementów")
	errMathTooDeep   = errors.New("wzór jest zagnieżdżony za głęboko")
	errMathUnopened  = errors.New("nadmiarowe } we wzorze")
	errMathOpen      = errors.New("niezamknięte { we wzorze")
	errMathDangling  = errors.New("niedokończona konstrukcja na końcu wzoru")
	errMathBrace     = errors.New("oczekiwano { po \\frac, \\binom, \\sqrt lub \\textcolor{kolor}")
	errMathScript    = errors.New("podwójny indeks ^ lub _")
)

func mathTokens(source string) ([]mathToken, error) {
	runes := []rune(source)
	tokens := []mathToken{}
	position := 0
	for step := 0; step < len(runes) && position < len(runes); step++ {
		token, next, err := mathTokenNext(runes, position)
		if err != nil {
			return nil, err
		}
		assert.That(next > position, "each token consumes a rune")
		position = next
		if token.kind != tokenSkip {
			tokens = append(tokens, token)
		}
	}
	assert.That(position == len(runes), "the tokenizer must consume every rune")
	return tokens, nil
}

func mathTokenNext(runes []rune, position int) (mathToken, int, error) {
	assert.That(position < len(runes), "position must be inside the runes")
	character := runes[position]
	switch character {
	case ' ', '\t':
		return mathToken{kind: tokenSkip}, position + 1, nil
	case '{':
		return mathToken{kind: tokenOpen}, position + 1, nil
	case '}':
		return mathToken{kind: tokenClose}, position + 1, nil
	case '^':
		return mathToken{kind: tokenSup}, position + 1, nil
	case '_':
		return mathToken{kind: tokenSub}, position + 1, nil
	case '\\':
		return mathCommandNext(runes, position+1)
	}
	return mathToken{kind: tokenRune, character: character}, position + 1, nil
}

func mathCommandNext(runes []rune, start int) (mathToken, int, error) {
	assert.That(start >= 1, "a command follows a backslash")
	if start >= len(runes) {
		return mathToken{}, 0, errMathBackslash
	}
	if !mathLetter(runes[start]) {
		return mathToken{kind: tokenCommand, value: string(runes[start])}, start + 1, nil
	}
	end := start
	for end = start; end < len(runes) && mathLetter(runes[end]); end++ {
	}
	name := string(runes[start:end])
	switch name {
	case "text":
		return mathBraced(runes, end, tokenText, errMathTextBrace)
	case colorCommand[1:]:
		return mathBraced(runes, end, tokenColor, errMathColor)
	}
	return mathToken{kind: tokenCommand, value: name}, end, nil
}

func mathBraced(runes []rune, start int, kind tokenKind, failure error) (mathToken, int, error) {
	assert.That(kind == tokenText || kind == tokenColor, "only text and colour take a braced argument")
	assert.That(start <= len(runes), "the argument starts inside the runes")
	if start >= len(runes) || runes[start] != '{' {
		return mathToken{}, 0, failure
	}
	for closing := start + 1; closing < len(runes); closing++ {
		if runes[closing] == '}' {
			return mathToken{kind: kind, value: string(runes[start+1 : closing])}, closing + 1, nil
		}
	}
	return mathToken{}, 0, failure
}

func mathLetter(character rune) bool {
	return (character >= 'a' && character <= 'z') || (character >= 'A' && character <= 'Z')
}

type frameKind uint8

const (
	frameNone frameKind = iota
	frameRoot
	frameGroup
	frameSup
	frameSub
	frameFractionTop
	frameFractionBottom
	frameBinomTop
	frameBinomBottom
	frameSqrt
	frameColor
)

type mathFrame struct {
	kind   frameKind
	items  []int32
	level  uint8
	first  int32
	color  Color
	attach frameKind
}

type mathParser struct {
	nodes        []Node
	stack        []mathFrame
	expected     frameKind
	script       frameKind
	carried      int32
	digits       bool
	display      bool
	colorPending Color
	colorScript  frameKind
}

func mathParse(source string, display bool) (Math, error) {
	tokens, err := mathTokens(source)
	if err != nil {
		return Math{}, err
	}
	parser := mathParser{
		stack:    []mathFrame{{kind: frameRoot, first: NodeNone}},
		expected: frameNone,
		script:   frameNone,
		carried:  NodeNone,
		display:  display,
	}
	for _, token := range tokens {
		if err := parser.step(token); err != nil {
			return Math{}, fmt.Errorf("%w (we wzorze %q)", err, source)
		}
	}
	math, err := parser.finish()
	if err != nil {
		return Math{}, fmt.Errorf("%w (we wzorze %q)", err, source)
	}
	return math, nil
}

func (parser *mathParser) step(token mathToken) error {
	assert.That(len(parser.stack) > 0, "the stack always holds the root")
	if len(parser.nodes)+mathNodesPerStep >= mathNodeCountMax {
		return errMathTooLarge
	}
	digit := token.kind == tokenRune && unicode.IsDigit(token.character)
	if !digit {
		parser.digits = false
	}
	if parser.expected != frameNone {
		if token.kind != tokenOpen {
			return errMathBrace
		}
		kind := parser.expected
		parser.expected = frameNone
		return parser.push(kind)
	}
	switch token.kind {
	case tokenOpen:
		kind := frameGroup
		if parser.script != frameNone {
			kind = parser.script
			parser.script = frameNone
		}
		return parser.push(kind)
	case tokenClose:
		return parser.close()
	case tokenSup, tokenSub:
		if parser.script != frameNone {
			return errMathScript
		}
		parser.script = frameSup
		if token.kind == tokenSub {
			parser.script = frameSub
		}
		return nil
	case tokenCommand:
		return parser.command(token.value)
	case tokenText:
		return parser.atomAdd(Node{Kind: NodeAtom, Variant: VariantUpright, Text: token.value})
	case tokenColor:
		return parser.colorOpen(token.value)
	case tokenRune:
		return parser.character(token.character)
	}
	assert.Fail("unknown token kind %d", token.kind)
	return nil
}

func (parser *mathParser) levelOf(kind frameKind) uint8 {
	level := parser.stack[len(parser.stack)-1].level
	assert.That(level <= LevelMax, "levels stay within the maximum")
	deeper := level
	if level < LevelMax {
		deeper = level + 1
	}
	switch kind {
	case frameSup, frameSub:
		return deeper
	case frameFractionTop, frameFractionBottom, frameBinomTop, frameBinomBottom:
		if parser.display && level == 0 {
			return level
		}
		return deeper
	}
	return level
}

func (parser *mathParser) push(kind frameKind) error {
	assert.That(kind != frameNone, "a pushed frame has a kind")
	assert.That(kind != frameRoot, "only the parse creates the root")
	if len(parser.stack) >= mathDepthMax {
		return errMathTooDeep
	}
	frame := mathFrame{kind: kind, level: parser.levelOf(kind), first: NodeNone, attach: frameNone}
	if kind == frameFractionBottom || kind == frameBinomBottom {
		assert.That(parser.carried != NodeNone, "a second part follows a first part")
		frame.first = parser.carried
		parser.carried = NodeNone
	}
	if kind == frameColor {
		assert.That(parser.colorPending != ColorNone, "a colour frame knows its colour")
		frame.color = parser.colorPending
		frame.attach = parser.colorScript
		if frame.attach != frameNone {
			frame.level = parser.levelOf(frame.attach)
		}
		parser.colorPending = ColorNone
		parser.colorScript = frameNone
	}
	parser.stack = append(parser.stack, frame)
	return nil
}

func (parser *mathParser) colorOpen(name string) error {
	color, ok := colorFind(name)
	if !ok {
		return fmt.Errorf("nieznany kolor %q", name)
	}
	assert.That(parser.expected == frameNone, "a colour opens only when nothing else is expected")
	parser.colorPending = color
	parser.colorScript = parser.script
	parser.script = frameNone
	parser.expected = frameColor
	return nil
}

func (parser *mathParser) colorClose(frame mathFrame) error {
	assert.That(frame.kind == frameColor, "only a colour frame closes here")
	assert.That(frame.color > ColorNone && frame.color < ColorCount, "a colour frame has a known colour")
	if frame.attach != frameNone {
		row := parser.nodeAppend(Node{Kind: NodeRow, Level: frame.level, Children: frame.items, First: NodeNone})
		parser.nodes[row].Color = frame.color
		return parser.scriptAttach(frame.attach, row)
	}
	for _, item := range frame.items {
		if parser.nodes[item].Color == ColorNone {
			parser.nodes[item].Color = frame.color
		}
		parser.itemAdd(item)
	}
	return nil
}

func (parser *mathParser) nodeAppend(node Node) int32 {
	assert.That(len(parser.nodes) < mathNodeCountMax, "the node arena must not overflow")
	index := int32(len(parser.nodes))
	parser.nodes = append(parser.nodes, node)
	assert.That(int(index) == len(parser.nodes)-1, "the index names the appended node")
	return index
}

func (parser *mathParser) itemAdd(index int32) {
	assert.That(index >= 0, "an item is a node")
	assert.That(int(index) < len(parser.nodes), "an item exists")
	top := len(parser.stack) - 1
	parser.stack[top].items = append(parser.stack[top].items, index)
}

func (parser *mathParser) atomAdd(node Node) error {
	assert.That(node.Kind == NodeAtom || node.Kind == NodeSpace || node.Kind == NodeDrawn, "only leaves are atoms")
	if parser.script != frameNone {
		node.Level = parser.levelOf(parser.script)
		kind := parser.script
		parser.script = frameNone
		parser.digits = false
		return parser.scriptAttach(kind, parser.nodeAppend(node))
	}
	node.Level = parser.stack[len(parser.stack)-1].level
	parser.itemAdd(parser.nodeAppend(node))
	return nil
}

func (parser *mathParser) scriptAttach(kind frameKind, script int32) error {
	assert.That(kind == frameSup || kind == frameSub, "only scripts attach")
	assert.That(script >= 0, "a script is a node")
	top := len(parser.stack) - 1
	items := parser.stack[top].items
	scripts := Node{
		Kind:   NodeScripts,
		Level:  parser.stack[top].level,
		First:  NodeNone,
		Second: NodeNone,
		Third:  NodeNone,
	}
	replace := false
	if len(items) > 0 {
		last := items[len(items)-1]
		replace = true
		scripts.First = last
		if parser.nodes[last].Kind == NodeScripts && parser.nodes[last].Color == ColorNone {
			scripts = parser.nodes[last]
		}
	}
	if kind == frameSup {
		if scripts.Second != NodeNone {
			return errMathScript
		}
		scripts.Second = script
	} else {
		if scripts.Third != NodeNone {
			return errMathScript
		}
		scripts.Third = script
	}
	index := parser.nodeAppend(scripts)
	if replace {
		parser.stack[top].items[len(items)-1] = index
	} else {
		parser.itemAdd(index)
	}
	return nil
}

func (parser *mathParser) close() error {
	top := len(parser.stack) - 1
	frame := parser.stack[top]
	if frame.kind == frameRoot {
		return errMathUnopened
	}
	if parser.script != frameNone {
		return errMathDangling
	}
	parser.stack = parser.stack[:top]
	if frame.kind == frameColor {
		return parser.colorClose(frame)
	}
	row := parser.nodeAppend(Node{Kind: NodeRow, Level: frame.level, Children: frame.items, First: NodeNone})
	level := parser.stack[len(parser.stack)-1].level
	switch frame.kind {
	case frameGroup:
		parser.itemAdd(row)
	case frameSup, frameSub:
		return parser.scriptAttach(frame.kind, row)
	case frameFractionTop:
		parser.carried = row
		parser.expected = frameFractionBottom
	case frameBinomTop:
		parser.carried = row
		parser.expected = frameBinomBottom
	case frameFractionBottom:
		parser.itemAdd(parser.nodeAppend(Node{Kind: NodeFraction, Level: level, First: frame.first, Second: row}))
	case frameBinomBottom:
		parser.itemAdd(parser.nodeAppend(Node{Kind: NodeBinom, Level: level, First: frame.first, Second: row}))
	case frameSqrt:
		parser.itemAdd(parser.nodeAppend(Node{Kind: NodeSqrt, Level: level, First: row}))
	default:
		assert.Fail("unknown frame kind %d", frame.kind)
	}
	return nil
}

func (parser *mathParser) finish() (Math, error) {
	if len(parser.stack) != 1 {
		return Math{}, errMathOpen
	}
	if parser.expected != frameNone || parser.script != frameNone {
		return Math{}, errMathDangling
	}
	root := parser.stack[0]
	assert.That(root.kind == frameRoot, "the last frame is the root")
	parser.nodeAppend(Node{Kind: NodeRow, Level: 0, Children: root.items, First: NodeNone})
	math := Math{Nodes: parser.nodes, Display: parser.display}
	assert.That(math.Root() == int32(len(math.Nodes)-1), "the root is the last node")
	return math, nil
}

func (parser *mathParser) character(character rune) error {
	if unicode.IsDigit(character) {
		items := parser.stack[len(parser.stack)-1].items
		if parser.digits && parser.script == frameNone && len(items) > 0 {
			last := items[len(items)-1]
			assert.That(parser.nodes[last].Kind == NodeAtom, "a digit run is an atom")
			parser.nodes[last].Text += string(character)
			return nil
		}
		parser.digits = parser.script == frameNone
		return parser.atomAdd(Node{Kind: NodeAtom, Variant: VariantUpright, Text: string(character)})
	}
	if mathLetter(character) {
		return parser.atomAdd(Node{Kind: NodeAtom, Variant: VariantItalic, Text: string(character)})
	}
	spec, ok := characterSymbols[character]
	if !ok {
		spec, ok = runeSymbols[character]
	}
	if !ok {
		return fmt.Errorf("nieznany znak %q we wzorze", character)
	}
	return parser.atomAdd(spec.node())
}

func (parser *mathParser) command(name string) error {
	assert.That(name != "", "a command has a name")
	switch name {
	case "frac":
		parser.expected = frameFractionTop
		return nil
	case "binom":
		parser.expected = frameBinomTop
		return nil
	case "sqrt":
		parser.expected = frameSqrt
		return nil
	}
	if mu, ok := spaceCommands[name]; ok {
		return parser.atomAdd(Node{Kind: NodeSpace, Mu: mu})
	}
	if spec, ok := commandSymbols[name]; ok {
		return parser.atomAdd(spec.node())
	}
	return fmt.Errorf("nieznane polecenie \\%s", name)
}
