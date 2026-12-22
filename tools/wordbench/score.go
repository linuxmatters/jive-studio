//go:build crispasr && cgo

package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/linuxmatters/jive-studio/internal/transcription"
)

type pair struct {
	Model, ID                         string
	Reference, Hypothesis             int
	Substitution, Placed, Start, Both bool
	Groups                            []string
}

func normalise(s string) string {
	return strings.TrimFunc(strings.ToLower(strings.TrimSpace(s)), func(r rune) bool { return r != '-' && unicode.IsPunct(r) })
}

// Minimum word edits, then most exact matches. Walk forwards so an
// ambiguous single copy of a repeated word maps to the first occurrence.
// Never use the times under test to decide between equal paths.
func align(ref, hyp []string) []int {
	n, m := len(ref), len(hyp)
	unit := n + 1
	cost := make([][]int, n+1)
	for i := n; i >= 0; i-- {
		cost[i] = make([]int, m+1)
		cost[i][m] = (n - i) * unit
		for j := m - 1; j >= 0; j-- {
			if i == n {
				cost[i][j] = (m - j) * unit
				continue
			}
			d := cost[i+1][j+1] - 1
			if ref[i] != hyp[j] {
				d = cost[i+1][j+1] + unit
			}
			cost[i][j] = min(d, cost[i+1][j]+unit, cost[i][j+1]+unit)
		}
	}
	match := make([]int, n)
	j := 0
	for i := range ref {
		match[i] = -1
		for j < m {
			d := unit
			if ref[i] == hyp[j] {
				d = -1
			}
			if cost[i][j] == cost[i+1][j+1]+d {
				match[i] = j
				j++
				break
			}
			if cost[i][j] == cost[i+1][j]+unit {
				break
			}
			j++
		}
	}
	return match
}

func classify(c recording, partner []reference, ref []string) [][]string {
	groups := make([][]string, len(ref))
	for first := 0; first < len(ref); {
		end := first + 1
		for end < len(ref) && c.Words[end].Start-c.Words[end-1].End < 500 {
			end++
		}
		for i := first; i < end; i++ {
			w := c.Words[i]
			g := []string{"all"}
			if w.Filler {
				g = append(g, "filler")
			}
			if i > first && ref[i] == ref[i-1] {
				g = append(g, "repeat")
			}
			if end-first <= 2 {
				g = append(g, "short")
			}
			for _, v := range partner {
				if v.Start < w.End && w.Start < v.End {
					g = append(g, "overlap")
					break
				}
			}
			if len(g) == 1 {
				g = append(g, "ordinary")
			}
			groups[i] = g
		}
		first = end
	}
	return groups
}

type counts struct {
	n, sub, del, timed, starts, both         int
	gainStart, loseStart, gainBoth, loseBoth int
}

func (d *counts) add(p, base pair) {
	d.n++
	if p.Hypothesis < 0 {
		d.del++
	}
	if p.Substitution {
		d.sub++
	}
	if p.Placed {
		d.timed++
	}
	if p.Start {
		d.starts++
	}
	if p.Both {
		d.both++
	}
	if p.Start && !base.Start {
		d.gainStart++
	}
	if !p.Start && base.Start {
		d.loseStart++
	}
	if p.Both && !base.Both {
		d.gainBoth++
	}
	if !p.Both && base.Both {
		d.loseBoth++
	}
}

func interval(hits, n int) string {
	const z = 1.96
	total := float64(n)
	p := float64(hits) / total
	mid := (float64(hits) + z*z/2) / (total + z*z)
	delta := z * math.Sqrt(total*p*(1-p)+z*z/4) / (total + z*z)
	return fmt.Sprintf("%d(%.1f%%[%.1f,%.1f])", hits, 100*p, 100*(mid-delta), 100*(mid+delta))
}

