package render_test

import (
	"math"
	"path/filepath"
	"slices"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
	"github.com/linuxmatters/jive-studio/internal/video"
)

func TestBreakNeedsAnAudibleAnchorAndAClearSplit(t *testing.T) {
	const rate = review.PlaybackRate
	const anchor = 4 * rate
	var s review.Session
	s.Tracks = make([]review.Track, 2)
	for i := range s.Tracks {
		levels := make([]float64, 600)
		for j := range levels {
			levels[j] = -90
		}
		s.Tracks[i].Sound.Levels = levels
	}
	s.Tracks[0].Words = []transcription.Word{{StartMS: new(int64(4000)), EndMS: new(int64(4800))}}
	s.Tracks[1].Sound.Levels[349] = -30
	s.Music.Sting = &review.Clip{Rate: rate, Frames: 5 * rate, Cue: 7 * rate / 2}
	s.Music.Breaks = []review.Break{{Anchor: anchor, Track: 1}}
	arrange := func(edits ...render.Edit) (render.Arrangement, error) {
		parts, _ := render.Plan(6*rate, 2, rate, edits)
		return render.Arrange(&s, parts, rate)
	}
	s.Tracks[0].PaddingFrames = rate / 4
	if _, err := arrange(); err == nil {
		t.Error("sync moved the incoming word but the sting stayed at its old position")
	}
	s.Tracks[0].PaddingFrames = 0
	for _, speaker := range []int{-1, 0} {
		if _, err := arrange(render.Edit{Start: anchor, End: anchor + rate, Speaker: speaker}); err == nil {
			t.Errorf("break survived removal of its incoming word (speaker %d)", speaker)
		}
	}
	// A quiet reply on the other microphone has no transcript.
	levels := s.Tracks[1].Sound.Levels
	levels[399], levels[400] = -45, -45
	if _, err := arrange(); err == nil {
		t.Error("break split an untranscribed reply")
	}
	s.Music.Breaks[0].Join = true
	levels[399], levels[400] = -55, -55
	if _, err := arrange(); err == nil {
		t.Error("new join split a quiet reply below the legacy threshold")
	}
	s.Music.Breaks[0].Join = false
	levels[399], levels[400] = -90, -90
	// Restore the word. Half a second of quiet leaves three seconds to add.
	// An empty ad break in that gap must not reserve any of the quiet.
	s.Music.Breaks = append(s.Music.Breaks, review.Break{Anchor: anchor - rate/4, Advert: true})
	a, err := arrange()
	if err != nil || a.Frames != 9*rate || len(a.Clips) != 1 || a.Clips[0].Output != 7*rate/2 {
		t.Fatalf("restored break: %+v, %v", a, err)
	}
}

