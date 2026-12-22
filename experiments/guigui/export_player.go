package desktop

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"os/exec"
	"strconv"
	"sync"
	"time"

	"github.com/guigui-gui/guigui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/video"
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
	clip *video.Preview
	err  error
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
			clip, err := render.Preview(ctx, &s)
			ready <- previewResult{clip, err}
		})
	}
}

func (v *exportPreview) seek(at time.Duration) {
	v.position = max(0, min(at, v.duration-time.Second/video.FPS))
	if v.movie.Path != "" {
		v.openMovie(v.position, v.playing)
	} else if v.player != nil {
		if err := v.player.SetPosition(v.position); err != nil {
			v.closeStream()
			v.issue = err.Error()
		}
	}
	guigui.RequestRedraw(&v.timeline)
}

// Decode independently so a slow frame never stalls the audio device.
// Seeking starts both streams at the same 30 Hz boundary. Each process
// gets its own seekable, rechecked descriptor, not a path it might reopen.
func (p *previewPlayer) openMovie(at time.Duration, play bool) {
	p.closeStream()
	p.issue = ""
	p.offset = (at * video.FPS / time.Second) * time.Second / video.FPS
	p.lastFrame, p.playing = -1, play
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	spare, frames := make(chan *image.RGBA, 3), make(chan *image.RGBA, 3)
	for range cap(spare) {
		spare <- image.NewRGBA(image.Rect(0, 0, 768, 432))
	}
	failed := make(chan error, 2)
	p.frames, p.spare, p.failed = frames, spare, failed
	for _, sound := range []bool{true, false} {
		file, err := p.movie.OpenMovie()
		if err != nil {
			p.closeStream()
			p.issue = err.Error()
			return
		}
		args := []string{
			"-nostdin", "-v", "error", "-xerror", "-threads", "2", "-ss",
			fmt.Sprintf("%.6f", p.offset.Seconds()), "-i", "fd:",
		}
		if sound {
			args = append(args, "-map", "0:a:0", "-ac", "2", "-ar", strconv.Itoa(playbackRate), "-f", "f32le")
		} else {
			args = append(args, "-map", "0:v:0", "-filter_threads", "2", "-vf", "scale=768:432", "-pix_fmt", "rgba", "-f", "rawvideo")
		}
		cmd := exec.CommandContext(ctx, "ffmpeg", append(args, "pipe:1")...) //nolint:gosec // Fixed options and a verified Studio export.
		cmd.Stdin = file
		if sound {
			reader, writer := io.Pipe()
			cmd.Stdout = writer
			context.AfterFunc(ctx, func() { _ = writer.Close() })
			p.player, err = audio.CurrentContext().NewPlayerF32(reader)
			if err != nil {
				file.Close()
				p.closeStream()
				p.issue = err.Error()
				return
			}
			p.workers.Go(func() {
				defer file.Close()
				defer writer.Close()
				if err := cmd.Run(); err != nil {
					failed <- err
				}
			})
			continue
		}
		p.workers.Go(func() {
			defer file.Close()
			out, err := cmd.StdoutPipe()
			if err == nil {
				err = cmd.Start()
			}
			if err != nil {
				failed <- err
				return
			}
			for {
				select {
				case <-ctx.Done():
					_ = cmd.Wait()
					return
				case img := <-spare:
					if _, err := io.ReadFull(out, img.Pix); err != nil {
						if exit := cmd.Wait(); exit != nil {
							failed <- exit
						} else if !errors.Is(err, io.EOF) {
							failed <- err
						}
						return
					}
					frames <- img
				}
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
			v.issue = "Could not prepare sample: " + r.err.Error()
			return
		}
		v.clip, v.lastFrame = r.clip, -1
		v.player = audio.CurrentContext().NewPlayerFromBytes(r.clip.Audio)
		v.duration = time.Duration(len(r.clip.Audio)/4) * time.Second / playbackRate
		v.playing = true
		v.player.Play()
	case err := <-v.failed:
		v.closeStream()
		v.issue = "Cannot decode MP4: " + err.Error()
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
	n := int((v.position - v.offset) * video.FPS / time.Second)
	if n != v.lastFrame {
		guigui.RequestRedraw(&v.timeline)
		switch {
		case v.clip != nil:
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
