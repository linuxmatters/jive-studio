// Generate two independent microphone files for a clock and conversation check.
package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"strconv"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run experiments/transcription/pair.go OUTPUT_DIRECTORY")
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
	ctx := context.Background()
	for i, track := range []struct {
		file, voice string
		rate, cueMS int
	}{
		{"fern.wav", "en-gb+f3", 48000, 1250},
		{"moss.wav", "en-us+m3", 44100, 2100},
	} {
		const rate = 22050
		pcm := make([]byte, 2*60*rate)
		// The same decaying burst starts on the cue sample in both files.
		seed := int32(42)
		for n := range rate / 10 {
			seed = seed*1664525 + 1013904223
			v := float64(seed>>16) * math.Exp(-float64(n)/350)
			binary.LittleEndian.PutUint16(pcm[2*n:], uint16(int(v)&0xffff))
		}
		end := rate / 10
		for _, turn := range script {
			if turn.mic != i {
				continue
			}
			// #nosec G204 -- The voices and speech come from the fixed script.
			wav, err := exec.CommandContext(ctx, "espeak-ng", "--stdout", "-D", "-z", "-a", "85",
				"-s", "158", "-v", track.voice, turn.line).Output()
			if err != nil {
				log.Fatal(err)
			}
			if len(wav) <= 44 || binary.LittleEndian.Uint32(wav[24:]) != rate {
				log.Fatal("expected 22050 Hz speech from espeak-ng")
			}
			start := turn.atMS * rate / 1000
			if start < end || start*2+len(wav)-44 > len(pcm) {
				log.Fatalf("speech outside slot: %q", turn.line)
			}
			end = start + copy(pcm[start*2:], wav[44:])/2
			fmt.Printf("%s\t%d\t%d\t%s\n", track.file, start, end, turn.line)
		}
		filter := fmt.Sprintf("aresample=%d,adelay=%dS", track.rate, track.cueMS*track.rate/1000)
		// #nosec G204 -- The rates, delays and filenames are fixed above.
		cmd := exec.CommandContext(ctx, "ffmpeg", "-n", "-v", "error", "-f", "s16le",
			"-ar", strconv.Itoa(rate), "-ac", "1", "-i", "pipe:0", "-af", filter, track.file)
		cmd.Dir = os.Args[1]
		cmd.Stdin, cmd.Stderr = bytes.NewReader(pcm), os.Stderr
		if err := cmd.Run(); err != nil {
			log.Fatal(err)
		}
	}
}
