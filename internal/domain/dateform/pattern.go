// Package dateform is the ways a date and a time of day are written: a pattern
// such as DD.MM.YYYY, what it writes, what it reads back, and how many
// different values it can give (DEC-396).
//
// # Why this is one package of the domain
//
// Three parts of the product need the same answer and may not know each other.
// A generator writes values by a pattern, damage reads such a value to break
// one part of it, and a table made for the values asks what they are. Each
// reading patterns its own way would part company on the first letter one of
// them took differently, and a column would then hold dates its own damage
// cannot read.
//
// # Why the calendar here is arithmetic and not the clock of the system
//
// A value may not depend on when or where the program runs, so nothing here
// asks what day it is or knows a time zone. The days are counted in the
// Gregorian calendar, carried back to the year 1, which is how the databases
// this program writes for count them too.
package dateform

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// Kind says what a pattern writes. The words are the ones the catalog of damage
// uses for the type of a field.
type Kind string

// The three kinds.
const (
	Date     Kind = "date"
	Time     Kind = "time"
	DateTime Kind = "datetime"
)

// The formats of a date with a time that no pattern can write, by name.
const (
	// UnixSeconds and UnixMillis count from the first moment of 1970 in UTC.
	UnixSeconds = "unix"
	UnixMillis  = "unix_ms"
	// HTTP is the date of an HTTP header, always in English and always GMT
	// (RFC 9110, section 5.6.7, read on 2026-12-23).
	HTTP = "http"
)

// Longest is how many characters a pattern takes at most, the number a pattern
// of a product code takes. It refuses a mistake rather than a format somebody
// uses.
const Longest = 64

// Part is what one piece of a pattern stands for.
type Part uint8

// The parts of a date and a time.
const (
	literal Part = iota
	Year
	Month
	Day
	Weekday
	Hour
	HalfDay
	Minute
	Second
	Milli
	offset
	sinceSeconds
	sinceMillis
)

// style is how a part is written.
type style uint8

const (
	padded   style = iota // two digits, or four for a year and three for milliseconds
	bare                  // no leading nought
	short                 // the last two digits of a year, or a name cut short
	long                  // a whole name
	padded12              // two digits of an hour counted to twelve
	bare12                // the same without a leading nought
)

// piece is one part of a pattern, or text that stands as it is written.
type piece struct {
	part  Part
	style style
	// text is the letters of the pattern, or the text of a literal.
	text string
}

// letters is every run of letters a pattern takes.
//
// 🔴 A run stands for one thing whichever of these kinds of value it is in.
// Small yyyy and dd mean the same as the capital ones, because a person copies
// a pattern from Java or .NET, and only M and m, H and h tell two things apart.
var letters = map[string]piece{
	"YYYY": {Year, padded, ""}, "yyyy": {Year, padded, ""},
	"YY": {Year, short, ""}, "yy": {Year, short, ""},
	"MMMM": {Month, long, ""}, "MMM": {Month, short, ""},
	"MM": {Month, padded, ""}, "M": {Month, bare, ""},
	"DD": {Day, padded, ""}, "dd": {Day, padded, ""},
	"D": {Day, bare, ""}, "d": {Day, bare, ""},
	"dddd": {Weekday, long, ""}, "ddd": {Weekday, short, ""},
	"HH": {Hour, padded, ""}, "H": {Hour, bare, ""},
	"hh": {Hour, padded12, ""}, "h": {Hour, bare12, ""},
	"mm": {Minute, padded, ""}, "ss": {Second, padded, ""},
	"SSS": {Milli, padded, ""}, "A": {HalfDay, padded, ""}, "Z": {offset, padded, ""},
}

// What several programs write each in letters of their own.
const (
	secondsAre = "seconds are ss"
	halfDayIs  = "AM or PM is A"
	offsetIs   = "the UTC offset is Z"
)

// meant is what a run of letters no pattern takes was most likely written for.
var meant = map[string]string{
	"SS": secondsAre, "S": secondsAre, "s": secondsAre, "m": "minutes are mm",
	"a": halfDayIs, "aa": halfDayIs, "tt": halfDayIs, "t": halfDayIs,
	"X": offsetIs, "XXX": offsetIs, "xxx": offsetIs, "K": offsetIs, "zzz": offsetIs, "ZZ": offsetIs, "ZZZZZ": offsetIs,
	"EEEE": "the day of the week is dddd", "EEE": "the day of the week is ddd",
	"E": "the day of the week is ddd", "fff": "milliseconds are SSS", "FFF": "milliseconds are SSS",
	"Y": "the year is YYYY", "y": "the year is YYYY", "B": "the name of the month is MMMM",
}

