package markup

import (
	"github.com/Piechutowski/volt/assert"
)

type symbolSpec struct {
	text    string
	class   Class
	variant Variant
	drawn   Drawn
	large   bool
}

func (spec symbolSpec) node() Node {
	assert.That(spec.text != "" || spec.drawn != DrawnNone, "a symbol shows something")
	if spec.drawn != DrawnNone {
		return Node{Kind: NodeDrawn, Class: spec.class, Drawn: spec.drawn, First: NodeNone}
	}
	node := Node{Kind: NodeAtom, Class: spec.class, Variant: spec.variant, Text: spec.text, Large: spec.large}
	node.First = NodeNone
	assert.That(node.Text != "", "an atom has text")
	return node
}

var spaceCommands = map[string]int8{
	",":     3,
	":":     4,
	";":     5,
	"!":     -3,
	" ":     6,
	"quad":  18,
	"qquad": 36,
}

var characterSymbols = map[rune]symbolSpec{
	'+':  {text: "+", class: ClassBin},
	'-':  {text: "−", class: ClassBin},
	'*':  {text: "*", class: ClassOrd},
	'=':  {text: "=", class: ClassRel},
	'<':  {text: "<", class: ClassRel},
	'>':  {text: ">", class: ClassRel},
	':':  {text: ":", class: ClassRel},
	'(':  {text: "(", class: ClassOpen},
	'[':  {text: "[", class: ClassOpen},
	')':  {text: ")", class: ClassClose},
	']':  {text: "]", class: ClassClose},
	'|':  {text: "|", class: ClassOrd},
	'!':  {text: "!", class: ClassClose},
	'?':  {text: "?", class: ClassClose},
	',':  {text: ",", class: ClassPunct},
	';':  {text: ";", class: ClassPunct},
	'.':  {text: ".", class: ClassOrd},
	'/':  {text: "/", class: ClassOrd},
	'\'': {text: "′", class: ClassOrd},
	'~':  {text: "∼", class: ClassOrd},
	'%':  {text: "%", class: ClassOrd},
}

