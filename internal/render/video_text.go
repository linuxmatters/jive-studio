package render

import (
	"context"
	"slices"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/review"
)

type VideoCopy struct {
	Title, Description, Warning string
}

func VideoText(ctx context.Context, s *review.Session) (VideoCopy, error) {
	pub := Details(s)
	settings, err := profile.Resolve(pub.Profile)
	if err != nil {
		return VideoCopy{}, err
	}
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
	var times []byte
	var out VideoCopy
	if named {
		times, out.Warning, err = Timestamps(ctx, s)
		switch {
		case pub.Profile == profile.LinuxMatters:
			description = strings.Replace(description, "<nn>/", "<nn>/\n\n<timestamps>", 1)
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
		"<timestamps>", strings.TrimSuffix(string(times), "\n"),
	)
	out.Title = fields.Replace(title)
	if err == nil {
		out.Description = fields.Replace(description)
	}
	return out, err
}
