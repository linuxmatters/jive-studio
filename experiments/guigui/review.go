package main

import (
	"cmp"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/review"
)

func reviewSample(ms int64) int { return int((ms*playbackRate + 500) / 1000) }

// The review never enters firstCut or applies the synthetic edits.
func loadReview(path string) (editor, error) {
	var e editor
	data, err := os.ReadFile(path)
	if err != nil {
		return e, err
	}
	var ep review.Episode
	if err := json.Unmarshal(data, &ep); err != nil {
		return e, err
	}
	var tracks [3][]int16
	if len(ep.Tracks) != len(tracks) || len(ep.Markers) == 0 {
		return e, fmt.Errorf("need three presenter tracks and their markers")
	}
	var endMS int64
	for _, t := range ep.Tracks {
		if t.OffsetMS < 0 || t.Sound.DurationMS <= 0 || filepath.Base(t.File) != t.File {
			return e, fmt.Errorf("invalid review track %q", t.Name)
		}
		endMS = max(endMS, t.OffsetMS+t.Sound.DurationMS)
	}
	// DurationMS rounds down. Allow the partial millisecond at the end.
	e.length = reviewSample(endMS + 1)
	for i, t := range ep.Tracks {
		names[i] = t.Name
		tracks[i] = make([]int16, e.length)
		if err := reviewAudio(t, tracks[i][reviewSample(t.OffsetMS):]); err != nil {
			return e, err
		}
		rows, err := reviewTurns(i, t)
		if err != nil {
			return e, err
		}
		e.turns = append(e.turns, rows...)
	}
	for _, m := range ep.Markers {
		if m.StartMS < 0 || m.EndMS <= m.StartMS || m.EndMS > endMS || m.Speaker < -1 || m.Speaker >= len(tracks) {
			return e, fmt.Errorf("invalid %s marker at %d ms", m.Kind, m.StartMS)
		}
		if m.Kind == "Pause" {
			e.turns = append(e.turns, turn{-1, []word{{"", reviewSample(m.StartMS), reviewSample(m.EndMS)}}})
		}
	}
	slices.SortStableFunc(e.turns, func(a, b turn) int { return cmp.Compare(a.start(), b.start()) })
	for _, m := range ep.Markers {
		a := edit{reviewSample(m.StartMS), reviewSample(m.EndMS), m.Speaker}
		row := markerRow(e.turns, m.Kind, a)
		if row < 0 {
			return e, fmt.Errorf("no turn for %s at %d ms", m.Kind, m.StartMS)
		}
		e.markers = append(e.markers, marker{edit: a, title: m.Kind, row: row})
	}
	e.readOnly = true
	e.reviewIndex = -1
	e.document = newDocument(e.turns)
	// Sum at one gain for the whole episode. Avoid clipping coincident voices
	// without changing their balance or processing individual samples.
	peak := 32768
	for i, a := range tracks[0] {
		sum := int(a) + int(tracks[1][i]) + int(tracks[2][i])
		peak = max(peak, sum, -sum)
	}
	e.player = newPlayback(tracks, peak)
	e.contributions(nil)
	return e, nil
}

func reviewAudio(t review.Track, dst []int16) error {
	path := filepath.Join("../../testdata", t.File)
	cmd := exec.CommandContext(context.Background(), "ffmpeg", "-nostdin", "-v", "error", "-protocol_whitelist", "file", "-i", path, "-ac", "1", "-ar", strconv.Itoa(playbackRate), "-f", "s16le", "pipe:1")
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	// Decode directly into the padded track, not a second full-length buffer.
	var block [32768]byte
	used := 0
	for {
		n, readErr := io.ReadFull(pipe, block[:])
		if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
			err = readErr
			break
		}
		if n%2 != 0 || used+n/2 > len(dst) {
			err = fmt.Errorf("unexpected audio length")
			break
		}
		if _, err = binary.Decode(block[:n], binary.LittleEndian, dst[used:used+n/2]); err != nil {
			break
		}
		used += n / 2
		if readErr != nil {
			break
		}
	}
	pipe.Close()
	if waitErr := cmd.Wait(); err == nil {
		err = waitErr
	}
	if err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	if delta := used - reviewSample(t.Sound.DurationMS); delta < -1 || delta > playbackRate/1000+1 {
		return fmt.Errorf("review does not match the length of %s", path)
	}
	return nil
}

// Break long contributions into readable rows, without changing word positions.
func reviewTurns(speaker int, t review.Track) ([]turn, error) {
	var rows []turn
	var words []word
	for _, w := range t.Words {
		if w.StartMS == nil || w.EndMS == nil || *w.StartMS < 0 || *w.EndMS <= *w.StartMS || *w.EndMS > t.Sound.DurationMS+1 {
			return nil, fmt.Errorf("%s has a word without usable times, check diagnostics", t.Name)
		}
		a, b := reviewSample(*w.StartMS+t.OffsetMS), reviewSample(*w.EndMS+t.OffsetMS)
		if n := len(words); n > 0 {
			prev := words[n-1]
			if a-prev.End > playbackRate*3/4 || n >= 28 || (n >= 7 && strings.ContainsAny(prev.Text, ".?!")) || (n >= 18 && strings.ContainsAny(prev.Text, ",;:")) {
				rows = append(rows, turn{speaker, words})
				words = nil
			}
		}
		words = append(words, word{w.Text, a, b})
	}
	if len(words) > 0 {
		rows = append(rows, turn{speaker, words})
	}
	return rows, nil
}

func markerRow(rows []turn, kind string, a edit) int {
	best, extent := -1, 0
	for i, t := range rows {
		if (t.Speaker < 0) != (kind == "Pause") || a.Speaker >= 0 && t.Speaker != a.Speaker {
			continue
		}
		overlap := min(t.end(), a.End) - max(t.start(), a.Start)
		if overlap > extent {
			best, extent = i, overlap
		}
	}
	return best
}
