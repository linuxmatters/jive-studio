package desktop

import (
	"fmt"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/review"
)

// The editor adds two kinds of marker for edits that the producer can restore.
const (
	cutMarker  = "Cut"
	muteMarker = "Mute"
)

// name is the text of the button that plays the marker.
func (m inlineMarker) name() string {
	switch m.kind {
	case review.RestartMarker:
		if m.second {
			return "Restart · 2"
		}
		return "Restart · 1"
	case review.RepetitionMarker:
		return "Repetition"
	case review.HesitationMarker:
		return "Hesitation"
	case review.OverlapMarker:
		return "Overlap"
	case review.SyncMarker:
		return "Sync"
	case review.PauseMarker:
		return "Preview"
	}
	return "Review" // An edit.
}

func (m marker) ignoreText() string {
	switch m.kind {
	case review.RestartMarker:
		return "Ignore this restart"
	case review.RepetitionMarker:
		return "Ignore this repetition"
	case review.HesitationMarker:
		return "Ignore this hesitation"
	case review.OverlapMarker:
		return "Ignore this overlap"
	}
	return "Ignore this pause"
}

func (m marker) showText() string {
	switch m.kind {
	case review.RestartMarker:
		return "Show this restart again"
	case review.RepetitionMarker:
		return "Show this repetition again"
	case review.HesitationMarker:
		return "Show this hesitation again"
	case review.OverlapMarker:
		return "Show this overlap again"
	}
	return "Show this pause again"
}

// cutTexts names the button of a suggestion that removes time, its tooltip and
// the tooltip when the cut also removes speech from someone else.
func (m inlineMarker) cutTexts(risk string) (action, tip, warning string) {
	switch {
	case m.kind == review.PauseMarker:
		return "Shorten", "", fmt.Sprintf("Shorten also removes speech from %s", risk)
	case m.kind == review.RestartMarker && m.second:
		return "Cut second", "Cut second across all microphones", fmt.Sprintf("Cut second also removes speech from %s", risk)
	case m.kind == review.RestartMarker:
		return "Cut first", "Cut first across all microphones", fmt.Sprintf("Cut first also removes speech from %s", risk)
	}
	return "Cut", "Cut across all microphones", fmt.Sprintf("Cut also removes speech from %s", risk)
}

// facts puts separate statements side by side on one line.
func facts(texts ...string) string {
	var shown []string
	for _, t := range texts {
		if t != "" {
			shown = append(shown, t)
		}
	}
	return strings.Join(shown, "   ·   ")
}

// withKeys adds the shortcut to a tooltip.
func withKeys(tip, keys string) string { return tip + "  " + keys }

// named lists the names of presenters or files in a sentence.
func named(names []string) string {
	if len(names) == 0 {
		return ""
	}
	list := names[0]
	for _, name := range names[1:] {
		list = fmt.Sprintf("%s and %s", list, name)
	}
	return list
}
