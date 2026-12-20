// Extract the fixed Map Task sample from the checked v2.2 download.
package main

import (
	"archive/zip"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"log"
	"math"
	"os"
	"strings"
)

func main() {
	archive, err := zip.OpenReader("map.zip")
	check(err)
	defer archive.Close()
	var tracks []any
	first, ends := 1, []int{57450, 31600, 57000, 60600}
	if len(os.Args) == 2 && os.Args[1] == "replication" {
		first, ends = 5, []int{10305, 15340, 89984, 89781}
	}
	// End both channels in a gap before any unit that spans multiple words.
	for i, end := range ends {
		group := first + i
		dialogue := fmt.Sprintf("q%dec1", group)
		split := "test"
		if group <= 2 {
			split = "dev"
		}
		for channel, role := range []string{"g", "f"} {
			id := dialogue + "." + role
			// Participant pairs change after q4 in maptask-corpus.xml.
			speaker := fmt.Sprintf("q%det%c1", group, 'a'+channel)
			if group > 4 {
				speaker = fmt.Sprintf("q%deta%d", group, channel+1)
			}
			words := timedWords(&archive.Reader, id, end)
			file := id + ".wav"
			tracks = append(tracks, map[string]any{
				"id": id, "speaker": speaker, "dialogue": dialogue, "split": split,
				"file": "renders/prepared/worddata/" + file, "words": words,
			})
			fmt.Println(dialogue+".mix.wav", channel, end, file)
		}
	}
	data, err := json.MarshalIndent(tracks, "", "  ")
	check(err)
	check(os.WriteFile("manifest.json", append(data, '\n'), 0o600))
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func timedWords(archive *zip.Reader, id string, end int) []any {
	read := func(layer string, dst any) {
		path := "maptaskv2-2/Data/" + layer + "/" + id + "." + layer + ".xml"
		r, err := archive.Open(path)
		check(err)
		defer r.Close()
		check(xml.NewDecoder(r).Decode(dst))
	}
	var units struct {
		Words []struct {
			ID    string  `xml:"id,attr"`
			Text  string  `xml:",chardata"`
			Start float64 `xml:"start,attr"`
			End   float64 `xml:"end,attr"`
		} `xml:"tu"`
	}
	var tags struct {
		Items []struct {
			Tag   string `xml:"tag,attr"`
			Child struct {
				Href string `xml:"href,attr"`
			} `xml:"child"`
		} `xml:"tw"`
	}
	read("timed-units", &units)
	read("pos", &tags)
	fillers := map[string]bool{}
	for _, tag := range tags.Items {
		if tag.Tag == "fp" {
			fillers[tag.Child.Href] = true
		}
	}
	var words []any
	last := 0
	for _, w := range units.Words {
		a, b := int(math.Round(w.Start*1000)), int(math.Round(w.End*1000))
		if a >= end {
			break
		}
		if a < last || b > end || b <= a || len(strings.Fields(w.Text)) != 1 {
			log.Fatalf("invalid word interval %s: %d to %d ms", w.ID, a, b)
		}
		last = b
		words = append(words, map[string]any{
			"text": w.Text, "start_ms": a, "end_ms": b,
			"filler": fillers[id+".timed-units.xml#id("+w.ID+")"],
		})
	}
	return words
}
