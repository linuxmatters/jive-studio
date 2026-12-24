package render

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// Export writes the same 24-bit master to base.flac and base.wav.
func Export(ctx context.Context, s *review.Session, base string) error {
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
	mix, err := master(ctx, s, nil)
	if err != nil {
		return err
	}
	flac, wav := filepath.Join(dir, "mix.flac"), filepath.Join(dir, "mix.wav")
	for _, path := range []string{flac, wav} {
		if err := mix.encode(ctx, path, nil); err != nil {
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

type programmeMaster struct {
	arrangement    Arrangement
	samples        []int32
	rate, channels int
}

func (m *programmeMaster) encode(ctx context.Context, path string, report func(media.Progress)) error {
	return media.EncodeMaster(ctx, path, m.samples, m.rate, m.channels, report)
}

func master(ctx context.Context, s *review.Session, report func(media.Progress)) (*programmeMaster, error) {
	channels := s.Music.OutputChannels()
	if report != nil {
		report(media.Progress{Stage: media.PreparingMaster, Started: time.Now(), Channels: channels})
	}
	if len(s.Tracks) == 0 || !s.Synced() {
		return nil, locale.Error(i18n.Message{
			ID:    "set-sync-on-each-microphone-before-exporting",
			Other: "set sync on each microphone before exporting",
		})
	}
	type source struct {
		samples       []float32
		rate, padding int
		playbackEnd   int
	}
	tracks := make([]source, len(s.Tracks))
	rate := MusicRate(s.Music)
	var playbackLength int
	for i, t := range s.Tracks {
		audio, hz, err := media.Decode(ctx, t.Source())
		if err != nil {
			return nil, err
		}
		n := media.Frames(len(audio), hz, review.PlaybackRate)
		cue := *s.CueFrames[i]
		if cue < 0 || cue >= n || cue > s.OriginFrame {
			return nil, fmt.Errorf("sync point outside %s", t.File)
		}
		tracks[i] = source{samples: audio, rate: hz, playbackEnd: s.OriginFrame - cue + n}
		playbackLength = max(playbackLength, tracks[i].playbackEnd)
		rate = max(rate, hz)
	}
	if err := s.CheckRecordings(ctx); err != nil {
		return nil, err
	}
	if err := s.CheckBounds(playbackLength); err != nil {
		return nil, err
	}

	// Map absolute boundaries once. Align the converted source cues and
	// keep the actual last sample, not a duration rounded via playback.
	at := func(frame int) int { return media.Frames(frame, review.PlaybackRate, rate) }
	var length int
	for i := range tracks {
		t := &tracks[i]
		audio, err := media.Resample(ctx, t.samples, t.rate, rate)
		if err != nil {
			return nil, err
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
		return nil, locale.Error(i18n.Message{ID: "no-programme-left-to-export", Other: "no programme left to export"})
	}
	// An explicit End at EOF must use the native end, including padding.
	// Rounding that padded length back to playback can shift it by a frame.
	programme := *s
	if s.EndFrame != nil && *s.EndFrame == playbackLength {
		programme.EndFrame = nil
	}
	mix, err := Arrange(&programme, parts, rate)
	if err != nil {
		return nil, err
	}
	music, err := LoadMusic(ctx, s, mix.Clips, rate)
	if err != nil {
		return nil, err
	}
	if err := s.Music.Validate(); err != nil {
		return nil, err
	}

	// Never change the level of the programme. The producer has already set
	// the voices, so clip the few samples that pass full scale when several
	// presenters are loud together.
	const full = 1 << 23
	sample := func(v float64) int32 {
		return int32(min(max(math.Round(v*full), -full), full-1)) << 8
	}
	pcm := make([]int32, mix.Frames*channels)
	progress := media.Progress{
		Stage: media.Mixing, Started: time.Now(), Duration: media.ProgrammeTime(mix.Frames, rate),
		InputRate: rate, Rate: rate, Channels: channels,
	}
	var last time.Time
	// Include the gap before each passage. The final empty passage
	// brings the cursor to the end of the last music clip.
	out := 0
	for _, p := range mix.Parts {
		for ; out < p.Output+p.End-p.Start; out++ {
			if out%65536 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
				if report != nil && time.Since(last) >= 60*time.Millisecond {
					progress.Position = media.ProgrammeTime(out, rate)
					report(progress)
					last = time.Now()
				}
			}
			var voice float64
			if out >= p.Output {
				src := p.Start + out - p.Output
				for _, i := range p.Speakers {
					t := &tracks[i]
					if j := src - t.padding; j >= 0 && j < len(t.samples) {
						voice += float64(t.samples[j]) * p.Gain(src, i)
					}
				}
			}
			left, right := AddMusic(voice, mix.Clips, music, out, channels)
			pcm[out*channels] = sample(left)
			if channels == 2 {
				pcm[out*channels+1] = sample(right)
			}
		}
	}
	if report != nil {
		progress.Position = media.ProgrammeTime(out, rate)
		report(progress)
	}
	return &programmeMaster{mix, pcm, rate, channels}, nil
}
