package encoder

import (
	"context"
	"errors"
	"fmt"

	ff "github.com/linuxmatters/ffmpeg-statigo"
	"github.com/linuxmatters/ffmpeg-statigo/av"
)

func transcode(ctx context.Context, input *ff.AVFormatContext, index int, decoder *av.Decoder, encoder *av.Encoder, frames int, write func(*ff.AVPacket) error, update func(int)) error {
	codec := encoder.Raw()
	layout := "mono"
	if codec.ChLayout().NbChannels() == 2 {
		layout = "stereo"
	}
	spec := fmt.Sprintf("aresample=%d:async=1,aformat=sample_fmts=%s:sample_rates=%d:channel_layouts=%s",
		codec.SampleRate(), ff.AVGetSampleFmtName(codec.SampleFmt()).String(), codec.SampleRate(), layout)
	graph, err := av.NewAudioFilterGraphFromContext(decoder.Raw(), spec, codec.SampleFmt(), 0, nil)
	if err != nil {
		return err
	}
	defer graph.Close()
	sink := ff.AVFilterGraphGetFilter(graph.Raw(), ff.GlobalCStr("out"))
	if sink == nil || codec.FrameSize() <= 0 {
		return errors.New("cannot set audio filter frame size")
	}
	frame := ff.AVFrameAlloc()
	if frame == nil {
		return errors.New("cannot allocate filtered frame")
	}
	defer ff.AVFrameFree(&frame)
	var nextPTS int64
	samples := 0
	feed := func(decoded *ff.AVFrame) error {
		if decoded != nil {
			if decoded.DecodeErrorFlags() != 0 || decoded.Flags()&ff.AVFrameFlagCorrupt != 0 {
				return errors.New("corrupt master frame")
			}
			samples += decoded.NbSamples()
			update(samples)
		}
		if err := graph.Push(decoded); err != nil {
			return err
		}
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			// Request complete codec frames except for the short tail at EOF.
			if _, err := ff.AVBuffersinkGetSamples(sink, frame, codec.FrameSize()); err != nil {
				if errors.Is(err, ff.EAgain) || errors.Is(err, ff.AVErrorEOF) {
					return nil
				}
				return fmt.Errorf("read filtered samples: %w", err)
			}
			frame.SetPts(nextPTS)
			if frame.Format() != int(codec.SampleFmt()) {
				return fmt.Errorf("unexpected sample format %d, want %d", frame.Format(), codec.SampleFmt())
			}
			nextPTS += int64(frame.NbSamples())
			if err := encoder.Encode(frame, write); err != nil {
				return err
			}
			ff.AVFrameUnref(frame)
		}
	}

	packet := ff.AVPacketAlloc()
	if packet == nil {
		return errors.New("cannot allocate master packet")
	}
	defer ff.AVPacketFree(&packet)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		_, err := ff.AVReadFrame(input, packet)
		if errors.Is(err, ff.AVErrorEOF) {
			if err := ff.WrapErr(input.Pb().Error()); err != nil {
				return fmt.Errorf("read master: %w", err)
			}
			break
		}
		if err != nil {
			return fmt.Errorf("read master: %w", err)
		}
		if packet.StreamIndex() == index {
			if packet.Flags()&ff.AVPktFlagCorrupt != 0 {
				return errors.New("corrupt master packet")
			}
			if err := decoder.Decode(packet, feed); err != nil {
				return err
			}
		}
		ff.AVPacketUnref(packet)
	}
	if err := decoder.Flush(feed); err != nil {
		return err
	}
	if samples != frames {
		return fmt.Errorf("master contains %d samples, expected %d", samples, frames)
	}
	if err := feed(nil); err != nil {
		return err
	}
	return encoder.Flush(write)
}
