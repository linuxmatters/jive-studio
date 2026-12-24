// Package locale gives the texts of Studio in the language of the interface.
// That language belongs to the person at this computer. A text from this
// package must never enter a published file.
package locale

import (
	"embed"
	"encoding/json"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/go-playground/locales"
	"github.com/go-playground/locales/en_GB"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

// The texts folder holds one file for each language. The English file is only
// the source for translators, because the code holds the English texts.
//
//go:embed texts/*.json
var texts embed.FS

// With holds the values for the places in a text. Count is the number that
// selects the plural form.
type With map[string]any

type setting struct {
	texts *i18n.Localizer
	rules locales.Translator
	point string // The decimal separator.
}

var current atomic.Pointer[setting]

func init() { Use("en") }

var rules = map[string]func() locales.Translator{
	"en": en_GB.New,
}

// Use sets the language of the interface.
func Use(code string) {
	bundle := i18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("json", json.Unmarshal)
	if code != "en" {
		if _, err := bundle.LoadMessageFileFS(texts, "texts/active."+code+".json"); err != nil {
			panic(err) // The file is part of Studio.
		}
	}
	r := rules[code]()
	current.Store(&setting{i18n.NewLocalizer(bundle, code), r, strings.Trim(r.FmtNumber(0.5, 1), "05")})
}

// Say returns a text in the language of the interface, or the English text
// when that language does not have it.
func Say(m i18n.Message, values ...With) string {
	config := i18n.LocalizeConfig{DefaultMessage: &m}
	if len(values) != 0 {
		config.TemplateData = map[string]any(values[0])
		if n, ok := values[0]["Count"]; ok {
			config.PluralCount = n
		}
	}
	// The error reports a missing translation. The text is then the English one.
	text, _ := current.Load().texts.Localize(&config)
	return text
}

// Decimal writes a number with a fixed count of digits after the separator.
func Decimal(v float64, digits int) string {
	return strings.Replace(strconv.FormatFloat(v, 'f', digits, 64), ".", current.Load().point, 1)
}

// Date writes a date for a line of facts.
func Date(t time.Time) string { return current.Load().rules.FmtDateMedium(t) }

// FullDate writes a date with its weekday.
func FullDate(t time.Time) string {
	r := current.Load().rules
	if r.Locale() == "en_GB" {
		return t.Format("Mon 2 January 2006")
	}
	return r.FmtDateFull(t)
}

// Day writes a date that needs no year in English.
func Day(t time.Time) string {
	if current.Load().rules.Locale() == "en_GB" {
		return t.Format("Mon 2 January")
	}
	return FullDate(t)
}

// List joins the items of a list.
func List(items []string) string {
	return strings.Join(items, Say(i18n.Message{
		ID:          "list-separator",
		Description: "The text between the items of a list, with its space.",
		Other:       ", ",
	}))
}

// Sentences joins sentences that have no full stop.
func Sentences(parts []string) string {
	return strings.Join(parts, Say(i18n.Message{
		ID:          "sentence-separator",
		Description: "The text between two sentences, with its space.",
		Other:       ". ",
	}))
}

// Weekdays returns the shortest clear names of the days, from Monday.
func Weekdays() [7]string {
	var names [7]string
	for i := range names {
		names[i] = current.Load().rules.WeekdayShort(time.Weekday((i + 1) % 7))
	}
	return names
}

type fault struct {
	message i18n.Message
	values  With
	cause   error
}

// Error returns an error that a producer can read. An Error value stays in the
// chain, so that callers can still look for it.
func Error(m i18n.Message, values ...With) error {
	f := &fault{message: m}
	if len(values) != 0 {
		f.values = values[0]
		f.cause, _ = f.values["Error"].(error)
	}
	return f
}

func (f *fault) Error() string { return Say(f.message, f.values) }
func (f *fault) Unwrap() error { return f.cause }
