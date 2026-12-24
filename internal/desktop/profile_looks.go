package desktop

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/png"
	"math"

	"github.com/guigui-gui/guigui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"golang.org/x/image/draw"
)

// profileLooks holds the cover and the waveforms of each installed profile, by
// revision. New project and the profile list share them.
type profileLooks struct {
	known map[string]*profileLook
	found chan foundLook
}

type profileLook struct {
	cover *ebiten.Image
	clips []clipView
}

type foundLook struct {
	revision string
	cover    image.Image
	clips    []clipView
}

func (l *profileLooks) find(ctx context.Context, installed []profile.Settings) {
	if l.known == nil {
		l.known, l.found = make(map[string]*profileLook), make(chan foundLook)
	}
	var missing []profile.Settings
	for _, s := range installed {
		if l.known[s.Revision] == nil {
			l.known[s.Revision] = &profileLook{}
			missing = append(missing, s)
		}
	}
	send := func(f foundLook) {
		select {
		case l.found <- f:
		case <-ctx.Done():
		}
	}
	go func() {
		for _, s := range missing {
			full, err := profile.Load(ctx, s.ID)
			if err != nil {
				continue
			}
			if img, _, err := shrink(full.Cover); err == nil {
				send(foundLook{revision: s.Revision, cover: img})
			}
			var clips []clipView
			for _, role := range clipRoles(full) {
				if track := full.Music[role]; track.Audio != nil {
					clips = append(clips, viewClip(ctx, full.ClipName(role), track))
				}
			}
			send(foundLook{revision: s.Revision, clips: clips})
		}
	}()
}

func (l *profileLooks) poll() {
	select {
	case f := <-l.found:
		if f.cover != nil {
			l.known[f.revision].cover = ebiten.NewImageFromImage(f.cover)
		} else {
			l.known[f.revision].clips = f.clips
		}
		guigui.RequestRebuild()
	default:
	}
}

func (l *profileLooks) cover(revision string) *ebiten.Image {
	if look := l.known[revision]; look != nil {
		return look.cover
	}
	return nil
}

// shrink decodes a picture for the screen, and returns its full size too. Cover
// art can be 4096 pixels wide.
func shrink(data []byte) (image.Image, image.Point, error) {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, image.Point{}, err
	}
	size := img.Bounds().Size()
	const most = 800
	if longest := max(size.X, size.Y); longest > most {
		small := image.NewRGBA(image.Rect(0, 0, max(1, size.X*most/longest), max(1, size.Y*most/longest)))
		draw.BiLinear.Scale(small, small.Bounds(), img, img.Bounds(), draw.Src, nil)
		return small, size, nil
	}
	return img, size, nil
}

// A clipView is what the screen needs from a clip without its samples.
type clipView struct {
	name         string
	peaks        []float32
	frames, rate int
	err          error
}

func viewClip(ctx context.Context, name string, track profile.Track) clipView {
	samples, rate, err := track.Decode(ctx)
	if err != nil {
		return clipView{name: name, err: err}
	}
	return clipView{name: name, peaks: clipPeaks(samples), frames: len(samples[0]), rate: rate}
}

func clipPlayer(track profile.Track) (*audio.Player, error) {
	samples, rate, err := track.Decode(context.Background())
	if err != nil {
		return nil, err
	}
	// A mono track goes to both speakers. Stream the resampling so
	// even a low-rate file needs only its native number of frames.
	pcm := make([]byte, len(samples[0])*8)
	for i, left := range samples[0] {
		binary.LittleEndian.PutUint32(pcm[i*8:], math.Float32bits(left))
		binary.LittleEndian.PutUint32(pcm[i*8+4:], math.Float32bits(samples[len(samples)-1][i]))
	}
	ctx := audio.CurrentContext()
	if ctx == nil {
		ctx = audio.NewContext(playbackRate) // No project open yet.
	}
	return ctx.NewPlayerF32(audio.ResampleReaderF32(bytes.NewReader(pcm), int64(len(pcm)), rate, playbackRate))
}

// clipRoles lists the places for clips in the order of a programme.
func clipRoles(s profile.Settings) []string {
	return append(append([]string{"intro"}, s.Bumpers()...), "outro")
}
