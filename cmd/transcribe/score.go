//go:build crispasr && cgo

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/linuxmatters/jive-studio/internal/transcription"
)

// This report contains private words. Redirect stdout into the trial directory.
// Only the pilot's human references determine what to exclude.
func score(full, out string, clips []clip, answers map[string]string, tail string) error {
	inputs := make(map[string]transcription.Window)
	for _, model := range []string{"nano", "parakeet", "cohere"} {
		var original []transcription.Word
		for _, position := range []string{"full", "control", "6", "14"} {
			if model == "parakeet" && position != "full" {
				continue
			}
			fmt.Println(model, position)
			var total differences
			for _, c := range clips {
				if position == "control" && c.ID != "02" {
					continue
				}
				if answers[c.ID] == "" {
					fmt.Println(c.ID, "unscored")
					continue
				}
				key := c.ID + "." + position
				path := filepath.Join(out, key+"."+model+".json")
				if position == "full" {
					path = filepath.Join(full, c.Track+"."+model+".json")
				}
				w, err := readWindow(path, c, position)
				if err != nil {
					return err
				}
				start := c.StartSample * 1000 / c.SampleRate
				if position == "full" && c.ID == "02" {
					original = w.Words
				}
				if position == "control" {
					if err := checkControl(original, w, start); err != nil {
						return fmt.Errorf("%s: %w", path, err)
					}
				}
				if position != "full" {
					if other, ok := inputs[key]; ok && (other.StartMS != w.StartMS || other.EndMS != w.EndMS || other.SHA256 != w.SHA256) {
						return fmt.Errorf("%s: models received different samples", path)
					}
					inputs[key] = w
				}
				d := scoreClip(c.ID, start, answers[c.ID], tail, w.Words)
				total.words += d.words
				total.sub += d.sub
				total.del += d.del
				total.ins += d.ins
			}
			if total.words > 0 {
				fmt.Printf("words=%d S=%d D=%d I=%d\n", total.words, total.sub, total.del, total.ins)
			}
		}
	}
	return nil
}

func readWindow(path string, c clip, position string) (transcription.Window, error) {
	var w transcription.Window
	data, err := os.ReadFile(path)
	if err != nil {
		return w, err
	}
	if err := json.Unmarshal(data, &w); err != nil {
		return w, fmt.Errorf("%s: %w", path, err)
	}
	start := c.StartSample * 1000 / c.SampleRate
	if w.Track != c.Track || w.DurationMS < start+8000 {
		return w, fmt.Errorf("%s: wrong source or duration", path)
	}
	if position == "full" {
		return w, nil
	}
	if w.SHA256 == [32]byte{} || w.StartMS < 0 || w.EndMS > w.DurationMS {
		return w, fmt.Errorf("%s: missing digest or invalid source range", path)
	}
	if position != "control" {
		before := int64(6000)
		if position == "14" {
			before = 14000
		}
		if w.EndMS-w.StartMS != 28000 || start-w.StartMS != before {
			return w, fmt.Errorf("%s: wrong recognition window", path)
		}
	}
	for _, word := range w.Words {
		if word.StartMS != nil && word.EndMS != nil && (*word.StartMS < w.StartMS || *word.EndMS > w.EndMS || *word.StartMS >= *word.EndMS) {
			return w, fmt.Errorf("%s: word outside source window", path)
		}
	}
	return w, nil
}

func checkControl(original []transcription.Word, control transcription.Window, start int64) error {
	if control.StartMS > start || control.EndMS < start+14000 {
		return fmt.Errorf("control does not cover the phrase")
	}
	var expected []transcription.Word
	for _, word := range original {
		if word.StartMS == nil {
			return fmt.Errorf("cannot place untimed word in original control")
		}
		if *word.StartMS >= control.StartMS && *word.StartMS < control.EndMS {
			expected = append(expected, word)
		}
	}
	if len(expected) == 0 || !reflect.DeepEqual(expected, control.Words) {
		return fmt.Errorf("control differs from full-track words or times")
	}
	return nil
}

func scoreClip(id string, start int64, answer, tail string, words []transcription.Word) differences {
	var text []string
	var starts, unknown, cue int
	end := start + 8000
	if id == "02" {
		end += 6000
	}
	previous := int64(-1)
	for _, w := range words {
		if w.StartMS == nil || w.EndMS == nil {
			if previous < end {
				unknown++
			}
			continue
		}
		a, b := *w.StartMS-start, *w.EndMS-start
		if a < 0 {
			unknown = 0
		}
		previous = *w.EndMS
		if a >= 0 && a < 8000 {
			starts++
		}
		if a >= 3000 && a < 5000 && strings.EqualFold(strings.TrimFunc(w.Text, unicode.IsPunct), "four") {
			cue++
		}
		if a+b >= 0 && a+b < 16000 {
			// A preceding word straddling the left edge is not an insertion.
			if a < 0 && !strings.EqualFold(strings.TrimFunc(w.Text, unicode.IsPunct), strings.Fields(answer)[0]) {
				continue
			}
			text = append(text, w.Text)
		}
	}
	fmt.Printf("%s unplaced_nearby=%d ", id, unknown)
	switch id {
	case "02":
		fmt.Printf("starts=%d ", starts)
		scorePhrase(start, tail, words)
	case "04", "08", "12":
		fmt.Printf("cue=%d heard=%q\n", cue, strings.Join(text, " "))
	case "06", "10":
		fmt.Printf("starts=%d\n", starts)
	default:
		ref, got := normalise(answer), normalise(strings.Join(text, " "))
		fmt.Printf("reference=%q heard=%q ", ref, got)
		d := comparePassage(id, ref, got)
		fmt.Printf("words=%d S=%d D=%d I=%d\n", d.words, d.sub, d.del, d.ins)
		return d
	}
	return differences{}
}

