package desktop

import (
	"context"
	"image"
	"io"
	"sync"
	"time"

	"github.com/guigui-gui/guigui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/video"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

type previewPlayer struct {
	workers sync.WaitGroup
	cancel  context.CancelFunc
	player  *audio.Player
	loading <-chan previewResult
	playing bool
	issue   string

	position, duration time.Duration
	mix                mix
	clip               *video.Preview
	movie              render.ExportedFile
	offset             time.Duration
	frame              *ebiten.Image
	lastFrame          int
	frames, spare      chan *image.RGBA
	failed             chan error
}

type previewResult struct {
	clip  *video.Preview
	joins []render.Join
	err   error
}

func (p *previewPlayer) closeStream() {
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
	if p.player != nil {
		p.player.PauseAndStopReading()
		p.player = nil
	}
	p.frames, p.spare, p.failed, p.loading = nil, nil, nil, nil
	p.playing = false
}

func (v *exportPreview) stop() {
	v.closeStream()
	v.clip, v.frame = nil, nil
	v.position, v.duration, v.offset = 0, 0, 0
	v.issue, v.bound = "", false
	v.mix, v.movie = mix{}, render.ExportedFile{}
	v.timeline.drag = false
}

func (v *exportPreview) toggle(s review.Session) {
	switch {
	case v.loading != nil:
		v.closeStream()
	case v.playing:
		v.player.Pause()
		v.playing = false
	case v.player != nil:
		if v.position >= v.duration {
			v.seek(0)
			if v.player == nil {
				return
			}
		}
		v.playing = true
		if v.lastFrame >= 0 || !v.video {
			v.player.Play()
		}
	case !v.video:
		v.issue = ""
		src := io.NewSectionReader(v.mix, 0, int64(v.arrangement.Frames)*8)
		player, err := audio.CurrentContext().NewPlayerF32(src)
		if err != nil {
			v.issue = err.Error()
			return
		}
		v.player, v.playing = player, true
		v.seek(v.position)
		if v.player != nil {
			v.player.Play()
		}
	case v.movie.Path != "":
		v.openMovie(v.position, true)
	default:
		ctx, cancel := context.WithCancel(context.Background())
		ready := make(chan previewResult, 1)
		v.loading, v.cancel, v.issue = ready, cancel, ""
		v.workers.Go(func() {
			clip, joins, err := render.Preview(ctx, &s)
			ready <- previewResult{clip, joins, err}
		})
	}
}

func (v *exportPreview) seek(at time.Duration) {
	last := v.duration - time.Second/video.FPS
	if v.movie.Path != "" {
		// The last movie picture may cover less than one frame of audio.
		last = v.duration - time.Second/playbackRate
	}
	v.position = max(0, min(at, last))
	if v.movie.Path != "" {
		v.openMovie(v.position, v.playing)
	} else if v.player != nil {
		if err := v.player.SetPosition(v.position); err != nil {
			v.closeStream()
			v.issue = err.Error()
		}
	}
	if v.clip == nil {
		guigui.RequestRedraw(&v.timeline)
	}
}

// Decode independently so a slow frame never stalls the audio device.
// Seeking starts both streams at the same 30 Hz boundary. Each worker
// gets its own seekable, rechecked descriptor, not a path it might reopen.
func (p *previewPlayer) openMovie(at time.Duration, play bool) {
	p.closeStream()
	p.issue = ""
	// Recover the exact audio sample before rounding down to a picture.
	// A chapter at 1/30 s truncates to 33,333,333 ns, just before frame 1.
	sample := media.Frames(int(at), int(time.Second), playbackRate)
	p.offset = time.Duration(sample*video.FPS/playbackRate) * time.Second / video.FPS
	p.lastFrame, p.playing = -1, play
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	spare, frames := make(chan *image.RGBA, 3), make(chan *image.RGBA, 3)
	for range cap(spare) {
		spare <- image.NewRGBA(image.Rect(0, 0, 768, 432))
	}
	failed := make(chan error, 2)
	p.frames, p.spare, p.failed = frames, spare, failed
	offset := p.offset
	for _, sound := range []bool{true, false} {
		file, err := p.movie.OpenMovie()
		if err != nil {
			p.closeStream()
			p.issue = err.Error()
			return
		}
		var writer *io.PipeWriter
		if sound {
			var reader *io.PipeReader
			reader, writer = io.Pipe()
			context.AfterFunc(ctx, func() { _ = writer.Close() })
			p.player, err = audio.CurrentContext().NewPlayerF32(reader)
			if err != nil {
				file.Close()
				p.closeStream()
				p.issue = err.Error()
				return
			}
		}
		p.workers.Go(func() {
			defer file.Close()
			var err error
			if sound {
				defer writer.Close()
				err = media.DecodeMovieAudio(ctx, file, offset, playbackRate, writer)
			} else {
				err = media.DecodeMovieVideo(ctx, file, offset, spare, frames)
			}
			if err != nil && ctx.Err() == nil {
				failed <- err
			}
		})
	}
}

func (v *exportPreview) upload(img *image.RGBA) {
	if v.frame == nil || v.frame.Bounds().Size() != img.Bounds().Size() {
		v.frame = ebiten.NewImage(img.Bounds().Dx(), img.Bounds().Dy())
		guigui.RequestRebuild()
	}
	v.frame.WritePixels(img.Pix)
	guigui.RequestRedraw(&v.image)
}

func (v *exportPreview) tick() {
	select {
	case r := <-v.loading:
		v.closeStream()
		if r.err != nil {
			v.issue = locale.Say(i18n.Message{ID: "no-preview", Other: "Could not prepare the preview: {{.Error}}"}, locale.With{"Error": r.err})
			return
		}
		v.clip, v.lastFrame = r.clip, -1
		v.player = audio.CurrentContext().NewPlayerFromBytes(r.clip.Audio)
		v.duration = time.Duration(len(r.clip.Audio)/4) * time.Second / playbackRate
		v.playing = true
		v.reel.ready(r.joins)
		v.player.Play()
	case err := <-v.failed:
		v.closeStream()
		v.issue = locale.Say(i18n.Message{ID: "cannot-decode-mp4", Other: "Cannot decode MP4: {{.Error}}"}, locale.With{"Error": err})
		guigui.RequestRebuild()
		return
	default:
	}
	if v.player == nil {
		return
	}
	if v.frames != nil && v.lastFrame < 0 {
		select {
		case img := <-v.frames:
			v.upload(img)
			v.spare <- img
			v.lastFrame = 0
			if v.playing {
				v.player.Play()
			}
		default:
			return
		}
	}
	// Only the audio clock advances the visualisation, including after a
	// pause, a seek or a slow UI tick. Drop pictures that are already late.
	if v.playing {
		v.position = min(v.duration, v.offset+v.player.Position())
		if !v.player.IsPlaying() {
			v.player.PauseAndStopReading()
			v.playing, v.position = false, v.duration
			guigui.RequestRebuild()
		}
	}
	elapsed := min(v.position, v.duration-time.Second/playbackRate) - v.offset
	n := media.Frames(int(elapsed), int(time.Second), playbackRate) * video.FPS / playbackRate
	if n != v.lastFrame {
		if v.clip == nil {
			guigui.RequestRedraw(&v.timeline)
		}
		switch {
		case v.clip != nil:
			guigui.RequestRedraw(v.reel.cards.At(v.reel.current()))
			v.upload(v.clip.Frame(min(n, v.clip.Frames-1)))
		case v.frames != nil:
			for v.lastFrame < n {
				select {
				case img := <-v.frames:
					v.lastFrame++
					if v.lastFrame == n || len(v.frames) == 0 {
						v.upload(img)
					}
					v.spare <- img
				default:
					return
				}
			}
		default:
			v.timeline.spectrum(v.mix, v.position)
		}
		v.lastFrame = n
	}
}
