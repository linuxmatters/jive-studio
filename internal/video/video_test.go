package video_test

import (
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/video"
)

// A device can pass the probe and then fail when the full encode starts.
func TestEncoderFallbackKeepsOutputErrors(t *testing.T) {
	if runtime.GOOS != "linux" && (runtime.GOOS != "darwin" || runtime.GOARCH != "arm64") {
		t.Skip("no hardware encoders on this platform")
	}
	dir := t.TempDir()
	master := filepath.Join(dir, "master.wav")
	if err := media.EncodeChannels(t.Context(), master, make([]int32, 4410), 44100, 1); err != nil {
		t.Fatal(err)
	}
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("REAL_FFMPEG", ffmpeg)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	const stub = `#!/bin/sh
case " $* " in
  *" libx264 "*) exec "$REAL_FFMPEG" "$@" ;;
  *" -f h264 "*) dd of=/dev/null 2>/dev/null && printf frame; exit ;;
esac
while [ "$#" -gt 1 ] && [ "$1" != "-c:v" ]; do shift; done
: > "$STAGED_MP4"
echo "[enc:$2 @ 0x0] $FAILURE" >&2
exit 1
`
	if err := os.WriteFile(filepath.Join(dir, "ffmpeg"), []byte(stub), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, failure := range []string{"Error while opening encoder", "No space left on device"} {
		output := filepath.Join(t.TempDir(), "movie.mp4")
		t.Setenv("STAGED_MP4", output)
		t.Setenv("FAILURE", failure)
		var last media.Progress
		err := (video.Episode{Title: "Test"}).Encode(t.Context(), master, output, 1, nil, nil, func(p media.Progress) { last = p })
		if failure == "No space left on device" {
			if err == nil || !strings.Contains(err.Error(), failure) || last.Fallback {
				t.Fatalf("masked output failure: %v, fallback: %v", err, last.Fallback)
			}
		} else if err != nil || !last.Fallback || last.Device != "CPU" || last.Encoder != "libx264" || last.Frame == 0 {
			t.Fatalf("software retry: %v, encoder %s on %s, fallback %v, frame %d", err, last.Encoder, last.Device, last.Fallback, last.Frame)
		}
	}
}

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
