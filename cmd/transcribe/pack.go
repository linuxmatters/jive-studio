//go:build crispasr && cgo

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json/v2"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
)

type clip struct {
	ID          string `json:"id"`
	Track       string `json:"track"`
	StartSample int64  `json:"start_sample"`
	EndSample   int64  `json:"end_sample"`
	SampleRate  int64  `json:"sample_rate"`
}

func readPackJSON(path string, dst any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, dst, json.RejectUnknownMembers(true)); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

func checkSamples(wav, track string, start, seconds int64) error {
	decode := func(path string, seek ...string) ([]byte, error) {
		args := []string{"-nostdin", "-v", "error", "-protocol_whitelist", "file", "-noauto_conversion_filters"}
		args = append(args, seek...)
		args = append(args, "-i", path, "-ac", "1", "-ar", "44100", "-f", "s16le", "pipe:1")
		return exec.CommandContext(context.Background(), "ffmpeg", args...).Output()
	}
	got, err := decode(wav)
	if err != nil {
		return fmt.Errorf("decode %s: %w", wav, err)
	}
	want, err := decode("testdata/"+track, "-ss", fmt.Sprint(start/44100), "-t", fmt.Sprint(seconds))
	if err != nil {
		return fmt.Errorf("decode %s: %w", track, err)
	}
	if int64(len(got)) != 2*44100*seconds || !bytes.Equal(got, want) {
		return fmt.Errorf("%s: samples differ from %s at sample %d", wav, track, start)
	}
	return nil
}

func loadPack() (clips []clip, answers map[string]string, tail string, err error) {
	const dir = "renders/episode-98-reference/"
	const pack = "episode-98-pilot-1"
	type entry struct {
		clip
		SHA256 string `json:"sha256"`
	}
	var manifest []entry
	if err := readPackJSON(dir+"manifest.json", &manifest); err != nil {
		return nil, nil, "", err
	}
	if len(manifest) != 12 {
		return nil, nil, "", fmt.Errorf("%s: expected 12 clips", pack)
	}
	slices.SortFunc(manifest, func(a, b entry) int { return strings.Compare(a.ID, b.ID) })
	remaining := map[string]int{
		"LMP-98-mark-LUFS-16-processed.flac":   4,
		"LMP-98-martin-LUFS-16-processed.flac": 4,
		"LMP-98-popey-LUFS-16-processed.flac":  4,
	}
	for i, c := range manifest {
		id := fmt.Sprintf("%02d", i+1)
		if c.ID != id || remaining[c.Track] == 0 {
			return nil, nil, "", fmt.Errorf("manifest: missing or invalid clip %s", id)
		}
		remaining[c.Track]--
		if c.SampleRate != 44100 || c.StartSample < 0 || c.StartSample%44100 != 0 || c.EndSample-c.StartSample != 8*44100 {
			return nil, nil, "", fmt.Errorf("clip %s: invalid sample range or rate", id)
		}
		wav := dir + id + ".wav"
		data, err := os.ReadFile(wav)
		if err != nil {
			return nil, nil, "", err
		}
		if fmt.Sprintf("%x", sha256.Sum256(data)) != c.SHA256 {
			return nil, nil, "", fmt.Errorf("%s: SHA-256 mismatch", wav)
		}
		if err := checkSamples(wav, c.Track, c.StartSample, 8); err != nil {
			return nil, nil, "", err
		}
		clips = append(clips, c.clip)
	}

	var sheet struct {
		Pack    string            `json:"pack"`
		Answers map[string]string `json:"answers"`
	}
	if err := readPackJSON("testdata/episode-98-answers.json", &sheet); err != nil {
		if !os.IsNotExist(err) {
			return nil, nil, "", err
		}
	} else if sheet.Pack != pack {
		return nil, nil, "", fmt.Errorf("answers do not match %s", pack)
	}
	answers = make(map[string]string)
	for _, c := range clips {
		if answer := sheet.Answers[c.ID]; strings.TrimSpace(answer) != "" {
			answers[c.ID] = answer
		} else {
			fmt.Fprintln(os.Stderr, "unscored:", c.ID)
		}
		delete(sheet.Answers, c.ID)
	}
	if len(sheet.Answers) != 0 {
		return nil, nil, "", fmt.Errorf("answers contain unknown clip IDs")
	}

	var followup struct {
		Pack   string `json:"pack"`
		ID     string `json:"id"`
		Audio  string `json:"audio"`
		Start  int    `json:"start_ms_from_clip"`
		End    int    `json:"end_ms_from_clip"`
		Answer string `json:"answer"`
	}
	if err := readPackJSON(dir+"02-tail.json", &followup); err != nil {
		if !os.IsNotExist(err) {
			return nil, nil, "", err
		}
	} else {
		c := clips[1]
		if followup.Pack != pack || followup.ID != c.ID || followup.Audio != "02-tail.wav" || followup.Start != 8000 || followup.End != 14000 {
			return nil, nil, "", fmt.Errorf("02-tail.json does not describe seconds 8 to 14 of clip 02")
		}
		if err := checkSamples(dir+followup.Audio, c.Track, c.EndSample, 6); err != nil {
			return nil, nil, "", err
		}
		tail = strings.TrimSpace(followup.Answer)
	}
	if tail == "" {
		fmt.Fprintln(os.Stderr, "unscored: 02-tail")
	}
	return clips, answers, tail, nil
}
