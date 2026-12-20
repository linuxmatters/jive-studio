// Command eventstudy compares speaker markers against the HCRC Map Task labels.
package main

import (
	"archive/zip"
	"cmp"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io/fs"
	"log"
	"math"
	"os"
	"slices"
	"time"

	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

const dir = "renders/prepared/events/"

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: eventstudy dev|test|episode")
	}
	first, last := 1, 2
	switch os.Args[1] {
	case "dev":
	case "test":
		first, last = 3, 8
	case "episode":
		ep, err := review.Prepare(context.Background(), "renders/trial/cpu/full")
		if err != nil {
			log.Fatal(err)
		}
		if err := json.NewEncoder(os.Stdout).Encode([][]review.Marker{
			review.SpeakerMarkers(ep.Tracks), review.LevelMarkers(ep.Tracks), review.CandidateMarkers(ep.Tracks),
		}); err != nil {
			log.Fatal(err)
		}
		return
	default:
		log.Fatal("usage: eventstudy dev|test|episode")
	}
	if err := run(first, last); err != nil {
		log.Fatal(err)
	}
}

func run(first, last int) error {
	archive, err := zip.OpenReader("renders/prepared/worddata/map.zip")
	if err != nil {
		return err
	}
	defer archive.Close()
	fmt.Println("track,ms,method,kind,reference,predicted,matched")
	for q := first; q <= last; q++ {
		for _, role := range []string{"g", "f"} {
			id := fmt.Sprintf("q%dec1.%s", q, role)
			if err := study(archive, id); err != nil {
				return fmt.Errorf("%s: %w", id, err)
			}
		}
	}
	return nil
}

func study(archive fs.FS, id string) error {
	ref, err := labels(archive, id)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(dir + id + ".wav.cohere.json")
	if err != nil {
		return err
	}
	var t transcription.Transcript
	if err := json.Unmarshal(raw, &t); err != nil {
		return err
	}
	if t.Track != id+".wav" {
		return fmt.Errorf("unexpected source %q", t.Track)
	}
	for _, w := range t.Words {
		if w.StartMS != nil && w.EndMS != nil && (*w.StartMS < 0 || *w.StartMS >= *w.EndMS || *w.EndMS > t.DurationMS+1) {
			return fmt.Errorf("invalid timed word")
		}
	}
	sound, err := review.Analyse(context.Background(), dir+t.Track, t.Words, 0)
	if err != nil {
		return err
	}
	if delta := sound.DurationMS - t.DurationMS; delta < -1 || delta > 1 {
		return fmt.Errorf("transcript duration differs by %d ms", delta)
	}
	tracks := []review.Track{{Sound: sound, Words: t.Words}}
	for _, run := range []struct {
		name   string
		detect func([]review.Track) []review.Marker
	}{{"baseline", review.SpeakerMarkers}, {"level", review.LevelMarkers}, {"candidate", review.CandidateMarkers}} {
		start := time.Now()
		markers := run.detect(tracks)
		fmt.Fprintf(os.Stderr, "%s %s %d us\n", id, run.name, time.Since(start).Microseconds())
		for _, kind := range []string{"Hesitation", "Repetition", "Restart"} {
			var predicted []review.Marker
			for _, m := range markers {
				if m.Kind == kind {
					predicted = append(predicted, m)
				}
			}
			fmt.Printf("%s,%d,%s,%s,", id, sound.DurationMS, run.name, kind)
			if kind == "Restart" {
				fmt.Printf(",%d,\n", len(predicted))
				continue
			}
			n := matches(ref[kind], predicted)[kind]
			fmt.Printf("%d,%d,%d\n", len(ref[kind]), len(predicted), n)
		}
	}
	for _, method := range []string{"sound", "background"} {
		gaps := sounds(tracks[0], method)
		n := matches(ref["noise"], gaps)
		for _, kind := range []string{"breath", "laugh", "cough"} {
			fmt.Printf("%s,%d,%s,%s,%d,%d,%d\n", id, sound.DurationMS, method, kind,
				len(ref[kind]), len(gaps), n[kind])
		}
	}
	return nil
}

