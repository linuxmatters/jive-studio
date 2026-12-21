package video_test

import (
	"math"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/video"
)

func TestSoundtrackKeepsStereoThroughOutro(t *testing.T) {
	dir := t.TempDir()
	master := filepath.Join(dir, "master.wav")
	const rate = 44100
	samples := make([]int32, 2*rate)
	for i := range rate {
		// Swap the active channel halfway through the programme.
		samples[2*i+i/(rate/2)] = int32(1 << 30 * math.Sin(2*math.Pi*440*float64(i)/rate))
	}
	if err := media.EncodeChannels(t.Context(), master, samples, rate, 2); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(dir, "episode.mp4")
	episode := video.Episode{LinuxMatters: true, Number: 7, Title: "Stereo check"}
	if err := episode.Encode(t.Context(), master, output, 2, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	decoded := filepath.Join(dir, "decoded.wav")
	if out, err := exec.CommandContext(t.Context(), "ffmpeg", "-v", "error", "-i", output, "-vn", decoded).CombinedOutput(); err != nil {
		t.Fatalf("decode soundtrack: %v: %s", err, out)
	}
	audio, hz, err := media.DecodeChannels(t.Context(), decoded)
	if err != nil {
		t.Fatal(err)
	}
	if len(audio) != 2 || len(audio[0]) < hz-1 {
		t.Fatal("expected a second of stereo audio")
	}
	for active := range 2 {
		start := active*hz/2 + hz/4
		var signal, leak float64
		for i := start; i < start+hz/4-1; i++ {
			signal += math.Abs(float64(audio[active][i]))
			leak += math.Abs(float64(audio[1-active][i]))
		}
		if signal == 0 || leak > signal/10 {
			t.Fatalf("channel %d: signal %g, leakage %g", active, signal, leak)
		}
	}
}
