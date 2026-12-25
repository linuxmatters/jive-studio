package video

import (
	"errors"
	"fmt"
	"image"
	"unsafe"

	ff "github.com/linuxmatters/ffmpeg-statigo"
	"github.com/linuxmatters/ffmpeg-statigo/av"
	"github.com/linuxmatters/jive-studio/internal/media"
)

// Only H.264 setup, upload and codec failures can select another device.
// In particular a mux or file failure while writing a video packet cannot.
var errH264 = errors.New("encode H.264")

type track struct {
	codec   *ff.AVCodecContext
	stream  *ff.AVStream
	frame   *ff.AVFrame
	packets int

	rgba, upload *ff.AVFrame
	scaler       *ff.SwsContext
}

func (t *track) close() {
	ff.AVCodecFreeContext(&t.codec)
	ff.SwsFreeContext(&t.scaler)
	ff.AVFrameFree(&t.rgba)
	ff.AVFrameFree(&t.upload)
	ff.AVFrameFree(&t.frame)
}

func (t *track) openAudio(out *ff.AVFormatContext, rate, channels int) error {
	codec := ff.AVCodecFindEncoder(ff.AVCodecIdAac)
	if codec == nil {
		return errors.New("AAC encoder not found")
	}
	t.codec = ff.AVCodecAllocContext3(codec)
	t.frame = ff.AVFrameAlloc()
	if t.codec == nil || t.frame == nil {
		return errors.New("allocate audio encoder")
	}
	t.codec.SetSampleFmt(ff.AVSampleFmtFltp)
	t.codec.SetSampleRate(rate)
	t.codec.SetTimeBase(ff.AVMakeQ(1, rate))
	t.codec.SetBitRate(192000)
	ff.AVChannelLayoutDefault(t.codec.ChLayout(), channels)
	if err := t.open(out, codec, nil); err != nil {
		return err
	}
	t.frame.SetNbSamples(t.codec.FrameSize())
	t.frame.SetFormat(int(ff.AVSampleFmtFltp))
	t.frame.SetSampleRate(rate)
	ff.AVChannelLayoutDefault(t.frame.ChLayout(), channels)
	_, err := ff.AVFrameGetBuffer(t.frame, 0)
	return err
}

func (t *track) openVideo(out *ff.AVFormatContext, p *media.Progress) error {
	err := t.openEncoder(out, p, false)
	if err != nil && p.Encoder == "h264_vaapi" && t.stream == nil {
		// Many Intel GPUs offer H.264 only in their low-power mode.
		// The output keeps a stream once added, so only a failure before that can retry.
		t.close()
		if t.openEncoder(out, p, true) == nil {
			return nil
		}
	}
	return err
}

func (t *track) openEncoder(out *ff.AVFormatContext, p *media.Progress, lowPower bool) error {
	name := ff.ToCStr(p.Encoder)
	defer name.Free()
	codec := ff.AVCodecFindEncoderByName(name)
	if codec == nil {
		return errors.New("encoder not found")
	}
	t.codec = ff.AVCodecAllocContext3(codec)
	t.frame, t.rgba = ff.AVFrameAlloc(), ff.AVFrameAlloc()
	if t.codec == nil || t.frame == nil || t.rgba == nil {
		return errors.New("allocate video encoder")
	}
	c := t.codec
	c.SetWidth(width)
	c.SetHeight(height)
	c.SetTimeBase(ff.AVMakeQ(1, FPS))
	c.SetFramerate(ff.AVMakeQ(FPS, 1))
	c.SetGopSize(2 * FPS)
	c.SetColorRange(ff.AVColRangeJpeg)
	c.SetColorspace(ff.AVColSpcSmpte170M)
	c.SetColorPrimaries(ff.AVColPriSmpte170M)
	c.SetColorTrc(ff.AVColTrcSmpte170M)
	c.SetProfile(ff.AVProfileH264Main)
	p.Device, p.Mode = "GPU", "QP 24"
	host := ff.AVPixFmtNv12
	var options map[string]string
	var device string
	switch p.Encoder {
	case "libx264":
		p.Device, p.Mode = "CPU", "CRF 24"
		host = ff.AVPixFmtYuv420P
		c.SetPixFmt(host)
		c.SetRefs(1)
		c.SetMaxBFrames(1)
		c.SetMeSubpelQuality(4)
		options = map[string]string{"preset": "veryfast", "crf": "24", "tune": "animation", "profile": "main"}
	case "h264_nvenc":
		p.Mode = "CQ 24"
		c.SetPixFmt(host)
		c.SetMaxBFrames(0)
		options = map[string]string{"rc": "vbr", "cq": "24"}
	case "h264_qsv":
		p.Mode, device = "ICQ 24", "qsv"
		c.SetPixFmt(ff.AVPixFmtQsv)
		c.SetGlobalQuality(24)
	case "h264_vaapi":
		device = "vaapi"
		c.SetPixFmt(ff.AVPixFmtVaapi)
		c.SetMaxBFrames(0)
		options = map[string]string{"qp": "24"}
		if lowPower {
			options["low_power"] = "1"
		}
	case "h264_vulkan":
		device = "vulkan"
		c.SetPixFmt(ff.AVPixFmtVulkan)
		c.SetMaxBFrames(0)
		options = map[string]string{"qp": "24"}
	case "h264_videotoolbox":
		// Let VideoToolbox create full-range buffers from the codec's range.
		// The generic hardware pool allocates video-range NV12 instead.
		p.Mode = "4 Mb/s"
		c.SetPixFmt(host)
		c.SetBitRate(4000000)
		options = map[string]string{"allow_sw": "0"}
	}
	if device != "" {
		if err := t.hardwareFrames(device); err != nil {
			return err
		}
	}
	if err := t.open(out, codec, options); err != nil {
		return err
	}
	t.rgba.SetFormat(int(ff.AVPixFmtRgba))
	t.frame.SetFormat(int(host))
	for _, frame := range []*ff.AVFrame{t.rgba, t.frame} {
		frame.SetWidth(width)
		frame.SetHeight(height)
		if _, err := ff.AVFrameGetBuffer(frame, 0); err != nil {
			return err
		}
	}
	// Match Visualiser's full-range BT.601. ScaleFrame reads it from the frame.
	t.frame.SetColorRange(c.ColorRange())
	t.frame.SetColorspace(c.Colorspace())
	t.scaler = ff.SwsAllocContext()
	if t.scaler == nil {
		return errors.New("allocate RGBA converter")
	}
	t.scaler.SetFlags(uint(ff.SwsAccurateRnd))
	// Conversion is the slowest step on one thread. Zero uses up to 16.
	t.scaler.SetThreads(0)
	return nil
}

