package main

import (
	"strings"
	"unicode/utf8"
)

type span struct{ start, end int }

type document struct {
	text  string
	spans [][]span // UTF-8 byte ranges indexed by original turn and word.
}

func newDocument(turns []turn) document {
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
			text.WriteString(w.Text)
			spans[i][j] = span{start, text.Len()}
		}
	}
	return document{text.String(), spans}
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
