package review

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/linuxmatters/jive-studio/internal/transcription"
)

// Prepare analyses the saved 2B pass. Only this pass located the count-in
// on all three microphones. It is not a choice of production recogniser.
func Prepare(ctx context.Context, full string) (Episode, error) {
	var ep Episode
	var cue int64
	for _, presenter := range []struct{ file, name string }{
		{"martin", "Martin"}, {"mark", "Mark"}, {"popey", "Alan"},
	} {
		file := "LMP-98-" + presenter.file + "-LUFS-16-processed.flac"
		raw, err := os.ReadFile(filepath.Join(full, file+".cohere.json"))
		if err != nil {
			return ep, err
		}
		var t transcription.Transcript
		if err := json.Unmarshal(raw, &t); err != nil {
			return ep, err
		}
		if t.Track != file || len(t.Words) == 0 {
			return ep, fmt.Errorf("missing transcript for %s", file)
		}
		if at := countIn(t.Words); at != 0 {
			if cue != 0 {
				return ep, fmt.Errorf("ambiguous count-in")
			}
			cue = at
		}
		ep.Tracks = append(ep.Tracks, Track{Name: presenter.name, File: file, Words: t.Words, Sound: Sound{DurationMS: t.DurationMS}})
	}
	var syncMS int64
	for i := range ep.Tracks {
		t := &ep.Tracks[i]
		s, err := analyse(ctx, filepath.Join("testdata", t.File), t.Words, cue)
		if err != nil {
			return ep, err
		}
		if d := s.DurationMS - t.Sound.DurationMS; d < -1 || d > 1 {
			return ep, fmt.Errorf("%s: need the full-track transcript for this source", t.Name)
		}
		t.Sound = s
		syncMS = max(syncMS, s.SyncMS)
	}
	// Delay the earlier cues with zero padding. Do not trim the preamble.
	var end int64
	for i := range ep.Tracks {
		t := &ep.Tracks[i]
		if t.Sound.SyncMS == 0 {
			return ep, fmt.Errorf("%s: no unique sync point, withholding shared markers", t.Name)
		}
		t.OffsetMS = syncMS - t.Sound.SyncMS
		// Include the longest audible count-in tail, not just the first syllable.
		for j := t.Sound.SyncMS / 10; j < int64(len(t.Sound.Levels)) && j < t.Sound.SyncMS/10+100; j++ {
			if t.Sound.Levels[j] >= -50 {
				end = max(end, (j+1)*10+t.OffsetMS)
			}
		}
	}
	ep.Markers = []Marker{{Kind: "Sync", Speaker: -1, StartMS: syncMS, EndMS: end}}
	ep.Markers = append(ep.Markers, conversation(ep.Tracks)...)
	ep.Markers = append(ep.Markers, speakerMarkers(ep.Tracks)...)
	slices.SortStableFunc(ep.Markers, func(a, b Marker) int { return cmp.Compare(a.StartMS, b.StartMS) })
	return ep, nil
}
