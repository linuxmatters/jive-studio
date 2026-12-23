//go:build crispasr && cgo

package transcription

import (
	"context"
	"time"

	"github.com/linuxmatters/jive-studio/internal/media"
)

const sampleRate = 16000

func decode(ctx context.Context, path string, limit time.Duration) ([]float32, error) {
	pcm, err := media.Load(ctx, media.File(path), sampleRate)
	if err != nil {
		return nil, err
	}
	if limit > 0 && limit < time.Duration(len(pcm))*time.Second/sampleRate {
		pcm = pcm[:(limit*sampleRate+time.Second/2)/time.Second]
	}
	return pcm, nil
}

// Split at the centre of the quietest 100 ms in the last five seconds
// of a 30 s window. Both models receive every sample exactly once.
func chunkSize(pcm []float32) int {
	const (
		window = 30 * sampleRate
		step   = sampleRate / 10
	)
	if len(pcm) <= window {
		return len(pcm)
	}
	best, lowest := 0, float32(0)
	for end := window; end > window-5*sampleRate; end -= step {
		var energy float32
		for _, sample := range pcm[end-step : end] {
			energy += sample * sample
		}
		if best == 0 || energy < lowest {
			best, lowest = end-step/2, energy
		}
	}
	return best
}

func sourceWord(text string, offset, samples int, startCS, endCS int64) Word {
	word := Word{Text: text}
	if startCS < 0 || endCS <= startCS || endCS*10 > int64(samples)*1000/sampleRate {
		return word
	}
	base := int64(offset) * 1000 / sampleRate
	start, end := base+startCS*10, base+endCS*10
	word.StartMS, word.EndMS = &start, &end
	return word
}