// HowTo says what a pattern is written with, for every refusal to point at.
const HowTo = "YYYY or YY for the year, MM, M, MMM or MMMM for the month, DD or D for the day, " +
	"dddd or ddd for the day of the week, HH or H for the hour, hh or h with A for the 12-hour clock, " +
	"mm for minutes, ss for seconds, SSS for milliseconds, Z for the UTC offset, and 'text' for text as it is"

// howToOf is HowTo for one kind, which leaves out what the kind refuses.
func howToOf(kind Kind) string {
	switch kind {
	case Date:
		return "YYYY or YY for the year, MM, M, MMM or MMMM for the month, DD or D for the day, " +
			"dddd or ddd for the day of the week, and 'text' for text as it is"
	case Time:
		return "HH or H for the hour, hh or h with A for the 12-hour clock, mm for minutes, " +
			"ss for seconds, SSS for milliseconds, and 'text' for text as it is"
	case DateTime:
	}
	return HowTo
}

// exampleOf is a pattern of a kind to show somebody.
func exampleOf(kind Kind) string {
	switch kind {
	case Date:
		return "DD.MM.YYYY"
	case Time:
		return "HH:mm"
	case DateTime:
	}
	return "YYYY-MM-DD HH:mm:ss"
}

// Pattern is a way of writing a date or a time that Read took.
type Pattern struct {
	text   string
	kind   Kind
	pieces []piece
	// english says the names are English whatever the data is written in.
	english bool
}

// String is the pattern as it was written.
func (p Pattern) String() string { return p.text }

// Read takes a pattern of a kind, or refuses one no value could be written by
// as it was meant, with the reason first and what to write instead.
//
// # Why so much is refused
//
// A pattern goes wrong in one letter, and most programs write the letter they
// do not know into the value and say nothing: .NET given YYYY-MM-DD writes
// YYYY-12-DD (measured on 2026-12-23). Each refusal here can be loosened later
// without breaking a recipe, and an acceptance cannot be taken back.
func Read(text string, kind Kind) (Pattern, error) {
	if err := readable(text, kind); err != nil {
		return Pattern{}, err
	}
	if named, is := byName(text); is {
		if kind != DateTime {
			return Pattern{}, refused(text, "is a format of a date with a time").
				DoInstead("write a format such as " + exampleOf(kind) + ", or use the generator datetime")
		}
		return named, nil
	}
	pieces, err := cut(text, kind)
	if err != nil {
		return Pattern{}, err
	}
	read := Pattern{text: text, kind: kind, pieces: pieces}
	for _, check := range []func(Pattern) error{noFormula, belongs, inPlace, onceEach, saysEnough, tellsApart} {
		if err := check(read); err != nil {
			return Pattern{}, err
		}
	}
	return read, nil
}

// byName is the pattern of a named format.
func byName(text string) (Pattern, bool) {
	named := Pattern{text: text, kind: DateTime}
	switch text {
	case UnixSeconds:
		named.pieces = []piece{{part: sinceSeconds}}
	case UnixMillis:
		named.pieces = []piece{{part: sinceMillis}}
	case HTTP:
		named.english = true
		// The pattern is one of this file's own, so it is cut without being
		// asked whether it may be.
		named.pieces, _ = cut("ddd, DD MMM YYYY HH:mm:ss 'GMT'", DateTime)
	default:
		return Pattern{}, false
	}
	return named, true
}

// refused starts a refusal of a pattern, which it quotes.
func refused(text, why string) *fault.Error {
	return fault.New(fault.Config, "the format "+strconv.Quote(text)+" "+why)
}

// refusedFor is refused for one thing the pattern holds, with what is wrong
// about that thing.
func refusedFor(text, held, wrong string) *fault.Error {
	return refused(text, "holds "+held+", which "+wrong)
}

// writeWith is the advice to write a pattern of a kind from its letters.
func writeWith(kind Kind) string { return "write it with " + howToOf(kind) }

// Takes reports whether a pattern may hold a character: anything that prints,
// and a space.
func Takes(character rune) bool { return unicode.IsPrint(character) }

// readable refuses text that is no pattern before a letter of it is read.
func readable(text string, kind Kind) error {
	written := utf8.RuneCountInString(text)
	switch {
	case strings.TrimSpace(text) == "":
		return fault.New(fault.Config, "the format is empty").DoInstead("write a format such as " + exampleOf(kind))
	case written > Longest:
		return fault.New(fault.Config, "the format is "+strconv.Itoa(written)+
			" characters long, and a format takes at most "+strconv.Itoa(Longest)).
			DoInstead("shorten it to " + strconv.Itoa(Longest) + " characters or fewer")
	}
	for _, character := range text {
		if !Takes(character) || character == utf8.RuneError {
			return refusedFor(text, strconv.QuoteRune(character), "does not print").DoInstead(writeWith(kind))
		}
	}
	return nil
}

