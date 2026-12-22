//go:build crispasr && cgo

// Command wordvariants tests timing and microphone attribution without reference words.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

const cache = "renders/prepared/hypotheses"

type clip struct{ ID, File, Split, Dialogue string }

type counts struct {
	words, eligible, changed, windows, failures int
	inputMS, extraMS                            int64
	inference                                   time.Duration
}

func main() {
	if len(os.Args) != 3 || !slices.Contains([]string{"dev", "test"}, os.Args[1]) ||
		!slices.Contains([]string{"retry", "agree", "acoustic", "bleed"}, os.Args[2]) {
		log.Fatal("usage: wordvariants dev|test retry|agree|acoustic|bleed")
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		log.Fatal(err)
	}
}

func run(split, method string) error {
	began := time.Now()
	var clips []clip
	if err := read("renders/prepared/worddata/manifest.json", &clips); err != nil {
		return err
	}
	var out string
	var engine *transcription.Engine
	var alignerPath string
	aligner := transcription.Model{
		File: "wav2vec2-xlsr-en-q4_k.gguf", Bytes: 221901472,
		SHA256: "e28e4131af7eb4cc2dc2c15464801f4a6437a5f7cd51f45e5b12883ef7e8bc8f",
	}
	switch method {
	case "bleed":
		out = cache + "/cohere-bleed"
	case "agree":
		out = cache + "/cohere-agree"
	case "retry":
		out = cache + "/cohere-retry"
		i := slices.IndexFunc(transcription.Models, func(m transcription.Model) bool { return m.ID == "cohere" })
		if i < 0 {
			return fmt.Errorf("missing Cohere model")
		}
		var err error
		engine, err = transcription.Open(transcription.Models[i], 4)
		if err != nil {
			return err
		}
		defer engine.Close()
		fmt.Printf("backend=%s load=%s\n", engine.Backend, engine.LoadTime)
	case "acoustic":
		out = cache + "/cohere-acoustic"
		dir, err := transcription.ModelDir()
		if err != nil {
			return err
		}
		if err := aligner.Verify(dir); err != nil {
			return err
		}
		alignerPath = filepath.Join(dir, aligner.File)
	}
	if err := os.MkdirAll(out, 0o700); err != nil {
		return err
	}
	var n counts
	for _, c := range clips {
		if c.Split != split {
			continue
		}
		if !filepath.IsLocal(c.ID) || filepath.Base(c.ID) != c.ID {
			return fmt.Errorf("invalid clip ID")
		}
		name := c.ID + ".json"
		var base transcription.Transcript
		if err := read(filepath.Join(cache, "cohere", name), &base); err != nil {
			return err
		}
		if base.Track != filepath.Base(c.File) {
			return fmt.Errorf("%s: wrong source", c.ID)
		}
		n.inputMS += base.DurationMS
		n.words += len(base.Words)
		words := slices.Clone(base.Words)
		switch method {
		case "agree":
			var nano, parakeet transcription.Transcript
			if err := read(filepath.Join(cache, "nano", name), &nano); err != nil {
				return err
			}
			if err := read(filepath.Join(cache, "parakeet", name), &parakeet); err != nil {
				return err
			}
			if nano.Track != base.Track || parakeet.Track != base.Track ||
				nano.DurationMS != base.DurationMS || parakeet.DurationMS != base.DurationMS {
				return fmt.Errorf("%s: different sources", c.ID)
			}
			a, b := match(base.Words, nano.Words), match(base.Words, parakeet.Words)
			for i, w := range base.Words {
				if a[i].StartMS != nil && b[i].StartMS != nil {
					n.eligible++
					start := median(*w.StartMS, *a[i].StartMS, *b[i].StartMS)
					end := median(*w.EndMS, *a[i].EndMS, *b[i].EndMS)
					words[i].StartMS, words[i].EndMS = &start, &end
				}
			}
		case "bleed":
			var err error
			words, err = n.filterDuplicates(c, clips, base)
			if err != nil {
				return err
			}
		default:
			src, err := transcription.DecodeSource(context.Background(), c.File)
			if err != nil {
				return err
			}
			if method == "retry" {
				n.retry(src, engine, base, words)
			} else {
				n.align(src, alignerPath, base.Words, words)
			}
		}
		if method == "bleed" {
			n.changed += len(base.Words) - len(words)
		} else {
			n.changed += keepOrdered(base.Words, words)
		}
		base.Words = words
		f, err := os.OpenFile(filepath.Join(out, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return err
		}
		err = json.NewEncoder(f).Encode(base)
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return err
		}
	}
	if n.inputMS == 0 {
		return fmt.Errorf("no audio for %s", split)
	}
	fmt.Printf("%s %s words=%d eligible=%d changed=%d windows=%d failures=%d input_ms=%d extra_ms=%d inference=%s total=%s\n",
		split, method, n.words, n.eligible, n.changed, n.windows, n.failures, n.inputMS, n.extraMS, n.inference, time.Since(began))
	return nil
}

