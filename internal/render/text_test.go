package render_test

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

func TestTranscriptOmitsRemovedSpeechWithoutLosingOverlaps(t *testing.T) {
	const rate = review.PlaybackRate
	word := func(text string, start, end int64) transcription.Word {
		return transcription.Word{Text: text, StartMS: &start, EndMS: &end}
	}
	var s review.Session
	s.Tracks = []review.Track{
		{Name: "Sam", Words: []transcription.Word{
			word("cut", 0, 500), word("muted", 1100, 1200), word("first", 2000, 2200), word("last", 2400, 2600),
			word("wrong", 3000, 3200), word("name", 3200, 3400),
		}},
		{Name: "Lee", Words: []transcription.Word{word("reply", 1000, 1300), word("yes", 3100, 3300)}},
	}
	s.Corrections = []review.Correction{{Word: 2, EndWord: 4, Text: "split"}, {Word: 4, EndWord: 6, Text: "Aster"}}
	parts, _ := render.Plan(4*rate, 2, rate, []render.Edit{
		{Start: 0, End: rate, Speaker: -1},
		{Start: review.Frame(1100), End: review.Frame(1200), Speaker: 0},
		{Start: review.Frame(2200), End: review.Frame(2400), Speaker: -1},
	})
	mix, err := render.Arrange(&s, parts, rate)
	if err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{".md", ".vtt"} {
		data, warning, err := render.Document(&s, mix, rate, suffix)
		got := string(data)
		if err != nil || warning == "" || !strings.Contains(got, "reply") || !strings.Contains(got, "yes") || strings.Count(got, "Aster") != 1 {
			t.Fatalf("%s: missing speech or review notice: %q %q %v", suffix, got, warning, err)
		}
		for _, excluded := range []string{"cut", "muted", "split", "first", "last", "wrong", "name"} {
			if strings.Contains(got, excluded) {
				t.Fatalf("%s leaked %q", suffix, excluded)
			}
		}
	}
}

func TestInsertedWordingKeepsCaptionTimes(t *testing.T) {
	const rate = review.PlaybackRate
	s := review.Session{Tracks: []review.Track{{Name: "Sam", Words: []transcription.Word{
		{Text: "One", StartMS: new(int64(0)), EndMS: new(int64(500))},
		{Text: "two", StartMS: new(int64(500)), EndMS: new(int64(1000))},
		{Text: "three.", StartMS: new(int64(1000)), EndMS: new(int64(1500))},
	}}}}
	parts, _ := render.Plan(2*rate, 1, rate, nil)
	mix, err := render.Arrange(&s, parts, rate)
	if err != nil {
		t.Fatal(err)
	}
	before, _, err := render.Document(&s, mix, rate, ".vtt")
	if err != nil {
		t.Fatal(err)
	}
	// The longer spelling takes the displayed cue past the grouping limit.
	replacement := "One " + strings.Repeat("extra ", 12) + "two"
	s.Corrections = []review.Correction{{Word: 0, EndWord: 2, Text: replacement}}
	after, _, err := render.Document(&s, mix, rate, ".vtt")
	if err != nil || string(after) != strings.Replace(string(before), "One two", replacement, 1) {
		t.Fatalf("correction changed more than the wording: %s, %v", after, err)
	}
}

func TestBumperStartsChapterBeforeSpeechAfterAdvert(t *testing.T) {
	const rate = review.PlaybackRate
	s := recordings(t, t.TempDir(), rate, rate, make([]int32, 39*rate), make([]int32, 40*rate))
	s.OriginFrame, s.CueFrames[1], s.Tracks[0].PaddingFrames = rate, new(rate), rate
	s.Cuts = []review.Cut{{StartFrame: 0, EndFrame: 2 * rate}}
	s.Tracks[0].Name = "Sam"
	s.Tracks[0].Words = []transcription.Word{{Text: "Hello", StartMS: new(int64(11000)), EndMS: new(int64(11500))}}
	s.Tracks[0].Sound.Levels[1099] = -90
	s.Tracks[1].Sound.Levels[1199] = -90
	files := recordings(t, t.TempDir(), rate, rate, make([]int32, 2*rate), make([]int32, 7*rate/2))
	sting, err := review.OpenClip(t.Context(), files.Tracks[0].File)
	if err != nil {
		t.Fatal(err)
	}
	sting.Cue = rate
	advert, err := review.OpenClip(t.Context(), files.Tracks[1].File)
	if err != nil {
		t.Fatal(err)
	}
	s.Music = review.Music{OpeningTitle: "Start", Breaks: []review.Break{
		{Title: "End", Anchor: 23 * rate},
		{Title: "Middle", Anchor: 11 * rate, Track: 1, Clip: sting},
		{Advert: true, Anchor: 11 * rate, Clip: advert},
		{Anchor: 6 * rate},
	}}
	parts, _ := render.Plan(40*rate, 2, rate, []render.Edit{{Start: rate, End: 3 * rate, Speaker: -1}})
	mix, err := render.Arrange(s, parts, rate)
	if err != nil {
		t.Fatal(err)
	}
	vtt, warning, err := render.Document(s, mix, rate, ".vtt")
	if err != nil || warning == "" || !strings.Contains(string(vtt), "00:00:14.500 --> 00:00:15.000\nSam: Hello") {
		t.Fatalf("caption did not follow the incoming voice: %s %q %v", vtt, warning, err)
	}
	data, warning, err := render.Document(s, mix, rate, ".chapters.json")
	var file struct {
		Chapters []struct {
			StartTime float64
			Title     string
		}
	}
	if err != nil || warning != "" || json.Unmarshal(data, &file) != nil || len(file.Chapters) != 3 ||
		file.Chapters[1].StartTime != 13.5 || file.Chapters[1].Title != "Middle" || file.Chapters[2].StartTime != 26.5 {
		t.Fatalf("chapters did not follow the bumper and unassigned marker: %s %q %v", data, warning, err)
	}
	video, warning, err := render.Timestamps(t.Context(), s)
	if err != nil || warning != "" || string(video) != "00:00 Start\n00:14 Middle\n00:26 End\n" {
		t.Fatalf("video chapters disagree with JSON: %s %q %v", video, warning, err)
	}
	s.Music.OpeningTitle = ""
	video, warning, err = render.Timestamps(t.Context(), s)
	if err != nil || warning == "" || string(video) != "00:14 Middle\n00:26 End\n" {
		t.Fatalf("missing opening chapter invented or not flagged: %s %q %v", video, warning, err)
	}
}

