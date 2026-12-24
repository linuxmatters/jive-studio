package language

import (
	"slices"
	"strings"
)

// Speech holds the spoken words that Studio looks for in one language, in lower
// case. Magic Edit cuts what these lists mark, so a missing word is better than
// a wrong one. docs/DESIGN.md records the source of each list, and whether a
// speaker of the language has checked it.
type Speech struct {
	fillers []string // Sounds that are never words.
	apart   []string // Sounds that also have a meaning, unless commas set them apart.
	doubled []string // Replies, emphasis and words that ordinary grammar repeats.

	// One to four, as a presenter counts in. English has no digits, so that an
	// earlier episode keeps its result.
	numbers [4][]string

	// ShortestRepeat is the fewest words that count as a repeated phrase, or
	// zero for none. A repeated single word is ordinary grammar in Chinese,
	// Japanese, Korean and Vietnamese. Chinese and Japanese arrive as single
	// characters, and many Vietnamese words have two parts.
	ShortestRepeat int
}

var speech = map[string]Speech{
	"en": {
		fillers: []string{"um", "uh", "er", "erm"},
		doubled: []string{"yeah", "yes", "yep", "no", "okay", "mm-hmm", "uh-huh", "very", "really"},
		numbers: [4][]string{{"one"}, {"two"}, {"three"}, {"four"}},

		ShortestRepeat: 1,
	},
	"de": {
		fillers: []string{"äh", "ähm", "öh", "öhm"},
		doubled: []string{
			"ja", "nein", "nee", "doch", "okay", "ok", "gut", "sehr", "ganz", "wirklich",
			"der", "die", "das", "den", "dem", "sie", "ihr", "wer", "nicht", "na", "teils", "bla",
		},
		numbers: [4][]string{{"eins", "1"}, {"zwei", "2"}, {"drei", "3"}, {"vier", "4"}},

		ShortestRepeat: 1,
	},
	"fr": {
		fillers: []string{"euh"},
		doubled: []string{"oui", "ouais", "si", "non", "ok", "okay", "accord", "très", "vraiment", "nous", "vous"},
		numbers: [4][]string{{"un", "1"}, {"deux", "2"}, {"trois", "3"}, {"quatre", "4"}},

		ShortestRepeat: 1,
	},
	"es": {
		apart:   []string{"eh"},
		doubled: []string{"sí", "no", "ok", "okay", "vale", "bueno", "ya", "muy", "casi"},
		numbers: [4][]string{{"uno", "1"}, {"dos", "2"}, {"tres", "3"}, {"cuatro", "4"}},

		ShortestRepeat: 1,
	},
	"it": {
		fillers: []string{"ehm"},
		doubled: []string{
			"sì", "no", "ok", "okay", "bene", "molto", "davvero", "vero",
			"così", "passo", "piano", "via", "quasi",
		},
		numbers: [4][]string{{"uno", "1"}, {"due", "2"}, {"tre", "3"}, {"quattro", "4"}},

		ShortestRepeat: 1,
	},
	"pt": {
		fillers: []string{"aa", "aam", "amm", "uum"},
		doubled: []string{
			"sim", "não", "é", "ok", "okay", "certo", "tá", "bom", "muito", "pois",
			"se", "já", "logo", "fácil", "blá", "quase",
		},
		numbers: [4][]string{{"um", "1"}, {"dois", "2"}, {"três", "3"}, {"quatro", "4"}},

		ShortestRepeat: 1,
	},
	"nl": {
		fillers: []string{"eh", "ehm", "uh", "uhm", "euh"},
		doubled: []string{
			"ja", "jawel", "nee", "neen", "oké", "ok", "okay", "zeer", "heel", "erg", "echt",
			"dat", "die", "jullie", "nooit", "wie", "wat",
		},
		numbers: [4][]string{{"een", "één", "1"}, {"twee", "2"}, {"drie", "3"}, {"vier", "4"}},

		ShortestRepeat: 1,
	},
	"pl": {
		fillers: []string{"yyy"},
		doubled: []string{"tak", "nie", "no", "ok", "okej", "dobrze", "dobra", "bardzo", "naprawdę"},
		numbers: [4][]string{{"raz", "jeden", "1"}, {"dwa", "2"}, {"trzy", "3"}, {"cztery", "4"}},

		ShortestRepeat: 1,
	},
	"el": {
		fillers: []string{"εε", "εεμ"},
		doubled: []string{"ναι", "όχι", "εντάξει", "οκ", "οκέι", "καλά", "πολύ", "σιγά"},
		numbers: [4][]string{{"ένα", "1"}, {"δύο", "δυο", "2"}, {"τρία", "3"}, {"τέσσερα", "4"}},

		ShortestRepeat: 1,
	},
	"vi": {
		fillers: []string{"ờm"},
		doubled: []string{"vâng", "dạ", "có", "không", "ừ", "ờ", "ok", "được", "rất", "lắm", "quá"},
		numbers: [4][]string{{"một", "1"}, {"hai", "2"}, {"ba", "3"}, {"bốn", "4"}},

		ShortestRepeat: 3,
	},
	"ko": {
		apart:   []string{"음"},
		doubled: []string{"네", "예", "응", "어", "아니", "아니요", "아뇨", "오케이", "아주", "매우", "너무", "정말"},
		numbers: [4][]string{{"하나", "일", "1"}, {"둘", "이", "2"}, {"셋", "삼", "3"}, {"넷", "사", "4"}},

		ShortestRepeat: 2,
	},
	"ja": {
		fillers: []string{"えーと", "えーっと"},
		apart:   []string{"ええと", "ええっと"},
		numbers: [4][]string{{"一", "いち", "1"}, {"二", "に", "2"}, {"三", "さん", "3"}, {"四", "よん", "4"}},
	},
	"zh": {
		apart:   []string{"呃"},
		numbers: [4][]string{{"一", "1"}, {"二", "2"}, {"三", "3"}, {"四", "4"}},
	},
}

// SpeechOf returns the lists of a language.
func SpeechOf(code string) Speech { return speech[code] }

// Filler returns how many words from the first one write a sound of hesitation,
// and whether that sound counts only between commas.
func (s Speech) Filler(words []string) (length int, apart bool) {
	if n := s.leading(words, s.fillers); n > 0 {
		return n, false
	}
	return s.leading(words, s.apart), true
}

// Doubled reports a word that people repeat on purpose.
func (s Speech) Doubled(word string) bool { return slices.Contains(s.doubled, word) }

// Number returns how many words from the first one write n, which is 1 to 4.
func (s Speech) Number(words []string, n int) int { return s.leading(words, s.numbers[n-1]) }

// The recogniser splits a Japanese or Chinese word into characters, so a form
// can cover several words there. Another language writes each form as one word.
func (s Speech) leading(words, forms []string) int {
	if s.ShortestRepeat > 0 {
		words = words[:min(1, len(words))]
	}
	for _, form := range forms {
		rest := form
		for i, w := range words {
			var found bool
			if rest, found = strings.CutPrefix(rest, w); !found || w == "" {
				break
			}
			if rest == "" {
				return i + 1
			}
		}
	}
	return 0
}