// The two microphones in a dialogue share a sample clock. Filter a copy only.
func (n *counts) filterDuplicates(c clip, clips []clip, base transcription.Transcript) ([]transcription.Word, error) {
	var partner clip
	for _, other := range clips {
		if c.Dialogue != "" && c.Dialogue == other.Dialogue && c.ID != other.ID && c.Split == other.Split {
			if partner.ID != "" {
				return nil, fmt.Errorf("expected a pair of microphones")
			}
			partner = other
		}
	}
	if !filepath.IsLocal(partner.ID) || filepath.Base(partner.ID) != partner.ID {
		return nil, fmt.Errorf("missing or invalid partner")
	}
	var other transcription.Transcript
	if err := read(filepath.Join(cache, "cohere", partner.ID+".json"), &other); err != nil {
		return nil, err
	}
	if other.Track != filepath.Base(partner.File) || base.DurationMS != other.DurationMS {
		return nil, fmt.Errorf("inconsistent dialogue")
	}
	a, err := review.Analyse(context.Background(), c.File, nil, 0)
	if err != nil {
		return nil, err
	}
	b, err := review.Analyse(context.Background(), partner.File, nil, 0)
	if err != nil {
		return nil, err
	}
	matched := match(base.Words, other.Words)
	var keep []transcription.Word
	for i, w := range base.Words {
		if v := matched[i]; v.StartMS != nil {
			start, end := max(*w.StartMS, *v.StartMS)/10, min(*w.EndMS, *v.EndMS)/10
			if end-start >= 4 && start >= 0 && end <= int64(min(len(a.Levels), len(b.Levels))) {
				n.eligible++
				var quieter int64
				for j := start; j < end; j++ {
					if b.Levels[j]-a.Levels[j] >= 9 {
						quieter++
					}
				}
				if quieter*2 > end-start {
					continue
				}
			}
		}
		keep = append(keep, w)
	}
	return keep, nil
}

func read(path string, dst any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dst)
}

func median(a, b, c int64) int64 {
	return max(min(a, b), min(max(a, b), c))
}

func nearby(a, b transcription.Word) bool {
	if a.StartMS == nil || a.EndMS == nil || b.StartMS == nil || b.EndMS == nil {
		return false
	}
	d, e := *b.StartMS-*a.StartMS, *b.EndMS-*a.EndMS
	return max(d, -d, e, -e) <= 300 && *b.EndMS-*b.StartMS >= 40
}

// Only accept an unambiguous match in both directions, in source order.
func match(base, other []transcription.Word) []transcription.Word {
	matched := make([]transcription.Word, len(base))
	uses := make([]int, len(other))
	js := make([]int, len(base))
	for i, w := range base {
		js[i] = -1
		label := strings.TrimFunc(w.Text, unicode.IsPunct)
		for j, v := range other {
			if label != "" && nearby(w, v) && strings.EqualFold(label, strings.TrimFunc(v.Text, unicode.IsPunct)) {
				uses[j]++
				if js[i] == -1 {
					js[i] = j
				} else {
					js[i] = -2
				}
			}
		}
	}
	last := -1
	for i, j := range js {
		if j > last && uses[j] == 1 {
			matched[i] = other[j]
			last = j
		}
	}
	return matched
}

func midpoint(dst *transcription.Word, candidate transcription.Word) {
	if nearby(*dst, candidate) {
		start := (*dst.StartMS + *candidate.StartMS) / 2
		end := (*dst.EndMS + *candidate.EndMS) / 2
		dst.StartMS, dst.EndMS = &start, &end
	}
}

func (n *counts) retry(src transcription.Source, engine *transcription.Engine, base transcription.Transcript, words []transcription.Word) {
	var matched []transcription.Word
	var until int64
	for i, w := range base.Words {
		if w.StartMS == nil || w.EndMS == nil {
			continue
		}
		duration := *w.EndMS - *w.StartMS
		afterPause := i > 0 && base.Words[i-1].EndMS != nil && *w.StartMS-*base.Words[i-1].EndMS >= 1000
		if duration > 80 && duration <= 700 && !afterPause {
			continue
		}
		n.eligible++
		if *w.EndMS+500 > until && until < base.DurationMS {
			start := max(0, *w.StartMS-2000)
			until = min(start+6000, base.DurationMS)
			window, err := engine.TranscribeWindow(context.Background(), src, start, until-start)
			n.windows++
			n.extraMS += until - start
			n.inference += window.Inference
			if err != nil {
				log.Print(err)
				n.failures++
				matched = nil
			} else {
				matched = match(base.Words, window.Words)
			}
		}
		if matched != nil {
			midpoint(&words[i], matched[i])
		}
	}
}

func (n *counts) align(src transcription.Source, path string, base, words []transcription.Word) {
	for chunk := range src.Chunks() {
		var indices []int
		var input []transcription.Word
		for i, w := range base {
			if w.StartMS != nil && w.EndMS != nil && *w.StartMS >= chunk.StartMS && *w.EndMS <= chunk.EndMS {
				indices = append(indices, i)
				input = append(input, w)
			}
		}
		if len(input) == 0 {
			continue
		}
		n.windows++
		n.extraMS += chunk.EndMS - chunk.StartMS
		start := time.Now()
		aligned, err := chunk.Align(path, input)
		n.inference += time.Since(start)
		if err != nil {
			log.Print(err)
			n.failures++
			continue
		}
		for j, i := range indices {
			if nearby(base[i], aligned[j]) {
				n.eligible++
				midpoint(&words[i], aligned[j])
			}
		}
	}
}

// Restoring a conflicting pair can expose a new conflict at either side.
func keepOrdered(base, words []transcription.Word) int {
	for {
		reverted := false
		last := -1
		changed := 0
		for i, w := range words {
			if w.StartMS == nil || w.EndMS == nil {
				continue
			}
			if last >= 0 && *words[last].EndMS > *w.StartMS {
				if *base[last].EndMS > *base[i].StartMS {
					log.Fatal("overlapping source words")
				}
				words[last], words[i] = base[last], base[i]
				reverted = true
			}
			if *base[i].StartMS != *w.StartMS || *base[i].EndMS != *w.EndMS {
				changed++
			}
			last = i
		}
		if !reverted {
			return changed
		}
	}
}
