//go:build crispasr && cgo

// Command alignstudy writes private episode 98 timing comparisons as JSON lines.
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

	"github.com/linuxmatters/jive-studio/internal/transcription"
)

var weights = transcription.Model{
	Source:   "https://huggingface.co/cstr/wav2vec2-large-xlsr-53-english-GGUF",
	Revision: "3de5f69700e163286eaae85952fba9bf4ab761f6",
	Licence:  "Apache-2.0",
	File:     "wav2vec2-xlsr-en-q4_k.gguf",
	Bytes:    221901472,
	SHA256:   "e28e4131af7eb4cc2dc2c15464801f4a6437a5f7cd51f45e5b12883ef7e8bc8f",
}

type clip struct {
	ID, Track   string
	StartSample int64 `json:"start_sample"`
	EndSample   int64 `json:"end_sample"`
	SampleRate  int64 `json:"sample_rate"`
}

type comparison struct {
	Track, Model, SHA256 string
	Clips                []string
	StartMS, EndMS       int64
	Original, Aligned    []transcription.Word
	Failure              string `json:",omitempty"`
}

func main() {
	dir, err := transcription.ModelDir()
	if err != nil {
		log.Fatal(err)
	}
	if len(os.Args) == 2 && os.Args[1] == "fetch" {
		if err := weights.Fetch(context.Background(), dir); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) != 1 {
		log.Fatal("usage: alignstudy fetch | alignstudy <04.14.cohere.json")
	}
	if err := weights.Verify(dir); err != nil {
		log.Fatal(err)
	}
	alignerPath := filepath.Join(dir, weights.File)
	var clips []clip
	read("renders/episode-98-reference/manifest.json", &clips)
	var alternate transcription.Window
	if err := json.NewDecoder(os.Stdin).Decode(&alternate); err != nil {
		log.Fatal(err)
	}
	if len(clips) != 12 || alternate.Track != "LMP-98-mark-LUFS-16-processed.flac" || alternate.StartMS != 47000 || alternate.EndMS != 75000 {
		log.Fatal("expected the episode 98 pilot and clip 04 at the 14 s position")
	}
	j := slices.IndexFunc(alternate.Words, func(w transcription.Word) bool { return cue(w, "for") })
	if j == -1 {
		log.Fatal("missing homophone")
	}
	for _, name := range []string{"mark", "martin", "popey"} {
		track := "LMP-98-" + name + "-LUFS-16-processed.flac"
		src, err := transcription.DecodeSource(context.Background(), filepath.Join("testdata", track))
		if err != nil {
			log.Fatal(err)
		}
		for _, model := range []string{"nano", "cohere", "parakeet"} {
			var full transcription.Transcript
			read(filepath.Join("renders/trial/cpu/full", track+"."+model+".json"), &full)
			if full.Track != track {
				log.Fatal("wrong source for ", track, " ", model)
			}
			for i, w := range full.Words {
				if w.StartMS == nil || w.EndMS == nil {
					log.Printf("%s %s: unplaced word %d %q, no known chunk", track, model, i, w.Text)
				}
			}
			for chunk := range src.Chunks() {
				row := comparison{Track: track, Model: model, StartMS: chunk.StartMS, EndMS: chunk.EndMS}
				for _, c := range clips {
					end := c.EndSample
					if c.ID == "02" {
						end += 6 * c.SampleRate
					}
					if c.Track == track && c.SampleRate == 44100 && c.StartSample*1000 < chunk.EndMS*c.SampleRate && end*1000 > chunk.StartMS*c.SampleRate {
						row.Clips = append(row.Clips, c.ID)
					}
				}
				if len(row.Clips) == 0 {
					continue
				}
				for _, w := range full.Words {
					if w.StartMS == nil || w.EndMS == nil || *w.StartMS < chunk.StartMS || *w.StartMS >= chunk.EndMS {
						continue
					}
					if *w.EndMS <= *w.StartMS || *w.EndMS > chunk.EndMS {
						log.Fatal("word outside original chunk")
					}
					row.Original = append(row.Original, w)
				}
				hash, err := chunk.SHA256()
				if err != nil {
					log.Fatal(err)
				}
				row.SHA256 = fmt.Sprintf("%x", hash)
				compare(alignerPath, chunk, row, row.Original)
				if model != "cohere" || !slices.Contains(row.Clips, "04") {
					continue
				}
				i := slices.IndexFunc(row.Original, func(w transcription.Word) bool { return cue(w, "four") })
				if i == -1 {
					log.Fatal("missing original cue")
				}
				row.Model = "cohere-homophone"
				variant := slices.Clone(row.Original)
				variant[i].Text = alternate.Words[j].Text
				compare(alignerPath, chunk, row, variant)
			}
		}
	}
}

func cue(w transcription.Word, spelling string) bool {
	return w.StartMS != nil && *w.StartMS >= 64000 && *w.StartMS < 66000 && strings.EqualFold(strings.TrimSuffix(w.Text, "."), spelling)
}

func read(path string, dst any) {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	if err := json.Unmarshal(data, dst); err != nil {
		log.Fatal(path, ": ", err)
	}
}

func compare(alignerPath string, chunk transcription.Chunk, row comparison, words []transcription.Word) {
	aligned, err := chunk.Align(alignerPath, words)
	if err != nil {
		row.Failure = err.Error()
	}
	row.Aligned = aligned
	if err := json.NewEncoder(os.Stdout).Encode(row); err != nil {
		log.Fatal(err)
	}
}
