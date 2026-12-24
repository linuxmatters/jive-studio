//go:build crispasr && cgo

package transcription

/*
#cgo LDFLAGS: -lcrispasr
#include <stdlib.h>
#include <crispasr_session.h>

// The session API reports the ABI version, not the library release.
extern const char *whisper_version(void);

static crispasr_session_result *english(crispasr_session *s, const float *pcm, int n) {
	return crispasr_session_transcribe_lang(s, pcm, n, "en");
}
*/
import "C"

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unsafe"
)

// Engine holds one local model. Transcribe tracks sequentially before Close.
type Engine struct {
	session  *C.crispasr_session
	LoadTime time.Duration
	Backend  string
}

func RuntimeVersion() string { return "CrispASR " + C.GoString(C.whisper_version()) }

// Open verifies cached weights before passing them to the native runtime. It
// names each slow step.
func Open(model Model, threads int, stage func(string)) (*Engine, error) {
	dir, err := ModelDir()
	if err != nil {
		return nil, err
	}
	stage("Checking the model")
	if err := model.Verify(dir); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrModelRequired, err)
	}
	stage("Loading the model")
	path := C.CString(filepath.Join(dir, model.File))
	defer C.free(unsafe.Pointer(path))
	start := time.Now()
	session := C.crispasr_session_open(path, C.int(threads))
	if session == nil {
		return nil, fmt.Errorf("cannot load %s", model.ID)
	}
	// CrispASR defaults to verbatim with word timestamps enabled.
	return &Engine{session, time.Since(start), C.GoString(C.crispasr_session_backend(session))}, nil
}

// Close releases the native model and scratch buffers.
func (e *Engine) Close() {
	C.crispasr_session_close(e.session)
	e.session = nil
}

// Transcribe returns the transcript and time spent in recognition, excluding
// model loading and audio decoding. A zero limit reads the entire track. After
// each part, it reports the share of the track that is ready and the new words.
func (e *Engine) Transcribe(ctx context.Context, path string, limit time.Duration, report func(done float64, heard []Word)) (Transcript, time.Duration, error) {
	pcm, err := decode(ctx, path, limit)
	if err != nil {
		return Transcript{}, 0, err
	}
	t := Transcript{Track: filepath.Base(path), DurationMS: int64(len(pcm)) * 1000 / sampleRate}
	start := time.Now()
	for offset := 0; offset < len(pcm); {
		if err := ctx.Err(); err != nil {
			return Transcript{}, 0, err
		}
		n, known := chunkSize(pcm[offset:]), len(t.Words)
		if err := e.recognise(&t, pcm[offset:offset+n], offset); err != nil {
			return Transcript{}, 0, err
		}
		offset += n
		report(float64(offset)/float64(len(pcm)), t.Words[known:])
	}
	return t, time.Since(start), nil
}

func (e *Engine) recognise(t *Transcript, pcm []float32, offset int) error {
	result := C.english(e.session, (*C.float)(&pcm[0]), C.int(len(pcm)))
	if result == nil {
		return fmt.Errorf("%s: recognition failed at sample %d", t.Track, offset)
	}
	defer C.crispasr_session_result_free(result)
	segments := C.crispasr_session_result_n_segments(result)
	if segments < 1 {
		// Parakeet can return a non-nil result after a failed encode.
		return fmt.Errorf("%s: no recognition result at sample %d", t.Track, offset)
	}
	for i := range segments {
		text := C.GoString(C.crispasr_session_result_segment_text(result, i))
		n := C.crispasr_session_result_n_words(result, i)
		words := make([]Word, n)
		for j := range n {
			label := C.GoString(C.crispasr_session_result_word_text(result, i, j))
			start := C.crispasr_session_result_word_t0(result, i, j)
			end := C.crispasr_session_result_word_t1(result, i, j)
			words[j] = sourceWord(label, offset, len(pcm), int64(start), int64(end))
		}
		t.Words = append(t.Words, segmentWords(text, words)...)
	}
	return nil
}

// A failed alignment in one part of a Cohere segment can leave only
// some words timed. Keep the full text without guessing which words match.
func segmentWords(text string, words []Word) []Word {
	var aligned strings.Builder
	for _, w := range words {
		aligned.WriteString(w.Text)
	}
	fields := strings.Fields(text)
	if len(fields) == 0 || strings.Join(fields, "") == strings.Join(strings.Fields(aligned.String()), "") {
		return words
	}
	untimed := make([]Word, len(fields))
	for i, field := range fields {
		untimed[i].Text = field
	}
	return untimed
}
