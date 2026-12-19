package restyle

import (
	"github.com/Piechutowski/discreat-math/solutions/internal/fonts"
	"github.com/Piechutowski/volt/assert"
)

type alphabetStyle uint8

const (
	styleKeep alphabetStyle = iota
	styleItalic
	styleBold
	styleBoldItalic
)

type mathAlphabet struct {
	first  rune
	count  rune
	target rune
	style  alphabetStyle
}

var mathAlphabets = []mathAlphabet{
	{first: 0x1D400, count: 26, target: 'A', style: styleBold},
	{first: 0x1D41A, count: 26, target: 'a', style: styleBold},
	{first: 0x1D434, count: 26, target: 'A', style: styleItalic},
	{first: 0x1D44E, count: 26, target: 'a', style: styleItalic},
	{first: 0x1D468, count: 26, target: 'A', style: styleBoldItalic},
	{first: 0x1D482, count: 26, target: 'a', style: styleBoldItalic},
	{first: 0x1D6A8, count: 25, target: 'Α', style: styleKeep},
	{first: 0x1D6C2, count: 25, target: 'α', style: styleKeep},
	{first: 0x1D6E2, count: 25, target: 'Α', style: styleKeep},
	{first: 0x1D6FC, count: 25, target: 'α', style: styleKeep},
	{first: 0x1D71C, count: 25, target: 'Α', style: styleKeep},
	{first: 0x1D736, count: 25, target: 'α', style: styleKeep},
	{first: 0x1D7CE, count: 10, target: '0', style: styleBold},
}

var characterSubstitutes = map[rune]rune{
	'\U0001D716': 'ε',
	'\u2236':     ':',
	'\u2219':     '·',
	'\u2223':     '|',
	'\u27F6':     '→',
	'\u27F9':     '⇒',
	'\u27E8':     '〈',
	'\u27E9':     '〉',
	'\uF0B7':     '•',
}

type piece struct {
	face        fonts.Face
	glyph       fonts.Glyph
	composite   fonts.Composite
	isComposite bool
	character   rune
}

func pieceFind(character rune, face fonts.Face) (piece, bool) {
	assert.That(face < fonts.FaceSymbol, "a replacement starts from a latin face")
	normalized, normalizedFace := characterNormalize(character, face)
	if composite, ok := fonts.CompositeFind(normalizedFace, normalized); ok {
		assert.That(composite.Base.Face == normalizedFace, "a composite keeps its face")
		return piece{face: normalizedFace, composite: composite, isComposite: true, character: character}, true
	}
	glyph, ok := fonts.GlyphFind(normalizedFace, normalized)
	if !ok {
		return piece{}, false
	}
	assert.That(glyph.Face == normalizedFace || glyph.Face == fonts.FaceSymbol, "a glyph comes from its face or Symbol")
	return piece{face: glyph.Face, glyph: glyph, character: character}, true
}

func characterNormalize(character rune, face fonts.Face) (rune, fonts.Face) {
	switch {
	case character == '\u00A0' || character == '\u202F' || character >= '\u2000' && character <= '\u200A':
		return ' ', face
	case character == '\u2010' || character == '\u2011' || character == '\u00AD':
		return '-', face
	case character == '\u210E':
		return 'h', italicOf(face)
	}
	if substitute, ok := characterSubstitutes[character]; ok {
		return substitute, face
	}
	for _, alphabet := range mathAlphabets {
		if character < alphabet.first || character >= alphabet.first+alphabet.count {
			continue
		}
		mapped := alphabet.target + character - alphabet.first
		switch alphabet.style {
		case styleItalic:
			return mapped, italicOf(face)
		case styleBold:
			return mapped, boldOf(face)
		case styleBoldItalic:
			return mapped, fonts.FaceBoldItalic
		}
		return mapped, face
	}
	return character, face
}

func italicOf(face fonts.Face) fonts.Face {
	if face == fonts.FaceBold || face == fonts.FaceBoldItalic {
		return fonts.FaceBoldItalic
	}
	return fonts.FaceItalic
}

func boldOf(face fonts.Face) fonts.Face {
	if face == fonts.FaceItalic || face == fonts.FaceBoldItalic {
		return fonts.FaceBoldItalic
	}
	return fonts.FaceBold
}

func isSpaceCharacter(character rune) bool {
	normalized, _ := characterNormalize(character, fonts.FaceRegular)
	return normalized == ' '
}
