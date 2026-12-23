package media_test

import (
	"path/filepath"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/media"
)

func TestStereoRoundTripAndPresenterFoldDown(t *testing.T) {
	const frames = 10003
	pcm := make([]int32, 2*frames)
	pcm[0], pcm[3] = 1<<30, -1<<29
	pcm[4], pcm[5] = 1<<28, -1<<28
	pcm[len(pcm)-1] = 1 << 8
	for _, name := range []string{"clip.wav", "clip.flac"} {
		path := filepath.Join(t.TempDir(), name)
		if err := media.EncodeChannels(t.Context(), path, pcm, 48000, 2); err != nil {
			t.Fatal(err)
		}
		stereo, rate, err := media.DecodeChannels(t.Context(), media.File(path))
		if err != nil {
			t.Fatal(err)
		}
		mono, _, err := media.Decode(t.Context(), media.File(path))
		if err != nil {
			t.Fatal(err)
		}
		if rate != 48000 || len(stereo) != 2 || len(stereo[0]) != frames || len(stereo[1]) != frames || len(mono) != frames {
			t.Fatalf("%s: wrong rate, channel count or length", name)
		}
		for i := range frames {
			left, right := float32(pcm[2*i])/(1<<31), float32(pcm[2*i+1])/(1<<31)
			if stereo[0][i] != left || stereo[1][i] != right || mono[i] != (left+right)/2 {
				t.Fatalf("%s frame %d: got %v, %v and mono %v from %v, %v", name, i, stereo[0][i], stereo[1][i], mono[i], left, right)
			}
		}
	}
}
