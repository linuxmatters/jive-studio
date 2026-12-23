package review

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/linuxmatters/jive-studio/internal/profile"
)

type WebsiteDraft struct {
	Text, Generated string
}

type MP3Measurement struct {
	Key      string
	Bytes    int64
	Duration time.Duration
	Modified int64
	Selected string `json:",omitempty"` // Filename only. The path stays on this computer.
}

func (m MP3Measurement) Clock() string {
	seconds := int64(m.Duration / time.Second)
	return fmt.Sprintf("%02d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
}

// MP3Key identifies the audio, chapters and tags, not the local paths or
// the notes, video IDs and other formats that travel with the project.
func (s *Session) MP3Key() string {
	p, m := s.Publication, s.Music
	clip := func(c *Clip) *Clip {
		if c == nil {
			return nil
		}
		return &Clip{SHA256: c.SHA256, Cue: c.VoiceEntry()}
	}
	m.Channels = m.OutputChannels()
	m.Breaks = slices.Clone(m.Breaks)
	for i, b := range m.Breaks {
		m.Breaks[i].Clip = clip(b.EffectiveClip(m))
	}
	m.Intro, m.Outro, m.Sting = clip(m.Intro), clip(m.Outro), nil
	// Raise the mix version when the same edit starts to sound different.
	// Earlier exports then show as out of date.
	const mix = 2
	data, _ := json.Marshal([]any{
		mix, s.recordingHashes, s.CueFrames, s.OriginFrame, s.StartFrame, s.EndFrame, append([]Cut(nil), s.Cuts...), m,
		p.Profile, p.Show, p.Number, p.Title, p.TagDate(),
	})
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

const plainWebsite = `---
draft: true
title: <title>
summary: <summary>
Date: <date>
podcast_duration: <duration>
podcast_bytes: <bytes>
episode: <nn>
youtube: <youtube>
peertube: <peertube>
hosts: <hosts>
guests: <guests>
sponsors: <sponsors>
---
`

func websiteParts(text string) ([]string, string) {
	if rest, ok := strings.CutPrefix(text, "---\n"); ok {
		if header, body, found := strings.Cut(rest, "\n---\n"); found {
			// Keep each list with its key so a refresh cannot replace
			// the key but leave the previous profile's IDs behind.
			lines := strings.Split(header, "\n")
			fields := lines[:0]
			for len(lines) > 0 {
				n := 1
				for n < len(lines) && strings.HasPrefix(lines[n], " - ") {
					n++
				}
				fields = append(fields, strings.Join(lines[:n], "\n"))
				lines = lines[n:]
			}
			return fields, body
		}
	}
	return nil, text
}

func websiteText(header []string, body string) string {
	if header == nil {
		return body
	}
	return "---\n" + strings.Join(header, "\n") + "\n---\n" + body
}

func (p Publication) websiteTemplate(template string, measured bool) string {
	if template == "" {
		template = plainWebsite
	}
	var duration, size string
	if measured {
		duration = p.MP3.Clock()
		size = strconv.FormatInt(p.MP3.Bytes, 10)
	}
	tokens := strings.NewReplacer(
		"<nn>", p.Number, "<title>", p.Title, "<summary>", p.Summary, "<show>", p.Show,
		"<date>", p.PublishedAt(), "<youtube>", p.YouTubeID, "<peertube>", p.PeerTubeID,
		"<duration>", duration, "<bytes>", size,
		"<hosts>", p.Hosts, "<guests>", p.Guests, "<sponsors>", p.Sponsors)
	template = strings.ReplaceAll(template, "\r\n", "\n")
	if strings.HasPrefix(template, "---\n") && strings.HasSuffix(template, "\n---") {
		template += "\n"
	}
	header, body := websiteParts(template)
	// The bundled template contains example values rather than tokens.
	if p.Profile == profile.LinuxMatters {
		fields := map[string]string{
			"title": "<title>", "summary": "<summary>", "Date": "<date>", "episode": "<nn>",
			"podcast_file":     "https://audio.linuxmatters.net/LMP<nn>.mp3",
			"podcast_duration": "<duration>", "podcast_bytes": "<bytes>",
			"#youtube": "<youtube>", "#peertube": "<peertube>",
		}
		// Use the supplied lists unless an older episode set its own IDs.
		if p.Hosts != "" || strings.Contains(p.Website.Generated, "\nhosts: []\n") {
			fields["hosts"] = "<hosts>"
		}
		if p.Guests != "" {
			fields["guests"] = "<guests>"
		}
		if p.Sponsors != "" {
			fields["sponsors"] = "<sponsors>"
		}
		for i, line := range header {
			key, _, _ := strings.Cut(line, ":")
			if field, ok := fields[key]; ok {
				header[i] = strings.TrimPrefix(key, "#") + ": " + field
			}
		}
	}
	for i, line := range header {
		key, raw, ok := strings.Cut(line, ":")
		if !ok || tokens.Replace(raw) == raw {
			continue
		}
		token := strings.Trim(strings.TrimSpace(raw), `"'`)
		value := tokens.Replace(token)
		switch token {
		case "<hosts>", "<guests>", "<sponsors>":
			var ids []string
			for id := range strings.SplitSeq(value, ",") {
				if id = strings.TrimSpace(id); id != "" {
					ids = append(ids, strconv.Quote(id))
				}
			}
			value = "[" + strings.Join(ids, ", ") + "]"
		case "<bytes>", "<date>":
			if value == "" {
				value = "null"
			}
		default:
			if (token == "<youtube>" || token == "<peertube>") && value == "" {
				key = "#" + key
			}
			value = strconv.Quote(value)
		}
		header[i] = key + ": " + value
	}
	return websiteText(header, tokens.Replace(body))
}

var (
	websiteHTML = regexp.MustCompile(`(?i)</?[a-z][a-z0-9-]*(?:\s+[^>]*)?/?>|<!--`)
	websiteLink = regexp.MustCompile(`(?m)(?:\]\(\s*|^\s*\[[^]]+\]:\s*)<?([^\s)>]+)`)
	absoluteURL = regexp.MustCompile(`(?i)^[a-z][a-z0-9+.-]*:`)
)

// RefreshWebsite updates only lines that still match the last generated
// draft. A producer can edit or remove any field, including a URL.
func (s *Session) RefreshWebsite(template string) (WebsiteDraft, []string) {
	p := s.Publication
	var warnings []string
	measured := false
	switch {
	case p.MP3.Bytes <= 0 || p.MP3.Duration <= 0:
		warnings = append(warnings, "MP3 not measured")
	case p.MP3.Key != s.MP3Key():
		warnings = append(warnings, "MP3 out of date")
	default:
		measured = true
	}
	fresh := p.websiteTemplate(template, measured)
	header, body := websiteParts(fresh)
	d := p.Website
	if d.Text != d.Generated {
		old, before := websiteParts(d.Generated)
		edited, notes := websiteParts(d.Text)
		if before != notes {
			// User templates can include measurements in the Markdown.
			// Do not search for numbers or other fragments in edited prose.
			lines := strings.Split(notes, "\n")
			previous, next := strings.Split(before, "\n"), strings.Split(body, "\n")
			check := len(previous) != len(next)
			for i, line := range previous {
				if len(previous) != len(next) || line == next[i] {
					continue
				}
				if i >= len(lines) || line != lines[i] {
					check = true
					continue
				}
				lines[i] = next[i]
			}
			if check {
				warnings = append(warnings, "Check edited notes")
			}
			body = strings.Join(lines, "\n")
		}
		if !slices.Equal(edited, old) {
			fields := make(map[string]string)
			for _, line := range header {
				if key, _, ok := strings.Cut(strings.TrimPrefix(line, "#"), ":"); ok {
					fields[key] = line
				}
			}
			for i, line := range edited {
				key, _, _ := strings.Cut(strings.TrimPrefix(line, "#"), ":")
				if replacement, ok := fields[key]; ok && slices.Contains(old, line) {
					edited[i] = replacement
				}
			}
			if !slices.Equal(edited, header) {
				warnings = append(warnings, "Check edited front matter")
			}
			header = edited
		}
	}
	if websiteHTML.MatchString(body) {
		warnings = append(warnings, "HTML in notes")
	}
	for _, link := range websiteLink.FindAllStringSubmatch(body, -1) {
		if !absoluteURL.MatchString(link[1]) {
			warnings = append(warnings, "Relative link")
			break
		}
	}
	return WebsiteDraft{Text: websiteText(header, body), Generated: fresh}, warnings
}
