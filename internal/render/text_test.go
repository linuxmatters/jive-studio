package render_test

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	ff "github.com/linuxmatters/ffmpeg-statigo"
	"github.com/linuxmatters/ffmpeg-statigo/av"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/mediatest"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

func TestTranscriptOmitsRemovedSpeechWithoutLosingOverlaps(t *testing.T) {
	const rate = review.PlaybackRate
	word := func(text string, start, end int64) transcription.Word {
		return transcription.Word{Text: text, StartMS: &start, EndMS: &end}
	}
	var s review.Session
	s.Tracks = []review.Track{
		{Name: "Sam", Words: []transcription.Word{
			word("cut", 0, 500), word("muted", 1100, 1200), word("first", 2000, 2200), word("last", 2400, 2600),
			word("wrong", 3000, 3200), word("name", 3200, 3400),
		}},
		{Name: "Lee", Words: []transcription.Word{word("reply", 1000, 1300), word("yes", 3100, 3300)}},
	}
	s.Corrections = []review.Correction{{Word: 2, EndWord: 4, Text: "split"}, {Word: 4, EndWord: 6, Text: "Aster"}}
	parts, _ := render.Plan(4*rate, 2, rate, []render.Edit{
		{Start: 0, End: rate, Speaker: -1},
		{Start: review.Frame(1100), End: review.Frame(1200), Speaker: 0},
		{Start: review.Frame(2200), End: review.Frame(2400), Speaker: -1},
	})
	mix, err := render.Arrange(&s, parts, rate)
	if err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{".md", ".vtt"} {
		data, warning, err := render.Document(&s, mix, rate, suffix)
		got := string(data)
		if err != nil || warning == "" || !strings.Contains(got, "reply") || !strings.Contains(got, "yes") || strings.Count(got, "Aster") != 1 {
			t.Fatalf("%s: missing speech or review notice: %q %q %v", suffix, got, warning, err)
		}
		for _, excluded := range []string{"cut", "muted", "split", "first", "last", "wrong", "name"} {
			if strings.Contains(got, excluded) {
				t.Fatalf("%s leaked %q", suffix, excluded)
			}
		}
	}
}

func TestInsertedWordingKeepsCaptionTimes(t *testing.T) {
	const rate = review.PlaybackRate
	s := review.Session{Tracks: []review.Track{{Name: "Sam", Words: []transcription.Word{
		{Text: "One", StartMS: new(int64(0)), EndMS: new(int64(500))},
		{Text: "two", StartMS: new(int64(500)), EndMS: new(int64(1000))},
		{Text: "three.", StartMS: new(int64(1000)), EndMS: new(int64(1500))},
	}}}}
	parts, _ := render.Plan(2*rate, 1, rate, nil)
	mix, err := render.Arrange(&s, parts, rate)
	if err != nil {
		t.Fatal(err)
	}
	before, _, err := render.Document(&s, mix, rate, ".vtt")
	if err != nil {
		t.Fatal(err)
	}
	// The longer spelling takes the displayed cue past the grouping limit.
	replacement := "One " + strings.Repeat("extra ", 12) + "two"
	s.Corrections = []review.Correction{{Word: 0, EndWord: 2, Text: replacement}}
	after, _, err := render.Document(&s, mix, rate, ".vtt")
	if err != nil || string(after) != strings.Replace(string(before), "One two", replacement, 1) {
		t.Fatalf("correction changed more than the wording: %s, %v", after, err)
	}
}

func TestJapaneseCaptionsGainNoSpaces(t *testing.T) {
	const rate = review.PlaybackRate
	var words []transcription.Word
	for i, text := range []string{"私", "は", "、", "Linux", "Matters", "が", "好き", "です。", "次", "へ"} {
		start := int64(i) * 300
		words = append(words, transcription.Word{Text: text, StartMS: &start, EndMS: new(start + 300)})
	}
	s := review.Session{Tracks: []review.Track{{Name: "Aki", Words: words}}}
	s.Tracks[0].Preparation.Language = "ja"
	parts, _ := render.Plan(4*rate, 1, rate, nil)
	mix, err := render.Arrange(&s, parts, rate)
	if err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{".md", ".vtt"} {
		data, _, err := render.Document(&s, mix, rate, suffix)
		if err != nil {
			t.Fatal(err)
		}
		got := string(data)
		if !strings.Contains(got, " 私は、Linux Mattersが好きです。\n\n") || !strings.Contains(got, " 次へ\n") {
			t.Fatalf("%s: extra spaces, or no break after the sentence: %q", suffix, got)
		}
	}
}

