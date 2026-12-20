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
