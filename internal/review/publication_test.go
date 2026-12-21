package review

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/profile"
)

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
}
