package media

import "context"

// Load makes a mono working copy for playback or analysis. Export reads the
// native samples instead, so the preview rate never limits the master.
func Load(ctx context.Context, path string, rate int) ([]float32, error) {
	samples, source, err := Decode(ctx, path)
	if err != nil {
		return nil, err
	}
	return Resample(ctx, samples, source, rate)
}
