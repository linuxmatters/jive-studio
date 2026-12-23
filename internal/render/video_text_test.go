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
	s.Publication = &review.Publication{Profile: show.Ref, Number: "42", Title: "Café", Summary: "Literal <nn>"}
	s.Music.Breaks = []review.Break{{Anchor: 3 * rate}}
	plain, err := render.VideoText(t.Context(), s)
	const link = "https://example.org/42/\n\n"
	if err != nil || plain.Title != "42: Café" || plain.Warning != "" ||
		!strings.Contains(plain.Description, "Literal <nn>\n\n"+link+"Feeds") {
		t.Fatalf("unexpected video text without named chapters: %+v, %v", plain, err)
	}
	s.Music.Breaks[0].Title = "Résumé"
	s.Cuts = []review.Cut{{StartFrame: 0, EndFrame: rate}}
	got, err := render.VideoText(t.Context(), s)
	want := strings.Replace(plain.Description, link, link+"00:02 Résumé\n\n", 1)
	if err != nil || got.Warning == "" || got.Description != want {
		t.Fatalf("expected the edited time and a separate warning: %+v, %v", got, err)
	}
}