func TestBumperStartsChapterBeforeSpeechAfterAdvert(t *testing.T) {
	const rate = review.PlaybackRate
	s := recordings(t, t.TempDir(), rate, rate, make([]int32, 39*rate), make([]int32, 40*rate))
	s.OriginFrame, s.CueFrames[1], s.Tracks[0].PaddingFrames = rate, new(rate), rate
	s.Cuts = []review.Cut{{StartFrame: 0, EndFrame: 2 * rate}}
	s.Tracks[0].Name = "Sam"
	s.Tracks[0].Words = []transcription.Word{{Text: "Hello", StartMS: new(int64(11000)), EndMS: new(int64(11500))}}
	s.Tracks[0].Sound.Levels[1099] = -90
	s.Tracks[1].Sound.Levels[1199] = -90
	files := recordings(t, t.TempDir(), rate, rate, make([]int32, 2*rate), make([]int32, 7*rate/2))
	sting, err := review.OpenClip(t.Context(), files.Tracks[0].File)
	if err != nil {
		t.Fatal(err)
	}
	sting.Cue = rate
	advert, err := review.OpenClip(t.Context(), files.Tracks[1].File)
	if err != nil {
		t.Fatal(err)
	}
	s.Music = review.Music{OpeningTitle: "Start", Breaks: []review.Break{
		{Title: "End", Anchor: 23 * rate},
		{Title: "Middle", Anchor: 11 * rate, Track: 1, Clip: sting},
		{Advert: true, Anchor: 11 * rate, Clip: advert},
		{Anchor: 6 * rate},
	}}
	parts, _ := render.Plan(40*rate, 2, rate, []render.Edit{{Start: rate, End: 3 * rate, Speaker: -1}})
	mix, err := render.Arrange(s, parts, rate)
	if err != nil {
		t.Fatal(err)
	}
	vtt, warning, err := render.Document(s, mix, rate, ".vtt")
	if err != nil || warning == "" || !strings.Contains(string(vtt), "00:00:14.500 --> 00:00:15.000\nSam: Hello") {
		t.Fatalf("caption did not follow the incoming voice: %s %q %v", vtt, warning, err)
	}
	data, warning, err := render.Document(s, mix, rate, ".chapters.json")
	var file struct {
		Chapters []struct {
			StartTime float64
			Title     string
		}
	}
	if err != nil || warning != "" || json.Unmarshal(data, &file) != nil || len(file.Chapters) != 3 ||
		file.Chapters[1].StartTime != 13.5 || file.Chapters[1].Title != "Middle" || file.Chapters[2].StartTime != 26.5 {
		t.Fatalf("chapters did not follow the bumper and unassigned marker: %s %q %v", data, warning, err)
	}
	list, err := render.Chapters(s, mix, rate)
	if err != nil {
		t.Fatal(err)
	}
	video, warning := render.Timestamps(list, mix.Frames/rate)
	if warning != "" || video != "00:00 Start\n00:14 Middle\n00:26 End\n" {
		t.Fatalf("video chapters disagree with JSON: %s %q", video, warning)
	}
	s.Music.OpeningTitle = ""
	if list, err = render.Chapters(s, mix, rate); err != nil {
		t.Fatal(err)
	}
	video, warning = render.Timestamps(list, mix.Frames/rate)
	if warning == "" || video != "00:14 Middle\n00:26 End\n" {
		t.Fatalf("missing opening chapter invented or not flagged: %s %q", video, warning)
	}
}

