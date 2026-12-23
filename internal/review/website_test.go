package review

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWebsiteRefreshKeepsManualEdits(t *testing.T) {
	template := strings.Replace(plainWebsite, "\n---\n", "\npodcast_file: \"https://example.org/GC<nn>.mp3\"\n---\nIn this episode:\n", 1)
	s, root := preparedSession(t)
	p := &Publication{Number: "12", Title: `It's "Linux"`}
	s.Publication = p
	d, _ := s.RefreshWebsite(template)
	if !strings.Contains(d.Text, `title: "It's \"Linux\""`) {
		t.Fatalf("incorrect YAML: %s", d.Text)
	}
	d.Text = strings.Replace(d.Text, `title: "It's \"Linux\""`, "title: Custom", 1) + "\nMy notes.\n"
	p.Website = d
	p.PublishDate, p.PublishTime, p.PublishOffset = "2026-07-01", "16:00", "+01:00"
	p.MP3 = MP3Measurement{Key: s.MP3Key(), Bytes: 42890, Duration: 3661999 * time.Millisecond}
	path := filepath.Join(root, "episode.jive")
	if err := s.SaveProject(t.Context(), path); err != nil {
		t.Fatal(err)
	}
	s, err := OpenProject(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	p = s.Publication
	p.PublishTime = "17:00"
	p.YouTubeID, p.PeerTubeID = "youtube-id", "peertube-id"
	p.Summary = "New summary"
	d, warnings := s.RefreshWebsite(template)
	for _, want := range []string{
		"title: Custom", "My notes.", `summary: "New summary"`,
		"2026-07-01T17:00:00+01:00", "https://example.org/GC12.mp3",
		"\nyoutube: \"youtube-id\"", "\npeertube: \"peertube-id\"", "podcast_bytes: 42890", "01:01:01",
	} {
		if !strings.Contains(d.Text, want) {
			t.Errorf("missing %s after refresh: %s", want, d.Text)
		}
	}
	if len(warnings) == 0 {
		t.Error("manual override needs review")
	}
}

func TestWebsiteRejectsOldMix(t *testing.T) {
	s := Session{Publication: &Publication{}, Music: Music{Intro: &Clip{File: "intro.flac", SHA256: "same"}}}
	s.Publication.MP3 = MP3Measurement{Key: s.MP3Key(), Bytes: 45000, Duration: time.Minute}
	s.Music.Intro.File = "moved.flac"
	s.Publication.Website, _ = s.RefreshWebsite("Size: <bytes>\n<duration>")
	if !strings.Contains(s.Publication.Website.Text, "45000") {
		t.Fatal("moving a clip invalidated the MP3")
	}
	s.Publication.Website.Text += "\nNotes to keep."
	s.Cuts = []Cut{{StartFrame: 21, EndFrame: 1300}}
	d, warnings := s.RefreshWebsite("Size: <bytes>\n<duration>")
	if strings.Contains(d.Text, "45000") || !strings.Contains(d.Text, "Notes to keep.") || len(warnings) == 0 {
		t.Fatalf("applied an earlier export to a new cut: %s", d.Text)
	}
}

func TestPublicationDateControlsMP3(t *testing.T) {
	p := &Publication{Date: "2026-12-22"}
	s := Session{Publication: p}
	if tag := p.TagDate(); tag != "" {
		t.Fatalf("recording date reached the tag: %q", tag)
	}
	p.PublishDate, p.PublishTime, p.PublishOffset = "2027-01-05", "15:30", "+00:00"
	key := s.MP3Key()
	if tag := p.TagDate(); tag != "2027-01-05" {
		t.Fatalf("got %q, want the publication date", tag)
	}
	p.PublishDate = "2027-01-12"
	if s.MP3Key() == key {
		t.Error("kept an MP3 with the previous publication date")
	}
}
