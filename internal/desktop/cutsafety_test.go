//go:build cutsafety

package desktop

import (
	"archive/zip"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

// Offline study only. Use the saved full-length recordings and hypotheses.
// See docs/research/cut-safety.md for the sampling rule and denominators.
func TestCutSafety(t *testing.T) {
	corpus := os.Getenv("JIVE_STUDIO_CORPUS")
	if corpus == "" {
		t.Skip("set JIVE_STUDIO_CORPUS to the prepared corpus")
	}
	first, last := 1, 2
	switch os.Getenv("CUT_STUDY") {
	case "reserved":
		first, last = 3, 8
	case "dev":
		if os.Getenv("JIVE_STUDIO_RECORDINGS") == "" || os.Getenv("EP98_SESSION") == "" {
			t.Skip("set JIVE_STUDIO_RECORDINGS and EP98_SESSION for the episode check")
		}
		measureEpisode(t)
	default:
		t.Fatal("choose dev or reserved")
	}
	archive, err := zip.OpenReader(filepath.Join(corpus, "worddata", "map.zip"))
	checkStudy(t, err)
	defer archive.Close()
	for q := first; q <= last; q++ {
		id := fmt.Sprintf("q%dec1", q)
		e := trialEditor(t, []string{id + ".g", id + ".f"}, []int64{0, 0})
		choices := studySelections(&e)
		for i := range choices {
			c := &choices[i]
			e.from, e.to = c.start, c.end
			a, _, ok, _ := e.selectedAudio()
			if !ok {
				t.Fatal("uncuttable text")
			}
			c.audio = a
			current := e.atRisk(a) != ""
			c.prompt = [4]bool{current, current || e.extraRisk(a, false) != "", current || e.extraRisk(a, true) != "", true}
			if current {
				e.notice = ""
				e.cutAudio(false)
				if e.notice != "Other speech overlaps. Use Cut all voices to confirm." {
					t.Fatal("Delete did not stop at the overlap")
				}
			}
		}
		// Do not open any human labels until all decisions have been made.
		units, laughs := studyLabels(t, &archive.Reader, &e)
		scoreChoices(id, choices, units, laughs)
	}
}

func checkStudy(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func trialEditor(t *testing.T, ids []string, cues []int64) editor {
	corpus := os.Getenv("JIVE_STUDIO_CORPUS")
	root, err := os.OpenRoot(corpus)
	checkStudy(t, err)
	defer root.Close()
	s := &review.Session{}
	for i, id := range ids {
		path := filepath.Join(corpus, "events", id+".wav")
		hyp := "events/" + id + ".wav.cohere.json"
		if len(ids) == 3 {
			path = filepath.Join(os.Getenv("JIVE_STUDIO_RECORDINGS"), "LMP-98-"+id+"-LUFS-16-processed.flac")
			hyp = fmt.Sprintf("sessions/%s/%d.json", os.Getenv("EP98_SESSION"), i)
		}
		data, err := root.ReadFile(hyp)
		checkStudy(t, err)
		var tr transcription.Transcript
		checkStudy(t, json.Unmarshal(data, &tr))
		if tr.Track != filepath.Base(path) {
			t.Fatal("wrong recording", tr.Track)
		}
		sound, err := review.Analyse(t.Context(), path, tr.Words, 0)
		checkStudy(t, err)
		if d := sound.DurationMS - tr.DurationMS; d < -1 || d > 1 {
			t.Fatal("wrong duration", id, d)
		}
		s.Tracks = append(s.Tracks, review.Track{Name: id, File: path, Sound: sound, Words: tr.Words})
		s.CueFrames = append(s.CueFrames, new(review.Frame(cues[i])))
	}
	s, err = s.WithCue(0, s.CueFrames[0])
	checkStudy(t, err)
	e, err := projectReview(t.Context(), s.Episode, nil)
	checkStudy(t, err)
	e.attachSession(s)
	e.initPresenters()
	fmt.Println(ids[0], "unplaced", e.unplaced, "frames", e.length)
	return e
}

type choice struct {
	span
	kind     string
	audio    edit
	selected [3]span // first to last selected word per microphone
	prompt   [4]bool
}

func studySelections(e *editor) []choice {
	var choices []choice
	prev := -1
	for i, row := range e.turns {
		if row.Speaker < 0 {
			continue
		}
		n := len(row.Words)
		add := func(kind string, first, begin, end int) {
			c := choice{kind: kind, span: span{e.spans[first][begin].start, e.spans[i][end].end}}
			for j := first; j <= i; j++ {
				r := e.turns[j]
				if r.Speaker < 0 {
					continue
				}
				for k, w := range r.Words {
					if j == first && k < begin || j == i && k > end {
						continue
					}
					p := &c.selected[r.Speaker]
					if p.end == 0 || w.Start < p.start {
						p.start = w.Start
					}
					p.end = max(p.end, w.End)
				}
			}
			choices = append(choices, c)
		}
		add("word", i, n/2, n/2)
		if n > 1 {
			add("row", i, 0, n-1)
		}
		if prev >= 0 {
			add("pair", prev, 0, n-1)
		}
		prev = i
	}
	return choices
}

func measureEpisode(t *testing.T) {
	e := trialEditor(t, []string{"mark", "martin", "popey"}, []int64{64600, 64590, 64520})
	choices := studySelections(&e)
	for method, name := range []string{"current", "level", "relative", "always"} {
		var elapsed []time.Duration
		var prompts, pairs, mixed, pairPrompts, mixedPrompts int
		for _, c := range choices {
			start := time.Now()
			e.from, e.to = c.start, c.end
			a, _, ok, _ := e.selectedAudio()
			warn := method == 3 || e.atRisk(a) != "" || method != 0 && e.extraRisk(a, method == 2) != ""
			elapsed = append(elapsed, time.Since(start))
			if !ok {
				t.Fatal("uncuttable selection")
			}
			if warn {
				prompts++
			}
			if c.kind == "pair" {
				pairs++
				if warn {
					pairPrompts++
				}
			}
			if a.Speaker < 0 {
				mixed++
				if warn {
					mixedPrompts++
				}
			}
		}
		slices.Sort(elapsed)
		n := len(elapsed)
		fmt.Printf("98 %s prompts %d/%d pairs %d/%d mixed %d/%d p50 %v p95 %v max %v\n",
			name, prompts, n, pairPrompts, pairs, mixedPrompts, mixed, elapsed[(n-1)/2], elapsed[(95*n-1)/100], elapsed[n-1])
	}
}

type speechUnit struct {
	span
	mic, short int
	missing    bool
}

func studyLabels(t *testing.T, archive fs.FS, e *editor) ([]speechUnit, []edit) {
	var units []speechUnit
	var laughs []edit
	for mic, track := range e.session.Tracks {
		data, err := fs.ReadFile(archive, "maptaskv2-2/Data/timed-units/"+track.Name+".timed-units.xml")
		checkStudy(t, err)
		var labels struct {
			Units []struct {
				Start *float64 `xml:"start,attr"`
				End   *float64 `xml:"end,attr"`
			} `xml:"tu"`
			Noises []struct {
				Kind  string  `xml:"type,attr"`
				Start float64 `xml:"start,attr"`
				End   float64 `xml:"end,attr"`
			} `xml:"noi"`
		}
		checkStudy(t, xml.Unmarshal(data, &labels))
		for _, n := range labels.Noises {
			if n.Kind == "laugh" && n.End > n.Start {
				laughs = append(laughs, edit{int(math.Round(n.Start * playbackRate)), int(math.Round(n.End * playbackRate)), mic})
			}
		}
		first := len(units)
		for _, u := range labels.Units {
			if u.Start == nil || u.End == nil {
				continue
			}
			a, b := int(math.Round(*u.Start*playbackRate)), int(math.Round(*u.End*playbackRate))
			if a < 0 || b <= a || b > e.sourceLengths[mic] {
				continue
			}
			absent := true
			for _, w := range track.Words {
				if w.StartMS != nil && review.Frame(*w.StartMS) < b && review.Frame(*w.EndMS) > a {
					absent = false
					break
				}
			}
			units = append(units, speechUnit{span: span{a, b}, mic: mic, missing: absent})
		}
		if len(units) == first {
			t.Fatal("no labels", track.Name)
		}
		fmt.Println(track.Name, "labels", len(units)-first, "unavailable", len(labels.Units)-(len(units)-first))
		slices.SortStableFunc(units[first:], func(a, b speechUnit) int { return a.start - b.start })
		for i := first; i < len(units); {
			j := i + 1
			end := units[i].end
			for j < len(units) && units[j].start-end < playbackRate/2 {
				end = max(end, units[j].end)
				j++
			}
			if j-i <= 2 {
				for k := i; k < j; k++ {
					units[k].short = i + 1
				}
			}
			i = j
		}
	}
	return units, laughs
}

// A run is missed if any selection can remove it without confirmation.
func scoreChoices(id string, choices []choice, units []speechUnit, laughs []edit) {
	const minOverlap = playbackRate * 40 / 1000
	for method, name := range []string{"current", "level", "relative", "always"} {
		var total, risk, misses, extra, unmatched, clear, strict, edges, unsupported int
		var short, shortMiss, missing, missingMiss, both, bothMiss int
		var laughter, laughPrompts, laughOnly, laughOnlyPrompts, supportedMiss, supportedAbsentMiss int
		var pairs, pairRisk, pairMiss, pairUnmatched, mixed, mixedRisk, mixedMiss, mixedUnmatched int
		runs, lost := map[int]bool{}, map[int]bool{}
		for _, c := range choices {
			a, warn := c.audio, c.prompt[method]
			var supported [3]bool
			var conflict, reply, absent, absentReply, split bool
			for _, u := range units {
				if u.end <= a.Start || u.start >= a.End {
					continue
				}
				p := c.selected[u.mic]
				if p.start < u.end && p.end > u.start {
					supported[u.mic] = true
					for _, edge := range []int{a.Start, a.End} {
						if edge-u.start >= minOverlap && u.end-edge >= minOverlap {
							split = true
						}
					}
					continue
				}
				if min(u.end, a.End)-max(u.start, a.Start) < minOverlap {
					continue
				}
				conflict = true
				absent = absent || u.missing
				if u.short != 0 {
					reply = true
					absentReply = absentReply || u.missing
					runs[u.short] = true
					if !warn {
						lost[u.short] = true
					}
				}
			}
			count := func(n *int, yes bool) {
				if yes {
					*n++
				}
			}
			ok := true
			for mic, p := range c.selected {
				if p.end > 0 && !supported[mic] {
					ok = false
				}
			}
			total++
			count(&unsupported, !ok)
			count(&edges, split)
			count(&risk, conflict)
			count(&misses, conflict && !warn)
			count(&extra, conflict && !c.prompt[0] && warn)
			count(&unmatched, !conflict && warn)
			count(&clear, !conflict && !warn)
			count(&strict, !conflict && !warn && !split && ok)
			count(&short, reply)
			count(&shortMiss, reply && !warn)
			count(&missing, absent)
			count(&missingMiss, absent && !warn)
			count(&supportedMiss, ok && conflict && !warn)
			count(&supportedAbsentMiss, ok && absent && !warn)
			for _, l := range laughs {
				if c.selected[l.Speaker].end == 0 && min(l.End, a.End)-max(l.Start, a.Start) >= minOverlap {
					laughter++
					count(&laughPrompts, warn)
					count(&laughOnly, !conflict)
					count(&laughOnlyPrompts, !conflict && warn)
					break
				}
			}
			count(&both, absentReply)
			count(&bothMiss, absentReply && !warn)
			if c.kind == "pair" {
				pairs++
				count(&pairRisk, conflict)
				count(&pairMiss, conflict && !warn)
				count(&pairUnmatched, !conflict && warn)
			}
			if a.Speaker < 0 {
				mixed++
				count(&mixedRisk, conflict)
				count(&mixedMiss, conflict && !warn)
				count(&mixedUnmatched, !conflict && warn)
			}
		}
		fmt.Println(id, name, "n", total, "risk", risk, "miss", misses, "caughtExtra", extra,
			"unmatched", unmatched, "clear", clear, "strict", strict, "split", edges, "unsupported", unsupported,
			"short", short, shortMiss, "missing", missing, missingMiss, "both", both, bothMiss, "runs", len(runs), len(lost),
			"pairs", pairs, pairRisk, pairMiss, pairUnmatched, "mixed", mixed, mixedRisk, mixedMiss, mixedUnmatched,
			"supportedMiss", supportedMiss, supportedAbsentMiss, "laugh", laughter, laughPrompts, laughOnly, laughOnlyPrompts)
	}
}