func TestPreviewFollowsAdvertsAndMovedMarkers(t *testing.T) {
	const rate = review.PlaybackRate
	s := review.Session{Tracks: make([]review.Track, 1)}
	s.Tracks[0].Sound.Levels = slices.Repeat([]float64{-90}, 6000)
	advert := &review.Clip{Rate: rate, Channels: 1, Frames: 10 * rate}
	// The producer added the later segment first, and an advert before the other.
	s.Music.Breaks = []review.Break{
		{Title: "Two", Anchor: 40 * rate, Silent: true},
		{Title: "One", Anchor: 20 * rate, Silent: true},
		{Anchor: 20 * rate, Advert: true, Clip: advert},
	}
	parts, _ := render.Plan(60*rate, 1, rate, nil)
	mix, err := render.Arrange(&s, parts, rate)
	if err != nil {
		t.Fatal(err)
	}
	// The advert moves the first join from 20 to 30 seconds, and all the later ones.
	// That join plays the whole advert, with four seconds of speech on each side.
	want := []render.Join{
		{Name: "Start", Edge: true, Span: video.Span{To: 8 * video.FPS}},
		{Name: "Segment 2", Title: "One", Span: video.Span{From: 16 * video.FPS, To: 34 * video.FPS}},
		{Name: "Segment 3", Title: "Two", Span: video.Span{From: 95 * video.FPS / 2, To: 111 * video.FPS / 2}},
		{Name: "End", Title: "The last words", Edge: true, Span: video.Span{From: 62 * video.FPS, To: 70 * video.FPS}},
	}
	if got := render.Joins(&s, mix, rate); !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestJoinUsesOnlyRetainedSpeech(t *testing.T) {
	const rate = review.PlaybackRate
	s := review.Session{Tracks: make([]review.Track, 2)}
	for i := range s.Tracks {
		s.Tracks[i].Sound.Levels = make([]float64, 500)
		for j := range s.Tracks[i].Sound.Levels {
			s.Tracks[i].Sound.Levels[j] = -100
		}
	}
	s.Tracks[0].Words = []transcription.Word{{StartMS: new(int64(4000)), EndMS: new(int64(4500))}}
	s.Tracks[1].Words = []transcription.Word{
		{StartMS: new(int64(1000)), EndMS: new(int64(2500))},
		{StartMS: new(int64(3500)), EndMS: new(int64(4100))},
	}
	clip := &review.Clip{Rate: rate, Frames: rate, Cue: -1}
	s.Music.Breaks = []review.Break{
		{Anchor: 4 * rate, Advert: true, Clip: clip},
		{Anchor: 4 * rate, Track: 1, Join: true, Clip: clip},
	}
	// Muting the second microphone trims the last word and removes an
	// interruption across the anchor. Neither should delay the advert.
	parts, _ := render.Plan(5*rate, 2, rate, []render.Edit{{Start: 2 * rate, End: 5 * rate, Speaker: 1}})
	a, err := render.Arrange(&s, parts, rate)
	if err != nil || a.Clips[0].Output != 2*rate || a.Clips[1].Output != 3*rate {
		t.Fatalf("join after mute: %+v, %v", a.Clips, err)
	}
}

func TestUnassignedMarkersLeaveSpeechAlone(t *testing.T) {
	dir := t.TempDir()
	voice := [1000]int32{0: 12 << 8, 500: 34 << 8, 999: 56 << 8}
	s := recordings(t, dir, 44100, 44100, voice[:], make([]int32, len(voice)))
	s.Music.Breaks = []review.Break{{Anchor: 800, Track: 1}, {Anchor: 900, Advert: true}}
	want := [1000]int32{0: 12, 500: 34, 999: 56}
	checkExport(t, s, filepath.Join(dir, "markers"), 44100, want[:])

	// Neither an advert nor a detached segment should use the stereo default.
	s.Music.Breaks[0].Silent = true
	s.Music.Sting = &review.Clip{Rate: 48000, Channels: 2}
	if render.MusicRate(s.Music) != 0 || s.Music.OutputChannels() != 1 {
		t.Fatal("unused sting changed the master format")
	}
}

func TestTransitionKeepsUnlabelledSoundAndEarlierSilentMarker(t *testing.T) {
	const rate = review.PlaybackRate
	var s review.Session
	s.Tracks = make([]review.Track, 2)
	for i := range s.Tracks {
		levels := make([]float64, 700)
		for j := range levels {
			levels[j] = -100
		}
		s.Tracks[i].Sound.Levels = levels
	}
	s.Tracks[0].Words = []transcription.Word{
		{StartMS: new(int64(500)), EndMS: new(int64(1000))},
		{StartMS: new(int64(6000)), EndMS: new(int64(6500))},
	}
	s.Tracks[1].PaddingFrames = 97
	s.Tracks[1].Sound.Levels[350] = -55
	s.Music.Sting = &review.Clip{Rate: rate, Frames: rate, Cue: rate / 2}
	s.Music.Breaks = []review.Break{{Anchor: 2 * rate, Silent: true}, {Anchor: 6 * rate, Shorten: true}}
	parts, _ := render.Plan(7*rate, 2, rate, nil)
	a, err := render.Arrange(&s, parts, rate)
	if err != nil {
		t.Fatal(err)
	}
	if a.Frames >= 7*rate || !a.Clips[0].Review {
		t.Fatal("expected a shorter gap with sound to review")
	}
	sound := review.Frame(3500) + s.Tracks[1].PaddingFrames
	if _, _, whole := a.Speech(sound, sound+review.Frame(10), 1); !whole {
		t.Fatal("lost the untranscribed sound on the other microphone")
	}
	if at, _, whole := a.Speech(2*rate, 2*rate+1, 0); !whole || at != 2*rate {
		t.Fatal("the unassigned marker moved or lost its anchor")
	}
}

func TestClosedGapKeepsTheLastWordAndReportsAReply(t *testing.T) {
	const rate = review.PlaybackRate
	var s review.Session
	s.Tracks = make([]review.Track, 2)
	for i := range s.Tracks {
		levels := make([]float64, 700)
		for j := range levels {
			levels[j] = -100
		}
		s.Tracks[i].Sound.Levels = levels
	}
	s.Tracks[0].Words = []transcription.Word{
		{StartMS: new(int64(500)), EndMS: new(int64(1000))},
		{StartMS: new(int64(6000)), EndMS: new(int64(6500))},
	}
	// The last word sounds for longer than its timing says. A click and a
	// reply that has no transcript follow it.
	for j := 50; j < 120; j++ {
		s.Tracks[0].Sound.Levels[j] = -20
	}
	s.Tracks[1].Sound.Levels[200] = -60
	s.Tracks[1].Sound.Levels[300], s.Tracks[1].Sound.Levels[301] = -30, -30
	clip := &review.Clip{Rate: rate, Frames: rate, Cue: rate / 2}
	s.Music.Breaks = []review.Break{{Anchor: 6 * rate, Track: 1, Word: 1, Join: true, Close: true, Clip: clip}}
	parts, _ := render.Plan(7*rate, 2, rate, nil)
	a, err := render.Arrange(&s, parts, rate)
	if err != nil {
		t.Fatal(err)
	}
	c := a.Clips[0]
	if c.Output < review.Frame(1200) || c.Output > review.Frame(1210) {
		t.Fatalf("the clip starts at frame %d, want the end of the last word near %d", c.Output, review.Frame(1200))
	}
	if !slices.Equal(c.Lost, []int{1}) || c.LostAt < review.Frame(2990) || c.LostAt > review.Frame(3000) {
		t.Fatalf("closing the gap hid a reply: speakers %v at %d", c.Lost, c.LostAt)
	}
}

func TestExportPlaysFullAdvertsBeforeSpeechOrASting(t *testing.T) {
	const rate = review.PlaybackRate
	dir := t.TempDir()
	voice := [2000]int32{882: 11 << 8, 1764: 22 << 8, 1999: 33 << 8}
	s := recordings(t, dir, rate, rate, voice[:], make([]int32, len(voice)))
	s.Cuts = []review.Cut{{StartFrame: 100, EndFrame: 200}}
	for _, track := range s.Tracks {
		track.Sound.Levels[1], track.Sound.Levels[3] = -90, -90
	}
	files := recordings(t, t.TempDir(), rate, rate,
		[]int32{1 << 8, 2 << 8, 3 << 8}, []int32{4 << 8, 5 << 8, 6 << 8})
	advert, err := review.OpenClip(t.Context(), files.Tracks[0].File)
	if err != nil {
		t.Fatal(err)
	}
	sting, err := review.OpenClip(t.Context(), files.Tracks[1].File)
	if err != nil {
		t.Fatal(err)
	}
	advert.Cue, sting.Cue = 1, 2
	s.Music.Sting = sting
	s.Music.Breaks = []review.Break{
		{Anchor: 1764},
		{Anchor: 882, Advert: true, Clip: advert},
		{Anchor: 1764, Advert: true, Clip: advert},
	}
	// The earlier cut removes 100 frames. Both adverts add three frames.
	// Only the final sting sample overlaps the returning voice.
	want := [1908]int32{782: 1, 2, 3, 11, 1667: 1, 2, 3, 4, 5, 28, 1907: 33}
	checkExport(t, s, filepath.Join(dir, "adverts"), rate, want[:])

	// The earlier cut leaves one frame of the intro still playing at
	// the first ad break. Do not mix it into the advert or truncate it.
	intro := [783]int32{782: 9 << 8}
	path := filepath.Join(dir, "intro.wav")
	if err := media.Encode(t.Context(), path, intro[:], rate); err != nil {
		t.Fatal(err)
	}
	s.Music.Intro, err = review.OpenClip(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	s.Music.Intro.Cue = 0
	extended := [1909]int32{782: 9}
	copy(extended[783:], want[782:])
	checkExport(t, s, filepath.Join(dir, "tail"), rate, extended[:])
}

func TestExportFoldsOrLinksStereoAtTheNativeVoiceCue(t *testing.T) {
	dir := t.TempDir()
	const peak = 1<<23 - 1
	voice := make([]int32, 2000)
	voice[0], voice[1], voice[1999] = -peak<<8, 680<<8, 144<<8
	s := recordings(t, dir, 48000, 44100, voice, make([]int32, 1837))
	s.Cuts = []review.Cut{{StartFrame: 294, EndFrame: 588}}

	clip := func(name string, channels int, samples []int32) *review.Clip {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := media.EncodeChannels(t.Context(), path, samples, 48000, channels); err != nil {
			t.Fatal(err)
		}
		c, err := review.OpenClip(t.Context(), path)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	intro := [2000]int32{
		1234 << 8, 0, 0, -2346 << 8, 3456 << 8, 3456 << 8, 4568 << 8, -4568 << 8,
		1 << 8, 0, -peak << 8, peak << 8,
		324 * 2: 680 << 8, 0, 0, 880 << 8,
	}
	s.Music.Intro = clip("intro.flac", 2, intro[:])
	s.Music.Intro.Cue = 5
	s.Music.Outro = clip("outro.wav", 1, []int32{999: 2468 << 8})

	// The 320-frame cut starts at output 325, after five native lead-in
	// frames. Only the voices ramp. The 1000-frame outro starts at 1685.
	// The voice and left music peak together. Mono cancels the music, while
	// stereo clips that one sample and leaves every other level alone.
	const frames = 2685
	mono := [frames]int32{617, -1173, 3456, 0, 1, -peak, 680, 324: 340, 440, 1684: 144, 2684: 2468}
	left := [frames]int32{1234, 0, 3456, 4568, 1, -1 << 23, 680, 324: 680, 1684: 144, 2684: 2468}
	right := [frames]int32{0, -2346, 3456, -4568, 0, 0, 680, 325: 880, 1684: 144, 2684: 2468}
	for _, want := range [][][]int32{{left[:], right[:]}, {mono[:]}} {
		s.Music.Channels = len(want)
		base := filepath.Join(t.TempDir(), "master")
		if err := render.Export(t.Context(), s, base); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{base + ".flac", base + ".wav"} {
			got, rate, err := media.DecodeChannels(t.Context(), media.File(path))
			if err != nil {
				t.Fatal(err)
			}
			if rate != 48000 || len(got) != len(want) || len(got[0]) != frames {
				t.Fatalf("%s: got %d Hz, %d channels, %d frames", path, rate, len(got), len(got[0]))
			}
			for ch, samples := range got {
				for i, sample := range samples {
					if sample*(1<<23) != float32(want[ch][i]) {
						t.Fatalf("%s channel %d frame %d: got %v, want %d", path, ch, i, sample*(1<<23), want[ch][i])
					}
				}
			}
		}
	}
}

func TestExportFinishesPaddedSpeechBeforeTheOutro(t *testing.T) {
	dir := t.TempDir()
	voice := make([]int32, 1004)
	voice[1003] = 2468 << 8
	s := recordings(t, dir, 48000, 48000, make([]int32, 900), voice)
	// The padded end is 6 + 922 playback frames or 7 + 1004 native
	// frames. Converting 928 back gives 1010, one frame too early.
	s.CueFrames[0], s.OriginFrame, s.EndFrame = new(6), 6, new(928)
	outro, err := review.OpenClip(t.Context(), s.Tracks[1].File)
	if err != nil {
		t.Fatal(err)
	}
	s.Music.Outro = outro
	want := make([]int32, 2015)
	want[1010], want[2014] = 2468, 2468
	checkExport(t, s, filepath.Join(dir, "end"), 48000, want)
}

// Listeners complained that full-level music drowned the speech.
func TestMusicSitsBelowSpeechButAdvertsDoNot(t *testing.T) {
	const rate = 44100
	loud := make([]int32, 4*rate)
	for i := range loud {
		loud[i] = 1 << 30 // Half of full scale, -6 dBFS.
	}
	path := filepath.Join(t.TempDir(), "clip.flac")
	if err := media.Encode(t.Context(), path, loud, rate); err != nil {
		t.Fatal(err)
	}
	clip, err := review.OpenClip(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	s := &review.Session{Music: review.Music{Breaks: []review.Break{{Advert: true, Clip: clip}}}}
	// The silence while the other presenter talks must not lower the target.
	s.Tracks = []review.Track{{Sound: review.Sound{Levels: []float64{-20, -120, -120}}}}
	music, err := render.LoadMusic(t.Context(), s, []render.Placement{{Clip: clip, Break: 0}, {Clip: clip, Break: -1}}, rate)
	if err != nil {
		t.Fatal(err)
	}
	level := func(i int) float64 { return 20 * math.Log10(float64(music[i][0][rate])) }
	if math.Abs(level(0)+6.02) > 0.01 || math.Abs(level(1)+21) > 0.01 {
		t.Fatalf("advert at %.2f dBFS and music at %.2f, want -6.02 and -21.00", level(0), level(1))
	}
}
