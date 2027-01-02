package transcription

import "github.com/linuxmatters/jive-studio/internal/language"

// A shorter part would make the recogniser read the same sound many times.
const leastPart = 12_000 // ms.

// The recogniser can time a word seconds late near silence, so a long gap can
// hold speech. The next part starts soon after the last word that stays.
const cutEdge = wordEdge * 1000 / sampleRate // ms.

// partEnd chooses the last sentence end in a part, or else the longest gap
// between two words. The recogniser ends the text of every part with a full
// stop, but it heard what follows an earlier word. partEnd returns how many
// words stay, and the time in ms where the next part starts. That time is zero
// when the part has no such place.
func partEnd(words []Word, startMS int64, code string) (keep int, next int64) {
	var longest int64 = -1
	for i := len(words) - 1; i > 0; i-- {
		end, start := words[i-1].EndMS, words[i].StartMS
		if end == nil || start == nil || *start < *end {
			continue
		}
		at := min((*end+*start)/2, *end+cutEdge)
		if at < startMS+leastPart {
			break
		}
		if language.Ends(code, words[i-1].Text) {
			return i, at
		}
		if gap := *start - *end; gap > longest {
			longest, keep, next = gap, i, at
		}
	}
	return keep, next
}
