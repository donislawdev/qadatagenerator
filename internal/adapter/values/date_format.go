package values

import (
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/dateform"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
)

// What a surface that offers a format in a list asks about it: what it writes,
// and which choices beside it change nothing while it stands.

// Idle names what changes nothing in the values of a generator while its
// settings stand as given: InputLocale for the locale, and the name of a setting
// for a setting. It speaks only of what the register says the generator depends
// on, so a generator that takes no locale is not named here (DependsOnLocale).
//
// # Why this exists
//
// A date is the same in every locale until its format writes the name of a month
// or a day, and utc_offset is refused until the format writes the offset. A
// window that showed both beside every date would offer one choice that does
// nothing and one that is refused.
//
// Known is false while the format cannot be read. The names are then everything
// that could be idle, for a surface to leave as it was, because a format half
// written says neither.
func (s Source) Idle(generator string, given []recipe.Parameter) (names []string, known bool) {
	kind, dated := momentKinds[generator]
	if !dated {
		return nil, true
	}
	written, err := kind.format.valueIn(generate.Request{Generator: generator, Settings: given})
	if err != nil {
		return kind.idle(dateform.Pattern{}), false
	}
	// valueIn has read it once already and refused what cannot be read.
	pattern, _ := dateform.Read(written, kind.kind)
	return kind.idle(pattern), true
}

// InputLocale is the locale among the names Idle gives. No setting has it.
const InputLocale = "locale"

// idle is what a pattern of this kind leaves without an effect.
func (m moments) idle(pattern dateform.Pattern) []string {
	var names []string
	if m.days && !pattern.Names() {
		names = append(names, InputLocale)
	}
	if m.offset && !pattern.Offset() {
		names = append(names, utcOffset.name)
	}
	return names
}

// shownMoment is what every format is shown writing: 31 December 2026 at
// 21:05:09.987. No two of its parts are the same number and none could be taken
// for another, so DD.MM and MM/DD are told apart by looking, and so are an hour
// from 1 to 12 and one from 0 to 23.
var shownMoment = dateform.Moment{
	Day:    dateform.Calendar{Year: 2026, Month: 12, Day: 31}.Number(),
	Second: (21*60+5)*60 + 9, Milli: 987,
}

// FormatExample is that moment written by a format of one of the settings that
// take one, in the language of a locale, and false for a setting that takes no
// format and for a format that cannot be read.
func FormatExample(name, written, locale string) (string, bool) {
	for _, kind := range momentKinds {
		if kind.format.name != name {
			continue
		}
		pattern, err := dateform.Read(written, kind.kind)
		if err != nil {
			return "", false
		}
		language, _ := dateform.LanguageOf(locale)
		return pattern.Write(shownMoment, dateform.Voice{Language: language}), true
	}
	return "", false
}
