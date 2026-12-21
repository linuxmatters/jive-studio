package review

import (
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Publication travels with the project. The destination directory belongs
// to the computer doing the export, not to the show.
type Publication struct {
	Show, Number, Title, Date string
	Outputs                   []string
}

func (p Publication) Validate() error {
	if p.Number != "" || p.Show == "Linux Matters" {
		if n, err := strconv.Atoi(p.Number); err != nil || n <= 0 || strings.HasPrefix(p.Number, "+") {
			return errors.New("enter a positive episode number")
		}
	}
	if p.Date != "" {
		if _, err := time.Parse(time.DateOnly, p.Date); err != nil {
			return errors.New("use YYYY-MM-DD for the date")
		}
	}
	return nil
}

// Base derives a single local filename stem for the whole set. Never treat
// a show name or number from a project as a path.
func (p Publication) Base() string {
	name := p.Show
	if name == "Linux Matters" {
		name = "LMP" + p.Number
	} else {
		if strings.TrimSpace(name) == "" {
			name = "episode"
		}
		if p.Number != "" {
			name += "-" + p.Number
		}
	}
	parts := strings.FieldsFunc(name, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if len(parts) == 0 {
		return "episode"
	}
	return strings.Join(parts, "-")
}
