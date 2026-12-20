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
	replacements := make(map[[2]int]string, len(corrections))
	for _, c := range corrections {
		replacements[[2]int{c.Track, c.Word}] = c.Text
	}
	var text strings.Builder
	spans := make([][]span, len(turns))
	for i, t := range turns {
		if i > 0 {
			text.WriteByte('\n')
		}
		spans[i] = make([]span, len(t.Words))
		for j, w := range t.Words {
			if j > 0 {
				text.WriteByte(' ')
			}
			start := text.Len()
			if replacement, ok := replacements[[2]int{t.Speaker, w.Source}]; ok {
				text.WriteString(replacement)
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
		if strings.IndexFunc(text, unicode.IsSpace) >= 0 {
			return false
		}
		w := turn.Words[j]
		if !e.typing {
			e.editUndo = append(e.editUndo, e.decisions())
			e.editRedo = nil
		}
		corrections := slices.DeleteFunc(slices.Clone(e.session.Corrections), func(c review.Correction) bool {
			return c.Track == turn.Speaker && c.Word == w.Source
		})
		if text != w.Text {
			corrections = append(corrections, review.Correction{Track: turn.Speaker, Word: w.Source, Text: strings.Clone(text)})
		}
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