// Count each occurrence once, in order. A second attempt must not rescue a
// missing first one, even if it starts within the 250 ms tolerance.
func matches(ref, predicted []review.Marker) map[string]int {
	n := make(map[string]int)
	for _, r := range ref {
		for len(predicted) > 0 && (predicted[0].StartMS < r.StartMS-250 || predicted[0].EndMS <= r.StartMS) {
			predicted = predicted[1:]
		}
		if len(predicted) > 0 && predicted[0].StartMS <= r.StartMS+250 && predicted[0].StartMS < r.EndMS {
			n[r.Kind]++
			predicted = predicted[1:]
		}
	}
	return n
}

// Map Task disfluencies can be nested in either side of a repair.
type element struct {
	XMLName  xml.Name
	Type     string    `xml:"type,attr"`
	Start    float64   `xml:"start,attr"`
	End      float64   `xml:"end,attr"`
	Time     float64   `xml:"time,attr"`
	Text     string    `xml:",chardata"`
	Children []element `xml:",any"`
}

func labels(archive fs.FS, id string) (map[string][]review.Marker, error) {
	ref := make(map[string][]review.Marker)
	for _, path := range []string{"timed-units/" + id + ".timed-units.xml", "disfluencies/" + id + ".disf.xml"} {
		data, err := fs.ReadFile(archive, "maptaskv2-2/Data/"+path)
		if err != nil {
			return nil, err
		}
		var root element
		if err := xml.Unmarshal(data, &root); err != nil {
			return nil, err
		}
		pending := root.Children
		for len(pending) > 0 {
			e := pending[0]
			pending = append(pending[1:], e.Children...)
			var kind string
			switch e.XMLName.Local {
			case "tu":
				switch e.Text {
				case "uh", "um", "er", "erm", "eh", "ehm":
					kind = "Hesitation"
				}
			case "noi":
				switch e.Type {
				case "inbreath", "outbreath", "breath":
					kind = "breath"
				case "laugh", "cough":
					kind = e.Type
				}
			case "disf":
				if e.Type == "r" {
					kind, e.End = "Repetition", 0
					for _, child := range e.Children {
						if child.XMLName.Local == "ip" {
							e.End = child.Time
						}
					}
				}
			}
			if kind == "" {
				continue
			}
			if e.End <= e.Start {
				return nil, fmt.Errorf("invalid %s at %fs", kind, e.Start)
			}
			label := review.Marker{Kind: kind, StartMS: int64(math.Round(e.Start * 1000)), EndMS: int64(math.Round(e.End * 1000))}
			ref[kind] = append(ref[kind], label)
			if e.XMLName.Local == "noi" {
				ref["noise"] = append(ref["noise"], label)
			}
		}
	}
	for _, events := range ref {
		slices.SortFunc(events, func(a, b review.Marker) int { return cmp.Compare(a.StartMS, b.StartMS) })
	}
	return ref, nil
}

// Test the untyped sound-without-text diagnostic, not a noise classifier.
func sounds(t review.Track, method string) []review.Marker {
	threshold := -45.0
	if method == "background" {
		ordered := slices.Clone(t.Sound.Levels)
		slices.Sort(ordered)
		threshold = max(-60, min(-40, ordered[len(ordered)/5]+6))
	}
	levels := slices.Clone(t.Sound.Levels)
	for _, w := range t.Words {
		if w.StartMS != nil && w.EndMS != nil {
			for i := *w.StartMS / 10; i < min((*w.EndMS+9)/10, int64(len(levels))); i++ {
				levels[i] = -120
			}
		}
	}
	var markers []review.Marker
	for i := 0; i < len(levels); i++ {
		start := i
		for i < len(levels) && levels[i] >= threshold {
			i++
		}
		if i-start >= 20 {
			markers = append(markers, review.Marker{StartMS: int64(start) * 10, EndMS: int64(i) * 10})
		}
	}
	return markers
}
