package media

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	ff "github.com/linuxmatters/ffmpeg-statigo"
	"golang.org/x/sys/unix"
)

// Source is encoded audio in a file of its own or inside a project.
type Source interface {
	Name() string
	Open() (io.ReadSeekCloser, error)
}

// File is the path of a local recording or clip.
type File string

func (f File) Name() string { return string(f) }

func (f File) Open() (io.ReadSeekCloser, error) {
	info, err := os.Stat(string(f))
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", f)
	}
	return os.Open(string(f))
}

// Memory is a short clip that is already loaded.
type Memory struct {
	Label string
	Data  []byte
}

func (m Memory) Name() string { return m.Label }

func (m Memory) Open() (io.ReadSeekCloser, error) {
	return memoryReader{bytes.NewReader(m.Data)}, nil
}

type memoryReader struct{ *bytes.Reader }

func (memoryReader) Close() error { return nil }

// input keeps the Go reader and its FFmpeg callbacks alive for the demuxer.
type input struct {
	format *ff.AVFormatContext
	custom *ff.AVIOCustomContext
	reader io.ReadSeekCloser
	bytes  int64
	err    error // The first Go read error, which FFmpeg can report only as a code.
}

// openSource never gives FFmpeg a path, so a file cannot refer to another one.
func openSource(src Source) (*input, error) {
	reader, err := src.Open()
	if err != nil {
		return nil, err
	}
	in := &input{reader: reader}
	if in.bytes, err = reader.Seek(0, io.SeekEnd); err == nil {
		_, err = reader.Seek(0, io.SeekStart)
	}
	if err != nil {
		in.close()
		return nil, err
	}
	in.custom = ff.AVIOAllocContext(256<<10, false, in.read, nil, in.seek)
	in.format = ff.AVFormatAllocContext()
	if in.custom == nil || in.format == nil {
		in.close()
		return nil, errors.New("cannot allocate audio input")
	}
	in.format.SetPb(in.custom.Context())
	in.format.SetFlags(in.format.Flags() | ff.AVFmtFlagCustomIo)
	var options *ff.AVDictionary
	defer ff.AVDictFree(&options)
	if err := SetTag(&options, "format_whitelist", "flac,wav"); err != nil {
		in.close()
		return nil, err
	}
	if _, err := ff.AVFormatOpenInput(&in.format, nil, nil, &options); err != nil {
		in.format = nil // FFmpeg has already freed it.
		in.close()
		return nil, fmt.Errorf("open %s (FLAC or WAV): %w", src.Name(), errors.Join(in.err, err))
	}
	return in, nil
}

func (in *input) fail(err error) int {
	if in.err == nil {
		in.err = err
	}
	return -int(unix.EIO)
}

func (in *input) read(buf []byte) int {
	n, err := in.reader.Read(buf)
	if n == 0 && err != nil && !errors.Is(err, io.EOF) {
		return in.fail(err)
	}
	return n
}

func (in *input) seek(offset int64, whence int) int64 {
	if whence&ff.AVSeekSize != 0 {
		return in.bytes
	}
	at, err := in.reader.Seek(offset, whence&^ff.AVSeekForce)
	if err != nil {
		return int64(in.fail(err))
	}
	return at
}

func (in *input) close() {
	if in.format != nil {
		ff.AVFormatCloseInput(&in.format)
	}
	if in.custom != nil {
		in.custom.Close()
	}
	_ = in.reader.Close()
}
