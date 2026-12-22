//go:build espeak

package speech

/*
#cgo pkg-config: espeak-ng
#include <espeak-ng/espeak_ng.h>
#include <stdlib.h>
#include <string.h>

struct recording {
    short *pcm;
    int length, capacity;
};

static int collect(short *pcm, int count, espeak_EVENT *events) {
    if (!pcm || !count) return 0;
    struct recording *out = events->user_data;
    if (count > out->capacity - out->length) {
        out->length = -1;
        return 1;
    }
    memcpy(out->pcm + out->length, pcm, count * sizeof(short));
    out->length += count;
    return 0;
}

static int speak(short *dst, int capacity, char *voice, char *text, int volume, int speed) {
    struct recording out = {dst, 0, capacity};
    espeak_VOICE spec = {.languages = voice};
    espeak_SetSynthCallback(collect);
    if (espeak_ng_SetRandSeed(1) ||
        (espeak_SetVoiceByName(voice) && espeak_SetVoiceByProperties(&spec)) ||
        espeak_SetParameter(espeakVOLUME, volume, 0) ||
        espeak_SetParameter(espeakRATE, speed, 0) ||
        espeak_Synth(text, strlen(text)+1, 0, POS_CHARACTER, 0, espeakCHARS_UTF8, NULL, &out))
        return -1;
    return out.length;
}
*/
import "C"

import (
	"fmt"
	"sync"
	"unsafe"
)

var lock sync.Mutex

// Say writes one scripted utterance at 22,050 Hz. eSpeak NG has
// process-wide state, so only one line can be synthesised at a time.
func Say(dst []int16, voice, text string, volume, speed int) (int, error) {
	lock.Lock()
	defer lock.Unlock()
	rate := C.espeak_Initialize(C.AUDIO_OUTPUT_SYNCHRONOUS, 0, nil, C.espeakINITIALIZE_DONT_EXIT)
	if rate < 0 {
		return 0, fmt.Errorf("cannot initialise eSpeak NG")
	}
	defer C.espeak_Terminate()
	if rate != 22050 {
		return 0, fmt.Errorf("expected 22050 Hz speech, got %d Hz", rate)
	}
	v, line := C.CString(voice), C.CString(text)
	defer C.free(unsafe.Pointer(v))
	defer C.free(unsafe.Pointer(line))
	n := C.speak((*C.short)(unsafe.Pointer(unsafe.SliceData(dst))), C.int(len(dst)), v, line, C.int(volume), C.int(speed))
	if n <= 0 {
		return 0, fmt.Errorf("cannot synthesise %q with %s in %d samples", text, voice, len(dst))
	}
	return int(n), nil
}