// noFormula refuses a pattern whose values begin with a character a spreadsheet
// takes for the start of a formula. The text is asked rather than the pattern,
// because '=1' begins with an apostrophe and its values do not.
func noFormula(p Pattern) error {
	if first := p.pieces[0]; first.part == literal && strings.ContainsRune("=+-@", rune(first.text[0])) {
		return refused(p.text, "begins with "+strconv.Quote(first.text[:1])+
			", and a spreadsheet opening the data reads a value beginning with = + - or @ as a formula").
			DoInstead("begin the format with a part of the date or with other text")
	}
	return nil
}

// cut splits a pattern into its pieces.
func cut(text string, kind Kind) ([]piece, error) {
	var pieces []piece
	say := func(words string) {
		if last := len(pieces) - 1; last >= 0 && pieces[last].part == literal {
			pieces[last].text += words
			return
		}
		pieces = append(pieces, piece{part: literal, text: words})
	}
	for at := 0; at < len(text); {
		switch character := text[at]; {
		case character == '\'':
			words, taken := quoted(text[at:])
			if taken == 0 {
				return nil, refused(text, "opens a quote with ' and never closes it").
					DoInstead("close it, as in D MMMM YYYY 'at' HH:mm, or write '' for one apostrophe")
			}
			say(words)
			at += taken
		case !isLetter(character):
			say(text[at : at+1])
			at++
		default:
			run := runOf(text[at:])
			known, takes := letters[run]
			switch {
			case takes:
				known.text = run
				pieces = append(pieces, known)
			case run == "T":
				// The letter between a date and a time in ISO 8601, which
				// people write without quotes.
				say(run)
			default:
				return nil, unknown(text, run, kind)
			}
			at += len(run)
		}
	}
	return pieces, nil
}

// quoted reads text between two apostrophes and says how much of the pattern it
// took, or nothing when the quote never closes. Two apostrophes together are
// one, inside a quote and on their own.
func quoted(text string) (string, int) {
	if strings.HasPrefix(text, "''") {
		return "'", 2
	}
	var words strings.Builder
	for at := 1; at < len(text); at++ {
		switch {
		case text[at] != '\'':
			words.WriteByte(text[at])
		case at+1 < len(text) && text[at+1] == '\'':
			words.WriteByte('\'')
			at++
		default:
			return words.String(), at + 1
		}
	}
	return "", 0
}

// isLetter reports whether a character is a letter a pattern has to know. A
// letter outside ASCII is text, so a Japanese date needs no quotes.
func isLetter(character byte) bool {
	return character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z'
}

// runOf is the same letter as many times as it stands at the start of a text.
func runOf(text string) string {
	end := 1
	for end < len(text) && text[end] == text[0] {
		end++
	}
	return text[:end]
}

// unknown refuses letters that stand for nothing.
func unknown(text, run string, kind Kind) error {
	instead := writeWith(kind)
	if hint, guessed := meant[run]; guessed {
		instead = hint + ". A format is written with " + howToOf(kind)
	}
	return refusedFor(text, run, "stands for no part of a "+wordOf(kind)).DoInstead(instead)
}

// wordOf is a kind as a refusal says it.
func wordOf(kind Kind) string {
	switch kind {
	case Date:
		return "date"
	case Time:
		return "time of day"
	case DateTime:
	}
	return "date with a time"
}

// partWords is a part as a refusal says it.
var partWords = map[Part]string{Year: "the year", Month: "the month", Day: "the day", Weekday: "the day of the week",
	Hour: "the hour", HalfDay: "AM or PM", Minute: "minutes", Second: "seconds", Milli: "milliseconds",
	offset: "the UTC offset"}

// ofDate and ofTime say which side of a date with a time a part belongs to.
func (p Part) ofDate() bool { return p >= Year && p <= Weekday }
func (p Part) ofTime() bool { return p >= Hour && p <= Milli }

// belongs refuses a part the kind does not have.
func belongs(p Pattern) error {
	for _, held := range p.pieces {
		switch {
		case p.kind == Date && held.part == Minute:
			return refusedFor(p.text, held.text, "is minutes, and a date has none").
				DoInstead("write MM in capital letters for the month")
		case p.kind == Time && held.part == Month:
			return refusedFor(p.text, held.text, "is the month, and a time of day has none").
				DoInstead("write mm in small letters for minutes")
		case p.kind == Date && (held.part.ofTime() || held.part == offset),
			p.kind == Time && (held.part.ofDate() || held.part == offset):
			return refusedFor(p.text, held.text, "is "+partWords[held.part]+", and a "+wordOf(p.kind)+" has none").
				DoInstead("leave " + held.text + " out, or use the generator datetime")
		}
	}
	return nil
}

