// Generate two independent microphone files for a clock and conversation check.
package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"

	"github.com/linuxmatters/jive-studio/experiments/internal/speech"
	"github.com/linuxmatters/jive-studio/experiments/internal/studypcm"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run -tags espeak experiments/transcription/pair.go OUTPUT_DIRECTORY")
	}
	// #nosec G703 -- The caller chooses a new output directory.
	if err := os.Mkdir(os.Args[1], 0o700); err != nil {
		log.Fatal(err)
	}
	script := []struct {
		mic, atMS int
		line      string
	}{
		{0, 1600, "Welcome back to the night train. Where did you go this week?"},
		{1, 5600, "I took the last train from Bristol to the coast on Friday night."},
		{0, 9600, "Were you the only passenger on board?"},
		{1, 11900, "No. A brass band got on at the next station."},
		{0, 15400, "Did they play anything?"},
		{1, 20800, "They played the same tune every time we went through a tunnel."},
		{0, 24300, "I remember that line because the tunnels are so long and dark."},
		{1, 24900, "And the drummer was sitting right behind my seat with a huge red drum."},
		{0, 28850, "Really? How did your ears survive that trip?"},
		{1, 32100, "Well, my ears, my ears were ringing all the way home."},
		{0, 35700, "Did you manage to get any sleep before the sun came up?"},
		{1, 39200, "Watching daylight slowly creep across those hills"},
		{0, 42200, "Wait a moment. Let me close the window."},
		{1, 45300, "Watching daylight slowly creep across those hills made every minute worth it."},
		{0, 49700, "That sounds beautiful. Would you ever do it again?"},
		{1, 53200, "Next time I will take the bus and bring a pillow."},
		{0, 56400, "And a pair of ear plugs."},
	}
	for i, track := range []struct {
		file, voice string
		rate, cueMS int
	}{
		{"fern.wav", "en-gb+f3", 48000, 1250},
		{"moss.wav", "en-us+m3", 44100, 2100},
	} {
		const rate = 22050
		pcm := make([]int16, 60*rate)
		// The same decaying burst starts on the cue sample in both files.
		seed := int32(42)
		for n := range rate / 10 {
			seed = seed*1664525 + 1013904223
			v := float64(seed>>16) * math.Exp(-float64(n)/350)
			pcm[n] = int16(v)
		}
		end := rate / 10
		for _, turn := range script {
			if turn.mic != i {
				continue
			}
			start := turn.atMS * rate / 1000
			if start < end || start >= len(pcm) {
				log.Fatalf("speech outside slot: %q", turn.line)
			}
			n, err := speech.Say(pcm[start:], track.voice, turn.line, 85, 158)
			if err != nil {
				log.Fatal(err)
			}
			end = start + n
			fmt.Printf("%s\t%d\t%d\t%s\n", track.file, start, end, turn.line)
		}
		samples, err := studypcm.Resample(pcm, rate, track.rate)
		if err != nil {
			log.Fatal(err)
		}
		cue := track.cueMS * track.rate / 1000
		delayed := make([]int16, cue+len(samples))
		copy(delayed[cue:], samples)
		if err := studypcm.WriteMono(filepath.Join(os.Args[1], track.file), delayed, track.rate); err != nil {
			log.Fatal(err)
		}
	}
}
