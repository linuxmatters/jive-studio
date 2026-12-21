package review

import "slices"

// LevelMarkers changes only the gain threshold, not the words or durations.
func LevelMarkers(tracks []Track) []Marker {
	return detectSpeakers(tracks, true, false)
}

// CandidateMarkers tests broader speaker rules with the same adaptive threshold.
func CandidateMarkers(tracks []Track) []Marker {
	return detectSpeakers(tracks, true, true)
}

func eventThreshold(levels []float64) float64 {
	if len(levels) == 0 {
		return -30
	}
	// Allow for lower recording gain but keep a floor above very quiet noise.
	sorted := slices.Clone(levels)
	slices.Sort(sorted)
	return max(-50, min(-30, sorted[95*len(sorted)/100]-12))
}

// QuietGate requires 100 times less amplitude than this microphone's
// event detector. Even a loud recording cannot lift it above -70 dBFS.
func (t Track) QuietGate(start, end int) float64 {
	lo := max(0, (start-t.PaddingFrames)*100/PlaybackRate)
	hi := min(len(t.Sound.Levels), (end-t.PaddingFrames)*100/PlaybackRate)
	if lo >= hi {
		return -120
	}
	return eventThreshold(t.Sound.Levels[lo:hi]) - 40
}
