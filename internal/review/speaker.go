package review

import (
	"strings"
	"unicode"
)

type heardWord struct {
	key              string
	start, end, loud int64
	comma, stop      bool
}

// SpeakerMarkers finds review candidates on each microphone independently.
func SpeakerMarkers(tracks []Track) []Marker {
	return detectSpeakers(tracks, false, false)
}

func detectSpeakers(tracks []Track, adaptive, broad bool) []Marker {
	var markers []Marker
	for speaker, track := range tracks {
		threshold := -30.0
		if adaptive {
			threshold = eventThreshold(track.Sound.Levels)
		}
		// Keep unsupported words in place so a missing time cannot join two runs.
		words := make([]heardWord, len(track.Words))
		for i, w := range track.Words {
			if w.StartMS == nil || w.EndMS == nil {
				continue
			}
			start, end := *w.StartMS, *w.EndMS
			if start < 0 || end <= start || end-start > 1200 || end > int64(len(track.Sound.Levels))*10 {
				continue
			}
			var loud int64
			for _, level := range track.Sound.Levels[start/10 : end/10] {
				if level >= threshold {
					loud += 10
				}
			}
			if loud >= 50 && loud*3 >= end-start {
				words[i] = heardWord{
					key:   strings.ToLower(strings.TrimFunc(w.Text, unicode.IsPunct)),
					start: start, end: end, loud: loud,
					comma: strings.HasSuffix(w.Text, ","), stop: strings.ContainsAny(w.Text, ".?!"),
				}
			}
		}
		for i := 0; i < len(words); i++ {
			w := words[i]
			kind, length, repeat := "", 1, 0
			switch w.key {
			case "", "yeah", "yes", "yep", "no", "okay", "mm-hmm", "uh-huh":
				continue
			case "um", "uh", "er", "erm":
				if broad || w.loud >= 400 && w.loud*3 >= 2*(w.end-w.start) {
					kind = "Hesitation"
				}
			default:
				kind, length, repeat = repeatedPhrase(words[i:], broad)
			}
			if kind == "" {
				continue
			}
			// Select the first occurrence, not the intervening speech or the repeat.
			marker := Marker{
				Kind: kind, Speaker: speaker,
				StartMS: w.start + track.OffsetMS, EndMS: words[i+length-1].end + track.OffsetMS,
			}
			if kind == "Restart" {
				marker.RepeatStartMS = words[i+repeat].start + track.OffsetMS
				marker.RepeatEndMS = words[i+repeat+length-1].end + track.OffsetMS
			}
			markers = append(markers, marker)
			i += length - 1
			if kind == "Repetition" {
				i += length
			}
		}
	}
	return markers
}

func repeatedPhrase(words []heardWord, broad bool) (kind string, length, repeat int) {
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
		if (n >= 6 || broad && n >= 3) && gap >= 1000 {
			return "Restart", n, j
		}
		if n == j && n <= 3 && gap >= 0 && gap <= 450 {
			if broad || n > 1 || (words[0].comma && gap > 0 && words[j].end-words[0].start >= 500) {
				return "Repetition", n, j
			}
		}
	}
	return "", 0, 0
}
