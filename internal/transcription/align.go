//go:build crispasr && cgo

package transcription

/*
#include <stdlib.h>
#include <crispasr_session.h>
*/
import "C"

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"iter"
	"strings"
	"unsafe"
)

// Chunk holds the samples used in one full-track recognition call.
type Chunk struct {
	StartMS, EndMS int64
	pcm            []float32
}

// Chunks follows the original recogniser's quiet-point splits.
func (s Source) Chunks() iter.Seq[Chunk] {
	return func(yield func(Chunk) bool) {
		for start := 0; start < len(s.pcm); {
			end := start + chunkSize(s.pcm[start:])
			if !yield(Chunk{int64(start) * 1000 / sampleRate, int64(end) * 1000 / sampleRate, s.pcm[start:end]}) {
				return
			}
			start = end
		}
	}
}

// SHA256 identifies the actual alignment input, as in TranscribeWindow.
func (c Chunk) SHA256() ([32]byte, error) {
	raw, err := binary.Append(nil, binary.LittleEndian, c.pcm)
	return sha256.Sum256(raw), err
}

// Align compares supplied words in order, using a verified local model.
// Never remap a repeated word by searching for its text.
func (c Chunk) Align(path string, words []Word) ([]Word, error) {
	if len(words) == 0 {
		return nil, nil
	}
	if len(c.pcm) == 0 {
		return nil, fmt.Errorf("empty audio chunk")
	}
	labels := make([]string, len(words))
	for i, word := range words {
		// CrispASR splits hyphenated compounds. Keep one label per source word.
		labels[i] = strings.ReplaceAll(word.Text, "-", "")
	}
	model := C.CString(path)
	defer C.free(unsafe.Pointer(model))
	text := C.CString(strings.Join(labels, " "))
	defer C.free(unsafe.Pointer(text))
	// Request chunk-relative centiseconds. Only sourceWord adds the source offset.
	result := C.crispasr_align_words_abi(model, text, (*C.float)(&c.pcm[0]), C.int32_t(len(c.pcm)), 0, 8)
	if result == nil {
		return nil, fmt.Errorf("alignment failed")
	}
	defer C.crispasr_align_result_free(result)
	if n := int(C.crispasr_align_result_n_words(result)); n != len(words) {
		return nil, fmt.Errorf("got %d words for %d labels", n, len(words))
	}
	aligned := make([]Word, len(words))
	for i, label := range labels {
		j := C.int(i)
		if C.GoString(C.crispasr_align_result_word_text(result, j)) != label {
			return nil, fmt.Errorf("label mismatch at word %d", i)
		}
		aligned[i].Text = words[i].Text
		if C.crispasr_align_result_n_characters(result, j) == 0 {
			continue
		}
		start := C.crispasr_align_result_word_t0(result, j)
		end := C.crispasr_align_result_word_t1(result, j)
		aligned[i] = sourceWord(words[i].Text, int(c.StartMS)*sampleRate/1000, len(c.pcm), int64(start), int64(end))
	}
	return aligned, nil
}
