//go:build crispasr && cgo

package transcription

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"path/filepath"
	"time"
)

// Source holds one complete decode so overlapping windows use the same samples.
type Source struct {
	track string
	pcm   []float32
}

// DecodeSource uses the same resampling as a complete transcription.
func DecodeSource(ctx context.Context, path string) (Source, error) {
	pcm, err := decode(ctx, path, 0)
	return Source{filepath.Base(path), pcm}, err
}

// Window records the samples given to the model and their source positions.
type Window struct {
	Transcript
	StartMS, EndMS int64
	SHA256         [sha256.Size]byte
	Inference      time.Duration
}

// TranscribeWindow recognises a single slice on the source clock. A zero
// length selects the original full-track chunk containing startMS.
func (e *Engine) TranscribeWindow(ctx context.Context, src Source, startMS, lengthMS int64) (Window, error) {
	if err := ctx.Err(); err != nil {
		return Window{}, err
	}
	const samplesPerMS = sampleRate / 1000
	start := int(startMS * samplesPerMS)
	end := start + int(lengthMS*samplesPerMS)
	if start < 0 || start >= len(src.pcm) || end > len(src.pcm) || end < start {
		return Window{}, fmt.Errorf("%s: invalid window at %d ms", src.track, startMS)
	}
	if lengthMS == 0 {
		target := start
		end = 0
		for end <= target {
			start = end
			end += chunkSize(src.pcm[start:])
		}
	}
	pcm := src.pcm[start:end]
	raw, err := binary.Append(nil, binary.LittleEndian, pcm)
	if err != nil {
		return Window{}, err
	}
	w := Window{
		Transcript: Transcript{Track: src.track, DurationMS: int64(len(src.pcm)) / samplesPerMS},
		StartMS:    int64(start) / samplesPerMS,
		EndMS:      int64(end) / samplesPerMS,
		SHA256:     sha256.Sum256(raw),
	}
	began := time.Now()
	err = e.recognise(&w.Transcript, pcm, start)
	w.Inference = time.Since(began)
	return w, err
}
