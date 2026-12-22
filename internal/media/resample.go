package media

// #cgo pkg-config: soxr
// #include <soxr.h>
import "C"

import (
	"context"
	"fmt"
	"unsafe"
)

// Frames converts an absolute position between positive rates, rounding to
// the nearest sample with halfway cases away from zero.
func Frames(n, from, to int) int {
	half := int64(from / 2)
	if n < 0 {
		half = -half
	}
	return int((int64(n)*int64(to) + half) / int64(from))
}

// Resample converts one mono recording. At equal rates it returns samples unchanged.
func Resample(ctx context.Context, samples []float32, from, to int) ([]float32, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ratio := float64(to) / float64(from)
	if from <= 0 || to <= 0 || ratio < 1.0/256 || ratio > 256 {
		return nil, fmt.Errorf("invalid sample rates: %d to %d Hz", from, to)
	}
	if from == to || len(samples) == 0 {
		return samples, nil
	}
	out := make([]float32, Frames(len(samples), from, to))
	if len(out) == 0 {
		return out, nil
	}
	state, err := newResampler(from, to, 1)
	if err != nil {
		return nil, err
	}
	defer state.close()

	padded := false
	for written := 0; written < len(out); {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		// Supply one extra output period of silence before drain, so
		// rounding inside soxr cannot omit a final interpolated sample.
		if len(samples) == 0 && !padded {
			samples = make([]float32, 1+(from-1)/to)
			padded = true
		}
		consumed, produced, err := state.process(samples[:min(len(samples), 16384)], out[written:])
		if err != nil {
			return nil, err
		}
		samples = samples[consumed:]
		written += produced
		if consumed == 0 && produced == 0 {
			return nil, fmt.Errorf("resampler produced %d of %d samples", written, len(out))
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

type resampler struct {
	state    C.soxr_t
	channels int
}

func newResampler(from, to, channels int) (*resampler, error) {
	// Interleaved float32, high-quality linear phase, one thread (soxr_create defaults).
	var code C.soxr_error_t
	state := C.soxr_create(C.double(from), C.double(to), C.uint(channels), &code, nil, nil, nil) //nolint:gocritic // CGO generates repeated nil checks for the three default parameters.
	if state == nil {
		return nil, fmt.Errorf("create resampler: %s", C.GoString(code))
	}
	return &resampler{state, channels}, nil
}

func (r *resampler) close() {
	C.soxr_delete(r.state)
}

// process counts interleaved elements, not samples per channel. Empty input drains the filter.
func (r *resampler) process(samples, out []float32) (int, int, error) {
	var input C.soxr_in_t
	if len(samples) > 0 {
		input = C.soxr_in_t(unsafe.Pointer(&samples[0]))
	}
	var consumed, produced C.size_t
	code := C.soxr_process(r.state, input, C.size_t(len(samples)/r.channels), &consumed,
		C.soxr_out_t(unsafe.Pointer(&out[0])), C.size_t(len(out)/r.channels), &produced)
	if code != nil {
		return 0, 0, fmt.Errorf("resample: %s", C.GoString(code))
	}
	return int(consumed) * r.channels, int(produced) * r.channels, nil
}
