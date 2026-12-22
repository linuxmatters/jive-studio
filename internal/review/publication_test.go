package review

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/linuxmatters/jive-studio/internal/profile"
)

func TestPublicationClocksAtDaylightSavingChanges(t *testing.T) {
	zone, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Fatal(err)
	}
	for clock, want := range map[string]string{
		"2027-03-28 01:30": "",
		"2027-10-31 01:30": "BST+01:00 GMT+00:00",
	} {
		wall, err := time.Parse("2006-01-02 15:04", clock)
		if err != nil {
			t.Fatal(err)
		}
		var offsets []string
		for _, instant := range PublicationTimes(wall, zone) {
			offsets = append(offsets, instant.Format("MST-07:00"))
		}
		if got := strings.Join(offsets, " "); got != want {
			t.Errorf("London %s resolves to %q, want %q", clock, got, want)
		}
	}
}

func TestPublicationHandover(t *testing.T) {
	s, root := preparedSession(t)
	cache := filepath.Join(s.dir, "session.json")
	legacy := `{"Version":4,"Edits":{"CueFrames":[null,null],"Publication":{"Show":"Linux Matters","Number":"41","Date":"2027-10-21"}}}`
	if err := os.WriteFile(cache, []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	paths := []string{s.Tracks[0].File, s.Tracks[1].File}
	ctx := t.Context()
	s, err := OpenSession(ctx, root, paths, nil)
	if err != nil {
		t.Fatal(err)
	}
	p := s.Publication
	if p.Profile != profile.LinuxMatters || p.Hosts != profile.LinuxMattersHosts || p.Date != "2027-10-21" || p.PublishedAt() != "" {
		t.Fatalf("legacy recording date became a release or profile defaults were lost: %+v", p)
	}

	// The same wall clock occurs twice when British summer time ends.
	p.PublishDate, p.PublishTime, p.PublishOffset = "2027-10-31", "01:30", "+01:00"
	p.Hosts, p.Guests, p.Sponsors = "", "guest", "sponsor"
	p.Summary, p.YouTubeID, p.PeerTubeID = "It's **café** time", "watch", "short"
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	cached, err := OpenSession(ctx, root, paths, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cached.Publication, p) || cached.Publication.PublishedAt() != "2027-10-31T01:30:00+01:00" {
		t.Fatal("cache changed the episode fields or summer time offset")
	}
	cached.Publication.PublishOffset = "+00:00"
	cached.Publication.PublishZone = "Europe/London"
	path := filepath.Join(root, "handover.jive")
	if err := cached.SaveProject(ctx, path); err != nil {
		t.Fatal(err)
	}
	opened, err := OpenProject(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(opened.Publication, cached.Publication) || opened.Publication.PublishedAt() != "2027-10-31T01:30:00+00:00" {
		t.Fatal("project changed the episode fields or winter time offset")
	}
	draft, _ := opened.RefreshWebsite("Date: <date>")
	if !strings.Contains(draft.Text, "Date: 2027-10-31T01:30:00+00:00") {
		t.Fatal("handed-over website used another publication instant")
	}
}
