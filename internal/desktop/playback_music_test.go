package desktop

import (
	"bytes"
	"encoding/binary"
	"math"
	"path/filepath"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
)

func TestPeaksDoNotLowerPlayback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "intro.wav")
	if err := media.Encode(t.Context(), path, []int32{1 << 30, 0}, playbackRate); err != nil {
		t.Fatal(err)
	}
	clip, err := review.OpenClip(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	clip.Cue = 1
	// Two loud presenters pass full scale together, beside quieter speech.
	track := []int16{24576, 8192, 8192, -24576}
	p := newPlayback([][]int16{track, track})
	for _, intro := range []*review.Clip{nil, clip} {
		s := review.Session{Music: review.Music{Intro: intro}}
		if err := p.ApplySession(nil, &s); err != nil {
			t.Fatal(err)
		}
		for i, want := range []float32{1, 0.5, 0.5, -1} {
			var frame [8]byte
			if _, err := p.stream.ReadAt(frame[:], int64(p.OutputTime(i))*8); err != nil {
				t.Fatal(err)
			}
			if got := math.Float32frombits(binary.LittleEndian.Uint32(frame[:])); got != want {
				t.Errorf("music=%t, source frame %d: got %g, want %g", intro != nil, i, got, want)
			}
		}
	}
}

func TestAudioPreviewProtectsPeakAtTrimmedJoin(t *testing.T) {
	// The cut ramps the first retained sample in Edit. At the start of the
	// exported programme there is no preceding speech, so there is no ramp.
	track := make([]int16, 64)
	track[32] = 24576
	r := &studio{}
	r.player = newPlayback([][]int16{track, track})
	r.player.Apply([]edit{{16, 32, -1}})
	v := exportPreview{root: r}
	v.arrangement.Parts, v.arrangement.Frames = render.Plan(len(track), 2, playbackRate, []render.Edit{{Start: 0, End: 32, Speaker: -1}})
	v.bind(review.Session{}, false)
	var frame [8]byte
	if _, err := v.mix.ReadAt(frame[:], 0); err != nil {
		t.Fatal(err)
	}
	if got := math.Float32frombits(binary.LittleEndian.Uint32(frame[:])); got != 1 {
		t.Fatalf("first preview sample = %g, want 1", got)
	}
}

func TestCoverThumbnailNeedsNoPreview(t *testing.T) {
	r := &studio{editor: restartProject(t)()}
	r.initPublication()
	if _, err := r.exportPanel.preview.thumbnailImage(*r.exportPanel.snapshot().Publication); err != nil {
		t.Fatal(err)
	}
}