var commandSymbols = map[string]symbolSpec{
	"to":              {text: "→", class: ClassRel},
	"rightarrow":      {text: "→", class: ClassRel},
	"leftarrow":       {text: "←", class: ClassRel},
	"leftrightarrow":  {text: "↔", class: ClassRel},
	"iff":             {text: "⇔", class: ClassRel},
	"Leftrightarrow":  {text: "⇔", class: ClassRel},
	"implies":         {text: "⇒", class: ClassRel},
	"Rightarrow":      {text: "⇒", class: ClassRel},
	"Leftarrow":       {text: "⇐", class: ClassRel},
	"equiv":           {text: "≡", class: ClassRel},
	"le":              {text: "≤", class: ClassRel},
	"leq":             {text: "≤", class: ClassRel},
	"ge":              {text: "≥", class: ClassRel},
	"geq":             {text: "≥", class: ClassRel},
	"ne":              {text: "≠", class: ClassRel},
	"neq":             {text: "≠", class: ClassRel},
	"approx":          {text: "≈", class: ClassRel},
	"in":              {text: "∈", class: ClassRel},
	"notin":           {text: "∉", class: ClassRel},
	"subset":          {text: "⊂", class: ClassRel},
	"subseteq":        {text: "⊆", class: ClassRel},
	"supset":          {text: "⊃", class: ClassRel},
	"supseteq":        {text: "⊇", class: ClassRel},
	"nsubseteq":       {text: "⊄", class: ClassRel},
	"mid":             {text: "|", class: ClassRel},
	"cong":            {text: "≅", class: ClassRel},
	"perp":            {text: "⊥", class: ClassRel},
	"models":          {class: ClassRel, drawn: DrawnModels},
	"land":            {text: "∧", class: ClassBin},
	"wedge":           {text: "∧", class: ClassBin},
	"lor":             {text: "∨", class: ClassBin},
	"vee":             {text: "∨", class: ClassBin},
	"ast":             {text: "∗", class: ClassBin},
	"cup":             {text: "∪", class: ClassBin},
	"cap":             {text: "∩", class: ClassBin},
	"times":           {text: "×", class: ClassBin},
	"cdot":            {text: "⋅", class: ClassBin},
	"setminus":        {text: "\\", class: ClassBin},
	"oplus":           {text: "⊕", class: ClassBin},
	"pm":              {text: "±", class: ClassBin},
	"div":             {text: "÷", class: ClassBin},
	"mod":             {text: "mod", class: ClassBin},
	"neg":             {text: "∼", class: ClassOrd},
	"sim":             {text: "∼", class: ClassRel},
	"cdots":           {text: "⋯", class: ClassOrd},
	"lnot":            {text: "¬", class: ClassOrd},
	"forall":          {text: "∀", class: ClassOrd},
	"exists":          {text: "∃", class: ClassOrd},
	"emptyset":        {text: "∅", class: ClassOrd},
	"infty":           {text: "∞", class: ClassOrd},
	"wp":              {text: "℘", class: ClassOrd},
	"dots":            {text: "…", class: ClassOrd},
	"ldots":           {text: "…", class: ClassOrd},
	"prime":           {text: "′", class: ClassOrd},
	"N":               {text: "N", class: ClassOrd, variant: VariantBold},
	"Z":               {text: "Z", class: ClassOrd, variant: VariantBold},
	"Q":               {text: "Q", class: ClassOrd, variant: VariantBold},
	"R":               {text: "R", class: ClassOrd, variant: VariantBold},
	"{":               {text: "{", class: ClassOpen},
	"}":               {text: "}", class: ClassClose},
	"|":               {text: "|", class: ClassOrd},
	"langle":          {text: "〈", class: ClassOpen},
	"rangle":          {text: "〉", class: ClassClose},
	"lfloor":          {class: ClassOpen, drawn: DrawnFloorLeft},
	"rfloor":          {class: ClassClose, drawn: DrawnFloorRight},
	"lceil":           {class: ClassOpen, drawn: DrawnCeilLeft},
	"rceil":           {class: ClassClose, drawn: DrawnCeilRight},
	"sum":             {text: "∑", class: ClassOp, large: true},
	"prod":            {text: "∏", class: ClassOp, large: true},
	"log":             {text: "log", class: ClassOp},
	"ln":              {text: "ln", class: ClassOp},
	"lim":             {text: "lim", class: ClassOp},
	"max":             {text: "max", class: ClassOp},
	"min":             {text: "min", class: ClassOp},
	"deg":             {text: "deg", class: ClassOp},
	"exp":             {text: "exp", class: ClassOp},
	"gcd":             {text: "NWD", class: ClassOp},
	"lcm":             {text: "NWW", class: ClassOp},
	"alpha":           {text: "α"},
	"beta":            {text: "β"},
	"gamma":           {text: "γ"},
	"delta":           {text: "δ"},
	"epsilon":         {text: "ε"},
	"varepsilon":      {text: "ε"},
	"zeta":            {text: "ζ"},
	"eta":             {text: "η"},
	"theta":           {text: "θ"},
	"iota":            {text: "ι"},
	"kappa":           {text: "κ"},
	"lambda":          {text: "λ"},
	"mu":              {text: "μ"},
	"nu":              {text: "ν"},
	"xi":              {text: "ξ"},
	"pi":              {text: "π"},
	"rho":             {text: "ρ"},
	"sigma":           {text: "σ"},
	"tau":             {text: "τ"},
	"upsilon":         {text: "υ"},
	"phi":             {text: "φ"},
	"varphi":          {text: "φ"},
	"chi":             {text: "χ"},
	"psi":             {text: "ψ"},
	"omega":           {text: "ω"},
	"Gamma":           {text: "Γ"},
	"Delta":           {text: "Δ"},
	"Theta":           {text: "Θ"},
	"Lambda":          {text: "Λ"},
	"Xi":              {text: "Ξ"},
	"Pi":              {text: "Π"},
	"Sigma":           {text: "Σ"},
	"Phi":             {text: "Φ"},
	"Psi":             {text: "Ψ"},
	"Omega":           {text: "Ω"},
	"rightsquigarrow": {text: "→", class: ClassRel},
}

var runeSymbols = runeSymbolsIndex()

func runeSymbolsIndex() map[rune]symbolSpec {
	index := map[rune]symbolSpec{}
	for _, spec := range commandSymbols {
		runes := []rune(spec.text)
		if len(runes) != 1 || spec.drawn != DrawnNone {
			continue
		}
		existing, ok := index[runes[0]]
		if ok && existing.class != spec.class {
			continue
		}
		index[runes[0]] = spec
	}
	assert.That(len(index) > 0, "the rune index must not be empty")
	assert.That(index['∈'].class == ClassRel, "membership must be a relation")
	return index
}
