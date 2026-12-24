package desktop

import (
	"strings"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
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
			return locale.Say(i18n.Message{
				ID:          "marker-restart-2",
				Description: "The second attempt after the presenter started a sentence again.",
				Other:       "Restart · 2",
			})
		}
		return locale.Say(i18n.Message{
			ID:          "marker-restart-1",
			Description: "The first attempt, before the presenter started the sentence again.",
			Other:       "Restart · 1",
		})
	case review.RepetitionMarker:
		return locale.Say(i18n.Message{
			ID:          "marker-repetition",
			Description: "The presenter said the same words twice.",
			Other:       "Repetition",
		})
	case review.HesitationMarker:
		return locale.Say(i18n.Message{
			ID:          "marker-hesitation",
			Description: "A sound such as \"um\".",
			Other:       "Hesitation",
		})
	case review.OverlapMarker:
		return locale.Say(i18n.Message{
			ID:          "marker-overlap",
			Description: "Two presenters speak at the same time.",
			Other:       "Overlap",
		})
	case review.SyncMarker:
		return locale.Say(syncText)
	case review.PauseMarker, review.SoundMarker:
		return locale.Say(i18n.Message{
			ID:          "play-this-edit",
			Description: "A button that plays one edit with some sound around it.",
			Other:       "Preview",
		})
	}
	return locale.Say(i18n.Message{
		ID:          "marker-review",
		Description: "A noun. The name of an edit that the producer should check.",
		Other:       "Review",
	}) // An edit.
}

func (m marker) ignoreText() string {
	switch m.kind {
	case review.RestartMarker:
		return locale.Say(i18n.Message{
			ID:          "ignore-this-restart",
			Description: "The presenter started a sentence again.",
			Other:       "Ignore this restart",
		})
	case review.RepetitionMarker:
		return locale.Say(i18n.Message{ID: "ignore-this-repetition", Other: "Ignore this repetition"})
	case review.HesitationMarker:
		return locale.Say(i18n.Message{ID: "ignore-this-hesitation", Other: "Ignore this hesitation"})
	case review.OverlapMarker:
		return locale.Say(i18n.Message{ID: "ignore-this-overlap", Other: "Ignore this overlap"})
	case review.SoundMarker:
		return locale.Say(i18n.Message{ID: "ignore-this-sound", Other: "Ignore this sound"})
	}
	return locale.Say(i18n.Message{ID: "ignore-this-pause", Other: "Ignore this pause"})
}

func (m marker) showText() string {
	switch m.kind {
	case review.RestartMarker:
		return locale.Say(i18n.Message{ID: "show-this-restart-again", Other: "Show this restart again"})
	case review.RepetitionMarker:
		return locale.Say(i18n.Message{ID: "show-this-repetition-again", Other: "Show this repetition again"})
	case review.HesitationMarker:
		return locale.Say(i18n.Message{ID: "show-this-hesitation-again", Other: "Show this hesitation again"})
	case review.OverlapMarker:
		return locale.Say(i18n.Message{ID: "show-this-overlap-again", Other: "Show this overlap again"})
	case review.SoundMarker:
		return locale.Say(i18n.Message{ID: "show-this-sound-again", Other: "Show this sound again"})
	}
	return locale.Say(i18n.Message{ID: "show-this-pause-again", Other: "Show this pause again"})
}

// cutTexts names the button of a suggestion that removes time, its tooltip and
// the tooltip when the cut also removes speech from someone else.
func (m inlineMarker) cutTexts(risk string) (action, tip, warning string) {
	names := locale.With{"Names": risk}
	switch {
	case m.kind == review.PauseMarker:
		action = locale.Say(i18n.Message{
			ID:          "shorten",
			Description: "A verb. The button that shortens a pause.",
			Other:       "Shorten",
		})
		warning = locale.Say(i18n.Message{
			ID:          "shorten-also-removes",
			Description: "Names is a list of presenters, or \"all voices\" or \"other voices\".",
			Other:       "Shorten also removes speech from {{.Names}}",
		}, names)
	case m.kind == review.RestartMarker && m.second:
		action = locale.Say(i18n.Message{
			ID:          "cut-second",
			Description: "A verb. Remove the second attempt at a sentence.",
			Other:       "Cut second",
		})
		tip = locale.Say(i18n.Message{
			ID:    "cut-second-across-all-microphones",
			Other: "Cut second across all microphones",
		})
		warning = locale.Say(i18n.Message{
			ID:          "cut-second-also-removes",
			Description: "Names is a list of presenters, or \"all voices\" or \"other voices\".",
			Other:       "Cut second also removes speech from {{.Names}}",
		}, names)
	case m.kind == review.RestartMarker:
		action = locale.Say(i18n.Message{
			ID:          "cut-first",
			Description: "A verb. Remove the first attempt at a sentence.",
			Other:       "Cut first",
		})
		tip = locale.Say(i18n.Message{
			ID:    "cut-first-across-all-microphones",
			Other: "Cut first across all microphones",
		})
		warning = locale.Say(i18n.Message{
			ID:          "cut-first-also-removes",
			Description: "Names is a list of presenters, or \"all voices\" or \"other voices\".",
			Other:       "Cut first also removes speech from {{.Names}}",
		}, names)
	default:
		action = locale.Say(cutText)
		tip = locale.Say(i18n.Message{ID: "cut-across-all-microphones", Other: "Cut across all microphones"})
		warning = locale.Say(cutAlsoRemovesText, names)
	}
	return action, tip, warning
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
		list = locale.Say(i18n.Message{
			ID:          "list-and",
			Description: "The end of a list. Names is one name, or several that this text joined.",
			Other:       "{{.Names}} and {{.Name}}",
		}, locale.With{"Names": list, "Name": name})
	}
	return list
}
