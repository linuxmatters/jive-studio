// Package language holds the rules for the written forms of the languages that
// Studio transcribes. Every consumer uses these rules, not its own.
package language

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Spaced reports whether the language writes a space between words. Chinese and
// Japanese do not, and the recogniser times them by character, not by word.
func Spaced(code string) bool { return code != "zh" && code != "ja" }

// Ideograph reports a character that needs no space beside it.
func Ideograph(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana) || r == 'ー' || r == '々'
}

// OneWord reports whether the recogniser split one word between a and b, where
// the text has no space. A name in Latin letters or a number in a Chinese or
// Japanese sentence arrives in pieces, and so can a punctuation mark.
func OneWord(a, b string) bool {
	last := strings.TrimRightFunc(a, unicode.IsPunct)
	next, _ := utf8.DecodeRuneInString(b)
	if last == "" { // Only an opening mark, such as a bracket.
		return true
	}
	if unicode.IsPunct(next) {
		return !unicode.In(next, unicode.Ps, unicode.Pi)
	}
	letter, _ := utf8.DecodeLastRuneInString(last)
	switch mark, _ := utf8.DecodeLastRuneInString(a); mark {
	case ',', '.', ':': // 7,000 is a number, but "end,Next" is not a word.
		return unicode.IsDigit(letter) && unicode.IsDigit(next)
	case '-', '\'', '’', letter:
		return !Ideograph(letter) && !Ideograph(next)
	}
	return false
}
