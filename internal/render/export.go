package render

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
)

// Export writes the same mono 24-bit master to base.flac and base.wav.
func Export(ctx context.Context, s *review.Session, base string) error {
	if len(s.Tracks) < 2 || !s.Synced() {
		return errors.New("set sync on each microphone before exporting")
	}
	for _, path := range []string{base + ".flac", base + ".wav"} {
		if _, err := os.Lstat(path); err == nil {
			return fmt.Errorf("%s: %w", path, os.ErrExist)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	dir, err := os.MkdirTemp(filepath.Dir(base), ".export-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	samples, rate, err := master(ctx, s)
	if err != nil {
		return err
	}
	flac, wav := filepath.Join(dir, "mix.flac"), filepath.Join(dir, "mix.wav")
	for _, path := range []string{flac, wav} {
		if err := media.Encode(ctx, path, samples, rate); err != nil {
			return fmt.Errorf("encode %s: %w", filepath.Base(path), err)
		}
		if err := os.Chmod(path, 0o600); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// A link, unlike a rename, cannot replace a file created during encoding.
	if err := os.Link(flac, base+".flac"); err != nil {
		return err
	}
	if err := os.Link(wav, base+".wav"); err != nil {
		return errors.Join(err, os.Remove(base+".flac"))
	}
	return nil
}

func master(ctx context.Context, s *review.Session) ([]int32, int, error) {
	type source struct {
		samples       []float32
		rate, padding int
		playbackEnd   int
	}
	tracks := make([]source, len(s.Tracks))
	var rate, playbackLength int
	for i, t := range s.Tracks {
		audio, hz, err := media.Decode(ctx, t.File)
		if err != nil {
			return nil, 0, err
		}
		n := media.Frames(len(audio), hz, review.PlaybackRate)
		cue := *s.CueFrames[i]
		if cue < 0 || cue >= n || cue > s.OriginFrame {
			return nil, 0, fmt.Errorf("sync point outside %s", t.File)
		}
		tracks[i] = source{samples: audio, rate: hz, playbackEnd: s.OriginFrame - cue + n}
		playbackLength = max(playbackLength, tracks[i].playbackEnd)
		rate = max(rate, hz)
	}
	if err := s.CheckRecordings(ctx); err != nil {
		return nil, 0, err
	}
	if err := s.CheckBounds(playbackLength); err != nil {
		return nil, 0, err
	}

	// Map absolute boundaries once. Align the converted source cues and
	// keep the actual last sample, not a duration rounded via playback.
	at := func(frame int) int { return media.Frames(frame, review.PlaybackRate, rate) }
	var length int
	for i := range tracks {
		t := &tracks[i]
		audio, err := media.Resample(ctx, t.samples, t.rate, rate)
		if err != nil {
			return nil, 0, err
		}
		t.samples = audio
		t.padding = at(s.OriginFrame) - at(*s.CueFrames[i])
		length = max(length, t.padding+len(audio))
	}
	// The last playback boundary stands for the physical end, not a
	// rounded duration. A mute can reach that point on a shorter track.
	boundary := func(frame, muteTrack int) int {
		if muteTrack > 0 {
			t := &tracks[muteTrack-1]
			if frame >= t.playbackEnd {
				return t.padding + len(t.samples)
			}
		}
		if frame == playbackLength {
			return length
		}
		return at(frame)
	}
	var edits []Edit
	if s.StartFrame != nil {
		edits = append(edits, Edit{0, boundary(*s.StartFrame, 0), -1})
	}
	if s.EndFrame != nil {
		edits = append(edits, Edit{boundary(*s.EndFrame, 0), length, -1})
	}
	for _, c := range s.Cuts {
		start := boundary(s.OriginFrame+c.StartFrame, c.MuteTrack)
		end := boundary(s.OriginFrame+c.EndFrame, c.MuteTrack)
		edits = append(edits, Edit{start, end, c.MuteTrack - 1})
	}
	parts, frames := Plan(length, len(tracks), rate, edits)
	if frames == 0 {
		return nil, 0, errors.New("no programme left to export")
	}

	// Sum twice rather than storing a second full mix. The first pass sets
	// one gain for both polarities. Keep unity wherever 24-bit PCM allows.
	const full = 1 << 23
	low, high := -1.0, float64(full-1)/full
	var pcm []int32
	for pass := range 2 {
		scale := min(-full/low, (full-1)/high)
		if pass == 1 {
			pcm = make([]int32, frames)
		}
		for _, p := range parts {
			for src := p.Start; src < p.End; src++ {
				if src%65536 == 0 && ctx.Err() != nil {
					return nil, 0, ctx.Err()
				}
				var sum float64
				for _, i := range p.Speakers {
					t := &tracks[i]
					if j := src - t.padding; j >= 0 && j < len(t.samples) {
						sum += float64(t.samples[j])
					}
				}
				value := sum * p.Gain(src)
				if pass == 0 {
					low, high = min(low, value), max(high, value)
				} else {
					pcm[p.Output+src-p.Start] = int32(math.Round(value*scale)) << 8
				}
			}
		}
	}
	return pcm, rate, nil
}
