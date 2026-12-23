package media

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math"
	"unsafe"

	ff "github.com/linuxmatters/ffmpeg-statigo"
	"github.com/linuxmatters/ffmpeg-statigo/av"
)

// CopyFLAC remuxes the staged master without re-encoding. Accept the copy
// only after reading back its chapters and comparing every audio packet.
func (t *Timeline) CopyFLAC(ctx context.Context, source, target string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	input, _, err := OpenRecording(source)
	if err != nil {
		return err
	}
	defer ff.AVFormatCloseInput(&input)
	if _, err := ff.AVFormatFindStreamInfo(input, nil); err != nil {
		return err
	}
	if input.NbStreams() != 1 || input.Streams().Get(0).Codecpar().CodecId() != ff.AVCodecIdFlac {
		return errors.New("expected one FLAC stream")
	}
	out, err := av.CreateOutput("file:" + target)
	if err != nil {
		return err
	}
	defer out.Close()
	stream := ff.AVFormatNewStream(out.Raw(), nil)
	if stream == nil {
		return errors.New("cannot allocate FLAC stream")
	}
	original := input.Streams().Get(0)
	if _, err := ff.AVCodecParametersCopy(stream.Codecpar(), original.Codecpar()); err != nil {
		return err
	}
	stream.SetTimeBase(original.TimeBase())
	if err := t.Apply(out.Raw()); err != nil {
		return err
	}
	if err := out.WriteHeader(); err != nil {
		return err
	}
	want, err := flacPackets(ctx, input, out)
	if err != nil {
		return err
	}
	if err := out.WriteTrailer(); err != nil {
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	tagged, _, err := OpenRecording(target)
	if err != nil {
		return err
	}
	defer ff.AVFormatCloseInput(&tagged)
	if _, err := ff.AVFormatFindStreamInfo(tagged, nil); err != nil {
		return err
	}
	if int(tagged.NbChapters()) != len(t.Chapters) {
		return errors.New("chapter count differs")
	}
	title := ff.ToCStr("title")
	defer title.Free()
	for i, c := range t.Chapters {
		ch := tagged.Chapters().Get(uintptr(i))
		tag := ff.AVDictGet(ch.Metadata(), title, nil, 0)
		diff, err := ff.AVCompareTs(ch.Start(), ch.TimeBase(), int64(c.StartMS), ff.AVMakeQ(1, 1000))
		if err != nil || diff != 0 || tag == nil || tag.Value().String() != c.Text {
			return errors.New("chapter titles or times could not be verified")
		}
	}
	got, err := flacPackets(ctx, tagged, nil)
	if err != nil {
		return err
	}
	if !bytes.Equal(got, want) {
		return errors.New("lossless audio could not be verified")
	}
	return nil
}

func flacPackets(ctx context.Context, input *ff.AVFormatContext, out *av.Output) ([]byte, error) {
	packet := ff.AVPacketAlloc()
	if packet == nil {
		return nil, errors.New("cannot allocate FLAC packet")
	}
	defer ff.AVPacketFree(&packet)
	hash := sha256.New()
	var size [8]byte
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		_, err := ff.AVReadFrame(input, packet)
		if errors.Is(err, ff.AVErrorEOF) {
			return hash.Sum(nil), ff.WrapErr(input.Pb().Error())
		}
		if err != nil {
			return nil, err
		}
		n := packet.Size()
		if packet.Flags()&ff.AVPktFlagCorrupt != 0 || n <= 0 {
			return nil, errors.New("corrupt FLAC packet")
		}
		binary.BigEndian.PutUint64(size[:], uint64(n))
		hash.Write(size[:])
		hash.Write(unsafe.Slice((*byte)(packet.Data()), n))
		if out != nil {
			ff.AVPacketRescaleTs(packet, input.Streams().Get(0).TimeBase(), out.Raw().Streams().Get(0).TimeBase())
			if err := out.WritePacket(packet); err != nil {
				return nil, err
			}
		}
		ff.AVPacketUnref(packet)
	}
}

// ToFLAC writes audio as 24-bit FLAC at its own rate. It keeps 16-bit and
// 24-bit samples exactly. Floating point can hold peaks above full scale, so
// report whether any had to be clipped.
func ToFLAC(ctx context.Context, src Source, path string) (clipped bool, err error) {
	audio, rate, err := DecodeChannels(ctx, src)
	if err != nil {
		return false, err
	}
	const scale = 1 << 23
	samples := make([]int32, len(audio)*len(audio[0]))
	for ch, channel := range audio {
		for i, v := range channel {
			clipped = clipped || v > 1 || v < -1
			x := math.Round(float64(v) * scale)
			samples[i*len(audio)+ch] = int32(max(-scale, min(scale-1, x))) << 8
		}
	}
	return clipped, EncodeChannels(ctx, path, samples, rate, len(audio))
}
