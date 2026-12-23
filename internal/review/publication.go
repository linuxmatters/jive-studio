package review

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/profile"
)

// Publication travels with the project. The destination directory belongs
// to the computer doing the export, not to the show.
type Publication struct {
	Profile                                 profile.Ref `json:",omitzero"`
	Show, Number, Title, Date               string      // Date is the recording date.
	RecordingDates                          []string    `json:",omitempty"` // Conflicting sources, pending confirmation.
	Summary, Hosts, Guests, Sponsors        string
	YouTubeID, PeerTubeID                   string
	PublishDate, PublishTime, PublishOffset string
	PublishZone                             string `json:",omitempty"`
	Outputs                                 []string
	Website                                 WebsiteDraft   `json:",omitzero"`
	MP3                                     MP3Measurement `json:",omitzero"`
}

var presenterName = regexp.MustCompile(`(?i)^LMP-([0-9]+)-.+\.(flac|wav)$`)

func (s *Session) SuggestedNumber() string {
	var number string
	for _, t := range s.Tracks {
		match := presenterName.FindStringSubmatch(filepath.Base(t.File))
		if match == nil || number != "" && match[1] != number {
			return ""
		}
		number = match[1]
	}
	return number
}

// InitialPublication never infers a recording date for an old project or cache.
// Its recordings may have been copied since the first import.
func (s *Session) InitialPublication() Publication {
	return s.initialPublication(s.dir == "" && s.projectPath == "")
}

func (s *Session) initialPublication(fresh bool) Publication {
	p := Publication{
		Title: s.Title, Number: s.SuggestedNumber(),
		Outputs: []string{".flac", ".mp3", ".mp4", ".md"},
	}
	if !fresh {
		return p
	}
	var dates []string
	for _, t := range s.Tracks {
		dates = append(dates, media.RecordingDates(t.File)...)
	}
	if len(dates) == 0 {
		for _, t := range s.Tracks {
			info, err := os.Stat(t.File)
			if err == nil && info.Mode().IsRegular() && info.ModTime().Unix() > 0 {
				dates = append(dates, info.ModTime().Format(time.DateOnly))
			}
		}
	}
	slices.Sort(dates)
	dates = slices.Compact(dates)
	if len(dates) == 1 {
		p.Date = dates[0]
	} else {
		p.RecordingDates = dates
	}
	return p
}

// In version 4 this exact name was the producer's only way to save the
// preset. Preserve the choice, not permission to use it on this computer.
func (p *Publication) migrate(version int) {
	if p != nil && version == 4 && p.Show == "Linux Matters" {
		p.Profile = profile.LinuxMatters
		p.Hosts = profile.LinuxMattersHosts
	}
}

// PublicationTimes resolves a wall clock (parsed without a zone) in instant
// order. A skipped time has no match and a repeated time has two.
func PublicationTimes(wall time.Time, zone *time.Location) []time.Time {
	var matches []time.Time
	// Check the actual zone intervals either side of the date. A transition
	// need not move the clock by an hour.
	for start := wall.Add(-24 * time.Hour).In(zone); start.Before(wall.Add(24 * time.Hour)); {
		_, offset := start.Zone()
		_, end := start.ZoneBounds()
		candidate := wall.Add(-time.Duration(offset) * time.Second).In(zone)
		if !candidate.Before(start) && (end.IsZero() || candidate.Before(end)) {
			matches = append(matches, candidate)
		}
		if !end.After(start) {
			break
		}
		start = end
	}
	return matches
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

// TagDate is the publication date written to audio tags. Linux Matters uses
// only the year and month. An unset publication date has no tag.
func (p Publication) TagDate() string {
	date, _, _ := strings.Cut(p.PublishedAt(), "T")
	if p.Profile == profile.LinuxMatters && date != "" {
		return date[:len("2006-01")]
	}
	return date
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
	if err := p.ValidateNumber(); err != nil {
		return err
	}
	return p.ValidateDate()
}

func (p Publication) ValidateNumber() error {
	if p.Number != "" || p.Profile == profile.LinuxMatters {
		if n, err := strconv.Atoi(p.Number); err != nil || n <= 0 || strings.HasPrefix(p.Number, "+") {
			return errors.New("enter a positive episode number")
		}
	}
	return nil
}

func (p Publication) ValidateDate() error {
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
