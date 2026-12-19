//go:build crispasr && cgo

package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"

	"github.com/linuxmatters/jive-studio/internal/transcription"
)

// Fixed windows help a listener find passages. A small timing shift across a
// window boundary can cause two disagreements even when the words match.
func review(w io.Writer, tracks []transcription.Transcript) error {
	if len(tracks) < 2 || len(tracks) > 3 {
		return fmt.Errorf("review needs Nano, Parakeet and optionally Cohere")
	}
	models := transcription.Models[:len(tracks)]
	source := tracks[0]
	const width = 5000
	type window struct {
		text, words    [3][]string
		filler, repeat bool
	}
	windows := make([]window, (source.DurationMS+width-1)/width)
	type counts struct{ untimed, covered, agree, disagree, empty int }
	totals := make([]counts, len(tracks))
	header := []string{"track", "start_ms", "end_ms", "score", "filler", "repeat"}
	for i, track := range tracks {
		if track.Track != source.Track || track.DurationMS != source.DurationMS {
			return fmt.Errorf("review needs the same track and duration for each model")
		}
		header = append(header, models[i].ID)
		for _, word := range track.Words {
			if word.StartMS == nil || word.EndMS == nil {
				totals[i].untimed++
				continue
			}
			if *word.StartMS < 0 || *word.StartMS >= source.DurationMS {
				return fmt.Errorf("%s: word starts outside the recording", models[i].ID)
			}
			bin := &windows[*word.StartMS/width]
			bin.text[i] = append(bin.text[i], word.Text)
			key := strings.ToLower(strings.TrimFunc(word.Text, unicode.IsPunct))
			if key == "" {
				continue
			}
			switch key {
			case "uh", "um", "er", "erm":
				bin.filler = true
			}
			if prev := bin.words[i]; len(prev) > 0 && prev[len(prev)-1] == key {
				bin.repeat = true
			}
			bin.words[i] = append(bin.words[i], key)
		}
	}

	for _, model := range models[1:] {
		header = append(header, "nano_vs_"+model.ID)
	}
	rows := [][]string{header}
	for j, bin := range windows {
		start := int64(j) * width
		end := min(start+width, source.DurationMS)
		row := []string{source.Track, fmt.Sprint(start), fmt.Sprint(end), "unscored", fmt.Sprint(bin.filler), fmt.Sprint(bin.repeat)}
		for i := range models {
			row = append(row, strings.Join(bin.text[i], " "))
			if len(bin.words[i]) > 0 {
				totals[i].covered++
			}
		}
		for i := 1; i < len(models); i++ {
			switch {
			case !slices.Equal(bin.words[0], bin.words[i]):
				row = append(row, "disagree")
				totals[i].disagree++
			case len(bin.words[0]) == 0:
				row = append(row, "both-empty")
				totals[i].empty++
			default:
				row = append(row, "agree")
				totals[i].agree++
			}
		}
		rows = append(rows, row)
	}
	if err := csv.NewWriter(w).WriteAll(rows); err != nil {
		return err
	}
	fmt.Printf("Unscored: %d windows of up to 5s by word start. Empty means no timed words after normalisation, not silence.\n", len(windows))
	for i, model := range models {
		n := totals[i]
		fmt.Printf("%s: words=%d untimed=%d windows_with_words=%d\n", model.ID, len(tracks[i].Words), n.untimed, n.covered)
		if i > 0 {
			fmt.Printf("nano vs %s: agree=%d disagree=%d both-empty=%d\n", model.ID, n.agree, n.disagree, n.empty)
		}
	}
	return nil
}