func score(dir *os.Root, clips []recording, models []string, pairs bool) error {
	encoder := json.NewEncoder(os.Stdout)
	base := map[string][]pair{}
	for _, model := range models {
		totals := map[string]*counts{}
		var inserted, unplaced, competing int
		for _, c := range clips {
			data, err := dir.ReadFile(filepath.Join("hypotheses", model, c.ID+".json"))
			if err != nil {
				return err
			}
			var t transcription.Transcript
			if err := json.Unmarshal(data, &t); err != nil {
				return err
			}
			if t.Track != filepath.Base(c.File) || t.DurationMS <= 0 || len(c.Words) == 0 {
				return fmt.Errorf("%s %s: wrong track, missing duration or empty reference", model, c.ID)
			}
			ref := make([]string, len(c.Words))
			for i, w := range c.Words {
				ref[i] = normalise(w.Text)
				if ref[i] == "" || w.Start < 0 || w.End <= w.Start || w.End > t.DurationMS || i > 0 && c.Words[i-1].Start > w.Start {
					return fmt.Errorf("%s: invalid reference %d", c.ID, i)
				}
			}
			var partner []reference
			for _, other := range clips {
				if other.ID != c.ID && c.Dialogue != "" && c.Dialogue == other.Dialogue {
					partner = other.Words
				}
			}
			groups := classify(c, partner, ref)
			var hyp []string
			var positions []int
			for j, w := range t.Words {
				s := normalise(w.Text)
				if s == "" {
					continue
				}
				if w.StartMS == nil || w.EndMS == nil {
					unplaced++
				} else if *w.StartMS < 0 || *w.EndMS <= *w.StartMS || *w.EndMS > t.DurationMS {
					return fmt.Errorf("%s %s: invalid hypothesis %d", model, c.ID, j)
				}
				hyp = append(hyp, s)
				positions = append(positions, j)
			}
			matched := make([]bool, len(hyp))
			for i, j := range align(ref, hyp) {
				p := pair{Model: model, ID: c.ID, Reference: i, Hypothesis: -1, Groups: groups[i]}
				if j >= 0 {
					matched[j] = true
					p.Hypothesis = positions[j]
					p.Substitution = ref[i] != hyp[j]
					w := t.Words[p.Hypothesis]
					if w.StartMS != nil && w.EndMS != nil {
						p.Placed = true
						p.Start = math.Abs(float64(*w.StartMS-c.Words[i].Start)) <= 100
						p.Both = p.Start && math.Abs(float64(*w.EndMS-c.Words[i].End)) <= 100
					}
				}
				if pairs {
					if err := encoder.Encode(p); err != nil {
						return err
					}
					continue
				}
				if model == models[0] {
					base[c.ID] = append(base[c.ID], p)
				}
				for _, g := range p.Groups {
					if totals[g] == nil {
						totals[g] = new(counts)
					}
					totals[g].add(p, base[c.ID][i])
				}
			}
			for j, used := range matched {
				if used {
					continue
				}
				inserted++
				w := t.Words[positions[j]]
				for k, v := range partner {
					if w.StartMS != nil && math.Abs(float64(*w.StartMS-v.Start)) <= 100 && hyp[j] == normalise(v.Text) {
						competing++
						partner = partner[k+1:]
						break
					}
				}
			}
		}
		if pairs {
			continue
		}
		d := totals["all"]
		fmt.Printf("%s WER=%.1f%% S=%d D=%d I=%d unplaced=%d partner=%d\n", model, 100*float64(d.sub+d.del+inserted)/float64(d.n), d.sub, d.del, inserted, unplaced, competing)
		for _, g := range []string{"all", "ordinary", "short", "repeat", "filler", "overlap"} {
			if s := totals[g]; s != nil {
				fmt.Printf("%s n=%d S=%d D=%d timed=%d start=%s both=%s start+%d/-%d both+%d/-%d\n", g, s.n, s.sub, s.del, s.timed, interval(s.starts, s.n), interval(s.both, s.n), s.gainStart, s.loseStart, s.gainBoth, s.loseBoth)
			}
		}
	}
	return nil
}
