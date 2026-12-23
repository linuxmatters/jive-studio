//go:build joinstudy

package desktop

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/studypcm"
)

// TestJoinStudy is the offline comparison described in wiki/Development.md.
// It needs no window, player, inference or session. Each trial is one cut.
func TestJoinStudy(t *testing.T) {
	lines := bufio.NewScanner(os.Stdin)
	episodes := 0
	for lines.Scan() {
		var episode int
		var cues [3]int64
		var status string
		if _, err := fmt.Sscan(lines.Text(), &episode, &cues[0], &cues[1], &cues[2], &status); err != nil {
			t.Fatal(err)
		}
		tracks := make([][]int16, 3)
		origin := reviewSample(max(cues[0], cues[1], cues[2]))
		length := 0
		for i, name := range []string{"mark", "martin", "popey"} {
			path := fmt.Sprintf("LMP-%d-%s-LUFS-16-processed.flac", episode, name)
			samples, rate, err := media.Decode(t.Context(), media.File(path))
			if err != nil {
				t.Fatal(err)
			}
			raw, err := studypcm.Resample(studypcm.Samples(samples), rate, playbackRate)
			if err != nil {
				t.Fatal(err)
			}
			pad := origin - reviewSample(cues[i])
			tracks[i] = append(make([]int16, pad, pad+len(raw)), raw...)
			length = max(length, len(tracks[i]))
			fmt.Println("source", episode, name, status, len(raw), pad)
		}
		for i, x := range tracks {
			tracks[i] = append(x, make([]int16, length-len(x))...)
		}
		cases, peak := joinCases(tracks)
		if episode == 98 {
			// First attempts in the original prepared review. Not human labels.
			cases = append(cases, trialCut{"restart", reviewSample(115660), reviewSample(117340)}, trialCut{"restart", reviewSample(1598160), reviewSample(1600450)})
		}
		for _, c := range cases {
			scoreJoin(t, episode, tracks, peak, c)
		}
		episodes++
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	if episodes == 0 {
		t.Skip("supply the episode and cue table on stdin")
	}
}

// The generator prints turn ranges relative to its clap. Remove only
// Moss's abandoned sentence, retaining Fern's interruption and the retry.
func TestScriptedRestart(t *testing.T) {
	const clap = 46305
	const start, end = clap + 864360, clap + 923055
	const length = clap + 60*playbackRate
	tracks := [][]int16{make([]int16, length), make([]int16, length)}
	for i, file := range []string{"fern.wav", "moss.wav"} {
		pad := []int{18742, 0}[i]
		track := review.Track{File: file, Sound: review.Sound{DurationMS: []int64{61250, 62100}[i]}}
		n, err := reviewAudio(t.Context(), track, tracks[i][pad:])
		if err != nil || n+pad != length {
			t.Fatalf("%s: decoded %d frames: %v", file, n, err)
		}
	}
	for mic, x := range tracks {
		p := newPlayback([][]int16{x})
		p.Apply([]edit{{start, end, -1}})
		const frames = length - (end - start)
		if p.stream.Size() != 8*frames {
			t.Fatal("wrong duration")
		}
		raw := make([]byte, 8*frames)
		if _, err := p.stream.ReadAt(raw, 0); err != nil {
			t.Fatal(err)
		}
		var removed, reply, retry int
		for i, v := range x {
			if i >= start && i < end {
				if v != 0 {
					removed++
				}
				continue
			}
			out := i
			if i >= end {
				out -= end - start
			}
			// Both retained edges are silent by construction.
			if binary.LittleEndian.Uint32(raw[8*out:]) != math.Float32bits(float32(v)/32768) {
				t.Fatalf("mic %d changed source frame %d", mic, i)
			}
			if v != 0 && i >= clap+930510 && i < clap+990083 {
				reply++
			}
			if v != 0 && i >= clap+998865 && i < clap+1086810 {
				retry++
			}
		}
		t.Logf("mic %d: removed %d, retained reply %d and retry %d nonzero frames", mic, removed, reply, retry)
		if mic == 0 && (removed != 0 || reply == 0) || mic == 1 && (removed == 0 || retry == 0) {
			t.Fatal("wrong occurrence")
		}
	}
}

type trialCut struct {
	kind   string
	lo, hi int
}

// Use voice activity only to stratify the stress test, not to label speech.
func joinCases(x [][]int16) ([]trialCut, int) {
	const block = 441 // 20 ms
	mask := make([]int, len(x[0])/block)
	loud := make([]bool, len(mask))
	peak := 32768
	for i := range mask {
		var power [3]int64
		for j := i * block; j < (i+1)*block; j++ {
			sum := 0
			for k, mic := range x {
				s := int(mic[j])
				sum += s
				power[k] += int64(s * s)
				if s > 8192 || s < -8192 {
					loud[i] = true
				}
			}
			peak = max(peak, sum, -sum)
		}
		for k, e := range power {
			if e >= block*582*582 {
				mask[i] |= 1 << k
			}
		}
	}
	for j := len(mask) * block; j < len(x[0]); j++ {
		sum := int(x[0][j]) + int(x[1][j]) + int(x[2][j])
		peak = max(peak, sum, -sum)
	}
	pools := map[string][]trialCut{}
	add := func(kind string, a, b int) {
		if a >= 6000 && b < len(mask)-50 {
			pools[kind] = append(pools[kind], trialCut{kind, a * block, b * block})
		}
	}
	for i := 6000; i < len(mask)-50; i++ {
		if loud[i] && loud[i+16] {
			add("loud", i, i+16)
		}
	}
	single := func(v int) bool { return v == 1 || v == 2 || v == 4 }
	for i := 0; i < len(mask); {
		v := mask[i]
		j := i + 1
		for j < len(mask) && mask[j] == v {
			j++
		}
		n := j - i
		switch {
		case v == 0 && n >= 35:
			add("pause", i+10, j-10)
		case v != 0 && !single(v) && n >= 5:
			add("overlap", i, j)
		case single(v):
			before := i - 1
			for before >= 0 && mask[before] == 0 {
				before--
			}
			if n >= 5 && n <= 30 && before >= 0 && i-before <= 50 && single(mask[before]) && mask[before] != v {
				add("reply", i, j)
			}
			next := j
			for next < len(mask) && mask[next] == 0 {
				next++
			}
			if n >= 15 && n <= 100 && next-j >= 8 && next-j <= 50 && next < len(mask) && mask[next] == v {
				add("break", i, j)
			}
		}
		i = j
	}
	var cuts []trialCut
	for _, key := range []string{"pause", "reply", "break", "overlap", "loud"} {
		pool := pools[key]
		count := min(len(pool), 24)
		for i := range count {
			cuts = append(cuts, pool[(2*i+1)*len(pool)/(2*count)])
		}
	}
	return cuts, peak
}

// Counterfactual only: seek the lowest total retained energy across mics.
func quietEdge(x [][]int16, at, side int) int {
	best, cost := at, int64(math.MaxInt64)
	for shift := -110; shift <= 110; shift++ {
		var energy int64
		for _, mic := range x {
			for i := range 22 {
				sample := int64(mic[at+shift+min(side, 0)+i*side])
				energy += sample * sample
			}
		}
		if energy < cost || energy == cost && absInt(shift) < absInt(best-at) {
			cost, best = energy, at+shift
		}
	}
	return best
}
func absInt(v int) int { return max(v, -v) }

func scoreJoin(t *testing.T, ep int, x [][]int16, peak int, c trialCut) {
	const side = 220
	p := playback{mix: mix{tracks: x, programme: span{0, len(x[0])}, gain: 32768.0 / float64(peak)}}
	if p.applyEdits([]edit{{c.lo, c.hi, -1}}) != len(x[0])-c.hi+c.lo {
		t.Fatal("duration")
	}
	var rendered [side * 2 * 8]byte
	if _, err := p.ReadAt(rendered[:], int64(c.lo-side)*8); err != nil {
		t.Fatal(err)
	}
	for _, width := range []int{0, 11, 22, 44, -1} {
		a, b := c.lo, c.hi
		if width < 0 {
			a, b = quietEdge(x, a, -1), quietEdge(x, b, 1)
		}
		for mic := range len(x) + 1 {
			var jump, energy, step, prev float64
			var clips int
			for j := -side; j < side; j++ {
				src := a + j
				if j >= 0 {
					src = b + j
				}
				var v int
				scale := 32768
				if mic == len(x) {
					v = int(x[0][src]) + int(x[1][src]) + int(x[2][src])
					scale = peak
				} else {
					v = int(x[mic][src])
				}
				gain := 1.0
				if width > 0 {
					gain = min(gain, float64(max(-j, j+1))/float64(width+1))
				}
				y := float32(float64(v) * gain * (1 / float64(scale)))
				if mic == 3 && width == 11 {
					at := (j + side) * 8
					for _, off := range []int{at, at + 4} {
						if binary.LittleEndian.Uint32(rendered[off:]) != math.Float32bits(y) {
							t.Fatal("rendered join differs from expected frames")
						}
					}
				}
				level := float64(y)
				if math.Abs(level) > 1 {
					clips++
				}
				diff := math.Abs(level - prev)
				if j == 0 {
					jump = diff
				}
				if j >= -44 && j <= 44 {
					step = max(step, diff)
				}
				energy += level * level
				prev = level
			}
			fmt.Println("join", ep, c.kind, c.lo, c.hi, width, mic, a-c.lo, b-c.hi, jump, step, energy/(2*side), clips)
		}
	}
}
