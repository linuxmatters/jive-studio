package desktop

import (
	"context"
	"encoding/binary"
	"fmt"
	"os/exec"
	"strings"
)

var names = []string{"Bea", "Kit", "Tom"}

type turn struct {
	Speaker int
	Words   []word
}

type word struct {
	Text       string
	Start, End int
	Source     int // Index in the recording's original transcript, including untimed words.
}

func fixture() ([]turn, [3][]int16, error) {
	const rate = 22050
	voices := [3]string{"en-gb+f3", "en-gb-scotland+m3", "en-gb+m2"}
	// Sample offsets from eSpeak NG 1.52 word events. Split joined words
	// ("with the", "had to", "of a", "for the") at their phoneme boundaries.
	script := []struct {
		speaker, atMS int
		speech        string
		starts        []int
	}{
		{
			0, 200, "I made a... I built a tiny radio with a Raspberry Pi.",
			[]int{0, 3466, 11090, 25567, 29215, 37875, 39897, 49245, 60335, 64823, 66753, 78911},
		},
		{
			1, 4550, "How tiny? Does it fit in your pocket?",
			[]int{0, 5096, 25771, 30603, 34847, 41106, 43794, 47132},
		},
		{
			0, 7550, "The whole thing fits inside a mint tin.",
			[]int{0, 3834, 11850, 19589, 28688, 40106, 42292, 50189},
		},
		{2, 9350, "With the mints?", []int{0, 4608, 7718}},
		{
			0, 10600, "Well, erm, I had to eat the mints. For science, obviously.",
			[]int{0, 13562, 27980, 30773, 37476, 40147, 45655, 49453, 71725, 77497, 96203},
		},
		{
			1, 16100, "Right. How do you change stations?",
			[]int{0, 18579, 23829, 28058, 31076, 41842},
		},
		{
			0, 21400, "You take the lid off and plug in a keyboard.",
			[]int{0, 4002, 12299, 16095, 21671, 30805, 36137, 43528, 46280, 47344},
		},
		{2, 24500, "How big is the keyboard?", []int{0, 6146, 12354, 15938, 19081}},
		{0, 26600, "About the size of a radio.", []int{0, 9869, 13857, 22340, 25476, 27326}},
		{
			1, 28750, "Could you fit a button instead?",
			[]int{0, 5618, 8122, 14497, 16673, 24758},
		},
		{
			0, 30800, "I did. I pinched one from an old doorbell.",
			[]int{0, 3648, 22016, 25434, 37882, 44253, 48656, 51280, 60365},
		},
		{1, 33150, "Oh, nice!", []int{0, 10903}},
		{
			2, 34450, "What happens when you press it?",
			[]int{0, 6351, 19031, 23447, 26458, 34723},
		},
		{
			0, 36550, "One press for the cricket. Two for the shipping forecast.",
			[]int{0, 6341, 14018, 18101, 21014, 44602, 50828, 54911, 57988, 68907},
		},
		{
			1, 40750, "And if you press it three times?",
			[]int{0, 4519, 7723, 10152, 17923, 22045, 27479},
		},
		{
			0, 42900, "It plays my dog barking at the postman.",
			[]int{0, 4572, 14075, 18619, 24965, 35023, 40392, 43531},
		},
		{1, 44650, "Just like home!", []int{0, 7025, 13209}},
		{2, 45000, "Hang on, your dog?", []int{0, 5122, 19733, 25045}},
		{
			0, 46850, "He barks every time that doorbell rings.",
			[]int{0, 4445, 14909, 22504, 32041, 38659, 49769},
		},
		{
			2, 49950, "Does he bark when he hears himself?",
			[]int{0, 5838, 10283, 18625, 23118, 27025, 36099},
		},
		{
			0, 52650, "Yes. We can keep that going for hours.",
			[]int{0, 19077, 22420, 28320, 37302, 43571, 51917, 57024},
		},
		{
			1, 56050, "Which one of you gives in first?",
			[]int{0, 8291, 12195, 16291, 18723, 25763, 29058},
		},
		{0, 58350, "Usually the neighbours.", []int{0, 12463, 15787}},
	}
	var tracks [3][]int16
	for i := range tracks {
		tracks[i] = make([]int16, 60*rate)
	}
	var turns []turn
	for _, line := range script {
		// #nosec G204 -- Both the voices and the script are constants above, not editor input.
		wav, err := exec.CommandContext(context.Background(), "espeak-ng", "--stdout", "-D", "-z", "-a", "65",
			"-s", "135", "-v", voices[line.speaker], line.speech).Output()
		if err != nil {
			return nil, tracks, fmt.Errorf("synthesise %s: %w", names[line.speaker], err)
		}
		if len(wav) < 44 || binary.LittleEndian.Uint32(wav[24:]) != rate {
			return nil, tracks, fmt.Errorf("expected a 22050 Hz WAV from espeak-ng")
		}
		pcm := wav[44:]
		start := line.atMS * rate / 1000
		n := len(pcm) / 2
		if n <= line.starts[len(line.starts)-1] || start+n > len(tracks[line.speaker]) {
			return nil, tracks, fmt.Errorf("espeak-ng timing mismatch for %q", line.speech)
		}
		if _, err := binary.Decode(pcm, binary.LittleEndian, tracks[line.speaker][start:start+n]); err != nil {
			return nil, tracks, err
		}
		t := turn{Speaker: line.speaker}
		line.starts = append(line.starts, n)
		for i, text := range strings.Fields(line.speech) {
			t.Words = append(t.Words, word{Text: text, Start: start + line.starts[i], End: start + line.starts[i+1]})
		}
		turns = append(turns, t)
	}
	turns[0].Words[11].Text = "Pie." // Deliberate transcription error.
	return turns, tracks, nil
}