func chapterTimes(t *testing.T, path string) string {
	t.Helper()
	in, err := av.Open("file:" + path)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	title := ff.ToCStr("title")
	defer title.Free()
	var got strings.Builder
	for i := range in.Raw().NbChapters() {
		c := in.Raw().Chapters().Get(uintptr(i))
		tag := ff.AVDictGet(c.Metadata(), title, nil, 0)
		if tag == nil {
			t.Fatalf("%s: missing title on chapter %d", path, i)
		}
		us := ff.AVRescaleQ(c.Start(), c.TimeBase(), ff.AVMakeQ(1, 1000000))
		fmt.Fprintf(&got, "%d %s\n", us, tag.Value().String())
	}
	return got.String()
}

func TestMediaRetainsNamedChaptersAndOverlappingCaptions(t *testing.T) {
	dir := exportDestination(t)
	const rate = 44100
	const frames = 6*rate + 2 // A millisecond clock would discard two tail samples.
	s := recordings(t, dir, rate, rate, make([]int32, frames), make([]int32, frames))
	s.Publication = &review.Publication{
		Show: "Linux Matters", Number: "9", Title: "Test",
		Outputs: []string{".flac", ".mp3", ".m4a", ".opus", ".mp4"},
	}
	s.Music = review.Music{OpeningTitle: "One #1", Breaks: []review.Break{{Title: "A=B; Two", Anchor: review.Frame(5760)}}}
	s.Tracks[0].Name, s.Tracks[1].Name = "Sam", "Lee"
	s.Tracks[0].Words = []transcription.Word{{Text: "wrong", StartMS: new(int64(100)), EndMS: new(int64(900))}}
	s.Tracks[1].Words = []transcription.Word{{Text: "yes", StartMS: new(int64(300)), EndMS: new(int64(500))}}
	s.Corrections = []review.Correction{{Text: "A & B"}}
	if err := render.ExportEpisode(t.Context(), s, dir, true, func(render.Result) {}); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(dir, s.Publication.Base())
	for _, ext := range s.Publication.Outputs {
		if got := chapterTimes(t, base+ext); got != "0 One #1\n5760000 A=B; Two\n" {
			t.Errorf("%s lost a title or shifted its time: %q", ext, got)
		}
	}
	audio, hz := mediatest.Decode(t, base+".mp4")
	// The AAC decoder returns full 1024-sample blocks. The movie must
	// present exactly the original samples, including the two at the end.
	if hz != rate || len(audio) != 1 || len(audio[0]) < frames || len(audio[0]) >= frames+1024 {
		t.Fatalf("captioned MP4: expected %d mono samples at %d Hz plus less than one AAC block of padding", frames, rate)
	}
	in, err := av.Open("file:" + base + ".mp4")
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	sound, err := in.BestStream(ff.AVMediaTypeAudio)
	if err != nil {
		t.Fatal(err)
	}
	if n := ff.AVRescaleQ(sound.Duration(), sound.TimeBase(), ff.AVMakeQ(1, rate)); n != frames {
		t.Fatalf("captioned MP4 presents %d samples, want %d", n, frames)
	}
	stream, err := in.BestStream(ff.AVMediaTypeSubtitle)
	if err != nil || stream.Codecpar().CodecId() != ff.AVCodecIdMovText {
		t.Fatalf("missing mov_text captions: %v", err)
	}
	packet := ff.AVPacketAlloc()
	if packet == nil {
		t.Fatal("cannot allocate caption packet")
	}
	defer ff.AVPacketFree(&packet)
	var got strings.Builder
	var audioEnd int64
	for {
		err := in.ReadPacket(packet)
		if errors.Is(err, ff.AVErrorEOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if packet.StreamIndex() == sound.Index() {
			audioEnd = ff.AVRescaleQ(packet.Pts()+packet.Duration(), sound.TimeBase(), ff.AVMakeQ(1, rate))
		}
		if packet.StreamIndex() == stream.Index() {
			data := unsafe.Slice((*byte)(packet.Data()), packet.Size())
			if len(data) < 2 || int(binary.BigEndian.Uint16(data)) != len(data)-2 {
				t.Fatalf("bad mov_text sample: %q", data)
			}
			if len(data) > 2 {
				start := ff.AVRescaleQ(packet.Pts(), stream.TimeBase(), ff.AVMakeQ(1, 1000))
				end := ff.AVRescaleQ(packet.Pts()+packet.Duration(), stream.TimeBase(), ff.AVMakeQ(1, 1000))
				fmt.Fprintf(&got, "%d-%d %s\n", start, end, data[2:])
			}
		}
		ff.AVPacketUnref(packet)
	}
	if audioEnd != frames {
		t.Fatalf("last audio packet ended at sample %d, want %d", audioEnd, frames)
	}
	if got.String() != "100-300 Sam: A & B\n300-500 Sam: A & B\nLee: yes\n500-900 Sam: A & B\n" {
		t.Fatalf("overlap lost a speaker or cut a caption short: %q", got.String())
	}
	if _, current := render.PreviewMovie(s, dir, false); !current {
		t.Fatal("resetting caption approval hid the current movie")
	}
	s.Corrections[0].Text = "Updated caption"
	if _, current := render.PreviewMovie(s, dir, false); current {
		t.Fatal("preview offered a movie with obsolete captions as the current edit")
	}
}

func TestUnnamedOpeningDoesNotMoveLaterChaptersToZero(t *testing.T) {
	dir := exportDestination(t)
	const rate = 44100
	s := recordings(t, dir, rate, rate, make([]int32, rate), make([]int32, rate))
	s.Publication = &review.Publication{Show: "Test", Title: "Later", Outputs: []string{".m4a", ".mp4"}}
	// One review frame beyond 700 ms catches a rounded Nero timestamp.
	s.Music.Breaks = []review.Break{{Anchor: review.Frame(200)}, {Title: "Café", Anchor: review.Frame(700) + 1}}
	s.Tracks[0].Words = []transcription.Word{{Text: "Hello", StartMS: new(int64(500)), EndMS: new(int64(900))}}
	if err := render.ExportEpisode(t.Context(), s, dir, true, func(render.Result) {}); err != nil {
		t.Fatal(err)
	}
	for _, ext := range s.Publication.Outputs {
		file := filepath.Join(dir, s.Publication.Base()+ext)
		if got := chapterTimes(t, file); got != "700023 Café\n" {
			t.Errorf("%s lost the named chapter or invented an opening: %q", ext, got)
		}
	}
}

// The files belong to the show, not to the person who exports them. The gaps in
// this project are places where a translated text could enter.
func TestExportsDoNotDependOnInterfaceLanguage(t *testing.T) {
	dir := exportDestination(t)
	const rate = 44100
	s := recordings(t, dir, rate, rate, make([]int32, 3*rate), make([]int32, 3*rate))
	s.Publication = &review.Publication{Show: "Test"}
	s.Tracks[0].Words = []transcription.Word{{Text: "No"}, {Text: "time", StartMS: new(int64(500)), EndMS: new(int64(900))}}
	s.Music.Breaks = []review.Break{{Anchor: review.Frame(1000)}, {Title: "Two", Anchor: review.Frame(2000)}}
	for _, ext := range render.Formats {
		if ext != ".opus" { // Each Ogg file has a random serial number.
			s.Publication.Outputs = append(s.Publication.Outputs, ext)
		}
	}
	t.Cleanup(func() { locale.Use("en") })
	export := func(code string) string {
		locale.Use(code)
		out := filepath.Join(dir, code)
		if err := os.Mkdir(out, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := render.ExportEpisode(t.Context(), s, out, true, func(render.Result) {}); err != nil {
			t.Fatal(err)
		}
		return filepath.Join(out, s.Publication.Base())
	}
	english, japanese := export("en"), export("ja")
	for _, ext := range render.Files(s.Publication.Outputs) {
		if ext == ".mp4" && runtime.GOOS == "darwin" {
			continue // VideoToolbox does not repeat its output exactly. Linux compares the movie.
		}
		want, err := os.ReadFile(english + ext)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(japanese + ext); err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s changed with the interface language: %v", ext, err)
		}
	}
}
