package review

import (
	"slices"
	"testing"
)

func TestNamesComeFromWhatDiffers(t *testing.T) {
	for _, test := range []struct {
		files, names  []string
		title, number string
	}{
		{[]string{"LMP-98-mark-LUFS-16-processed.flac", "LMP-98-popey.flac"}, []string{"Mark", "Popey"}, "LMP-98", "98"},
		{[]string{"show_42_alice-smith.wav", "show_42_bob-jones.wav"}, []string{"Alice Smith", "Bob Jones"}, "show_42", "42"},
		{[]string{"Episode 42 Alice.wav", "Episode 42 Bob.wav"}, []string{"Alice", "Bob"}, "Episode 42", "42"},
		{[]string{"alice-2026-01-02.wav", "bob-2026-01-02.wav"}, []string{"Alice", "Bob"}, "", ""},
		{[]string{"chat-2026-01-02-alice.wav", "chat-2026-01-02-bob.wav"}, []string{"Alice", "Bob"}, "chat-2026-01-02", ""},
		{[]string{"ep7-speaker-1.wav", "ep7-speaker-2.wav"}, []string{"Speaker 1", "Speaker 2"}, "ep7", "7"},
		{[]string{"LMP-98-mark.wav", "LMP-99-popey.wav"}, []string{"98 Mark", "99 Popey"}, "LMP", ""},
		{[]string{"a/audio.wav", "b/audio.wav"}, []string{"Audio", "Audio 2"}, "", ""},
		{[]string{"garden-chat-12-alice.wav"}, []string{"Alice"}, "garden-chat-12", "12"},
		{[]string{"Garden Chat 12.wav"}, []string{"Presenter"}, "Garden Chat 12", "12"},
		{[]string{"---.wav"}, []string{"---.wav"}, "", ""},
	} {
		names, title := RecordingNames(test.files)
		s := &Session{}
		for _, file := range test.files {
			s.Tracks = append(s.Tracks, Track{File: file})
		}
		if number := s.SuggestedNumber(); !slices.Equal(names, test.names) || title != test.title || number != test.number {
			t.Errorf("%q: got names %q, title %q, number %q", test.files, names, title, number)
		}
	}
}
