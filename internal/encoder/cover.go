package encoder

import (
	"bytes"
	"errors"
	"fmt"
	"image/png"
	"unsafe"

	ff "github.com/linuxmatters/ffmpeg-statigo"
	"github.com/linuxmatters/ffmpeg-statigo/av"
	"github.com/linuxmatters/jive-studio/internal/media"
)

func writeHeader(output *av.Output, metadata Metadata, timeline media.Timeline, coverCapable bool) error {
	var tags *ff.AVDictionary
	for _, tag := range metadata.Tags() {
		if err := media.SetTag(&tags, tag.Key, tag.Value); err != nil {
			ff.AVDictFree(&tags)
			return err
		}
	}
	output.Raw().SetMetadata(tags)
	if err := timeline.Apply(output.Raw()); err != nil {
		return err
	}

	art := metadata.Cover()
	if !coverCapable || len(art) == 0 {
		return output.WriteHeader()
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(art))
	if err != nil {
		return fmt.Errorf("read cover dimensions: %w", err)
	}
	coverStream := ff.AVFormatNewStream(output.Raw(), nil)
	if coverStream == nil {
		return errors.New("cannot create cover stream")
	}
	params := coverStream.Codecpar()
	params.SetCodecType(ff.AVMediaTypeVideo)
	params.SetCodecId(ff.AVCodecIdPng)
	params.SetWidth(cfg.Width)
	params.SetHeight(cfg.Height)
	coverStream.SetDisposition(ff.AVDispositionAttachedPic)
	if err := output.WriteHeader(); err != nil {
		return err
	}

	packet := ff.AVPacketAlloc()
	if packet == nil {
		return errors.New("cannot allocate cover packet")
	}
	defer ff.AVPacketFree(&packet)
	if _, err := ff.AVNewPacket(packet, len(art)); err != nil {
		return fmt.Errorf("allocate cover packet data: %w", err)
	}
	copy(unsafe.Slice((*byte)(packet.Data()), len(art)), art)
	packet.SetStreamIndex(coverStream.Index())
	packet.SetFlags(ff.AVPktFlagKey)
	packet.SetPts(0)
	packet.SetDts(0)
	return output.WritePacket(packet)
}