func TestMediaRetainsNamedChaptersAndOverlappingCaptions(t *testing.T) {
	dir := exportDestination(t)
	const rate = 44100
	const frames = 6*rate + 2 // A millisecond clock would discard two tail samples.
	s := recordings(t, dir, rate, rate, make([]int32, frames), make([]int32, frames))
	s.Publication = &review.Publication{
		Show: "Linux Matters", Number: "9", Title: "Test",
		Outputs: []string{".flac", ".mp3", ".m4a", ".opus", ".mp4"},
	}
	s.Music = review.Music{OpeningTitle: "One #1", Breaks: []review.Break{{Title: "A=B; Two", Anchor: review.Frame(5760)}}}
	s.Tracks[0].Name, s.Tracks[1].Name = "Sam", "Lee"
	s.Tracks[0].Words = []transcription.Word{{Text: "wrong", StartMS: new(int64(100)), EndMS: new(int64(900))}}
	s.Tracks[1].Words = []transcription.Word{{Text: "yes", StartMS: new(int64(300)), EndMS: new(int64(500))}}
	s.Corrections = []review.Correction{{Text: "A & B"}}
	if err := render.ExportEpisode(t.Context(), s, dir, true, func(render.Result) {}); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(dir, s.Publication.Base())
	for _, ext := range s.Publication.Outputs {
		data, err := exec.CommandContext(t.Context(), "ffprobe", "-v", "error", "-show_entries", "chapter=start_time:chapter_tags=title", //nolint:gosec // Test outputs only.
			"-of", "default=nokey=1:noprint_wrappers=1", base+ext).Output()
		if err != nil || string(data) != "0.000000\nOne #1\n5.760000\nA=B; Two\n" {
			t.Errorf("%s lost a title or shifted its time: %q %v", ext, data, err)
		}
	}
	audio, err := exec.CommandContext(t.Context(), "ffmpeg", "-v", "error", "-i", base+".mp4", "-map", "0:a", "-f", "s16le", "-").Output() //nolint:gosec // Test output only.
	if err != nil || len(audio) != 2*frames {
		t.Fatalf("captioned MP4 lost audio samples: got %d frames, want %d: %v", len(audio)/2, frames, err)
	}
	data, err := exec.CommandContext(t.Context(), "ffmpeg", "-v", "error", "-i", base+".mp4", "-map", "0:s", "-f", "srt", "-").Output() //nolint:gosec // Test output only.
	if err != nil || !strings.Contains(string(data), "00:00:00,300 --> 00:00:00,500\nSam: A & B\nLee: yes") ||
		!strings.Contains(string(data), "00:00:00,500 --> 00:00:00,900\nSam: A & B") {
		t.Fatalf("overlap lost a speaker or cut a caption short: %q %v", data, err)
	}
	if _, current := render.PreviewMovie(s, dir, false); !current {
		t.Fatal("resetting caption approval hid the current movie")
	}
	s.Corrections[0].Text = "Updated caption"
	if _, current := render.PreviewMovie(s, dir, false); current {
		t.Fatal("preview offered a movie with obsolete captions as the current edit")
	}
}

func TestUnnamedOpeningDoesNotMoveLaterChaptersToZero(t *testing.T) {
	dir := exportDestination(t)
	const rate = 44100
	s := recordings(t, dir, rate, rate, make([]int32, rate), make([]int32, rate))
	s.Publication = &review.Publication{Show: "Test", Title: "Later", Outputs: []string{".m4a", ".mp4"}}
	s.Music.Breaks = []review.Break{{Anchor: review.Frame(200)}, {Title: "Café", Anchor: review.Frame(700)}}
	s.Tracks[0].Words = []transcription.Word{{Text: "Hello", StartMS: new(int64(500)), EndMS: new(int64(900))}}
	if err := render.ExportEpisode(t.Context(), s, dir, true, func(render.Result) {}); err != nil {
		t.Fatal(err)
	}
	for _, ext := range s.Publication.Outputs {
		file := filepath.Join(dir, s.Publication.Base()+ext)
		data, err := exec.CommandContext(t.Context(), "ffprobe", "-v", "error", "-show_entries", "chapter=start_time:chapter_tags=title", //nolint:gosec // Test outputs only.
			"-of", "default=nokey=1:noprint_wrappers=1", file).Output()
		if err != nil || string(data) != "0.700000\nCafé\n" {
			t.Errorf("%s lost the named chapter or invented an opening: %q %v", ext, data, err)
		}
	}
}
