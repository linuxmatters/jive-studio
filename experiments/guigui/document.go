package desktop

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/linuxmatters/jive-studio/internal/review"
)

type span struct{ start, end int }

type document struct {
	text  string
	spans [][]span // UTF-8 byte ranges indexed by original turn and word.
}

func newDocument(turns []turn, corrections ...review.Correction) document {
	replacements := review.CorrectionIndex(corrections)
	var text strings.Builder
	spans := make([][]span, len(turns))
	for i, t := range turns {
		if i > 0 {
			text.WriteByte('\n')
		}
		spans[i] = make([]span, len(t.Words))
		for j, w := range t.Words {
			replacement, ok := replacements[[2]int{t.Speaker, w.Source}]
			if ok && j > 0 && w.Source != replacement.Word {
				// A selection anywhere in the phrase covers every source word.
				spans[i][j] = spans[i][j-1]
				continue
			}
			if j > 0 {
				text.WriteByte(' ')
			}
			start := text.Len()
			if ok {
				text.WriteString(replacement.Text)
			} else {
				text.WriteString(w.Text)
			}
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
		e.document = newDocument(e.turns, corrections...)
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

const sentencePunctuation = ".,;:!?…"

func (d document) phrase(i, first, last int) phrase {
	s := d.spans[i][last]
	word := d.text[s.start:s.end]
	p := phrase{row: i, first: first, last: last}
	if core := strings.TrimRight(word, sentencePunctuation); core != "" {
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
		if strings.TrimRight(text, sentencePunctuation) == text {
			c.Text += p.suffix
		}
		if len(words) > 1 {
			c.EndWord = words[len(words)-1].Source + 1
		}
		var original strings.Builder
		for j, w := range words {
			replaced[[2]int{t.Speaker, w.Source}] = true
			if j > 0 {
				original.WriteByte(' ')
			}
			original.WriteString(w.Text)
		}
		if c.Text != original.String() {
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

func (d document) revise(value string, caret int) document {
	if value == d.text {
		return d
	}
	// The post-edit caret disambiguates identical neighbours, especially
	// an inserted newline just before a speaker break.
	end, insertedEnd := len(d.text), len(value)
	if caret >= 0 && caret <= len(value) && strings.HasSuffix(d.text, value[caret:]) {
		end -= len(value) - caret
		insertedEnd = caret
	}
	start := 0
	for start < end && start < insertedEnd {
		a, size := utf8.DecodeRuneInString(d.text[start:])
		b, _ := utf8.DecodeRuneInString(value[start:])
		if a != b {
			break
		}
		start += size
	}
	for end > start && insertedEnd > start {
		a, size := utf8.DecodeLastRuneInString(d.text[:end])
		b, _ := utf8.DecodeLastRuneInString(value[:insertedEnd])
		if a != b {
			break
		}
		end -= size
		insertedEnd -= size
	}

	// A correction cannot add a turn or put speech on a pause line.
	if strings.ContainsAny(value[start:insertedEnd], "\r\n") {
		return d
	}
	spans := make([][]span, len(d.spans))
	breaks := 0
	assigned := false
	for i, row := range d.spans {
		// Restore structural breaks removed by a selection across turns.
		if pos := d.rowStart(i); start < pos && pos <= end {
			breaks++
		}
		spans[i] = make([]span, len(row))
		for j, s := range row {
			if s.end >= start {
				// The first affected word takes the replacement. Later deleted
				// words keep a zero-width anchor at the start of the suffix.
				if assigned {
					s.start = insertedEnd + breaks + max(0, s.start-end)
				}
				s.end = insertedEnd + breaks + max(0, s.end-end)
				assigned = true
			}
			spans[i][j] = s
		}
	}
	if breaks > 0 {
		value = value[:insertedEnd] + strings.Repeat("\n", breaks) + value[insertedEnd:]
	}
	return document{value, spans}
}