// The original clip and the follow-up contain one phrase between them.
// Keep separate initials for the timing check, but join them for comparison.
func scorePhrase(start int64, tail string, words []transcription.Word) {
	if tail == "" {
		fmt.Println("follow-up unscored")
		return
	}
	var text []string
	var early, late int
	for _, w := range words {
		if w.StartMS == nil || w.EndMS == nil {
			continue
		}
		a, b := *w.StartMS-start, *w.EndMS-start
		if b <= 0 || a >= 14000 {
			continue
		}
		if a < 8000 {
			early++
		}
		if b > 14000 {
			late++
		}
		fmt.Printf("%s[%d,%d] ", w.Text, a, b)
		text = append(text, w.Text)
	}
	ref := normalise(tail)
	got := normalise(strings.Join(text, " "))
	// Only the third term of the checked phrase is a pair of initials.
	want := strings.Fields(ref)
	if len(want) > 2 && len(want[2]) == 2 {
		pair := want[2]
		got = strings.TrimSpace(strings.ReplaceAll(" "+got+" ", " "+pair[:1]+" "+pair[1:]+" ", " "+pair+" "))
	}
	fields := strings.Fields(got)
	copies := 0
	for i := 0; len(want) > 0 && i+len(want) <= len(fields); i++ {
		if slices.Equal(fields[i:i+len(want)], want) {
			copies++
		}
	}
	fmt.Printf("copies=%d exact=%t early=%d late=%d\n", copies, got == ref, early, late)
}

var soundLabel = regexp.MustCompile(`\[[^]]*\]`)

func normalise(s string) string {
	fields := strings.Fields(strings.ToLower(soundLabel.ReplaceAllString(s, " ")))
	for i, word := range fields {
		word = strings.TrimFunc(word, func(r rune) bool { return unicode.IsPunct(r) && r != '-' })
		switch word {
		case "cos", "coz":
			word = "because"
		case "er", "err":
			word = "uh"
		}
		fields[i] = word
	}
	return strings.ReplaceAll(strings.Join(fields, " "), "mac os", "macos")
}

type differences struct{ words, sub, del, ins int }

func (d differences) cost() int { return d.sub + d.del + d.ins }

// Positions refer to the listener's answers after removing bracketed labels,
// not to word positions in a particular model output.
func comparePassage(id, answer, heard string) differences {
	ref, got := strings.Fields(answer), strings.Fields(heard)
	if n := len(ref); n > 0 && strings.HasSuffix(ref[n-1], "-") {
		stem := strings.TrimSuffix(ref[n-1], "-")
		ref = ref[:n-1]
		if m := len(got); m > 0 && strings.HasPrefix(got[m-1], stem) {
			got = got[:m-1]
		}
	}
	// Two possible unfinished sounds. Exclude them from lexical scores.
	switch id {
	case "05":
		if len(ref) > 3 {
			ref = slices.Delete(ref, 3, 4)
		}
	case "07":
		if len(ref) > 15 {
			ref = slices.Delete(ref, 15, 16)
		}
	case "11":
		// Unclear speech between words seven and eight. Keep the first
		// occurrence of the right anchor, including all its repetitions.
		if len(ref) > 7 {
			left := slices.Index(got, ref[6])
			if left >= 0 {
				if n := slices.Index(got[left+1:], ref[7]); n >= 0 {
					got = slices.Delete(got, left+1, left+1+n)
				}
			}
		}
	}
	// Minimum word edits. Prefer a substitution in an equal-cost alignment.
	row := make([]differences, len(got)+1)
	for j := range row {
		row[j].ins = j
	}
	for i, want := range ref {
		diagonal := row[0]
		row[0] = differences{del: i + 1}
		for j, word := range got {
			best := diagonal
			if word != want {
				best.sub++
			}
			diagonal = row[j+1]
			if diagonal.cost()+1 < best.cost() {
				best = diagonal
				best.del++
			}
			if row[j].cost()+1 < best.cost() {
				best = row[j]
				best.ins++
			}
			row[j+1] = best
		}
	}
	result := row[len(got)]
	result.words = len(ref)
	return result
}
