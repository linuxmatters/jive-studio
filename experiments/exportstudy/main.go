// Command exportstudy compares recognition on two exports of the same programme.
package main

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"unicode"

	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

const radiusMS = 750

type starts map[string][]int64

func (s starts) near(key string, at, radius int64) (int64, int) {
	var found int64
	var n int
	for _, t := range s[key] {
		if at-radius <= t && t <= at+radius {
			found = t
			n++
		}
	}
	return found, n
}

type mix struct {
	expected, heard starts
}

// Reject both a choice of recognitions and a recognition shared by two words.
func (m mix) match(key string, at int64) (int64, int) {
	t, n := m.heard.near(key, at, radiusMS)
	if n == 1 {
		_, n = m.expected.near(key, t, radiusMS)
	}
	return t, n
}

func token(w transcription.Word) string {
	if w.StartMS == nil || w.EndMS == nil || *w.StartMS < 0 || *w.EndMS <= *w.StartMS {
		return ""
	}
	return strings.ToLower(strings.TrimFunc(strings.TrimSpace(w.Text), unicode.IsPunct))
}

type word struct {
	key, kind                   string
	mic, start, end, output     int
	overlap, neighbour, partner bool
}

func project(s *review.Session, start, length int) ([]word, int) {
	var edits []render.Edit
	for _, c := range s.Cuts {
		a := max(0, c.StartFrame+s.OriginFrame-start)
		b := min(length, c.EndFrame+s.OriginFrame-start)
		if a < b {
			edits = append(edits, render.Edit{Start: a, End: b, Speaker: c.MuteTrack - 1})
		}
	}
	parts, duration := render.Plan(length, len(s.Tracks), review.PlaybackRate, edits)
	var words []word
	var invalid, outside, edge int
	for i, track := range s.Tracks {
		for _, src := range track.Words {
			key := token(src)
			if key == "" {
				invalid++
				continue
			}
			a := review.Frame(*src.StartMS) + track.PaddingFrames - start
			b := review.Frame(*src.EndMS) + track.PaddingFrames - start
			if b <= 0 || a >= length {
				outside++
				continue
			}
			w := word{key: key, mic: i, start: a, end: b}
			var kept, audible int
			for _, p := range parts {
				w.output += max(0, min(a, p.End)-p.Start)
				n := max(0, min(b, p.End)-max(a, p.Start))
				kept += n
				if slices.Contains(p.Speakers, i) {
					audible += n
				}
			}
			switch {
			case a < 0 || b > length:
				edge++
			case audible == b-a:
				w.kind = "retained"
			case kept == 0:
				w.kind = "cut"
			case kept == b-a && audible == 0:
				w.kind = "muted"
			default:
				edge++
			}
			words = append(words, w)
		}
	}
	fmt.Printf("source=%d invalid=%d outside=%d edge=%d decisions=%d\n", len(words)+invalid+outside, invalid, outside, edge, len(edits))
	slices.SortStableFunc(words, func(a, b word) int { return cmp.Compare(a.start, b.start) })
	for i, w := range words {
		for j := i + 1; j < len(words) && words[j].start < w.end; j++ {
			if w.mic != words[j].mic {
				words[i].overlap, words[j].overlap = true, true
			}
		}
	}
	for _, e := range edits {
		var left, right *word
		for i := range words {
			w := &words[i]
			if w.kind != "retained" {
				continue
			}
			if e.Speaker >= 0 && w.mic != e.Speaker {
				if w.start < e.End && w.end > e.Start {
					w.partner = true
				}
				continue
			}
			if w.end <= e.Start && (left == nil || w.end > left.end) {
				left = w
			}
			if w.start >= e.End && right == nil {
				right = w
			}
		}
		for _, w := range []*word{left, right} {
			if w != nil {
				w.neighbour = true
			}
		}
	}
	return words, duration
}

