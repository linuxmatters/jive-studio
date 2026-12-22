package encoder

import (
	"cmp"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	ff "github.com/linuxmatters/ffmpeg-statigo"
	"github.com/linuxmatters/ffmpeg-statigo/av"
	"github.com/linuxmatters/jive-studio/internal/media"
)

//go:embed linuxmatters-3000x3000.png
var cover []byte

type Metadata struct {
	LinuxMatters              bool
	Show, Number, Title, Date string
	Artist, Album, Comment    string
	Artwork                   []byte
}

type Tag struct {
	Key, Value string
}

func (m Metadata) Cover() []byte {
	if m.LinuxMatters {
		return cover
	}
	return m.Artwork
}

func (m Metadata) Tags() []Tag {
	var tags []Tag
	add := func(key, value string) {
		if value != "" {
			tags = append(tags, Tag{key, value})
		}
	}
	if m.Title != "" && m.Number != "" {
		m.Title = m.Number + ": " + m.Title
	}
	if m.LinuxMatters {
		m.Show = "Linux Matters"
		m.Comment = "https://linuxmatters.sh"
		if date, err := time.Parse(time.DateOnly, m.Date); err == nil {
			m.Date = date.Format("2006-01")
		}
	}
	add("title", m.Title)
	add("artist", cmp.Or(m.Artist, m.Show))
	add("album", cmp.Or(m.Album, m.Show))
	add("date", m.Date)
	add("comment", m.Comment)
	add("track", m.Number)
	return tags
}

type formatPreset struct {
	name, codec, mode          string
	sampleFmt                  ff.AVSampleFormat
	rate                       int
	monoBitrate, stereoBitrate int64
	coverCapable               bool
}

var formatPresets = map[string]formatPreset{
	".mp3":  {"MP3", "libmp3lame", "CBR", ff.AVSampleFmtS16P, 44100, 112000, 192000, true},
	".m4a":  {"AAC", "aac", "CBR", ff.AVSampleFmtFltp, 44100, 64000, 128000, true},
	".opus": {"Opus", "libopus", "VBR", ff.AVSampleFmtFlt, 48000, 32000, 48000, false},
}

