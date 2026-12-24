package media

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	ff "github.com/linuxmatters/ffmpeg-statigo"
	"github.com/linuxmatters/ffmpeg-statigo/av"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// Decode reads a recording at its original rate, averaging stereo channels.
func Decode(ctx context.Context, src Source) ([]float32, int, error) {
	audio, rate, err := decode(ctx, src, true, math.MaxInt)
	if err != nil {
		return nil, 0, err
	}
	return audio[0], rate, nil
}

// DecodeChannels returns one sample slice per channel at the recording's original rate.
func DecodeChannels(ctx context.Context, src Source) ([][]float32, int, error) {
	return decode(ctx, src, false, math.MaxInt)
}

// DecodeProfileMusic limits each imported clip to 16,777,216 native frames
// (128 MiB of stereo samples). Even a small FLAC can expand past that.
func DecodeProfileMusic(ctx context.Context, src Source) ([][]float32, int, error) {
	return decode(ctx, src, false, 1<<24)
}

// OpenRecording opens a local FLAC or WAV and returns its size in bytes.
// The caller must close the input with AVFormatCloseInput.
func OpenRecording(path string) (*ff.AVFormatContext, int64, error) {
	return openLocal(path, "flac,wav")
}

func openLocal(path, formats string) (*ff.AVFormatContext, int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, 0, err
	}
	if !info.Mode().IsRegular() {
		return nil, 0, locale.Error(i18n.Message{
			ID:          "not-a-regular-file",
			Description: "For example a folder or a device.",
			Other:       "{{.File}} is not a regular file",
		}, locale.With{"File": path})
	}

	// Restrict probing before FFmpeg can follow references from a playlist.
	var options *ff.AVDictionary
	defer ff.AVDictFree(&options)
	for key, value := range map[string]string{
		"protocol_whitelist": "file",
		"format_whitelist":   formats,
	} {
		if err := SetTag(&options, key, value); err != nil {
			return nil, 0, err
		}
	}
	name := ff.ToCStr("file:" + path)
	defer name.Free()
	var input *ff.AVFormatContext
	if _, err := ff.AVFormatOpenInput(&input, name, nil, &options); err != nil {
		return nil, 0, fmt.Errorf("open %s (%s): %w", path, formats, err)
	}
	return input, info.Size(), nil
}

// MP3Duration measures the finished enclosure, including the muxer's
// treatment of encoder delay and padding. Never infer it from the master.
func MP3Duration(ctx context.Context, path string) (time.Duration, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	input, _, err := openLocal(path, "mp3")
	if err != nil {
		return 0, err
	}
	defer ff.AVFormatCloseInput(&input)
	if _, err := ff.AVFormatFindStreamInfo(input, nil); err != nil {
		return 0, fmt.Errorf("read MP3 streams: %w", err)
	}
	index, err := ff.AVFindBestStream(input, ff.AVMediaTypeAudio, -1, -1, nil, 0)
	if err != nil || input.Streams().Get(uintptr(index)).Codecpar().CodecId() != ff.AVCodecIdMp3 {
		return 0, errors.New("no MP3 audio stream")
	}
	us := input.Duration()
	if us <= 0 || us > math.MaxInt64/int64(time.Microsecond) {
		return 0, errors.New("cannot read MP3 duration")
	}
	return time.Duration(us) * time.Microsecond, ctx.Err()
}

// RecordingDates keeps the source's own calendar day, even across midnight
// in the importing computer's zone. FFmpeg maps WAV ICRD and BWF dates to date.
func RecordingDates(path string) []string {
	input, _, err := OpenRecording(path)
	if err != nil {
		return nil
	}
	defer ff.AVFormatCloseInput(&input)
	var days []string
	tags := input.Metadata()
	for tag := ff.AVDictIterate(tags, nil); tag != nil; tag = ff.AVDictIterate(tags, tag) {
		switch strings.ToLower(tag.Key().String()) {
		case "date", "creation_time", "origination_date", "recording_date":
			value := strings.TrimSpace(tag.Value().String())
			for _, layout := range []string{time.DateOnly, time.RFC3339, time.DateTime, "2006-01-02T15:04:05"} {
				if t, err := time.Parse(layout, value); err == nil && !t.IsZero() {
					days = append(days, t.Format(time.DateOnly))
					break
				}
			}
		}
	}
	return days
}

