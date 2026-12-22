package profile

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/png"
	"regexp"
	"strings"
	"unicode"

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

func ValidatePNG(name string, data []byte) error {
	config, err := png.DecodeConfig(bytes.NewReader(data))
	if len(data) > maxAsset || err != nil || config.Width > 4096 || config.Height > 4096 {
		return fmt.Errorf("%s: choose a PNG up to 4096 × 4096 and 16 MiB", name)
	}
	reader := bytes.NewReader(data)
	if _, err := png.Decode(reader); err != nil || reader.Len() != 0 {
		return fmt.Errorf("%s: invalid PNG", name)
	}
	return nil
}

func (s Settings) validate(ctx context.Context) error {
	key := nameKey(s.Name)
	if key == "" || key == "linuxmatters" || len(s.Name) > 128 || strings.TrimSpace(s.Name) != s.Name ||
		strings.ContainsAny(s.Name, "/\\") || strings.Contains(s.Name, "..") {
		return errors.New("choose a distinct show name, not a path or Linux Matters")
	}
	if len(s.Prefix) > 64 || !prefixPattern.MatchString(s.Prefix) {
		return errors.New("use only letters, numbers, hyphens and underscores in the filename prefix")
	}
	for _, value := range []string{s.Name, s.Hosts, s.Artist, s.Album, s.Comment, s.VideoTitle} {
		if len(value) > 1024 || strings.IndexFunc(value, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
			return errors.New("use one line of up to 1024 bytes per metadata field")
		}
	}
	for _, value := range []string{s.Website, s.VideoDescription} {
		if len(value) > 256<<10 || strings.IndexFunc(value, func(r rune) bool {
			return unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t'
		}) >= 0 {
			return errors.New("use plain text up to 256 KiB for each template")
		}
	}
	for _, colour := range []string{s.TextColour, s.BarColour} {
		if colour != "" && !colourPattern.MatchString(colour) {
			return errors.New("use #RRGGBB for each colour")
		}
	}
	for name, data := range map[string][]byte{"cover": s.Cover, "background": s.Background, "thumbnail": s.Thumbnail} {
		if data == nil {
			continue
		}
		if err := ValidatePNG(name, data); err != nil {
			return err
		}
	}
	for name, data := range map[string][]byte{"regular": s.Regular, "bold": s.Bold} {
		if data == nil {
			continue
		}
		if len(data) > maxAsset || !bytes.HasPrefix(data, []byte{0, 1, 0, 0}) {
			return fmt.Errorf("%s: choose a TrueType font up to 16 MiB", name)
		}
		if _, err := opentype.Parse(data); err != nil {
			return fmt.Errorf("%s: invalid TrueType font: %w", name, err)
		}
	}
	for role, track := range s.Music {
		bumper := BumperNumber(role) != 0
		if !bumper && role != "intro" && role != "outro" || len(track.Audio) == 0 || len(track.Audio) > maxAsset {
			return errors.New("choose an intro, bumper or outro up to 16 MiB")
		}
		if name := track.Name; name != "" && (!bumper || len(name) > 128 || strings.TrimSpace(name) != name ||
			strings.IndexFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0) {
			return errors.New("use a single line of up to 128 bytes for each bumper name")
		}
		samples, _, err := track.Decode(ctx)
		if err != nil {
			return fmt.Errorf("%s: %w", role, err)
		}
		if track.Cue != nil && (*track.Cue < 0 || *track.Cue > len(samples[0])) {
			return fmt.Errorf("%s: voice cue outside the music", role)
		}
	}
	return nil
}
