package render_test

import (
	"encoding/json"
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
	for _, suffix := range []string{".txt", ".md", ".vtt"} {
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

func TestBumperStartsChapterBeforeSpeechAfterAdvert(t *testing.T) {
	const rate = review.PlaybackRate
	var s review.Session
	s.Tracks = []review.Track{{
		Name: "Sam", PaddingFrames: rate, Sound: review.Sound{Levels: make([]float64, 4000)},
		Words: []transcription.Word{{Text: "Hello", StartMS: new(int64(11000)), EndMS: new(int64(11500))}},
	}}
	s.Tracks[0].Sound.Levels[1099] = -90
	s.Music = review.Music{OpeningTitle: "Start", Breaks: []review.Break{
		{Title: "End", Anchor: 24 * rate},
		{Title: "Middle", Anchor: 12 * rate, Track: 1, Clip: &review.Clip{Rate: rate, Frames: 2 * rate, Cue: rate}},
		{Advert: true, Anchor: 12 * rate, Clip: &review.Clip{Rate: rate, Frames: 7 * rate / 2}},
	}}
	parts, _ := render.Plan(40*rate, 1, rate, []render.Edit{{Start: rate, End: 3 * rate, Speaker: -1}})
	mix, err := render.Arrange(&s, parts, rate)
	if err != nil {
		t.Fatal(err)
	}
	vtt, warning, err := render.Document(&s, mix, rate, ".vtt")
	if err != nil || warning == "" || !strings.Contains(string(vtt), "00:00:14.500 --> 00:00:15.000\n<v Sam>Hello") {
		t.Fatalf("caption did not follow the incoming voice: %s %q %v", vtt, warning, err)
	}
	data, warning, err := render.Document(&s, mix, rate, ".chapters.json")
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
	video, warning, err := render.Document(&s, mix, rate, ".chapters.txt")
	if err != nil || warning != "" || string(video) != "00:00 Start\n00:14 Middle\n00:26 End\n" {
		t.Fatalf("video chapters disagree with JSON: %s %q %v", video, warning, err)
	}
}
