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

func reviewSample(ms int64) int { return review.Frame(ms) }

func markerFrame(ms int64, t review.Track) int {
	return t.PaddingFrames + reviewSample(ms-t.OffsetMS)
}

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
	for i, t := range ep.Tracks {
		if filepath.Base(t.File) != t.File {
			return e, fmt.Errorf("invalid demo track %q", t.Name)
		}
		ep.Tracks[i].File = filepath.Join("../../testdata", t.File)
		ep.Tracks[i].PaddingFrames = reviewSample(t.OffsetMS)
	}
	return projectReview(context.Background(), ep, nil)
}

// projectReview reuses the original decoded samples when a cue moves.
// Padding is a property of the new clock, never part of the recording.
func projectReview(ctx context.Context, ep review.Episode, previous *editor) (editor, error) {
	var e editor
	tracks := make([][]int16, len(ep.Tracks))
	if len(tracks) < 2 {
		return e, fmt.Errorf("need presenter tracks")
	}
	e.sourceLengths = make([]int, len(tracks))
	var endMS int64
	var capacity int
	for i, t := range ep.Tracks {
		if t.OffsetMS < 0 || t.Sound.DurationMS <= 0 {
			return e, fmt.Errorf("invalid review track %q", t.Name)
		}
		endMS = max(endMS, t.OffsetMS+t.Sound.DurationMS)
		// DurationMS rounds down. Reserve the last partial millisecond only
		// until the decoder gives us the exact number of frames.
		n := reviewSample(t.Sound.DurationMS) + playbackRate/1000 + 1
		if previous != nil {
			n = previous.sourceLengths[i]
		}
		capacity = max(capacity, t.PaddingFrames+n)
	}
	reuseMix := previous != nil && previous.length == capacity && len(previous.player.edits) == 0
	for i, t := range ep.Tracks {
		e.presenters = append(e.presenters, t.Name)
		padding := t.PaddingFrames
		if previous == nil {
			tracks[i] = make([]int16, capacity)
			n, err := reviewAudio(ctx, t, tracks[i][padding:])
			if err != nil {
				return e, err
			}
			e.sourceLengths[i] = n
		} else {
			e.sourceLengths[i] = previous.sourceLengths[i]
			src := previous.player.tracks[i]
			from := previous.session.Tracks[i].PaddingFrames
			if from == padding && capacity <= cap(src) {
				tracks[i] = src[:capacity]
			} else {
				reuseMix = false
				tracks[i] = make([]int16, capacity)
				copy(tracks[i][padding:], src[from:from+e.sourceLengths[i]])
			}
		}
		e.length = max(e.length, padding+e.sourceLengths[i])
		rows, err := e.reviewTurns(i, t)
		if err != nil {
			return e, err
		}
		e.turns = append(e.turns, rows...)
	}
	if len(e.turns) == 0 {
		return e, fmt.Errorf("no timed speech found on these recordings")
	}
	for i := range tracks {
		tracks[i] = tracks[i][:e.length]
	}
	for _, m := range ep.Markers {
		from, to := int64(0), endMS
		// Overlap names a speaker but its edges come from the shared clock.
		onTrack := m.Speaker >= 0 && m.Speaker < len(tracks) && m.Kind != "Overlap"
		if onTrack {
			t := ep.Tracks[m.Speaker]
			from, to = t.OffsetMS, t.OffsetMS+t.Sound.DurationMS+1
		}
		if m.StartMS < from || m.EndMS <= m.StartMS || m.EndMS > to || m.Speaker < -1 || m.Speaker >= len(tracks) {
			return e, fmt.Errorf("invalid %s marker at %d ms", m.Kind, m.StartMS)
		}
		a := edit{reviewSample(m.StartMS), min(e.length, reviewSample(m.EndMS)), m.Speaker}
		if m.Kind == "Sync" && ep.OriginFrame > 0 {
			// The last real frame can round to the duration in milliseconds.
			a.Start = ep.OriginFrame
			a.End = min(e.length, max(a.Start+1, a.End))
		}
		if onTrack {
			t := ep.Tracks[m.Speaker]
			a.Start = markerFrame(m.StartMS, t)
			a.End = min(t.PaddingFrames+e.sourceLengths[m.Speaker], markerFrame(m.EndMS, t))
		}
		if a.Start >= a.End {
			return e, fmt.Errorf("empty %s marker at %d ms", m.Kind, m.StartMS)
		}
		if m.Kind == "Pause" {
			e.turns = append(e.turns, turn{-1, []word{{"", a.Start, a.End}}})
		}
		e.markers = append(e.markers, marker{edit: a, title: m.Kind})
	}
	slices.SortStableFunc(e.turns, func(a, b turn) int { return cmp.Compare(a.start(), b.start()) })
	for i, m := range e.markers {
		row := markerRow(e.turns, m.title, m.edit)
		if row < 0 && m.title == "Sync" {
			// A clap before the first word still has a waveform location.
			row = e.rowAt(m.Start)
		}
		if row < 0 {
			return e, fmt.Errorf("no turn for %s at %d ms", m.title, ep.Markers[i].StartMS)
		}
		e.markers[i].row = row
	}
	e.readOnly = true
	e.reviewIndex = -1
	e.document = newDocument(e.turns)
	e.contributions(nil)
	if reuseMix {
		e.player = previous.player
		return e, nil
	}
	// Sum at one gain for the whole episode. Avoid clipping coincident voices
	// without changing their balance or processing individual samples.
	peak := 32768
	for i := range tracks[0] {
		sum := 0
		for _, samples := range tracks {
			sum += int(samples[i])
		}
		peak = max(peak, sum, -sum)
	}
	e.player = newPlayback(tracks, peak)
	return e, nil
}

func reviewAudio(ctx context.Context, t review.Track, dst []int16) (int, error) {
	path := t.File
	cmd := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-protocol_whitelist", "file", "-i", path, "-ac", "1", "-ar", strconv.Itoa(playbackRate), "-f", "s16le", "pipe:1")
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return 0, err
	}
	if err := cmd.Start(); err != nil {
		return 0, err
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
		return 0, fmt.Errorf("decode %s: %w", path, err)
	}
	if delta := used - reviewSample(t.Sound.DurationMS); delta < -1 || delta > playbackRate/1000+1 {
		return 0, fmt.Errorf("review does not match the length of %s", path)
	}
	return used, nil
}

// Break long contributions into readable rows, without changing word positions.
func (e *editor) reviewTurns(speaker int, t review.Track) ([]turn, error) {
	var rows []turn
	var words []word
	padding := t.PaddingFrames
	for _, w := range t.Words {
		if w.StartMS == nil && w.EndMS == nil {
			e.unplaced++
			continue
		}
		if w.StartMS == nil || w.EndMS == nil || *w.StartMS < 0 || *w.EndMS <= *w.StartMS || *w.EndMS > t.Sound.DurationMS+1 {
			return nil, fmt.Errorf("%s has a word without usable times, check diagnostics", t.Name)
		}
		a := padding + reviewSample(*w.StartMS)
		b := padding + min(reviewSample(*w.EndMS), e.sourceLengths[speaker])
		if a >= b {
			e.unplaced++
			continue
		}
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