// Encode writes one staged output and measures the MP3 enclosure for show notes.
func Encode(ctx context.Context, master, path string, channels, rate, frames int, metadata Metadata, timeline media.Timeline, report func(media.Progress)) (duration time.Duration, err error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	ext := filepath.Ext(path)
	preset, ok := formatPresets[ext]
	if !ok {
		return 0, fmt.Errorf("unsupported podcast format %q", ext)
	}
	bitrate := preset.monoBitrate
	if channels == 2 {
		bitrate = preset.stereoBitrate
	} else if channels != 1 {
		return 0, fmt.Errorf("invalid channel count: %d", channels)
	}

	input, _, err := media.OpenRecording(master)
	if err != nil {
		return 0, err
	}
	defer ff.AVFormatCloseInput(&input)
	if _, err := ff.AVFormatFindStreamInfo(input, nil); err != nil {
		return 0, fmt.Errorf("inspect master: %w", err)
	}
	index, err := ff.AVFindBestStream(input, ff.AVMediaTypeAudio, -1, -1, nil, 0)
	if err != nil {
		return 0, fmt.Errorf("find master audio: %w", err)
	}
	stream := input.Streams().Get(uintptr(index))
	params := stream.Codecpar()
	if params.CodecId() != ff.AVCodecIdPcmS24Le || params.ChLayout().NbChannels() != channels || params.SampleRate() != rate {
		return 0, fmt.Errorf("expected a %d-channel 24-bit WAV master at %d Hz", channels, rate)
	}
	decoder, err := av.NewDecoder(stream)
	if err != nil {
		return 0, err
	}
	defer decoder.Close()

	// Reserve only a new file inside the private staging directory. The muxer
	// opens it for writing when it writes the header.
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return 0, err
	}
	defer func() {
		if err != nil {
			os.Remove(path)
		}
	}()
	if err := file.Close(); err != nil {
		return 0, err
	}
	output, err := av.CreateOutput("file:" + path)
	if err != nil {
		return 0, err
	}
	defer output.Close()

	codec := ff.AVCodecFindEncoderByName(ff.GlobalCStr(preset.codec))
	if codec == nil {
		return 0, fmt.Errorf("%s encoder not found", preset.codec)
	}
	var optionErr error
	encoder, err := av.NewEncoder(codec, func(c *ff.AVCodecContext) {
		c.SetBitRate(bitrate)
		ff.AVChannelLayoutDefault(c.ChLayout(), channels)
		c.SetSampleRate(preset.rate)
		c.SetSampleFmt(preset.sampleFmt)
		c.SetTimeBase(ff.AVMakeQ(1, preset.rate))
		if output.Raw().Oformat().Flags()&ff.AVFmtGlobalheader != 0 {
			c.SetFlags(c.Flags() | ff.AVCodecFlagGlobalHeader)
		}
		switch ext {
		case ".mp3":
			c.SetCompressionLevel(3)
			c.SetCutoff(20500)
		case ".m4a":
			c.SetProfile(ff.AVProfileAacLow)
		case ".opus":
			c.SetCompressionLevel(10)
			_, optionErr = ff.AVOptSet(c.PrivData(), ff.GlobalCStr("vbr"), ff.GlobalCStr("on"), 0)
		}
	})
	if err != nil {
		return 0, err
	}
	defer encoder.Close()
	if optionErr != nil {
		return 0, fmt.Errorf("set Opus VBR: %w", optionErr)
	}
	audio, err := output.AddStream(encoder)
	if err != nil {
		return 0, err
	}
	switch ext {
	case ".mp3":
		if _, err := ff.AVOptSetInt(output.Raw().PrivData(), ff.GlobalCStr("id3v2_version"), 4, 0); err != nil {
			return 0, fmt.Errorf("set ID3 version: %w", err)
		}
	case ".m4a":
		// Avoid rounding the final AAC edit to a whole millisecond.
		if _, err := ff.AVOptSetInt(output.Raw().PrivData(), ff.GlobalCStr("movie_timescale"), int64(preset.rate), 0); err != nil {
			return 0, fmt.Errorf("set M4A timescale: %w", err)
		}
	}
	if err := writeHeader(output, metadata, timeline, preset.coverCapable); err != nil {
		return 0, err
	}

	progress := media.Progress{
		Stage: "Encoding", Started: time.Now(), Duration: media.ProgrammeTime(frames, rate),
		InputRate: rate, Rate: preset.rate, Channels: channels, AudioCodec: preset.name,
		Encoder: preset.codec, Device: "CPU", Bitrate: fmt.Sprintf("%d kb/s", bitrate/1000), Mode: preset.mode,
	}
	if report != nil {
		report(progress)
	}
	last := progress.Started
	write := func(packet *ff.AVPacket) error {
		packet.SetStreamIndex(audio.Index())
		ff.AVPacketRescaleTs(packet, encoder.Raw().TimeBase(), audio.TimeBase())
		return output.WritePacket(packet)
	}
	update := func(samples int) {
		if report != nil && time.Since(last) >= 60*time.Millisecond {
			progress.Position = min(media.ProgrammeTime(samples, rate), progress.Duration)
			progress.Report(path, report)
			last = time.Now()
		}
	}
	if err := transcode(ctx, input, index, decoder, encoder, frames, write, update); err != nil {
		return 0, fmt.Errorf("encode %s: %w", ext, err)
	}
	if err := errors.Join(output.WriteTrailer(), output.Close()); err != nil {
		return 0, err
	}
	if ext == ".mp3" {
		duration, err = media.MP3Duration(ctx, path)
		if err != nil {
			return 0, fmt.Errorf("measure MP3 duration: %w", err)
		}
	}
	if report != nil {
		progress.Position = progress.Duration
		progress.Report(path, report)
	}
	return duration, ctx.Err()
}
