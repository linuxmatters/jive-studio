package media

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"os"
	"runtime"
	"strconv"
	"time"
	"unsafe"

	ff "github.com/linuxmatters/ffmpeg-statigo"
	"github.com/linuxmatters/ffmpeg-statigo/av"
)

// The fd protocol duplicates the checked descriptor, not the path. Audio and
// video need separate opens because duplicates share a file offset.
func openMovie(file *os.File, kind ff.AVMediaType) (*ff.AVFormatContext, *ff.AVStream, error) {
	var options *ff.AVDictionary
	defer ff.AVDictFree(&options)
	for key, value := range map[string]string{
		"fd":                 strconv.FormatUint(uint64(file.Fd()), 10),
		"protocol_whitelist": "fd",
		"format_whitelist":   "mov",
	} {
		if err := SetTag(&options, key, value); err != nil {
			return nil, nil, err
		}
	}
	url := ff.ToCStr("fd:")
	defer url.Free()
	var input *ff.AVFormatContext
	if _, err := ff.AVFormatOpenInput(&input, url, nil, &options); err != nil {
		return nil, nil, err
	}
	runtime.KeepAlive(file)
	if _, err := ff.AVFormatFindStreamInfo(input, nil); err != nil {
		ff.AVFormatCloseInput(&input)
		return nil, nil, err
	}
	index, err := ff.AVFindBestStream(input, kind, -1, -1, nil, 0)
	if err != nil {
		ff.AVFormatCloseInput(&input)
		return nil, nil, err
	}
	return input, input.Streams().Get(uintptr(index)), nil
}

// As in Jive Visualiser's StreamingReader, drain the decoder before the
// converter. Each seek creates a fresh decoder, so no old pictures survive.
func decodeMovie(ctx context.Context, input *ff.AVFormatContext, stream *ff.AVStream, pts int64, consume func(*ff.AVFrame) error) error {
	if pts > 0 {
		if _, err := ff.AVSeekFrame(input, stream.Index(), pts, ff.AVSeekFlagBackward); err != nil {
			return err
		}
	}
	decoder, err := av.NewDecoder(stream)
	if err != nil {
		return err
	}
	defer decoder.Close()
	packet := ff.AVPacketAlloc()
	if packet == nil {
		return errors.New("cannot allocate movie packet")
	}
	defer ff.AVPacketFree(&packet)
	checked := func(frame *ff.AVFrame) error {
		if frame.DecodeErrorFlags() != 0 || frame.Flags()&ff.AVFrameFlagCorrupt != 0 || frame.BestEffortTimestamp() == ff.AVNoptsValue {
			return errors.New("corrupt or untimed movie frame")
		}
		return consume(frame)
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		_, err := ff.AVReadFrame(input, packet)
		if errors.Is(err, ff.AVErrorEOF) {
			if err := ff.WrapErr(input.Pb().Error()); err != nil {
				return err
			}
			return decoder.Flush(checked)
		}
		if err != nil {
			return err
		}
		if packet.StreamIndex() == stream.Index() {
			if packet.Flags()&ff.AVPktFlagCorrupt != 0 {
				return errors.New("corrupt movie packet")
			}
			if err := decoder.Decode(packet, checked); err != nil {
				return err
			}
		}
		ff.AVPacketUnref(packet)
	}
}

