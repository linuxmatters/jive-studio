package video

import (
	"context"
	"errors"
	"math"
	"time"
	"unsafe"

	ff "github.com/linuxmatters/ffmpeg-statigo"
	"github.com/linuxmatters/jive-studio/internal/media"
)

// FPS is the shared preview and export clock.
const FPS = 30

const (
	fftSize    = 2048
	barCount   = 64
	binsPerBar = fftSize / 2 / barCount
)

type (
	spectrum [barCount]float64
	heights  = [barCount / 2]uint8
)

func analyse(ctx context.Context, master string, update func(frame, total, rate int)) ([]heights, error) {
	samples, rate, err := media.Decode(ctx, master)
	if err != nil {
		return nil, err
	}

	var tx *ff.AVTXContext
	var fn ff.AVTxFn
	scale := float32(1)
	if _, err := ff.AVTxInit(&tx, &fn, ff.AVTxFloatRdft, 0, fftSize, unsafe.Pointer(&scale), 0); err != nil {
		return nil, err
	}
	defer ff.AVTxUninit(&tx)
	// AVTX needs aligned buffers. The real transform returns N/2+1 complex pairs.
	const stride = 4
	in, out := ff.AVMalloc(fftSize*stride), ff.AVMalloc((fftSize+2)*stride)
	defer ff.AVFree(in)
	defer ff.AVFree(out)
	if in == nil || out == nil {
		return nil, errors.New("allocate spectrum buffers")
	}
	input := unsafe.Slice((*float32)(in), fftSize)
	output := unsafe.Slice((*float32)(out), fftSize+2)
	var window [fftSize]float64
	for i := range window {
		window[i] = 0.5 * (1 - math.Cos(2*math.Pi*float64(i)/(fftSize-1)))
	}

	frames := make([]spectrum, (len(samples)*FPS+rate-1)/rate)
	var last time.Time
	peak := 0.0
	for n := range frames {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if update != nil && time.Since(last) >= 60*time.Millisecond {
			update(n, len(frames), rate)
			last = time.Now()
		}
		// Use absolute sample positions so partial frames cannot accumulate drift.
		start := n * rate / FPS
		count := min(len(samples)-start, fftSize)
		for i, v := range samples[start : start+count] {
			input[i] = float32(float64(v) * window[i])
		}
		clear(input[count:])
		ff.AVTxCall(fn, tx, out, in, stride)
		for bar := range barCount {
			sum := 0.0
			for bin := range binsPerBar {
				j := 2 * (bar*binsPerBar + bin)
				sum += math.Hypot(float64(output[j]), float64(output[j+1]))
			}
			frames[n][bar] = sum / binsPerBar
			peak = max(peak, frames[n][bar])
		}
	}
	bars := animate(frames, peak)
	if update != nil {
		update(len(bars), len(bars), rate)
	}
	return bars, nil
}

func animate(frames []spectrum, peak float64) []heights {
	bars := make([]heights, len(frames))
	if peak == 0 {
		return bars
	}

	const (
		available = maxHeight / 2
		frequency = 6.0
		dt        = 1.0 / FPS
	)
	decay := math.Exp(-frequency * dt)
	var position, velocity [barCount / 2]float64
	scale, sensitivity := 0.85/peak, 1.0
	for n, frame := range frames {
		overshoot := false
		for i, value := range frame {
			v := value * scale * sensitivity
			if v < 0.01 {
				v = 0
			} else {
				v = math.Log10(1 + v*9)
			}
			if v > 1 {
				overshoot = true
				v = 1 + (v-1)*math.Exp(1-v)
			}
			frame[i] = v
		}
		// All bins affect gain, but only the lower half is mirrored on screen.
		for i := range position {
			target := frame[i] * available * 2
			if target >= position[i] {
				position[i], velocity[i] = target, 0
			} else {
				// Instant attack, critically damped return to the new level.
				x := position[i] - target
				step := (velocity[i] + frequency*x) * dt
				position[i] = target + (x+step)*decay
				velocity[i] = (velocity[i] - frequency*step) * decay
				if position[i] < 0 {
					position[i], velocity[i] = 0, 0
				}
			}
			h := position[i]
			if extra := h - available; extra > 0 {
				h = available + extra*math.Exp(-extra/available)
			}
			bars[n][i] = uint8(h)
		}
		if overshoot {
			sensitivity = max(0.05, sensitivity*0.985)
		} else {
			sensitivity = min(2.0, sensitivity*1.002)
		}
	}
	return bars
}
