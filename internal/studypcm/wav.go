package studypcm

import (
	"encoding/binary"
	"errors"
	"math"
	"os"
	"runtime"
	"unsafe"

	ff "github.com/linuxmatters/ffmpeg-statigo"
)

func Samples(input []float32) []int16 {
	pcm := make([]int16, len(input))
	for i, v := range input {
		pcm[i] = int16(math.Round(float64(max(-32768, min(32767, v*32768)))))
	}
	return pcm
}

// Resample retains the original studies' PCM16 converter rather than changing
// the reference samples to Studio's SoXR. Adapted from Jive Visualiser
// 69d8c1a, internal/audio/reader.go, with one pinned mono buffer per side.
func Resample(pcm []int16, from, to int) ([]int16, error) {
	frame := ff.AVFrameAlloc()
	if frame == nil {
		return nil, errors.New("cannot allocate mono layout")
	}
	defer ff.AVFrameFree(&frame)
	layout := frame.ChLayout()
	ff.AVChannelLayoutDefault(layout, 1)
	var swr *ff.SwrContext
	if _, err := ff.SwrAllocSetOpts2(&swr, layout, ff.AVSampleFmtS16, to, layout, ff.AVSampleFmtS16, from, 0, nil); err != nil {
		return nil, err
	}
	defer ff.SwrFree(&swr)
	if _, err := ff.SwrInit(swr); err != nil {
		return nil, err
	}
	size, err := ff.SwrGetOutSamples(swr, len(pcm))
	if err != nil {
		return nil, err
	}
	out := make([]int16, size)
	var pin runtime.Pinner
	defer pin.Unpin()
	pin.Pin(&pcm[0])
	pin.Pin(&out[0])
	written := 0
	for written < len(out) {
		n := min(16384, len(pcm))
		var input []unsafe.Pointer
		if n > 0 {
			input = []unsafe.Pointer{unsafe.Pointer(&pcm[0])}
		}
		buf := []unsafe.Pointer{unsafe.Pointer(&out[written])}
		got, err := ff.SwrConvert(swr, buf, len(out)-written, input, n)
		if err != nil {
			return nil, err
		}
		if n == 0 && got == 0 {
			break
		}
		pcm = pcm[n:]
		written += got
	}
	return out[:written], nil
}

// WriteMono uses the PCM16 fixture layout from Jive Visualiser 69d8c1a,
// internal/audio/analyzer_test.go. The timing corpus needs a 44-byte header.
func WriteMono(path string, samples []int16, rate int) error {
	count := len(samples)
	if count > (math.MaxUint32-36)/2 || rate <= 0 || rate > math.MaxUint32/2 {
		return errors.New("invalid WAV length or rate")
	}
	dataSize := uint32(count) * 2
	data := make([]byte, 44+2*count)
	copy(data, "RIFF")
	binary.LittleEndian.PutUint32(data[4:], 36+dataSize)
	copy(data[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(data[16:], 16)
	binary.LittleEndian.PutUint16(data[20:], 1)
	binary.LittleEndian.PutUint16(data[22:], 1)
	binary.LittleEndian.PutUint32(data[24:], uint32(rate))
	binary.LittleEndian.PutUint32(data[28:], uint32(rate)*2)
	binary.LittleEndian.PutUint16(data[32:], 2)
	binary.LittleEndian.PutUint16(data[34:], 16)
	copy(data[36:], "data")
	binary.LittleEndian.PutUint32(data[40:], dataSize)
	if _, err := binary.Encode(data[44:], binary.LittleEndian, samples); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}