// inPlace refuses minutes that stand among the parts of a date and a month that
// stands among the parts of a time. A date with a time has both, so nothing else
// would notice that mm and MM changed places, and YYYY-mm-DD would write
// 2021-46-18 for a date.
func inPlace(p Pattern) error {
	for at, held := range p.pieces {
		date, time := p.beside(at, Part.ofDate), p.beside(at, Part.ofTime)
		among := ""
		switch {
		case held.part == Minute && date && !time:
			among = "the date"
		case held.part == Month && !held.named() && time && !date:
			among = "the time"
		default:
			continue
		}
		return refusedFor(p.text, held.text, "is "+partWords[held.part]+", among the parts of "+among).
			DoInstead("write MM in capital letters for the month and mm in small letters for minutes")
	}
	return nil
}

// beside reports whether the nearest part before a piece or the nearest one
// after it is one a rule picks. Text between them does not count.
func (p Pattern) beside(at int, which func(Part) bool) bool {
	for _, step := range []int{-1, 1} {
		next := at + step
		for next >= 0 && next < len(p.pieces) && p.pieces[next].part == literal {
			next += step
		}
		if next >= 0 && next < len(p.pieces) && which(p.pieces[next].part) {
			return true
		}
	}
	return false
}

// onceEach refuses a number written twice, because a second one says nothing
// new.
func onceEach(p Pattern) error {
	seen := map[Part]string{}
	for _, held := range p.pieces {
		if held.part == literal || held.named() {
			continue
		}
		before, twice := seen[held.part]
		if !twice {
			seen[held.part] = held.text
			continue
		}
		return refused(p.text, "writes "+partWords[held.part]+" twice, as "+before+" and as "+held.text).
			DoInstead("leave one of them out")
	}
	return nil
}

// named reports whether a piece is written as a word rather than as digits.
func (held piece) named() bool {
	return held.part == Weekday || held.part == Month && (held.style == short || held.style == long)
}

// shows reports whether a pattern writes a part in any way.
func (p Pattern) shows(part Part) bool {
	for _, held := range p.pieces {
		if held.part == part {
			return true
		}
	}
	return false
}

// showsAny reports whether a pattern writes any part a rule picks.
func (p Pattern) showsAny(which func(Part) bool) bool {
	for _, held := range p.pieces {
		if which(held.part) {
			return true
		}
	}
	return false
}

// saysEnough refuses a pattern that writes nothing of what its kind is.
func saysEnough(p Pattern) error {
	date, time := p.showsAny(Part.ofDate), p.showsAny(Part.ofTime)
	switch {
	case !date && !time:
		return refused(p.text, "has no part of a "+wordOf(p.kind)+", so every value would be the same").
			DoInstead(writeWith(p.kind))
	case p.kind == DateTime && !time:
		return refused(p.text, "writes a date and no time").
			DoInstead("add the time, as in " + exampleOf(DateTime) + ", or use the generator date")
	case p.kind == DateTime && !date:
		return refused(p.text, "writes a time and no date").
			DoInstead("add the date, as in " + exampleOf(DateTime) + ", or use the generator time")
	}
	return nil
}

// tellsApart refuses two numbers of one or two digits with nothing between
// them, where one text would stand for two dates: with MD, 111 is 11 January
// and 1 November. Every other pattern reads back to what it was written from.
func tellsApart(p Pattern) error {
	loose := ""
	for _, held := range p.pieces {
		switch {
		case held.part == literal:
			if !digitsOnly(held.text) {
				loose = ""
			}
		case held.named() || held.part == HalfDay || held.part == offset:
			loose = ""
		case held.style == bare || held.style == bare12:
			if loose != "" {
				return refused(p.text, "writes "+loose+" and "+held.text+" with no mark between them, so 111 "+
					"would stand for two different values").
					DoInstead("put a character between them, or write " + loose + loose + " and " + held.text + held.text)
			}
			loose = held.text
		}
	}
	return nil
}

// digitsOnly reports whether a text is digits of ASCII and nothing else.
func digitsOnly(text string) bool {
	for at := range len(text) {
		if text[at] < '0' || text[at] > '9' {
			return false
		}
	}
	return text != ""
}

// Names reports whether the pattern writes the name of a month or of a day of
// the week in the language of the data.
func (p Pattern) Names() bool {
	if p.english {
		return false
	}
	for _, held := range p.pieces {
		if held.named() {
			return true
		}
	}
	return false
}

// Offset reports whether the pattern writes the UTC offset.
func (p Pattern) Offset() bool { return p.shows(offset) }

// Number reports whether every value of the pattern is one whole number counted
// from 1970, so that it is a number to whatever holds it.
func (p Pattern) Number() bool { return p.shows(sinceSeconds) || p.shows(sinceMillis) }

// Fraction reports whether the pattern writes milliseconds.
func (p Pattern) Fraction() bool { return p.shows(Milli) }
