//go:build crispasr && cgo

package transcription

/*
#cgo LDFLAGS: -lcrispasr
#include <stdlib.h>
#include <crispasr_session.h>

// The session API reports the ABI version, not the library release.
extern const char *whisper_version(void);

// From ggml-backend.h, which the library does not install.
typedef struct ggml_backend_device *ggml_backend_dev_t;
extern ggml_backend_dev_t ggml_backend_dev_by_type(int type);
extern const char *ggml_backend_dev_description(ggml_backend_dev_t device);
extern void ggml_backend_dev_memory(ggml_backend_dev_t device, size_t *free, size_t *total);
#define GPU 1
*/
import "C"

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"unsafe"

	"github.com/linuxmatters/jive-studio/internal/language"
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
func Open(model Model, threads int, stage func(Stage)) (*Engine, error) {
	dir, err := ModelDir()
	if err != nil {
		return nil, err
	}
	stage(CheckingModel)
	if err := model.Verify(dir); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrModelRequired, err)
	}
	stage(LoadingModel)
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

// metalDevice names the GPU that holds the loaded weights, or nothing. The
// recogniser changes to the CPU without an error when Metal does not start.
func metalDevice(weights int64) string {
	device := C.ggml_backend_dev_by_type(C.GPU)
	if device == nil {
		return ""
	}
	var free, total C.size_t
	C.ggml_backend_dev_memory(device, &free, &total)
	if int64(total-free) < weights/2 {
		return ""
	}
	return C.GoString(C.ggml_backend_dev_description(device))
}

// firstPass is the usual share of the time that the first pass takes.
const firstPass = 0.8

// Transcribe returns the transcript in one of the model's languages and the
// time spent in recognition, excluding model loading and audio decoding. A zero limit reads the entire track. After
// each part, it reports the share of the work that is ready and the new words.
// A second pass adds the short replies that the first one missed.
func (e *Engine) Transcribe(ctx context.Context, path, code string, limit time.Duration, report func(done float64, heard []Word)) (Transcript, time.Duration, error) {
	pcm, err := decode(ctx, path, limit)
	if err != nil {
		return Transcript{}, 0, err
	}
	t := Transcript{Track: filepath.Base(path), DurationMS: int64(len(pcm)) * 1000 / sampleRate}
	lang := C.CString(code)
	defer C.free(unsafe.Pointer(lang))
	start := time.Now()
	levels, speech := loudness(pcm)
	again := -1 // The start of a word that the next part must read again.
	for offset := nextSound(levels, speech, 0, len(pcm)); offset < len(pcm); {
		if err := ctx.Err(); err != nil {
			return Transcript{}, 0, err
		}
		n, known := chunkSize(pcm[offset:]), len(t.Words)
		// Silence takes the recogniser as long as speech. A presenter is often silent.
		if again >= 0 || !silent(levels[offset/soundBlock:(offset+n)/soundBlock], speech) {
			if err := e.recognise(&t, pcm[offset:offset+n], offset, lang, language.Spaced(code)); err != nil {
				return Transcript{}, 0, err
			}
			again = -1
			if offset+n < len(pcm) {
				if keep, next := partEnd(t.Words[known:], int64(offset)*1000/sampleRate, code); next > 0 {
					again = int(*t.Words[known+keep].StartMS) * sampleRate / 1000
					t.Words = t.Words[:known+keep]
					n = int(next)*sampleRate/1000 - offset
				}
			}
		}
		offset = nextSound(levels, speech, offset+n, len(pcm))
		if again >= 0 {
			offset = min(offset, again) // That word can be quiet.
		}
		report(firstPass*float64(offset)/float64(len(pcm)), t.Words[known:])
	}
	found, quiet := unheard(pcm, t.Words), make([]float32, 4*sampleRate/10)
	for i, s := range found {
		if err := ctx.Err(); err != nil {
			return Transcript{}, 0, err
		}
		alone := Transcript{Track: t.Track}
		clip := slices.Concat(quiet, pcm[s.clipStart:s.clipEnd], quiet) // Alone, between silence.
		if err := e.recognise(&alone, clip, s.clipStart-len(quiet), lang, language.Spaced(code)); err != nil {
			return Transcript{}, 0, err
		}
		found[i].heard = alone.Words
		report(firstPass+(1-firstPass)*float64(i)/float64(len(found)), nil)
	}
	t.Words = addReplies(t.Words, found, language.SpeechOf(code))
	report(1, nil)
	return t, time.Since(start), nil
}

func (e *Engine) recognise(t *Transcript, pcm []float32, offset int, lang *C.char, spaced bool) error {
	result := C.crispasr_session_transcribe_lang(e.session, (*C.float)(&pcm[0]), C.int(len(pcm)), lang)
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
		t.Words = append(t.Words, segmentWords(text, words, spaced)...)
	}
	return nil
}

// A failed alignment in one part of a Cohere segment can leave only
// some words timed. Keep the full text without guessing which words match.
func segmentWords(text string, words []Word, spaced bool) []Word {
	var aligned strings.Builder
	for _, w := range words {
		aligned.WriteString(w.Text)
	}
	fields := strings.Fields(text)
	joined := strings.Join(fields, "")
	if joined != strings.Join(strings.Fields(aligned.String()), "") {
		if !spaced {
			fields = strings.Split(joined, "")
		}
		words = make([]Word, len(fields))
		for i, field := range fields {
			words[i].Text = field
		}
	}
	if spaced {
		return words
	}
	return joinPieces(text, words)
}

// joinPieces puts the pieces of one word together. The text holds the same
// characters as the pieces, and it also holds the spaces.
func joinPieces(text string, pieces []Word) []Word {
	var words []Word
	for _, p := range pieces {
		p.Text = strings.Join(strings.Fields(p.Text), "")
		if p.Text == "" {
			continue
		}
		rest := strings.TrimLeftFunc(text, unicode.IsSpace)
		split := len(rest) < len(text)
		for range p.Text {
			rest = strings.TrimLeftFunc(rest, unicode.IsSpace)
			_, size := utf8.DecodeRuneInString(rest)
			rest = rest[size:]
		}
		text = rest
		if len(words) == 0 || split || !language.OneWord(words[len(words)-1].Text, p.Text) {
			words = append(words, p)
			continue
		}
		w := &words[len(words)-1]
		w.Text += p.Text
		mark := strings.IndexFunc(p.Text, func(r rune) bool { return !unicode.IsPunct(r) }) < 0
		switch {
		case w.StartMS != nil && p.EndMS != nil:
			w.EndMS = p.EndMS
		case !mark:
			w.StartMS, w.EndMS = nil, nil // Half a word has no known range.
		}
	}
	return words
}
