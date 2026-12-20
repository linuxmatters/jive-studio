package media

// SuggestEntry returns a native frame to audition, not a confirmed voice cue.
// Look for a lasting fall in level near the end of pre-ducked music.
func SuggestEntry(samples [][]float32, rate int) (int, bool) {
	if len(samples) == 0 || rate < 10 || len(samples[0]) < rate {
		return 0, false
	}
	n := len(samples[0])
	for _, channel := range samples {
		if len(channel) != n {
			return 0, false
		}
	}
	// Sum powers, not channels: opposite polarities must not look like silence.
	power := func(start, end int) float64 {
		var sum float64
		for _, channel := range samples {
			for _, x := range channel[start:end] {
				sum += float64(x) * float64(x)
			}
		}
		return sum / float64(end-start)
	}

	// Scan back to the last recovery. Require at least half a second of
	// music 10 to 30 dB below the first half, not just trailing silence.
	ref := power(0, n/2)
	quiet := 0
	for i, end := 1, n; end >= n/2; i++ {
		start := n - Frames(i, 10, rate)
		p := power(start, end)
		if p > ref/10 {
			if quiet < 5 {
				return 0, false
			}
			return end, true
		}
		if p > ref/1000 {
			quiet++
		}
		end = start
	}
	return 0, false
}