func decode(ctx context.Context, src Source, mono bool, maxFrames int) ([][]float32, int, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	path := src.Name()
	in, err := openSource(src)
	if err != nil {
		return nil, 0, err
	}
	defer in.close()
	input := in.format
	if _, err := ff.AVFormatFindStreamInfo(input, nil); err != nil {
		return nil, 0, fmt.Errorf("read %s: %w", path, err)
	}
	index, err := ff.AVFindBestStream(input, ff.AVMediaTypeAudio, -1, -1, nil, 0)
	if err != nil {
		return nil, 0, locale.Error(i18n.Message{ID: "no-audio-in-error", Other: "no audio in {{.File}}: {{.Error}}"}, locale.With{"File": path, "Error": err})
	}
	stream := input.Streams().Get(uintptr(index))
	params := stream.Codecpar()
	switch params.CodecId() {
	case ff.AVCodecIdFlac, ff.AVCodecIdPcmS16Le, ff.AVCodecIdPcmS24Le, ff.AVCodecIdPcmS32Le, ff.AVCodecIdPcmF32Le:
	default:
		return nil, 0, locale.Error(i18n.Message{
			ID:    "expected-flac-or-pcm",
			Other: "{{.File}}: expected FLAC or 16-, 24- or 32-bit PCM WAV",
		}, locale.With{"File": path})
	}
	rate, channels := params.SampleRate(), params.ChLayout().NbChannels()
	if rate <= 0 || channels < 1 || channels > 2 {
		return nil, 0, fmt.Errorf("%s: invalid sample rate or channel count (%d Hz, %d channels)", path, rate, channels)
	}
	decoder, err := av.NewDecoder(stream)
	if err != nil {
		return nil, 0, err
	}
	defer decoder.Close()
	packet := ff.AVPacketAlloc()
	if packet == nil {
		return nil, 0, errors.New("cannot allocate audio packet")
	}
	defer ff.AVPacketFree(&packet)

	var expected int64
	if stream.Duration() > 0 && input.DurationEstimationMethod() == ff.AVFmtDurationFromStream {
		expected = ff.AVRescaleQ(stream.Duration(), stream.TimeBase(), ff.AVMakeQ(1, rate))
	}
	// Do not reserve an arbitrary amount of memory on the strength of a header.
	output := channels
	if mono {
		output = 1
	}
	audio := make([][]float32, output)
	for i := range audio {
		audio[i] = make([]float32, 0, max(0, min(expected, in.bytes*8/int64(output), int64(maxFrames))))
	}
	consume := func(frame *ff.AVFrame) error {
		if frame.NbSamples() > maxFrames-len(audio[0]) {
			return fmt.Errorf("profile music exceeds %d frames at %d Hz", maxFrames, rate)
		}
		if frame.SampleRate() != rate || frame.ChLayout().NbChannels() != channels {
			return locale.Error(i18n.Message{
				ID:    "audio-format-changed",
				Other: "{{.File}}: audio format changed within the recording",
			}, locale.With{"File": path})
		}
		if frame.DecodeErrorFlags() != 0 || frame.Flags()&ff.AVFrameFlagCorrupt != 0 {
			return fmt.Errorf("%s: corrupt audio frame", path)
		}
		switch frame.Format() {
		case int(ff.AVSampleFmtS16):
			appendSamples[int16](audio, frame, channels, 1<<15)
		case int(ff.AVSampleFmtS32):
			appendSamples[int32](audio, frame, channels, 1<<31)
		case int(ff.AVSampleFmtFlt):
			start := len(audio[0])
			appendSamples[float32](audio, frame, channels, 1)
			for _, channel := range audio {
				for _, sample := range channel[start:] {
					if math.IsNaN(float64(sample)) || math.IsInf(float64(sample), 0) {
						return fmt.Errorf("%s: non-finite audio sample", path)
					}
				}
			}
		default:
			return fmt.Errorf("%s: unsupported sample format %d", path, frame.Format())
		}
		return nil
	}
	for {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
		_, err := ff.AVReadFrame(input, packet)
		if errors.Is(err, ff.AVErrorEOF) {
			if err := errors.Join(in.err, ff.WrapErr(input.Pb().Error())); err != nil {
				return nil, 0, fmt.Errorf("read %s: %w", path, err)
			}
			break
		}
		if err != nil {
			return nil, 0, fmt.Errorf("read %s: %w", path, errors.Join(in.err, err))
		}
		if packet.StreamIndex() == index {
			if packet.Flags()&ff.AVPktFlagCorrupt != 0 {
				return nil, 0, fmt.Errorf("%s: corrupt audio packet", path)
			}
			if err := decoder.Decode(packet, consume); err != nil {
				return nil, 0, fmt.Errorf("decode %s: %w", path, err)
			}
		}
		ff.AVPacketUnref(packet)
	}
	if err := decoder.Flush(consume); err != nil {
		return nil, 0, fmt.Errorf("decode %s: %w", path, err)
	}
	if len(audio[0]) == 0 {
		return nil, 0, locale.Error(i18n.Message{ID: "no-audio-in", Other: "no audio in {{.File}}"}, locale.With{"File": path})
	}
	if expected > 0 && int64(len(audio[0])) != expected {
		return nil, 0, fmt.Errorf("%s: decoded %d samples, expected %d", path, len(audio[0]), expected)
	}
	return audio, rate, nil
}

