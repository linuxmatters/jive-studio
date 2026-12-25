package render_test

import (
	"strings"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
)

func TestVideoDescriptionRefreshesProgrammeTimesWithoutCopyingWarnings(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	show, err := profile.Save(t.Context(), profile.Settings{
		Name: "Garden Chat", VideoTitle: "<nn>: <title>",
		VideoDescription: "<episode_summary>\n\nhttps://example.org/<nn>/\n\n<timestamps>\n\nFeeds",
	})
	if err != nil {
		t.Fatal(err)
	}
	const rate = review.PlaybackRate
	s := recordings(t, t.TempDir(), rate, rate, make([]int32, 5*rate), make([]int32, 5*rate))
	s.Publication = &review.Publication{Profile: show, Number: "42", Title: "Café", Summary: "Literal <nn>"}
	s.Music.Breaks = []review.Break{{Anchor: 3 * rate}}
	copyFor := func() render.VideoCopy {
		t.Helper()
		var edits []render.Edit
		for _, c := range s.Cuts {
			edits = append(edits, render.Edit{Start: c.StartFrame, End: c.EndFrame, Speaker: -1})
		}
		parts, _ := render.Plan(5*rate, 2, rate, edits)
		mix, err := render.Arrange(s, parts, rate)
		if err != nil {
			t.Fatal(err)
		}
		chapters, err := render.Chapters(s, mix, rate)
		if err != nil {
			t.Fatal(err)
		}
		return render.VideoText(s, chapters, mix.Frames/rate)
	}
	plain := copyFor()
	const link = "https://example.org/42/\n\n"
	if plain.Title != "42: Café" || plain.Warning != "" ||
		!strings.Contains(plain.Description, "Literal <nn>\n\n"+link+"Feeds") {
		t.Fatalf("unexpected video text without named chapters: %+v", plain)
	}
	s.Music.Breaks[0].Title = "Résumé"
	s.Cuts = []review.Cut{{StartFrame: 0, EndFrame: rate}}
	got := copyFor()
	want := strings.Replace(plain.Description, link, link+"00:02 Résumé\n\n", 1)
	if got.Warning == "" || got.Description != want {
		t.Fatalf("expected the edited time and a separate warning: %+v", got)
	}
}
