package review

import (
	"slices"
	"strings"
	"unicode"

	"github.com/linuxmatters/jive-studio/internal/language"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

type heardWord struct {
	key        string
	start, end int64
	stop, tail bool // Sentence end, or any closing punctuation.
}

// SpeakerMarkers finds review candidates on each microphone independently.
func SpeakerMarkers(tracks []Track) []Marker {
	var markers []Marker
	code := Episode{Tracks: tracks}.Language()
	stops, speech := language.Stops(code), language.SpeechOf(code)
	for speaker, track := range tracks {
		usual, _ := track.loudness()
		markers = append(markers, soundMarkers(speaker, track, usual-10)...)
		// Keep unsupported words in place so a missing time cannot join two runs.
		// A reply is neither a filler nor a repeat, and it must not divide one.
		spoken := slices.DeleteFunc(slices.Clone(track.Words), func(w transcription.Word) bool { return w.Added })
		words, keys := make([]heardWord, len(spoken)), make([]string, len(spoken))
		for i, w := range spoken {
			if w.StartMS == nil || w.EndMS == nil {
				continue
			}
			start, end := *w.StartMS, *w.EndMS
			if start < 0 || end <= start || end-start > 1200 || end > int64(len(track.Sound.Levels))*10 {
				continue
			}
			var loud int64
			for _, level := range track.Sound.Levels[start/10 : end/10] {
				if level >= usual-10 {
					loud += 10
				}
			}
			if loud >= 50 && loud*3 >= end-start {
				words[i] = heardWord{
					key:   strings.ToLower(strings.TrimFunc(w.Text, unicode.IsPunct)),
					start: start, end: end, stop: strings.ContainsAny(w.Text, stops),
					tail: strings.ContainsAny(w.Text, language.Commas+stops),
				}
				keys[i] = words[i].key
			}
		}
		for i := 0; i < len(words); i++ {
			w := words[i]
			if w.key == "" || speech.Doubled(w.key) {
				continue // Usually a reply or an emphasis, even when repeated.
			}
			var kind string
			var length, repeat int
			switch n, apart := speech.Filler(keys[i:]); {
			case n > 0 && (!apart || setApart(words, i, i+n-1)):
				kind, length = HesitationMarker, n
			// Punctuation separates the filler from "do you know the way".
			case w.key == "you" && i+1 < len(words) && words[i+1].key == "know" && words[i+1].tail:
				kind, length = HesitationMarker, 2
			default:
				kind, length, repeat = repeatedPhrase(words[i:], speech.ShortestRepeat)
			}
			if kind == "" {
				continue
			}
			// Select the first occurrence, not the intervening speech or the repeat.
			marker := Marker{
				Kind: kind, Speaker: speaker,
				StartMS: w.start + track.OffsetMS, EndMS: words[i+length-1].end + track.OffsetMS,
			}
			if repeat > 0 {
				marker.RepeatStartMS = words[i+repeat].start + track.OffsetMS
				marker.RepeatEndMS = words[i+repeat+length-1].end + track.OffsetMS
			}
			markers = append(markers, marker)
			i += length - 1
			if kind == RepetitionMarker {
				i += length
			}
		}
	}
	return markers
}

// A mark on each side shows that a sound with a second meaning is a hesitation.
// A sentence of its own is a reply.
func setApart(words []heardWord, first, last int) bool {
	return words[last].tail && !words[last].stop && (first == 0 || words[first-1].tail)
}

// A phrase that starts with a doubled word is one long repeat of that word, so
// it does not count when shortest rules out single words.
func repeatedPhrase(words []heardWord, shortest int) (kind string, length, repeat int) {
	if words[0].stop {
		return "", 0, 0
	}
	for j := 1; j < len(words); j++ {
		if words[j].start-words[0].start > 30000 {
			break
		}
		if words[j].key != words[0].key || words[j-1].key == "" {
			continue
		}
		gap := words[j].start - words[j-1].end
		n := 1
		for n < j && j+n < len(words) && words[n].key != "" && words[n].key == words[j+n].key {
			a, b := words[n].start-words[n-1].end, words[j+n].start-words[j+n-1].end
			if words[n].stop || words[j+n-1].stop || min(a, b) < 0 || max(a, b) > 450 {
				break
			}
			n++
		}
		if n >= 6 && gap >= 1000 {
			return RestartMarker, n, j
		}
		phrase := shortest == 1 || shortest > 1 && n >= shortest && words[1].key != words[0].key
		if phrase && n == j && n <= 3 && gap >= 0 && gap <= 1000 {
			return RepetitionMarker, n, j
		}
	}
	return "", 0, 0
}

// soundMarkers finds 400 ms or more of sound that has no word, such as a laugh,
// a cough or missed speech. It names no kind of sound and suggests no edit.
func soundMarkers(speaker int, t Track, limit float64) []Marker {
	const least, gap, edge = 40, 12, 60 // Two lengths in 10 ms blocks, then ms.
	covered := make([]bool, len(t.Sound.Levels))
	cover := func(from, to int64) {
		for i := max(0, from/10); i < min(int64(len(covered)), (to+9)/10); i++ {
			covered[i] = true
		}
	}
	var last int64
	known := true
	for _, w := range t.Words {
		if w.StartMS == nil || w.EndMS == nil {
			known = false // It can be anywhere before the next word.
			continue
		}
		if !known {
			cover(last, *w.StartMS)
		}
		cover(*w.StartMS-edge, *w.EndMS+edge) // The time of a word is an estimate.
		last, known = max(last, *w.EndMS), true
	}
	if !known {
		cover(last, t.Sound.DurationMS)
	}
	var markers []Marker
	first, end, sound := 0, 0, 0
	add := func() {
		if sound >= least {
			markers = append(markers, Marker{
				Kind: SoundMarker, Speaker: speaker,
				StartMS: t.OffsetMS + int64(first)*10, EndMS: t.OffsetMS + min(int64(end)*10, t.Sound.DurationMS),
			})
		}
	}
	for i, level := range t.Sound.Levels {
		if covered[i] || level < limit {
			continue
		}
		if i-end > gap || slices.Contains(covered[end:i], true) {
			add()
			first, sound = i, 0
		}
		end = i + 1
		sound++
	}
	add()
	return markers
}