func TestMusicPreviewKeepsBreakTarget(t *testing.T) {
	open := restartProject(t)
	r := studio{editor: open()}
	path := filepath.Join(t.TempDir(), "theme.wav")
	if err := media.Encode(t.Context(), path, make([]int32, playbackRate), playbackRate); err != nil {
		t.Fatal(err)
	}
	clip, err := review.OpenClip(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	if !r.changeMusic(review.Music{Intro: clip, Sting: clip, Breaks: []review.Break{{Anchor: 2 * playbackRate}}}) {
		t.Fatal(r.notice)
	}
	// Auditioning the intro must not send a moved segment back to the intro.
	at := 4 * playbackRate
	r.selectTime(at, at, 0)
	r.showMusic()
	r.previewMusic(-1)
	r.musicPanel.placeBreak(&r, r.markerTarget(), 0)
	if got := open().session.Music.Breaks; len(got) != 1 || got[0].Anchor != at {
		t.Fatalf("break moved away from the selected waveform point: %v (%s)", got, r.notice)
	}
}

func quietTracks(level float64) func([]review.Track) {
	return func(tracks []review.Track) {
		for _, track := range tracks {
			for i := range track.Sound.Levels {
				track.Sound.Levels[i] = level
			}
		}
	}
}

func TestShortenedGapKeepsTheAdvertAndSavedVoiceEntry(t *testing.T) {
	open := restartProject(t, quietTracks(-100))
	r := studio{editor: open()}
	clip, err := review.OpenClip(t.Context(), r.session.RecordingPath(0))
	if err != nil {
		t.Fatal(err)
	}
	anchor := review.Frame(4200)
	clip.Cue = playbackRate / 2
	if !r.changeMusic(review.Music{Sting: clip, Breaks: []review.Break{{Anchor: anchor, Clip: clip, Advert: true}}}) {
		t.Fatal(r.notice)
	}
	r.musicPanel.addMarker(&r, review.Break{Anchor: anchor, Track: 1, Word: 6})
	if !r.changePassage(edit{0, playbackRate / 2, -1}, false) {
		t.Fatal(r.notice)
	}
	reopened := open()
	p := reopened.player
	if len(p.placements) != 2 {
		t.Fatalf("missing shared transition: %s", reopened.musicIssue)
	}
	ad, sting := p.placements[0], p.placements[1]
	if ad.Output != review.Frame(2200)+review.Frame(150)-playbackRate/2 || ad.Output+clip.Frames != sting.Output || sting.Output+clip.Cue != p.OutputTime(anchor) {
		t.Fatalf("wrong transition after shortening and reopening: %v", p.placements)
	}
	r = studio{editor: reopened}
	r.showMusic()
	r.previewMusic(ad.Break)
	r.player.Pause()
	if r.player.OutputPosition() >= p.OutputTime(review.Frame(2000)) || r.mixEnd < p.OutputTime(review.Frame(4400)) {
		t.Fatal("shared preview missed the outgoing or incoming words")
	}
}

func TestMovingSegmentKeepsItsCueAtSharedAdBreak(t *testing.T) {
	open := restartProject(t, quietTracks(-80))
	r := studio{editor: open()}
	clip, err := review.OpenClip(t.Context(), r.session.RecordingPath(0))
	if err != nil {
		t.Fatal(err)
	}
	const destination, cue = 4 * playbackRate, playbackRate / 2
	if !r.changeMusic(review.Music{Sting: clip, OpeningTitle: "Welcome", Breaks: []review.Break{
		{Anchor: playbackRate, Track: 1, Title: "Moving"},
		{Anchor: 3 * playbackRate, Title: "Fixed"},
		{Anchor: destination, Advert: true, Clip: clip},
	}}) {
		t.Fatal(r.notice)
	}
	// The first transition gets its own entry, then moves past the second.
	r.selectTime(destination, destination, 0)
	r.showMusic()
	p := &r.musicPanel
	p.selectBreak(0)
	p.configure(&r)
	p.setEntry(cue)
	p.placeBreak(&r, r.markerTarget(), 0)
	r.history(false)
	r.history(true)
	reopened := open()
	placements := reopened.player.placements
	if len(placements) != 3 {
		t.Fatalf("expected three clips after reopening: %v (%s)", placements, reopened.musicIssue)
	}
	first, ad, moved := placements[0], placements[1], placements[2]
	m := reopened.session.Music
	if m.OpeningTitle != "Welcome" || m.Breaks[first.Break].Title != "Fixed" || m.Breaks[moved.Break].Title != "Moving" {
		t.Fatal("chapter titles followed the display numbers instead of the markers")
	}
	if first.Anchor != 3*playbackRate || first.Clip.Cue != clip.Cue ||
		ad.Anchor != destination || !reopened.session.Music.Breaks[ad.Break].Advert || ad.Clip.Cue != clip.Cue ||
		moved.Anchor != destination || moved.Clip.Cue != cue {
		t.Fatalf("the cue did not follow the moved segment: %+v", placements)
	}
}

func TestMusicPreviewKeepsInsertedFramesAndLevels(t *testing.T) {
	const cue, speech = 441, 883
	const anchor = speech - 1
	const sting, outro = cue + anchor, 2*cue + speech
	const frames = outro + cue + 1
	path := filepath.Join(t.TempDir(), "theme.wav")
	pcm := make([]int32, 2*(cue+1))
	pcm[0], pcm[1] = 1<<30, -1<<30
	pcm[2*cue], pcm[2*cue+1] = 3<<29, -1<<29
	if err := media.EncodeChannels(t.Context(), path, pcm, playbackRate, 2); err != nil {
		t.Fatal(err)
	}
	clip, err := review.OpenClip(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	clip.Cue = cue
	s := review.Session{Music: review.Music{Intro: clip, Sting: clip, Outro: clip, Breaks: []review.Break{{Anchor: anchor}}}}
	s.Tracks = []review.Track{{Sound: review.Sound{Levels: []float64{-80, 0, -80}}}}
	track := make([]int16, speech)
	track[0], track[speech-1] = 24576, 12288
	p := newPlayback([][]int16{track})
	for _, channels := range []int{2, 1} {
		s.Music.Channels = channels
		if err := p.ApplySession(nil, &s); err != nil {
			t.Fatal(err)
		}
		if p.OutputTime(0) != cue || p.OutputTime(anchor) != sting+cue || p.OutputTime(speech) != frames || p.stream.Size() != frames*8 {
			t.Fatal("music was clipped to the speech bounds")
		}
		w := waveform{editor: &editor{player: p}}
		if w.peak(0, 0, cue) != 0 || w.peak(0, cue-1, cue+1) != 0.75 || w.peak(0, outro, frames) != 0 {
			t.Fatal("waveform moved the voice into music-only time")
		}
		if w.peak(1, 0, peakBlock) != float32(channels-1)/2 {
			t.Fatal("the music waveform did not follow stereo cancellation in mono")
		}
		raw := make([]byte, frames*8)
		if _, err := p.stream.ReadAt(raw, 0); err != nil {
			t.Fatal(err)
		}
		want := map[int][2]float32{
			0: {0.5, -0.5}, cue: {1, 0.5}, // 1.5 clips on one side only.
			sting: {0.5, -0.5}, sting + cue: {1, 0.125},
			outro: {0.5, -0.5}, frames - 1: {0.75, -0.25},
		}
		if channels == 1 {
			want = map[int][2]float32{cue: {1, 1}, sting + cue: {0.625, 0.625}, frames - 1: {0.25, 0.25}}
		}
		for i := range frames {
			for ch, sample := range want[i] {
				if got := math.Float32frombits(binary.LittleEndian.Uint32(raw[8*i+4*ch:])); got != sample {
					t.Fatalf("%d channels, frame %d, side %d: got %g, want %g", channels, i, ch, got, sample)
				}
			}
		}
		for _, seek := range []struct {
			out, source int
			music       bool
		}{
			{cue - 1, 0, true},
			{cue, 0, false},
			{sting + 1, anchor, true},
			{sting + cue, anchor, false},
			{frames - 1, speech, true},
			{frames, speech, false},
		} {
			p.SeekOutput(seek.out)
			if p.Playing() || p.OutputPosition() != seek.out || p.Position() != seek.source || p.MusicOnly(seek.out) != seek.music {
				t.Fatalf("wrong seek at %d: got output %d, source %d", seek.out, p.OutputPosition(), p.Position())
			}
		}
		partial := make([]byte, len(raw)-5)
		if _, err := p.stream.ReadAt(partial, 5); err != nil || !bytes.Equal(partial, raw[5:]) {
			t.Fatal("an unaligned read changed the mix")
		}
		p.SeekOutput(cue - 1)
		p.PlayUntilOutput(cue + 1)
		p.Pause()
		if p.stream.Size() != 8*(cue+1) || p.OutputPosition() != cue-1 {
			t.Fatal("bounding the preview skipped the music lead-in")
		}
		p.PlayUntil(anchor)
		p.Pause()
		if p.stream.Size() != 8*sting || p.SpeechEnd(speech) != outro {
			t.Fatal("the selected passage included music after its end")
		}
		p.PlayUntilOutput(p.OutputTime(speech))
		p.Pause()
		if p.stream.Size() != 8*frames {
			t.Fatal("the selection cut the outro from full playback")
		}
	}
	if err := p.ApplySession([]edit{{anchor, speech, -1}}, &s); err == nil || p.stream.Size() != 8*anchor || len(p.music) != 0 {
		t.Fatal("a cut removed a break anchor without warning or disabled speech editing")
	}
}
