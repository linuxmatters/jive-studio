package review

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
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
	ctx := t.Context()
	p := s.Publication
	p.Show, p.Number, p.Date = "Garden Chat", "41", "2027-10-21"

	// The same wall clock occurs twice when British summer time ends.
	p.PublishDate, p.PublishTime, p.PublishOffset = "2027-10-31", "01:30", "+01:00"
	p.Hosts, p.Guests, p.Sponsors = "", "guest", "sponsor"
	p.Summary, p.YouTubeID, p.PeerTubeID = "It's **café** time", "watch", "short"
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	closeSession(t, s)
	cached := openSession(t, root, s.Tracks[0].File, s.Tracks[1].File)
	if !reflect.DeepEqual(cached.Publication, p) || cached.Publication.PublishedAt() != "2027-10-31T01:30:00+01:00" {
		t.Fatal("cache changed the episode fields or summer time offset")
	}
	cached.Publication.PublishOffset = "+00:00"
	cached.Publication.PublishZone = "Europe/London"
	path := filepath.Join(root, "handover.jive")
	if err := cached.SaveProject(ctx, path); err != nil {
		t.Fatal(err)
	}
	closeSession(t, cached)
	opened := openProject(t, path)
	if !reflect.DeepEqual(opened.Publication, cached.Publication) || opened.Publication.PublishedAt() != "2027-10-31T01:30:00+00:00" {
		t.Fatal("project changed the episode fields or winter time offset")
	}
	draft, _ := opened.RefreshWebsite("Date: <date>")
	if !strings.Contains(draft.Text, "Date: 2027-10-31T01:30:00+00:00") {
		t.Fatal("handed-over website used another publication instant")
	}
}
