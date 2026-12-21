package review

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/linuxmatters/jive-studio/internal/profile"
)

// Publication travels with the project. The destination directory belongs
// to the computer doing the export, not to the show.
type Publication struct {
	Profile                                 profile.Ref `json:",omitzero"`
	Show, Number, Title, Date               string      // Date is the recording date.
	Summary, Hosts, Guests, Sponsors        string
	YouTubeID, PeerTubeID                   string
	PublishDate, PublishTime, PublishOffset string
	Outputs                                 []string
	Website                                 WebsiteDraft   `json:",omitzero"`
	MP3                                     MP3Measurement `json:",omitzero"`
}

// In version 4 this exact name was the producer's only way to save the
// preset. Preserve the choice, not permission to use it on this computer.
func (p *Publication) migrate(version int) {
	if p != nil && version == 4 && p.Show == "Linux Matters" {
		p.Profile = profile.LinuxMatters
		p.Hosts = profile.LinuxMattersHosts
	}
}

// PublishedAt keeps the producer's wall clock and UTC offset, including
// +00:00. An incomplete or invalid draft has no publication instant.
func (p Publication) PublishedAt() string {
	if p.PublishDate == "" || p.PublishTime == "" || p.PublishOffset == "" {
		return ""
	}
	const layout = "2006-01-02T15:04:05-07:00"
	value := p.PublishDate + "T" + p.PublishTime + ":00" + p.PublishOffset
	t, err := time.Parse(layout, value)
	if err != nil || t.Format(layout) != value {
		return ""
	}
	return value
}

var summaryMarkdown = regexp.MustCompile(`(?m)^(?:#{1,6}|[-+*>]|[0-9]+\.)\s|\*[^*\n]+\*|_[^_\n]+_|~~.+~~|\][(\[]`)

// SummaryAdvice flags common feed issues without blocking a save or editing the text.
func (p Publication) SummaryAdvice() (int, string) {
	n := utf8.RuneCountInString(p.Summary)
	var issues []string
	if strings.ContainsAny(p.Summary, "'‘’") {
		issues = append(issues, "single quotes")
	}
	if websiteHTML.MatchString(p.Summary) {
		issues = append(issues, "HTML")
	}
	if strings.Contains(p.Summary, "`") || summaryMarkdown.MatchString(p.Summary) {
		issues = append(issues, "Markdown")
	}
	if n > 240 {
		issues = append(issues, "over 240 characters")
	}
	if len(issues) == 0 {
		return n, ""
	}
	return n, "Check: " + strings.Join(issues, ", ")
}

func (p Publication) Validate() error {
	if p.Number != "" || p.Profile == profile.LinuxMatters {
		if n, err := strconv.Atoi(p.Number); err != nil || n <= 0 || strings.HasPrefix(p.Number, "+") {
			return errors.New("enter a positive episode number")
		}
	}
	if p.Date != "" {
		if _, err := time.Parse(time.DateOnly, p.Date); err != nil {
			return errors.New("use YYYY-MM-DD for the recording date")
		}
	}
	return nil
}

// Base derives a single local filename stem for the whole set. Never treat
// a show name or number from a project as a path.
func (p Publication) Base() string {
	name := p.Show
	if p.Profile == profile.LinuxMatters {
		name = "LMP" + p.Number
	} else if settings, err := profile.Resolve(p.Profile); err == nil && settings.Prefix != "" {
		name = settings.Prefix + p.Number
	} else {
		if strings.TrimSpace(name) == "" {
			name = "episode"
		}
		if p.Number != "" {
			name += "-" + p.Number
		}
	}
	parts := strings.FieldsFunc(name, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if len(parts) == 0 {
		return "episode"
	}
	return strings.Join(parts, "-")
}
