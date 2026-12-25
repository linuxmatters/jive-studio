package render

import (
	"slices"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/review"
)

type VideoCopy struct {
	Title, Description, Warning string
	NoTimes                     bool // A named chapter has no valid time, so there is no description.
}

func VideoText(s *review.Session, chapters []Chapter, seconds int) VideoCopy {
	pub := Details(s)
	settings := pub.Profile
	title, description := settings.VideoTitle, settings.VideoDescription
	if title == "" {
		title = "<title>"
	}
	if description == "" {
		description = "<episode_summary>"
	}
	named := strings.TrimSpace(s.Music.OpeningTitle) != "" || slices.ContainsFunc(s.Music.Breaks, func(b review.Break) bool {
		return !b.Advert && strings.TrimSpace(b.Title) != ""
	})
	var times string
	out := VideoCopy{NoTimes: named && len(chapters) == 0}
	if named && !out.NoTimes {
		times, out.Warning = Timestamps(chapters, seconds)
		switch {
		case settings.VideoDescription == "" && pub.Summary == "":
			description = "<timestamps>"
		case !strings.Contains(description, "<timestamps>"):
			description = strings.TrimRight(description, "\n") + "\n\n<timestamps>"
		}
	} else {
		description = strings.ReplaceAll(description, "<timestamps>\n\n", "")
		description = strings.ReplaceAll(description, "<timestamps>\n", "")
		description = strings.TrimSuffix(description, "\n\n<timestamps>")
	}
	// Substitute once so that text supplied by the producer stays literal.
	fields := strings.NewReplacer(
		"<nn>", pub.Number, "<title>", pub.Title, "<episode_summary>", pub.Summary,
		"<timestamps>", strings.TrimSuffix(times, "\n"),
	)
	out.Title = fields.Replace(title)
	if !out.NoTimes {
		out.Description = fields.Replace(description)
	}
	return out
}
