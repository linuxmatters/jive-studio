package desktop

import (
	"strings"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

func TestRowEndsBeforeAnAnswer(t *testing.T) {
	// One word every 300 ms, without a pause between the two sentences.
	text := "there were some changes in my project year. Oh, is it last year already?"
	var track review.Track
	track.Sound.DurationMS = 10000
	for i, word := range strings.Fields(text) {
		start := int64(1000 + 300*i)
		track.Words = append(track.Words, transcription.Word{Text: word, StartMS: &start, EndMS: new(start + 250)})
	}
	reply := review.Track{Words: []transcription.Word{{Text: "Last year.", StartMS: new(int64(2900)), EndMS: new(int64(3200))}}}
	for _, test := range []struct {
		other review.Track
		want  int
	}{{review.Track{}, 1}, {reply, 2}} {
		e := editor{sourceLengths: []int{review.Frame(10000)}}
		rows, err := e.reviewTurns(0, review.Episode{Tracks: []review.Track{track, test.other}})
		if err != nil || len(rows) != test.want {
			t.Errorf("rows %d, want %d, error %v", len(rows), test.want, err)
		}
	}
}
