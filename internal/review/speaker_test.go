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
