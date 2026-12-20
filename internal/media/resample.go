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
	// Float32 mono, high-quality linear phase, one thread (soxr_create defaults).
	var code C.soxr_error_t
	state := C.soxr_create(C.double(from), C.double(to), 1, &code, nil, nil, nil) //nolint:gocritic // CGO generates repeated nil checks for the three default parameters.
	if state == nil {
		return nil, fmt.Errorf("create resampler: %s", C.GoString(code))
	}
	defer C.soxr_delete(state)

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
		var input C.soxr_in_t
		n := min(len(samples), 16384)
		if n > 0 {
			input = C.soxr_in_t(unsafe.Pointer(&samples[0]))
		}
		var consumed, produced C.size_t
		code := C.soxr_process(state, input, C.size_t(n), &consumed,
			C.soxr_out_t(unsafe.Pointer(&out[written])), C.size_t(len(out)-written), &produced)
		if code != nil {
			return nil, fmt.Errorf("resample: %s", C.GoString(code))
		}
		samples = samples[int(consumed):]
		written += int(produced)
		if consumed == 0 && produced == 0 {
			return nil, fmt.Errorf("resampler produced %d of %d samples", written, len(out))
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