func appendSamples[T int16 | int32 | float32](dst [][]float32, frame *ff.AVFrame, channels int, scale float64) {
	data := unsafe.Slice((*T)(frame.Data().Get(0)), frame.NbSamples()*channels)
	if len(dst) == 2 {
		for i := 0; i < len(data); i += 2 {
			dst[0] = append(dst[0], float32(float64(data[i])/scale))
			dst[1] = append(dst[1], float32(float64(data[i+1])/scale))
		}
		return
	}
	mono := dst[0]
	for i := 0; i < len(data); i += channels {
		v := float64(data[i])
		if channels == 2 {
			v = (v + float64(data[i+1])) / 2
		}
		mono = append(mono, float32(v/scale))
	}
	dst[0] = mono
}

// Encode writes mono signed 24-bit samples, left-aligned in int32, to a temporary file.
func Encode(ctx context.Context, path string, samples []int32, rate int) error {
	return EncodeChannels(ctx, path, samples, rate, 1)
}

// EncodeChannels writes interleaved mono or stereo signed 24-bit samples, left-aligned in int32.
func EncodeChannels(ctx context.Context, path string, samples []int32, rate, channels int) error {
	return EncodeMaster(ctx, path, samples, rate, channels, nil)
}

func EncodeMaster(ctx context.Context, path string, samples []int32, rate, channels int, report func(Progress)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if strings.IndexByte(path, 0) >= 0 {
		return errors.New("invalid output path")
	}
	if rate <= 0 || rate > math.MaxInt32 || len(samples) == 0 {
		return errors.New("invalid sample rate or empty audio")
	}
	if channels < 1 || channels > 2 || len(samples)%channels != 0 {
		return errors.New("expected complete mono or stereo frames")
	}
	frames := len(samples) / channels
	progress := Progress{
		Stage: Encoding, Started: time.Now(), Duration: ProgrammeTime(frames, rate),
		InputRate: rate, Rate: rate, Channels: channels, Device: "CPU", Mode: "24-bit",
	}
	var id ff.AVCodecID
	switch strings.ToLower(filepath.Ext(path)) {
	case ".flac":
		id = ff.AVCodecIdFlac
		progress.AudioCodec = "FLAC"
	case ".wav":
		id = ff.AVCodecIdPcmS24Le
		progress.AudioCodec = "PCM"
	default:
		return errors.New("output must be a .flac or .wav file")
	}
	output, err := av.CreateOutput("file:" + path)
	if err != nil {
		return err
	}
	defer output.Close()
	encoder, err := av.NewEncoderByID(id, func(c *ff.AVCodecContext) {
		c.SetSampleFmt(ff.AVSampleFmtS32)
		c.SetBitsPerRawSample(24)
		c.SetSampleRate(rate)
		c.SetTimeBase(ff.AVMakeQ(1, rate))
		ff.AVChannelLayoutDefault(c.ChLayout(), channels)
		if output.Raw().Oformat().Flags()&ff.AVFmtGlobalheader != 0 {
			c.SetFlags(c.Flags() | ff.AVCodecFlagGlobalHeader)
		}
	})
	if err != nil {
		return err
	}
	defer encoder.Close()
	if report != nil {
		progress.Encoder = encoder.Raw().Codec().Name().String()
		report(progress)
	}
	stream, err := output.AddStream(encoder)
	if err != nil {
		return err
	}
	if err := output.WriteHeader(); err != nil {
		return err
	}
	write := func(packet *ff.AVPacket) error {
		packet.SetStreamIndex(stream.Index())
		ff.AVPacketRescaleTs(packet, encoder.Raw().TimeBase(), stream.TimeBase())
		return output.WritePacket(packet)
	}
	size := encoder.Raw().FrameSize()
	if size == 0 {
		size = 4096
	}
	frame := ff.AVFrameAlloc()
	if frame == nil {
		return errors.New("cannot allocate audio frame")
	}
	defer ff.AVFrameFree(&frame)
	frame.SetNbSamples(size)
	frame.SetFormat(int(ff.AVSampleFmtS32))
	frame.SetSampleRate(rate)
	ff.AVChannelLayoutDefault(frame.ChLayout(), channels)
	if _, err := ff.AVFrameGetBuffer(frame, 0); err != nil {
		return err
	}
	last := progress.Started
	for start := 0; start < frames; start += size {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, err := ff.AVFrameMakeWritable(frame); err != nil {
			return err
		}
		n := min(size, frames-start)
		frame.SetNbSamples(n)
		frame.SetPts(int64(start))
		copy(unsafe.Slice((*int32)(frame.Data().Get(0)), n*channels), samples[start*channels:(start+n)*channels])
		if err := encoder.Encode(frame, write); err != nil {
			return err
		}
		if report != nil && time.Since(last) >= 60*time.Millisecond {
			progress.Position = ProgrammeTime(start+n, rate)
			progress.Report(path, report)
			last = time.Now()
		}
	}
	if err := encoder.Flush(write); err != nil {
		return err
	}
	if err := output.WriteTrailer(); err != nil {
		return err
	}
	err = output.Close()
	if err == nil && report != nil {
		progress.Position = progress.Duration
		progress.Report(path, report)
	}
	return err
}
