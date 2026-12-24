// Package language holds the rules for the written forms of the languages that
// Studio transcribes. Every consumer uses these rules, not its own.
package language

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/width"
)

// The marks between the parts of a sentence, in Latin, Chinese, Japanese and
// Arabic text. Clauses adds the marks that part two longer statements.
const (
	Commas      = ",，、،"
	Clauses     = Commas + ";:；：؛"
	Punctuation = Clauses + everyStop + "…"

	everyStop = ".?!。？！｡؟"
	closing   = "」』）】》〉"
)

// Stops returns the marks that end a sentence. A Greek question ends with a
// semicolon.
func Stops(code string) string {
	if code == "el" {
		return everyStop + ";\u037e"
	}
	return everyStop
}

// Ends reports whether text ends a sentence, or a quotation of one.
func Ends(code, text string) bool {
	last, _ := utf8.DecodeLastRuneInString(strings.TrimRight(text, closing))
	return strings.ContainsRune(Stops(code), last)
}

// Sentences returns the complete sentences in text.
func Sentences(code, text string) []string {
	var list []string
	start, stops := 0, Stops(code)
	for i, r := range text {
		if !strings.ContainsRune(stops, r) {
			continue
		}
		end := i + utf8.RuneLen(r)
		end = len(text) - len(strings.TrimLeft(text[end:], closing))
		// A point inside a number or an address ends nothing.
		if next, _ := utf8.DecodeRuneInString(text[end:]); end < len(text) && next != ' ' && !wide(r) {
			continue
		}
		list = append(list, strings.TrimSpace(text[start:end]))
		start = end
	}
	return list
}

func wide(r rune) bool {
	kind := width.LookupRune(r).Kind()
	return kind == width.EastAsianWide || kind == width.EastAsianFullwidth
}

// Width counts the columns of text. A Chinese, Japanese or Korean character
// takes the room of two letters.
func Width(text string) int {
	n := 0
	for _, r := range text {
		n++
		if wide(r) {
			n++
		}
	}
	return n
}

// Gap returns what the language writes between two words. Two names in Latin
// letters still need a space inside a Chinese or Japanese sentence.
func Gap(code, a, b string) string {
	if Spaced(code) {
		return " "
	}
	last, _ := utf8.DecodeLastRuneInString(a)
	letter, _ := utf8.DecodeLastRuneInString(strings.TrimRightFunc(a, unicode.IsPunct))
	next, _ := utf8.DecodeRuneInString(b)
	if wide(last) || wide(letter) || wide(next) {
		return ""
	}
	return " "
}

// Join writes words as one line of text.
func Join(code string, words []string) string {
	var text strings.Builder
	for i, w := range words {
		if i > 0 {
			text.WriteString(Gap(code, words[i-1], w))
		}
		text.WriteString(w)
	}
	return text.String()
}

// Breaks reports whether a line can end between two characters.
func Breaks(prev, next rune) bool {
	switch {
	case next == ' ', prev == ' ':
		return true
	case unicode.Is(unicode.Katakana, prev) && unicode.Is(unicode.Katakana, next),
		unicode.In(prev, unicode.Ps, unicode.Pi), unicode.In(next, unicode.Pe, unicode.Pf, unicode.Po),
		strings.ContainsRune("ーぁぃぅぇぉっゃゅょァィゥェォッャュョ々", next):
		return false // Inside a katakana word, or beside a mark.
	}
	return wide(prev) || wide(next)
}

// Halves breaks a title into two lines. Without spaces, it breaks near the
// middle, but never inside a katakana word or before a mark that belongs to the
// line above.
func Halves(code, title string) (string, string) {
	words := strings.Fields(title)
	title = strings.Join(words, " ")
	if Spaced(code) {
		mid := max(min(1, len(words)), len(words)/2)
		return strings.Join(words[:mid], " "), strings.Join(words[mid:], " ")
	}
	at, total, column := len(title), Width(title), 0
	var prev rune
	for i, r := range title {
		if i > 0 && Breaks(prev, r) && (at == len(title) || 2*column <= total) {
			at = i
		}
		column += Width(string(r))
		prev = r
	}
	return strings.TrimSpace(title[:at]), strings.TrimSpace(title[at:])
}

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
