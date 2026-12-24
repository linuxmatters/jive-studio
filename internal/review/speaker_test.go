package review

import (
	"slices"
	"strings"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/transcription"
)

// spokenTrack says each word for 200 ms, with 300 ms of quiet before it. A mark
// belongs to the word before it, as the recogniser writes it.
func spokenTrack(code, text string) Track {
	tr := Track{Preparation: transcription.Preparation{Language: code}}
	marks := strings.NewReplacer(" ,", ",", " .", ".", " ，", "，", " 。", "。", " 、", "、")
	for i, word := range strings.Fields(marks.Replace(text)) {
		at := int64(1000 + 500*i)
		tr.Words = append(tr.Words, transcription.Word{Text: word, StartMS: &at, EndMS: new(at + 200)})
	}
	tr.Sound.Levels = slices.Repeat([]float64{-80}, 200+50*len(tr.Words))
	tr.Sound.DurationMS = int64(len(tr.Sound.Levels)) * 10
	for _, w := range tr.Words {
		for t := *w.StartMS / 10; t < *w.EndMS/10+5; t++ {
			tr.Sound.Levels[t] = -15
		}
	}
	return tr
}

// Magic Edit cuts these markers. Repeated words are ordinary grammar in some
// languages, and the characters of one word must not count as a phrase.
//
//nolint:dupword // The repeats are the test.
func TestRepeatsFollowTheLanguage(t *testing.T) {
	for _, tt := range []struct{ code, text, want string }{
		{"en", "it was was fine , um , today", "Repetition Hesitation"},
		{"zh", "我 们 慢 慢 走 ， 研 究 研 究 。", ""},
		{"vi", "đi từ từ thôi , vui vẻ vui vẻ nhé", ""},
		{"vi", "tôi nghĩ là tôi nghĩ là được", "Repetition"},
		{"ko", "빨리 빨리 빨리 빨리 가요", ""},
		{"fr", "nous nous levons euh maintenant", "Hesitation"},
		{"ja", "え ー と 、 今 日 は", "Hesitation"},
		{"zh", "他 打 呃 ， 好 ， 呃 ， 对", "Hesitation"},
	} {
		var got []string
		for _, m := range SpeakerMarkers([]Track{spokenTrack(tt.code, tt.text)}) {
			got = append(got, m.Kind)
		}
		if strings.Join(got, " ") != tt.want {
			t.Errorf("%s %q: got %q, want %q", tt.code, tt.text, got, tt.want)
		}
	}
}

// Each microphone hears the number four at its own time. A wrong word there
// moves a whole recording against the others.
func TestCountInFollowsTheLanguage(t *testing.T) {
	for code, text := range map[string][2]string{
		"de": {"Also gut . Eins , zwei , drei , vier . Hallo", "Ja . Ich höre dich vier . Hallo"},
		"ja": {"で は 、 い ち 、 に 、 さ ん 、 四 。 は い", "は い 、 そ う で す ね 、 四 。 は い"},
	} {
		s := &Session{Tracks: []Track{spokenTrack(code, text[0]), spokenTrack(code, text[1])}}
		if err := s.initialise(); err != nil {
			t.Fatal(err)
		}
		for i, tr := range s.Tracks {
			four := slices.IndexFunc(tr.Words, func(w transcription.Word) bool {
				return strings.HasPrefix(w.Text, "vier") || strings.HasPrefix(w.Text, "四")
			})
			if got, want := s.CueFrames[i], Frame(*tr.Words[four].StartMS); got == nil || *got != want {
				t.Errorf("%s, microphone %d: sync point %v, want %d", code, i+1, got, want)
			}
		}
	}
}

// Many producers import a recording before they raise its level. Without these
// markers, Magic Edit has nothing to do.
func TestQuietRecordingKeepsItsMarkers(t *testing.T) {
	type said struct {
		text       string
		start, end int64
	}
	markers := func(change float64) []Marker {
		tracks := make([]Track, 2)
		for i, words := range [][]said{
			{
				{"it", 1000, 1200},
				{"was", 1300, 1500},
				{"was", 1600, 1800},
				{"um,", 2300, 2500},
				{"we", 3000, 3300},
				{"talk", 3300, 3600},
				{"again.", 5650, 5900},
			},
			{{"oh", 3050, 3350}, {"no", 3350, 3650}},
		} {
			levels := slices.Repeat([]float64{-80 + change}, 700)
			for _, w := range words {
				tracks[i].Words = append(tracks[i].Words, transcription.Word{Text: w.text, StartMS: &w.start, EndMS: &w.end})
				for t := w.start / 10; t < w.end/10; t++ {
					levels[t] = -20 + change
				}
			}
			tracks[i].Sound = Sound{Levels: levels, DurationMS: 7000}
		}
		return append(sharedMarkers(tracks), SpeakerMarkers(tracks)...)
	}
	loud := markers(0)
	for _, kind := range []string{OverlapMarker, PauseMarker, RepetitionMarker, HesitationMarker} {
		if !slices.ContainsFunc(loud, func(m Marker) bool { return m.Kind == kind }) {
			t.Fatalf("the test has no %s marker: %v", kind, loud)
		}
	}
	if quiet := markers(-18); !slices.Equal(quiet, loud) {
		t.Errorf("18 dB lower: got %v, want %v", quiet, loud)
	}
}
