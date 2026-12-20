package transcription

// Transcript times are relative to the source, before any sync or edits.
type Transcript struct {
	Track      string
	DurationMS int64
	Words      []Word
}

// Word keeps untimed speech visible without inventing a cut point.
type Word struct {
	Text    string
	StartMS *int64
	EndMS   *int64
}
