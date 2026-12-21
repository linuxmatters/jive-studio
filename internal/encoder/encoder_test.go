package encoder_test

import (
	"math"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/encoder"
	"github.com/linuxmatters/jive-studio/internal/media"
)

func TestStereoDeliveryPreservesLeftOnlySignal(t *testing.T) {
	dir := t.TempDir()
	master := filepath.Join(dir, "master.wav")
	pcm := make([]int32, 2*12000)
	for i := range len(pcm) / 2 {
		pcm[2*i] = int32(1 << 30 * math.Sin(2*math.Pi*440*float64(i)/48000))
	}
	if err := media.EncodeChannels(t.Context(), master, pcm, 48000, 2); err != nil {
		t.Fatal(err)
	}
	for _, ext := range []string{".mp3", ".m4a", ".opus"} {
		path := filepath.Join(dir, "episode"+ext)
		if _, err := encoder.Encode(t.Context(), master, path, 2, 48000, len(pcm)/2, encoder.Metadata{LinuxMatters: true}, nil, nil, nil); err != nil {
			t.Fatal(err)
		}
		wav := path + ".wav"
		if out, err := exec.CommandContext(t.Context(), "ffmpeg", "-v", "error", "-i", path, "-vn", wav).CombinedOutput(); err != nil {
			t.Fatalf("decode %s: %v: %s", ext, err, out)
		}
		audio, _, err := media.DecodeChannels(t.Context(), wav)
		if err != nil {
			t.Fatal(err)
		}
		if len(audio) != 2 {
			t.Fatalf("%s: got %d channels, want stereo", ext, len(audio))
		}
		var left, right float64
		for i := range audio[0] {
			left += math.Abs(float64(audio[0][i]))
			right += math.Abs(float64(audio[1][i]))
		}
		if left == 0 || right > left/10 {
			t.Fatalf("%s: left-only signal lost, left %g right %g", ext, left, right)
		}
	}
}
