package media

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"unsafe"

	ff "github.com/linuxmatters/ffmpeg-statigo"
)

type Interval struct {
	StartMS, EndMS int
	Text           string
}

type Timeline struct {
	Chapters, Captions []Interval
	Xiph               bool
	subtitle           *ff.AVStream
}

// SetTag adds one entry in order. The caller owns the dictionary until it
// passes it to the muxer, as in Jive Encoder's setMuxerMetadata.
func SetTag(tags **ff.AVDictionary, key, value string) error {
	if strings.IndexByte(value, 0) >= 0 {
		return fmt.Errorf("invalid NUL in %s", key)
	}
	k, v := ff.ToCStr(key), ff.ToCStr(value)
	defer k.Free()
	defer v.Free()
	_, err := ff.AVDictSet(tags, k, v, 0)
	return err
}

func Stamp(ms int) string {
	return fmt.Sprintf("%02d:%02d:%02d.%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}

// Apply attaches chapters and a selectable caption track before the header.
func (t *Timeline) Apply(format *ff.AVFormatContext) error {
	if len(t.Chapters) > 0 {
		if err := t.addChapters(format); err != nil {
			return err
		}
	}
	if len(t.Captions) == 0 {
		return nil
	}
	t.subtitle = ff.AVFormatNewStream(format, nil)
	if t.subtitle == nil {
		return errors.New("cannot allocate caption stream")
	}
	t.subtitle.SetTimeBase(ff.AVMakeQ(1, 1000))
	var tags *ff.AVDictionary
	if err := SetTag(&tags, "handler_name", "Captions"); err != nil {
		return err
	}
	t.subtitle.SetMetadata(tags)
	params := t.subtitle.Codecpar()
	params.SetCodecType(ff.AVMediaTypeSubtitle)
	params.SetCodecId(ff.AVCodecIdMovText)
	// Statigo muxes tx3g but has no mov_text encoder. Plain UTF-8 samples
	// use a default box, bottom-centred white text and one font table entry.
	description := []byte{
		0, 0, 0, 0, 1, 0xff, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 1, 0, 18, 255, 255, 255, 255,
		0, 0, 0, 18, 'f', 't', 'a', 'b', 0, 1, 0, 1, 5, 'A', 'r', 'i', 'a', 'l',
	}
	data := ff.AVMallocz(uint64(len(description) + ff.AVInputBufferPaddingSize))
	if data == nil {
		return errors.New("cannot allocate caption description")
	}
	copy(unsafe.Slice((*byte)(data), len(description)), description)
	params.SetExtradata(data)
	params.SetExtradataSize(len(description))
	return nil
}

func (t *Timeline) addChapters(format *ff.AVFormatContext) error {
	if t.Xiph {
		// Automatic mapping rounds Opus seconds separately from the fraction.
		// FLAC and Opus both need the timestamp before the name.
		tags := format.Metadata()
		defer func() { format.SetMetadata(tags) }()
		for i, c := range t.Chapters {
			key := fmt.Sprintf("CHAPTER%03d", i+1)
			if err := SetTag(&tags, key, Stamp(c.StartMS)); err != nil {
				return err
			}
			if err := SetTag(&tags, key+"NAME", c.Text); err != nil {
				return err
			}
		}
		return nil
	}
	// Statigo 8.1 wraps a *C.AVChapter but exposes no allocator. Size the
	// pointee, not the Go wrapper. SetChapters takes Array[AVChapter] while
	// ToAVChapterArray returns Array[*AVChapter] for the same pointer table.
	size := reflect.TypeFor[ff.AVChapter]().Field(0).Type.Elem().Size()
	table := ff.AVCalloc(uint64(len(t.Chapters)), uint64(unsafe.Sizeof(uintptr(0))))
	if table == nil {
		return errors.New("cannot allocate chapter table")
	}
	array := ff.ToAVChapterArray(table)
	format.SetChapters((*ff.Array[ff.AVChapter])(unsafe.Pointer(array)))
	entries := unsafe.Slice((*unsafe.Pointer)(table), len(t.Chapters))
	for i, c := range t.Chapters {
		entries[i] = ff.AVMallocz(uint64(size))
		if entries[i] == nil {
			return errors.New("cannot allocate chapter")
		}
		format.SetNbChapters(uint(i + 1)) // The format now owns this entry.
		ch := array.Get(uintptr(i))
		ch.SetId(int64(i))
		ch.SetTimeBase(ff.AVMakeQ(1, 1000))
		ch.SetStart(int64(c.StartMS))
		ch.SetEnd(int64(c.EndMS))
		var tags *ff.AVDictionary
		if err := SetTag(&tags, "title", c.Text); err != nil {
			return err
		}
		ch.SetMetadata(tags)
	}
	return nil
}

// WriteCaptions interleaves length-prefixed UTF-8 samples as the movie advances.
func (t *Timeline) WriteCaptions(format *ff.AVFormatContext, throughMS int) error {
	if len(t.Captions) == 0 || t.Captions[0].StartMS > throughMS {
		return nil
	}
	packet := ff.AVPacketAlloc()
	if packet == nil {
		return errors.New("cannot allocate caption packet")
	}
	defer ff.AVPacketFree(&packet)
	for len(t.Captions) > 0 && t.Captions[0].StartMS <= throughMS {
		c := t.Captions[0]
		n := len(c.Text)
		if n > math.MaxUint16 {
			return fmt.Errorf("caption at %s exceeds 65535 bytes", Stamp(c.StartMS))
		}
		if _, err := ff.AVNewPacket(packet, 2+n); err != nil {
			return err
		}
		data := unsafe.Slice((*byte)(packet.Data()), packet.Size())
		binary.BigEndian.PutUint16(data, uint16(n))
		copy(data[2:], c.Text)
		packet.SetPts(int64(c.StartMS))
		packet.SetDts(int64(c.StartMS))
		packet.SetDuration(int64(c.EndMS - c.StartMS))
		packet.SetFlags(ff.AVPktFlagKey)
		packet.SetStreamIndex(t.subtitle.Index())
		ff.AVPacketRescaleTs(packet, ff.AVMakeQ(1, 1000), t.subtitle.TimeBase())
		if _, err := ff.AVInterleavedWriteFrame(format, packet); err != nil {
			return fmt.Errorf("write caption: %w", err)
		}
		t.Captions = t.Captions[1:]
	}
	return nil
}
