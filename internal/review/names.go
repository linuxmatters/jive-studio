package review

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

var (
	processingSuffix = regexp.MustCompile(`(?i)(-LUFS-\d+)?-processed$`) // From Jive Vocals.
	namePart         = regexp.MustCompile(`[^-_ .]+`)
	datePart         = regexp.MustCompile(`(19|20)\d\d([-_ .]?\d\d){0,2}\b`)
	numberPart       = regexp.MustCompile(`^\pL*(\d{1,4})$`)
)

// RecordingNames separates what the filenames share from what differs. The
// difference names each presenter. The shared start names the episode.
func RecordingNames(paths []string) (names []string, title string) {
	stems := make([]string, len(paths))
	parts := make([][][]int, len(paths))
	shortest := 0
	for i, path := range paths {
		base := filepath.Base(path)
		stems[i] = processingSuffix.ReplaceAllString(strings.TrimSuffix(base, filepath.Ext(base)), "")
		parts[i] = namePart.FindAllStringIndex(stems[i], -1)
		if i == 0 || len(parts[i]) < shortest {
			shortest = len(parts[i])
		}
	}
	if shortest == 0 {
		for _, path := range paths {
			names = append(names, filepath.Base(path))
		}
		return number(names), ""
	}
	part := func(i, j int) string { return stems[i][parts[i][j][0]:parts[i][j][1]] }
	lettered := func(s string) bool { return strings.ContainsFunc(s, unicode.IsLetter) }

	var lead, trail int
	if len(paths) == 1 {
		// A trailing number belongs to a show, not to a person.
		lead = shortest - 1
		if !lettered(part(0, lead)) {
			return []string{locale.Say(i18n.Message{
				ID:          "presenter",
				Description: "The first name that Studio gives to a person whose recording has no name.",
				Other:       "Presenter",
			})}, stems[0]
		}
	} else {
		shared := func(at func(i int) int) bool {
			for i := range paths {
				if !strings.EqualFold(part(i, at(i)), part(0, at(0))) {
					return false
				}
			}
			return true
		}
		for lead < shortest-1 && shared(func(int) int { return lead }) {
			lead++
		}
		for lead+trail < shortest-1 && shared(func(i int) int { return len(parts[i]) - 1 - trail }) {
			trail++
		}
	}
	for i := range paths {
		var words []string
		for j := lead; j < len(parts[i])-trail; j++ {
			word := []rune(part(i, j))
			word[0] = unicode.ToUpper(word[0])
			words = append(words, string(word))
		}
		names = append(names, strings.Join(words, " "))
	}
	// Speaker 1 and Speaker 2 differ only by number, so keep the word.
	if lead > 0 && slices.ContainsFunc(names, func(s string) bool { return !lettered(s) }) {
		lead--
		word := []rune(part(0, lead))
		word[0] = unicode.ToUpper(word[0])
		for i := range names {
			names[i] = string(word) + " " + names[i]
		}
	}
	return number(names), strings.TrimRight(stems[0][:parts[0][lead][0]], "-_ .")
}

// number separates files with the same name in different folders.
func number(names []string) []string {
	seen := make(map[string]int)
	for i, name := range names {
		seen[name]++
		if n := seen[name]; n > 1 {
			names[i] = fmt.Sprintf("%s %d", name, n)
		}
	}
	return names
}

// SuggestedNumber reads an episode number from the start that every
// recording shares. A date there is not an episode number.
func (s *Session) SuggestedNumber() string {
	paths := make([]string, len(s.Tracks))
	for i, t := range s.Tracks {
		paths[i] = t.File
	}
	_, title := RecordingNames(paths)
	words := namePart.FindAllString(datePart.ReplaceAllString(title, ""), -1)
	for _, word := range slices.Backward(words) {
		if match := numberPart.FindStringSubmatch(word); match != nil {
			return match[1]
		}
	}
	return ""
}

// Rename changes a presenter's name in the editor, transcript and captions.
func (s Session) Rename(track int, name string) (*Session, error) {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		return nil, locale.Error(i18n.Message{ID: "enter-a-presenter-name", Other: "enter a presenter name"})
	}
	for i, t := range s.Tracks {
		if i != track && strings.EqualFold(t.Name, name) {
			return nil, locale.Error(i18n.Message{
				ID:    "presenter-exists",
				Other: "another presenter is already called {{.Name}}",
			}, locale.With{"Name": t.Name})
		}
	}
	s.Tracks = slices.Clone(s.Tracks)
	s.Tracks[track].Name = name
	return &s, nil
}
