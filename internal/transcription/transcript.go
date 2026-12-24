package transcription

// Transcript times are relative to the source, before any sync or edits.
type Transcript struct {
	Track       string
	DurationMS  int64
	Words       []Word
	Preparation Preparation `json:",omitzero"`
}

// Preparation records the original recognition pass, not the current preference.
type Preparation struct {
	Model, Revision, Runtime, Language, Device string
}

// Word keeps untimed speech visible without inventing a cut point.
type Word struct {
	Text    string
	StartMS *int64
	EndMS   *int64
	Added   bool `json:",omitempty"` // A reply that only the second pass heard.
}
