//go:build crispasr && cgo

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/linuxmatters/jive-studio/internal/transcription"
)

func windows(ctx context.Context, modelID, out string, clips []clip) error {
	const threads = 8
	start := time.Now()
	index := slices.IndexFunc(transcription.Models, func(m transcription.Model) bool { return m.ID == modelID })
	if index < 0 || (modelID != "nano" && modelID != "cohere") {
		return fmt.Errorf("windows requires nano or cohere")
	}
	if err := os.MkdirAll(out, 0o700); err != nil {
		return err
	}
	engine, err := transcription.Open(transcription.Models[index], "models", threads)
	if err != nil {
		return err
	}
	defer engine.Close()
	fmt.Printf("%s backend=%s threads=%d load=%s\n", modelID, engine.Backend, threads, engine.LoadTime)
	clips = slices.Clone(clips)
	slices.SortStableFunc(clips, func(a, b clip) int { return strings.Compare(a.Track, b.Track) })
	var track string
	var src transcription.Source
	var inference time.Duration
	for _, c := range clips {
		if c.Track != track {
			src, err = transcription.DecodeSource(ctx, filepath.Join("testdata", c.Track))
			if err != nil {
				return err
			}
			track = c.Track
		}
		for _, before := range []int64{0, 6, 14} {
			position, lengthMS := fmt.Sprint(before), int64(28000)
			if before == 0 {
				if c.ID != "02" {
					continue
				}
				position, lengthMS = "control", 0
			}
			startMS := c.StartSample*1000/c.SampleRate - before*1000
			w, err := engine.TranscribeWindow(ctx, src, startMS, lengthMS)
			if err != nil {
				return err
			}
			name := c.ID + "." + position + "." + modelID + ".json"
			f, err := os.OpenFile(filepath.Join(out, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
			if err != nil {
				return err
			}
			err = json.NewEncoder(f).Encode(w)
			if closeErr := f.Close(); err == nil {
				err = closeErr
			}
			if err != nil {
				return err
			}
			inference += w.Inference
			fmt.Printf("%s start_ms=%d end_ms=%d sha256=%x inference=%s\n", name, w.StartMS, w.EndMS, w.SHA256, w.Inference)
		}
	}
	fmt.Printf("inference=%s total=%s\n", inference, time.Since(start))
	transcription.ReportDevice(os.Stdout)
	return nil
}