func (t *track) hardwareFrames(device string) error {
	dev, err := av.NewHWDevice(device)
	if err != nil {
		return err
	}
	defer dev.Close()
	ref := ff.AVHWFrameCtxAlloc(dev.Raw())
	t.upload = ff.AVFrameAlloc()
	if ref == nil {
		return errors.New("allocate hardware frame pool")
	}
	t.codec.SetHwFramesCtx(ref) // The codec owns the pool, including on failure.
	if t.upload == nil {
		return errors.New("allocate hardware frame")
	}
	frames := ff.ToAVHWFramesContext(ref.Data())
	frames.SetFormat(t.codec.PixFmt())
	frames.SetSwFormat(ff.AVPixFmtNv12)
	frames.SetWidth(width)
	frames.SetHeight(height)
	frames.SetInitialPoolSize(20)
	if device == "qsv" {
		frames.SetInitialPoolSize(64)
	}
	_, err = ff.AVHWFrameCtxInit(ref)
	return err
}

func (t *track) open(out *ff.AVFormatContext, codec *ff.AVCodec, options map[string]string) error {
	var opts *ff.AVDictionary
	defer ff.AVDictFree(&opts)
	for key, value := range options {
		if err := media.SetTag(&opts, key, value); err != nil {
			return err
		}
	}
	t.codec.SetFlags(t.codec.Flags() | ff.AVCodecFlagGlobalHeader)
	if _, err := ff.AVCodecOpen2(t.codec, codec, &opts); err != nil {
		return err
	}
	if opt := ff.AVDictIterate(opts, nil); opt != nil {
		return fmt.Errorf("unsupported encoder option %s", opt.Key().String())
	}
	t.stream = ff.AVFormatNewStream(out, nil)
	if t.stream == nil {
		return errors.New("allocate MP4 stream")
	}
	t.stream.SetTimeBase(t.codec.TimeBase())
	_, err := ff.AVCodecParametersFromContext(t.stream.Codecpar(), t.codec)
	return err
}

func (t *track) writeRGBA(out *av.Output, pkt *ff.AVPacket, img *image.RGBA, n int) error {
	stride := t.rgba.Linesize().Get(0)
	dst := unsafe.Slice((*byte)(t.rgba.Data().Get(0)), stride*height)
	for y := range height {
		copy(dst[y*stride:], img.Pix[y*img.Stride:y*img.Stride+width*4])
	}
	frame := t.frame
	if _, err := ff.AVFrameMakeWritable(frame); err != nil {
		return err
	}
	if _, err := ff.SwsScaleFrame(t.scaler, frame, t.rgba); err != nil {
		return err
	}
	if t.upload != nil {
		frame = t.upload
		ff.AVFrameUnref(frame)
		if _, err := ff.AVHWFrameGetBuffer(t.codec.HwFramesCtx(), frame, 0); err != nil {
			return fmt.Errorf("%w: get hardware frame: %w", errH264, err)
		}
		if _, err := ff.AVHWFrameTransferData(frame, t.frame, 0); err != nil {
			return fmt.Errorf("%w: upload: %w", errH264, err)
		}
	}
	frame.SetPts(int64(n))
	frame.SetDuration(1)
	frame.SetColorRange(t.codec.ColorRange())
	frame.SetColorspace(t.codec.Colorspace())
	frame.SetColorPrimaries(t.codec.ColorPrimaries())
	frame.SetColorTrc(t.codec.ColorTrc())
	return t.write(out, pkt, frame)
}

func (t *track) write(out *av.Output, pkt *ff.AVPacket, frame *ff.AVFrame) error {
	_, err := ff.AVCodecSendFrame(t.codec, frame)
	for err == nil {
		_, err = ff.AVCodecReceivePacket(t.codec, pkt)
		if errors.Is(err, ff.EAgain) || errors.Is(err, ff.AVErrorEOF) {
			return nil
		}
		if err != nil {
			break
		}
		if t.rgba != nil {
			pkt.SetDuration(1)
		}
		pkt.SetStreamIndex(t.stream.Index())
		ff.AVPacketRescaleTs(pkt, t.codec.TimeBase(), t.stream.TimeBase())
		if err := out.WritePacket(pkt); err != nil {
			return err
		}
		t.packets++
	}
	if t.rgba != nil {
		return fmt.Errorf("%w: %w", errH264, err)
	}
	return fmt.Errorf("encode AAC: %w", err)
}
