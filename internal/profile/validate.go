package profile

import (
	"bytes"
	"context"
	"fmt"
	"image/png"
	"regexp"
	"strings"
	"unicode"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/image/font/opentype"
)

var (
	prefixPattern = regexp.MustCompile(`^[\pL\pN_-]*$`)
	colourPattern = regexp.MustCompile("^#[a-fA-F0-9]{6}$")
)

func nameKey(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, name)
}

// The pictures and fonts of a profile.
var (
	CoverArt = i18n.Message{
		ID:          "cover-art",
		Description: "The square cover picture of the podcast.",
		Other:       "Cover art",
	}
	Thumbnail = i18n.Message{
		ID:          "thumbnail",
		Description: "The small picture for the video.",
		Other:       "Thumbnail",
	}
	Background = i18n.Message{ID: "video-background", Other: "Video background"}

	regularFont = i18n.Message{ID: "regular-font", Other: "Regular font"}
	boldFont    = i18n.Message{ID: "bold-font", Other: "Bold font"}
)

// ValidatePNG checks a picture for a profile.
func ValidatePNG(name i18n.Message, data []byte) error {
	config, err := png.DecodeConfig(bytes.NewReader(data))
	if len(data) > maxAsset || err != nil || config.Width > 4096 || config.Height > 4096 {
		return locale.Error(i18n.Message{
			ID:    "choose-a-png-up-to",
			Other: "{{.Picture}}: choose a PNG up to 4096 × 4096 and 16 MiB",
		}, locale.With{"Picture": locale.Say(name)})
	}
	reader := bytes.NewReader(data)
	if _, err := png.Decode(reader); err != nil || reader.Len() != 0 {
		return locale.Error(i18n.Message{ID: "invalid-png", Other: "{{.Picture}}: invalid PNG"}, locale.With{"Picture": locale.Say(name)})
	}
	return nil
}

func (s Settings) validate(ctx context.Context) error {
	key := nameKey(s.Name)
	if key == "" || len(s.Name) > 128 || strings.TrimSpace(s.Name) != s.Name ||
		strings.ContainsAny(s.Name, "/\\") || strings.Contains(s.Name, "..") {
		return locale.Error(i18n.Message{ID: "choose-a-show-name-not-a-path", Other: "choose a show name, not a path"})
	}
	if len(s.Prefix) > 64 || !prefixPattern.MatchString(s.Prefix) {
		return locale.Error(i18n.Message{
			ID:    "use-only-letters-numbers-hyphens-and-underscores-in",
			Other: "use only letters, numbers, hyphens and underscores in the filename prefix",
		})
	}
	for _, value := range []string{s.Name, s.Hosts, s.Language, s.Artist, s.Album, s.Comment, s.VideoTitle} {
		if len(value) > 1024 || strings.IndexFunc(value, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
			return locale.Error(i18n.Message{
				ID:          "one-line-per-metadata-field",
				Description: "The fields for the artist, the album and so on.",
				Other:       "use one line of up to 1024 bytes per metadata field",
			})
		}
	}
	for _, value := range []string{s.Website, s.VideoDescription} {
		if len(value) > 256<<10 || strings.IndexFunc(value, func(r rune) bool {
			return unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t'
		}) >= 0 {
			return locale.Error(i18n.Message{
				ID:    "use-plain-text-up-to-256-kib-for",
				Other: "use plain text up to 256 KiB for each template",
			})
		}
	}
	for _, colour := range []string{s.TextColour, s.BarColour} {
		if colour != "" && !colourPattern.MatchString(colour) {
			return locale.Error(i18n.Message{ID: "use-rrggbb-for-each-colour", Other: "use #RRGGBB for each colour"})
		}
	}
	type part struct {
		name i18n.Message
		data []byte
	}
	for _, v := range []part{{CoverArt, s.Cover}, {Background, s.Background}, {Thumbnail, s.Thumbnail}} {
		if v.data == nil {
			continue
		}
		if err := ValidatePNG(v.name, v.data); err != nil {
			return err
		}
	}
	for _, v := range []part{{regularFont, s.Regular}, {boldFont, s.Bold}} {
		if v.data == nil {
			continue
		}
		if len(v.data) > maxAsset || !bytes.HasPrefix(v.data, []byte{0, 1, 0, 0}) {
			return locale.Error(i18n.Message{
				ID:    "choose-a-font-up-to",
				Other: "{{.Font}}: choose a TrueType font up to 16 MiB",
			}, locale.With{"Font": locale.Say(v.name)})
		}
		if _, err := opentype.Parse(v.data); err != nil {
			return locale.Error(i18n.Message{ID: "invalid-font", Other: "{{.Font}}: invalid TrueType font: {{.Error}}"}, locale.With{"Font": locale.Say(v.name), "Error": err})
		}
	}
	for role, track := range s.Music {
		bumper := BumperNumber(role) != 0
		if !bumper && role != "intro" && role != "outro" || len(track.Audio) == 0 || len(track.Audio) > maxAsset {
			return locale.Error(i18n.Message{
				ID:    "choose-an-intro-bumper-or-outro-up-to",
				Other: "choose an intro, bumper or outro up to 16 MiB",
			})
		}
		if name := track.Name; name != "" && (!bumper || len(name) > 128 || strings.TrimSpace(name) != name ||
			strings.IndexFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0) {
			return locale.Error(i18n.Message{
				ID:    "use-a-single-line-of-up-to-128",
				Other: "use a single line of up to 128 bytes for each bumper name",
			})
		}
		samples, _, err := track.Decode(ctx)
		if err != nil {
			return fmt.Errorf("%s: %w", s.ClipName(role), err)
		}
		if track.Cue != nil && (*track.Cue < 0 || *track.Cue > len(samples[0])) {
			return locale.Error(i18n.Message{
				ID:          "voice-cue-outside",
				Description: "The time at which the voice starts is not inside the music.",
				Other:       "{{.Clip}}: voice cue outside the music",
			}, locale.With{"Clip": s.ClipName(role)})
		}
	}
	return nil
}
