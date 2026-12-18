package main

import (
	"unicode/utf8"

	"github.com/Piechutowski/volt/assert"
)

type tokenKind uint8

const (
	tokenRune tokenKind = iota
	tokenBold
	tokenScriptOpen
	tokenScriptClose
)

type token struct {
	kind      tokenKind
	script    script
	character rune
}

type lexState uint8

const (
	lexText lexState = iota
	lexStar
	lexTextEscape
	lexScriptStart
	lexGroup
	lexGroupEscape
)

type lexEmit struct {
	tokens [2]token
	count  int
}

func inlineTokenize(content string) ([]token, error) {
	if utf8.RuneCountInString(content) > lineRuneCountMax {
		return nil, errLineTooLong
	}
	tokens := make([]token, 0, len(content)+2)
	state := lexText
	for _, character := range content {
		if state == lexStar {
			state = lexText
			if character == '*' {
				tokens = append(tokens, token{kind: tokenBold})
				continue
			}
			tokens = append(tokens, tokenRuneMake('*'))
		}
		next, emit, err := lexStep(state, character)
		if err != nil {
			return nil, err
		}
		assert.That(emit.count <= len(emit.tokens), "a step emits at most two tokens")
		tokens = append(tokens, emit.tokens[:emit.count]...)
		state = next
	}
	if state == lexStar {
		tokens = append(tokens, tokenRuneMake('*'))
		state = lexText
	}
	if state != lexText {
		return nil, errScriptUnclosed
	}
	return tokens, nil
}

func lexStep(state lexState, character rune) (lexState, lexEmit, error) {
	assert.That(state != lexStar, "a pending star must be resolved before a step")
	assert.That(utf8.ValidRune(character), "range over a valid string yields valid runes")
	switch state {
	case lexText:
		return lexTextStep(character)
	case lexTextEscape:
		return lexText, lexEmitOne(tokenRuneMake(character)), nil
	case lexScriptStart:
		return lexScriptStartStep(character)
	case lexGroup:
		return lexGroupStep(character)
	case lexGroupEscape:
		return lexGroup, lexEmitOne(tokenRuneMake(character)), nil
	}
	assert.Fail("unknown lexer state %d", state)
	return state, lexEmit{}, nil
}

func lexTextStep(character rune) (lexState, lexEmit, error) {
	assert.That(utf8.ValidRune(character), "character must be a valid rune")
	switch character {
	case '\\':
		return lexTextEscape, lexEmit{}, nil
	case '*':
		return lexStar, lexEmit{}, nil
	case '^':
		return lexScriptStart, lexEmitOne(token{kind: tokenScriptOpen, script: scriptSuper}), nil
	case '_':
		return lexScriptStart, lexEmitOne(token{kind: tokenScriptOpen, script: scriptSub}), nil
	}
	return lexText, lexEmitOne(tokenRuneMake(character)), nil
}

func lexScriptStartStep(character rune) (lexState, lexEmit, error) {
	assert.That(utf8.ValidRune(character), "character must be a valid rune")
	switch character {
	case '{':
		return lexGroup, lexEmit{}, nil
	case ' ', '}', '\\', '^', '_':
		return lexText, lexEmit{}, errScriptEmpty
	}
	emit := lexEmit{tokens: [2]token{tokenRuneMake(character), {kind: tokenScriptClose}}, count: 2}
	return lexText, emit, nil
}

func lexGroupStep(character rune) (lexState, lexEmit, error) {
	assert.That(utf8.ValidRune(character), "character must be a valid rune")
	switch character {
	case '}':
		return lexText, lexEmitOne(token{kind: tokenScriptClose}), nil
	case '\\':
		return lexGroupEscape, lexEmit{}, nil
	case '{', '^', '_':
		return lexGroup, lexEmit{}, errScriptNested
	}
	return lexGroup, lexEmitOne(tokenRuneMake(character)), nil
}

func lexEmitOne(item token) lexEmit {
	assert.That(item.kind <= tokenScriptClose, "token kind must be known")
	emit := lexEmit{tokens: [2]token{item}, count: 1}
	assert.That(emit.tokens[0] == item, "the token must be the first emitted")
	return emit
}

func tokenRuneMake(character rune) token {
	assert.That(utf8.ValidRune(character), "character must be a valid rune")
	made := token{kind: tokenRune, character: character}
	assert.That(made.script == scriptNone, "a rune token carries no script")
	return made
}

func spansBuild(tokens []token) ([]span, error) {
	assert.That(tokens != nil, "tokens must not be nil")
	spans := []span{}
	text := []rune{}
	style := spanStyle{}
	for _, item := range tokens {
		if item.kind == tokenRune {
			text = append(text, item.character)
			continue
		}
		if len(text) > 0 {
			spans = append(spans, span{style: style, text: string(text)})
			text = text[:0]
		}
		style = spanStyleNext(style, item)
	}
	if len(text) > 0 {
		spans = append(spans, span{style: style, text: string(text)})
	}
	if style.bold {
		return nil, errBoldUnclosed
	}
	assert.That(style.script == scriptNone, "the lexer must close every script")
	return spans, nil
}

func spanStyleNext(style spanStyle, item token) spanStyle {
	assert.That(item.kind != tokenRune, "only markers change the style")
	switch item.kind {
	case tokenBold:
		assert.That(style.script == scriptNone, "bold cannot toggle inside a script")
		return spanStyle{bold: !style.bold, script: style.script}
	case tokenScriptOpen:
		assert.That(style.script == scriptNone, "scripts must not nest")
		assert.That(item.script != scriptNone, "an opening marker names its script")
		return spanStyle{bold: style.bold, script: item.script}
	case tokenScriptClose:
		assert.That(style.script != scriptNone, "a closing marker needs an open script")
		return spanStyle{bold: style.bold, script: scriptNone}
	}
	assert.Fail("unknown token kind %d", item.kind)
	return style
}
