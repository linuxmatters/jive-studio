// Package mediatest reads the compressed audio in generated test exports.
package mediatest

import (
	"errors"
	"fmt"
	"testing"
	"unsafe"

	ff "github.com/linuxmatters/ffmpeg-statigo"
	"github.com/linuxmatters/ffmpeg-statigo/av"
)

// Decode returns all decoded samples per channel, including any final padding.
func Decode(t *testing.T, path string) ([][]float32, int) {
	t.Helper()
	in, err := av.Open("file:" + path)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	stream, err := in.BestStream(ff.AVMediaTypeAudio)
	if err != nil {
		t.Fatal(err)
	}
	decoder, err := av.NewDecoder(stream)
	if err != nil {
		t.Fatal(err)
	}
	defer decoder.Close()
	packet := ff.AVPacketAlloc()
	if packet == nil {
		t.Fatal("cannot allocate audio packet")
	}
	defer ff.AVPacketFree(&packet)
	audio := make([][]float32, stream.Codecpar().ChLayout().NbChannels())
	consume := func(frame *ff.AVFrame) error {
		if frame.Format() != int(ff.AVSampleFmtFltp) || frame.ChLayout().NbChannels() != len(audio) {
			return fmt.Errorf("unexpected decoded format %d or channel count %d", frame.Format(), frame.ChLayout().NbChannels())
		}
		for i := range audio {
			samples := unsafe.Slice((*float32)(frame.ExtendedData().Get(uintptr(i))), frame.NbSamples())
			audio[i] = append(audio[i], samples...)
		}
		return nil
	}
	for {
		err := in.ReadPacket(packet)
		if errors.Is(err, ff.AVErrorEOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if packet.StreamIndex() == stream.Index() {
			if err := decoder.Decode(packet, consume); err != nil {
				t.Fatal(err)
			}
		}
		ff.AVPacketUnref(packet)
	}
	if err := decoder.Flush(consume); err != nil {
		t.Fatal(err)
	}
	return audio, stream.Codecpar().SampleRate()
}
