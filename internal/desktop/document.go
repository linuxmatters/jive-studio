package desktop

import (
	"slices"
	"strings"
	"unicode"

	"github.com/linuxmatters/jive-studio/internal/language"
	"github.com/linuxmatters/jive-studio/internal/review"
)

type span struct{ start, end int }

type document struct {
	text  string
	spans [][]span // UTF-8 byte ranges indexed by original turn and word.
}

func newDocument(code string, turns []turn, corrections ...review.Correction) document {
	replacements := review.CorrectionIndex(corrections)
	var text strings.Builder
	spans := make([][]span, len(turns))
	for i, t := range turns {
		if i > 0 {
			text.WriteByte('\n')
		}
		spans[i] = make([]span, len(t.Words))
		var prev string
		for j, w := range t.Words {
			replacement, ok := replacements[[2]int{t.Speaker, w.Source}]
			if ok && j > 0 && w.Source != replacement.Word {
				// A selection anywhere in the phrase covers every source word.
				spans[i][j] = spans[i][j-1]
				continue
			}
			next := w.Text
			if ok {
				next = replacement.Text
			}
			if j > 0 {
				text.WriteString(language.Gap(code, prev, next))
			}
			start := text.Len()
			text.WriteString(next)
			prev = next
			spans[i][j] = span{start, text.Len()}
		}
	}
	return document{text.String(), spans}
}

// Keep the original word, timing and marker analysis. Only the displayed
// spelling can change, even when two adjacent words have identical text.
func (e *editor) correctWord(value string, caret int) bool {
	row := e.textRow()
	turn := e.turns[row]
	if turn.Speaker < 0 || e.window.start < e.window.end {
		return false
	}
	for j, s := range e.spans[row] {
		if e.from < s.start || e.to > s.end {
			continue
		}
		end := s.end + len(value) - len(e.text)
		if end <= s.start || caret < s.start || caret > end ||
			!strings.HasPrefix(value, e.text[:s.start]) || !strings.HasSuffix(value, e.text[s.end:]) {
			return false
		}
		text := value[s.start:end]
		if strings.IndexFunc(text, unicode.IsSpace) >= 0 &&
			(strings.Count(text, " ") != strings.Count(e.text[s.start:s.end], " ") || strings.Join(strings.Fields(text), " ") != text) {
			return false
		}
		last := j
		for last+1 < len(turn.Words) && e.spans[row][last+1] == s {
			last++
		}
		if !e.typing {
			e.editUndo = append(e.editUndo, e.decisions())
			e.editRedo = nil
		}
		corrections := e.replacements([]phrase{{row: row, first: j, last: last}}, strings.Clone(text))
		e.session.Corrections = corrections
		e.document = newDocument(e.session.Language(), e.turns, corrections...)
		e.player.Pause()
		e.endPreview()
		e.reviewIndex = -1
		e.from, e.to = caret, caret
		e.typing = true
		e.notice = ""
		e.saveCountdown = 30 // Coalesce keystrokes before writing a full project.
		return true
	}
	return false
}

func (e *editor) flushCorrections() error {
	if e.saveCountdown == 0 {
		return nil
	}
	if err := e.session.Save(); err != nil {
		e.saveCountdown = -1 // Retry on the next change, explicit save or close.
		return err
	}
	e.saveCountdown = 0
	return nil
}

func (d document) rowStart(row int) int {
	return d.spans[row][0].start
}

type phrase struct {
	row, first, last int // Inclusive indices in the original turn.
	suffix           string
}

func (d document) phrase(i, first, last int) phrase {
	s := d.spans[i][last]
	word := d.text[s.start:s.end]
	p := phrase{row: i, first: first, last: last}
	if core := strings.TrimRight(word, language.Punctuation); core != "" {
		p.suffix = word[len(core):]
	}
	return p
}

func (d document) wording(p phrase) string {
	row := d.spans[p.row]
	return d.text[row[p.first].start : row[p.last].end-len(p.suffix)]
}

func (e *editor) selectedPhrase() (phrase, bool) {
	if e.from == e.to || e.window.start < e.window.end {
		return phrase{}, false
	}
	i := e.textRow()
	t, spans := e.turns[i], e.spans[i]
	if t.Speaker < 0 || e.to > spans[len(spans)-1].end {
		return phrase{}, false
	}
	first := slices.IndexFunc(spans, func(s span) bool { return s.end > e.from })
	if first < 0 {
		return phrase{}, false
	}
	last := len(spans) - 1
	for last >= first && spans[last].start >= e.to {
		last--
	}
	if first > last || t.Words[last].Source-t.Words[first].Source != last-first {
		return phrase{}, false
	}
	return e.phrase(i, first, last), true
}

// Only match whole displayed ranges. Prefer the selected occurrence when
// repeated words overlap, so Replace all always includes Replace.
func (e *editor) matches(selected phrase) []phrase {
	query := e.wording(selected)
	var matches []phrase
	for i, t := range e.turns {
		if t.Speaker < 0 {
			continue
		}
		row := e.spans[i]
		for j := 0; j < len(row); j++ {
			start := row[j].start
			if j > 0 && row[j] == row[j-1] || !strings.HasPrefix(e.text[start:], query) {
				continue
			}
			end, k := start+len(query), j
			for k+1 < len(row) && (row[k].end < end || row[k+1] == row[k]) {
				k++
			}
			p := e.phrase(i, j, k)
			if e.wording(p) != query || t.Words[k].Source-t.Words[j].Source != k-j ||
				i == selected.row && j < selected.first && k >= selected.first {
				continue
			}
			matches = append(matches, p)
			j = k
		}
	}
	return matches
}

func (e *editor) replacements(matches []phrase, text string) []review.Correction {
	var next []review.Correction
	replaced := make(map[[2]int]bool)
	for _, p := range matches {
		t := e.turns[p.row]
		words := t.Words[p.first : p.last+1]
		c := review.Correction{Track: t.Speaker, Word: words[0].Source, Text: text}
		if strings.TrimRight(text, language.Punctuation) == text {
			c.Text += p.suffix
		}
		if len(words) > 1 {
			c.EndWord = words[len(words)-1].Source + 1
		}
		original := make([]string, len(words))
		for j, w := range words {
			replaced[[2]int{t.Speaker, w.Source}] = true
			original[j] = w.Text
		}
		if c.Text != language.Join(e.session.Language(), original) {
			next = append(next, c)
		}
	}
	for _, c := range e.session.Corrections {
		if !replaced[[2]int{c.Track, c.Word}] {
			next = append(next, c)
		}
	}
	return next
}

func (e *editor) replace(matches []phrase, text string) bool {
	before := e.decisions()
	next := before
	next.corrections = e.replacements(matches, text)
	if !e.saveDecisions(next, e.player.Position()) {
		return false
	}
	e.editUndo = append(e.editUndo, before)
	e.editRedo = nil
	e.notice = ""
	return true
}