// DecodeMovieAudio streams interleaved stereo float32 from a verified MP4.
func DecodeMovieAudio(ctx context.Context, file *os.File, at time.Duration, rate int, dst io.Writer) error {
	input, stream, err := openMovie(file, ff.AVMediaTypeAudio)
	if err != nil {
		return err
	}
	defer ff.AVFormatCloseInput(&input)
	params := stream.Codecpar()
	hz, channels := params.SampleRate(), params.ChLayout().NbChannels()
	if params.CodecId() != ff.AVCodecIdAac || hz <= 0 || channels < 1 || channels > 2 || stream.Duration() <= 0 {
		return errors.New("expected a mono or stereo AAC soundtrack")
	}
	state, err := newResampler(hz, rate, 2)
	if err != nil {
		return err
	}
	defer state.close()
	// Warm up AAC overlap and SoXR from a whole second so the output
	// sample grid stays aligned even when the two rates differ.
	base := max(0, int(at/time.Second)-1)
	start := base * hz
	end := int(ff.AVRescaleQ(stream.Duration(), stream.TimeBase(), ff.AVMakeQ(1, hz)))
	skip := Frames(int(at), int(time.Second), rate) - base*rate
	remaining := Frames(end-start, hz, rate)
	out := make([]float32, 8192)
	write := func(samples []float32) error {
		drain := len(samples) == 0
		for remaining > 0 && (drain || len(samples) != 0) {
			if err := ctx.Err(); err != nil {
				return err
			}
			used, n, err := state.process(samples, out[:min(len(out), 2*remaining)])
			if err != nil {
				return err
			}
			if used == 0 && n == 0 {
				return fmt.Errorf("missing %d soundtrack samples", remaining)
			}
			samples = samples[used:]
			remaining -= n / 2
			drop := min(skip, n/2)
			skip -= drop
			if 2*drop < n {
				pcm := out[2*drop : n]
				if _, err := dst.Write(unsafe.Slice((*byte)(unsafe.Pointer(&pcm[0])), len(pcm)*4)); err != nil {
					return err
				}
			}
		}
		return nil
	}
	var stereo []float32
	consume := func(frame *ff.AVFrame) error {
		if frame.Format() != int(ff.AVSampleFmtFltp) || frame.SampleRate() != hz || frame.ChLayout().NbChannels() != channels {
			return errors.New("unexpected AAC sample format")
		}
		pos := int(ff.AVRescaleQ(frame.BestEffortTimestamp(), stream.TimeBase(), ff.AVMakeQ(1, hz)))
		first, last := max(0, start-pos), min(frame.NbSamples(), end-pos)
		if first >= last {
			return nil
		}
		left := unsafe.Slice((*float32)(frame.Data().Get(0)), last)
		right := unsafe.Slice((*float32)(frame.Data().Get(uintptr(channels-1))), last)
		stereo = stereo[:0]
		for i := first; i < last; i++ {
			if channels == 1 {
				s := left[i] / math.Sqrt2
				stereo = append(stereo, s, s)
			} else {
				stereo = append(stereo, left[i], right[i])
			}
		}
		return write(stereo)
	}
	pts := ff.AVRescaleQ(int64(base), ff.AVMakeQ(1, 1), stream.TimeBase())
	if err := decodeMovie(ctx, input, stream, pts, consume); err != nil {
		return err
	}
	// Match Resample's final interpolation and exclude AAC packet padding.
	if err := write(make([]float32, 2*(1+(hz-1)/rate))); err != nil {
		return err
	}
	return write(nil)
}

// DecodeMovieVideo scales H.264 pictures into the player's fixed buffer pool.
func DecodeMovieVideo(ctx context.Context, file *os.File, at time.Duration, spare <-chan *image.RGBA, frames chan<- *image.RGBA) error {
	input, stream, err := openMovie(file, ff.AVMediaTypeVideo)
	if err != nil {
		return err
	}
	defer ff.AVFormatCloseInput(&input)
	if stream.Codecpar().CodecId() != ff.AVCodecIdH264 {
		return errors.New("expected H.264 video")
	}
	// Reverse the conversion in Jive Visualiser's SwsConverter. ScaleFrame
	// reads the colour range and matrix from each decoded picture.
	scaler := ff.SwsAllocContext()
	if scaler == nil {
		return errors.New("cannot allocate movie scaler")
	}
	defer ff.SwsFreeContext(&scaler)
	rgba := ff.AVFrameAlloc()
	if rgba == nil {
		return errors.New("cannot allocate movie picture")
	}
	defer ff.AVFrameFree(&rgba)
	pts := ff.AVRescaleQ(int64(at), ff.AVMakeQ(1, int(time.Second)), stream.TimeBase())
	sent := false
	err = decodeMovie(ctx, input, stream, pts, func(frame *ff.AVFrame) error {
		if frame.BestEffortTimestamp() < pts {
			return nil
		}
		var img *image.RGBA
		select {
		case <-ctx.Done():
			return ctx.Err()
		case img = <-spare:
		}
		if !sent {
			rgba.SetWidth(img.Rect.Dx())
			rgba.SetHeight(img.Rect.Dy())
			rgba.SetFormat(int(ff.AVPixFmtRgba))
			if _, err := ff.AVFrameGetBuffer(rgba, 0); err != nil {
				return err
			}
		}
		// Older exports report full range in the deprecated pixel format.
		if frame.Format() == int(ff.AVPixFmtYuvj420P) {
			frame.SetFormat(int(ff.AVPixFmtYuv420P))
			frame.SetColorRange(ff.AVColRangeJpeg)
		}
		if _, err := ff.SwsScaleFrame(scaler, rgba, frame); err != nil {
			return err
		}
		data, stride := rgba.Data().Get(0), rgba.Linesize().Get(0)
		for y := range img.Rect.Dy() {
			copy(img.Pix[y*img.Stride:], unsafe.Slice((*byte)(unsafe.Add(data, y*stride)), 4*img.Rect.Dx()))
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case frames <- img:
			sent = true
			return nil
		}
	})
	if err == nil && !sent {
		return errors.New("no picture at the requested time")
	}
	return err
}
