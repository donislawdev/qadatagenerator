package dateform

import "strings"

// Language is one this build has the names of months and days in.
type Language uint8

// The languages.
const (
	English Language = iota
	Polish
)

// LanguageOf is the language of a data locale such as pl-PL, and whether this
// build has the names in it.
func LanguageOf(locale string) (Language, bool) {
	spoken, _, _ := strings.Cut(locale, "-")
	switch spoken {
	case "en":
		return English, true
	case "pl":
		return Polish, true
	}
	return English, false
}

// names are the names of one language, January and Monday first.
type names struct {
	months, monthsCut [12]string
	// beside are the names of the months as they stand after the number of a
	// day, which in Polish is another form of the word than without one.
	beside            [12]string
	weekdays, daysCut [7]string
}

// spoken holds every language. The Polish forms and the English ones were read
// off Windows on 2026-12-23, which has them from Unicode CLDR.
var spoken = [...]names{English: english, Polish: polish}

var english = names{
	months: [12]string{"January", "February", "March", "April", "May", "June", "July", "August",
		"September", "October", "November", "December"},
	beside: [12]string{"January", "February", "March", "April", "May", "June", "July", "August",
		"September", "October", "November", "December"},
	monthsCut: [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
	weekdays:  [7]string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"},
	daysCut:   [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"},
}

var polish = names{
	months: [12]string{"styczeń", "luty", "marzec", "kwiecień", "maj", "czerwiec", "lipiec", "sierpień",
		"wrzesień", "październik", "listopad", "grudzień"},
	beside: [12]string{"stycznia", "lutego", "marca", "kwietnia", "maja", "czerwca", "lipca", "sierpnia",
		"września", "października", "listopada", "grudnia"},
	monthsCut: [12]string{"sty", "lut", "mar", "kwi", "maj", "cze", "lip", "sie", "wrz", "paź", "lis", "gru"},
	weekdays:  [7]string{"poniedziałek", "wtorek", "środa", "czwartek", "piątek", "sobota", "niedziela"},
	daysCut:   [7]string{"pon.", "wt.", "śr.", "czw.", "pt.", "sob.", "niedz."},
}

// listOf is the names a piece picks from in a language.
func (p Pattern) listOf(held piece, language Language) []string {
	known := &spoken[language]
	switch {
	case held.part == Weekday && held.style == long:
		return known.weekdays[:]
	case held.part == Weekday:
		return known.daysCut[:]
	case held.style == short:
		return known.monthsCut[:]
	case p.shows(Day):
		return known.beside[:]
	}
	return known.months[:]
}

// nameOf is the name a piece writes for a month or for a day of the week.
func (p Pattern) nameOf(held piece, month, weekday int, language Language) string {
	at := weekday
	if held.part == Month {
		at = month - 1
	}
	return p.listOf(held, language)[at]
}