func main() {
	log.SetFlags(0)
	if len(os.Args) != 4 {
		log.Fatal("usage: exportstudy PROJECT.jive UNEDITED.json EDITED.json")
	}
	s, err := review.OpenProject(context.Background(), os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	if !s.Synced() || s.StartFrame == nil || s.EndFrame == nil {
		log.Fatal("set sync, Start and End for this trial")
	}
	length := *s.EndFrame - *s.StartFrame
	words, duration := project(s, *s.StartFrame, length)
	var mixes [2]mix
	for i, frames := range []int{length, duration} {
		path := os.Args[2+i]
		// #nosec G703 -- The producer supplies both transcript paths on the command line.
		data, err := os.ReadFile(path)
		if err != nil {
			log.Fatal(err)
		}
		var t transcription.Transcript
		if err := json.Unmarshal(data, &t); err != nil {
			log.Fatalf("mix %d: %v", i, err)
		}
		if d := t.DurationMS - review.Milliseconds(frames); d < -1 || d > 1 {
			log.Fatalf("mix %d: transcript duration differs from the saved edit by more than 1 ms", i)
		}
		mixes[i] = mix{starts{}, starts{}}
		var invalid int
		for _, w := range t.Words {
			if key := token(w); key != "" {
				mixes[i].heard[key] = append(mixes[i].heard[key], *w.StartMS)
			} else {
				invalid++
			}
		}
		fmt.Printf("mix=%d duration_ms=%d invalid=%d/%d\n", i, t.DurationMS, invalid, len(t.Words))
		for _, w := range words {
			at := review.Milliseconds([]int{w.start, w.output}[i])
			mixes[i].expected[w.key] = append(mixes[i].expected[w.key], at)
		}
	}
	score(words, mixes[0], mixes[1])
}

func score(words []word, before, after mix) {
	groups := make(map[string][]word)
	for _, w := range words {
		if w.kind == "" {
			continue
		}
		groups[w.kind] = append(groups[w.kind], w)
		if w.neighbour {
			groups["neighbour"] = append(groups["neighbour"], w)
		}
		if w.partner {
			groups["partner"] = append(groups["partner"], w)
		}
		if w.kind != "retained" {
			letters := 0
			for _, r := range w.key {
				if unicode.IsLetter(r) || unicode.IsDigit(r) {
					letters++
				}
			}
			_, n := after.expected.near(w.key, review.Milliseconds(w.output), 2*radiusMS)
			if n == 1 && letters >= 4 {
				group := "distinctive-" + w.kind
				groups[group] = append(groups[group], w)
			}
		}
	}
	fmt.Println("group overlap total base_miss base_amb edited_amb missing_or_survivor start_error")
	for _, group := range []string{"retained", "neighbour", "partner", "cut", "muted", "distinctive-cut", "distinctive-muted"} {
		for _, overlap := range []bool{false, true} {
			var total, miss, amb, unsure, changed, shifted int
			for _, w := range groups[group] {
				if w.overlap != overlap {
					continue
				}
				total++
				base, n := before.match(w.key, review.Milliseconds(w.start))
				edited, m := after.match(w.key, review.Milliseconds(w.output))
				switch {
				case n == 0:
					miss++
				case n > 1:
					amb++
				case m > 1:
					unsure++
				case (w.kind == "retained") != (m == 1):
					changed++
				case m == 1:
					if delta := edited - base + review.Milliseconds(w.start-w.output); delta < -100 || delta > 100 {
						shifted++
					}
				}
			}
			eligible := total - miss - amb
			decided := eligible - unsure
			fmt.Printf("%s %t %d %d/%d %d/%d %d/%d %d/%d ", group, overlap, total, miss, total, amb, total, unsure, eligible, changed, decided)
			if group == "retained" || group == "neighbour" || group == "partner" {
				fmt.Printf("%d/%d\n", shifted, decided-changed)
			} else {
				fmt.Println("-")
			}
		}
	}
}
