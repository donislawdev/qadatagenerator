package values

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/dateform"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// Dates, times of day and the two together, drawn from a range and written by a
// format (DEC-396). What a format may hold and what it writes is dateform, which
// damage and the table made for a column read as well.
//
// # Why the range is fixed and never counted from today
//
// A date counted from the day of the run would make the same seed give another
// dataset tomorrow. So the days are 2020-01-01 to 2029-12-31 unless a recipe
// says otherwise. They end before 19 January 2038, after which a column of the
// type TIMESTAMP in MySQL takes nothing (measured on 2026-12-23), so whoever
// wants that day asks for it with last_date.
//
// # Why the range says what stands in the value
//
// The hours drawn are the hours written, and utc_offset only says how far that
// clock is from UTC. Turning the hours into UTC first would give a person who
// asked for 08:00 to 16:00 values from 07:00 to 15:00.

const (
	// datesAny and datesEdge are what the setting dates takes.
	datesAny, datesEdge = "any", "edge"
	// noOffset is UTC itself, the default of utc_offset.
	noOffset = "+00:00"
)

// The settings of the three kinds. A format is offered from a list, the default
// first, beside a field for any other.
var (
	dateFormat = formatSetting(SettingDateFormat, dateform.Date,
		"YYYY-MM-DD", "DD.MM.YYYY", "DD/MM/YYYY", "MM/DD/YYYY", "DD-MM-YYYY", "YYYYMMDD", "D MMMM YYYY",
		"MM/YYYY", "YYYY-MM", "YYYY", "MM", "DD")
	timeFormat = formatSetting(SettingTimeFormat, dateform.Time,
		"HH:mm:ss", "HH:mm", "HH:mm:ss.SSS", "hh:mm A", "HH")
	// The default has no T and no Z, because MySQL and MariaDB refuse a value
	// with a Z in a column of either type they have for it (measured on
	// 2026-12-23).
	dateTimeFormat = formatSetting(SettingDateTimeFormat, dateform.DateTime,
		"YYYY-MM-DD HH:mm:ss", "YYYY-MM-DDTHH:mm:ssZ", "YYYY-MM-DDTHH:mm:ss.SSSZ", "DD.MM.YYYY HH:mm",
		"MM/DD/YYYY hh:mm A", "D MMMM YYYY, HH:mm", dateform.UnixSeconds, dateform.UnixMillis, dateform.HTTP)

	firstDate = momentSetting(SettingFirstDate, "2020-01-01", isDay, dayTakes)
	lastDate  = momentSetting(SettingLastDate, "2029-12-31", isDay, dayTakes)
	firstTime = momentSetting(SettingFirstTime, "00:00:00", isClock, clockTakes)
	lastTime  = momentSetting(SettingLastTime, "23:59:59", isClock, clockTakes)
	utcOffset = momentSetting(SettingUTCOffset, noOffset, isOffset, offsetTakes)

	whichDates = setting{name: SettingDates, kind: SettingChoice, fallback: datesAny,
		choices: []string{datesAny, datesEdge}}
)

// moments is one of the three kinds: what it writes and which settings it reads.
type moments struct {
	kind                dateform.Kind
	format              setting
	days, hours, offset bool
}

var (
	onlyDates    = moments{kind: dateform.Date, format: dateFormat, days: true}
	onlyTimes    = moments{kind: dateform.Time, format: timeFormat, hours: true}
	datesAndTime = moments{kind: dateform.DateTime, format: dateTimeFormat, days: true, hours: true, offset: true}

	// momentKinds are the three by the generator, for whoever asks about one
	// rather than draws from it.
	momentKinds = map[string]moments{Date: onlyDates, Time: onlyTimes, DateTime: datesAndTime}
)

// formatSetting is a setting taking a format of a kind, the first of the ones it
// offers being the default.
func formatSetting(name string, kind dateform.Kind, offered ...string) setting {
	return setting{name: name, kind: SettingText, fallback: offered[0], suggested: offered,
		check: func(value string) error {
			_, err := dateform.Read(value, kind)
			return err
		}, longest: dateform.Longest, takes: dateform.Takes}
}

// form is one spelling a day, a time or an offset is taken in, with the words
// for it.
type form struct {
	reads func(text string) bool
	says  string
	// longest is the most characters a value has.
	longest int
}

var (
	isDay = form{func(text string) bool { _, is := dateform.ParseDay(text); return is },
		"a day of the calendar written as YYYY-MM-DD, from 0001-01-01 to 9999-12-31", len("YYYY-MM-DD")}
	isClock = form{func(text string) bool { _, is := dateform.ParseClock(text); return is },
		"a time of day written as HH:mm or HH:mm:ss, from 00:00 to 23:59:59", len("HH:mm:ss")}
	isOffset = form{func(text string) bool { _, is := dateform.ParseOffset(text); return is },
		"an offset written with its sign, such as +01:00, from -12:00 to +14:00", len("+01:00")}
)

// momentSetting is a setting taking text of one spelling.
func momentSetting(name, fallback string, spelled form, takes func(rune) bool) setting {
	return setting{name: name, kind: SettingText, fallback: fallback, longest: spelled.longest, takes: takes,
		check: func(value string) error {
			if spelled.reads(value) {
				return nil
			}
			return fault.New(fault.Config, name+" is "+strconv.Quote(value)+", and "+name+" takes "+spelled.says).
				DoInstead("write it that way, or leave " + name + " out for " + fallback)
		}}
}

func isDigit(character rune) bool    { return character >= '0' && character <= '9' }
func dayTakes(character rune) bool   { return isDigit(character) || character == '-' }
func clockTakes(character rune) bool { return isDigit(character) || character == ':' }
func offsetTakes(character rune) bool {
	return clockTakes(character) || character == '+' || character == '-'
}

// dated is what the settings of a request ask for, read once and kept for the
// run: the values of a range written by a format.
type dated struct {
	pattern dateform.Pattern
	voice   dateform.Voice
	all     dateform.Distinct
	// refused is why nothing can be drawn, with culprit the setting to change
	// where one is to blame.
	refused error
	culprit string
}

// datedKey is everything a dated is worked out from. The locale is not in it
// because one source has one locale.
type datedKey struct {
	kind                                                                  dateform.Kind
	format, firstDate, lastDate, dates, firstTime, lastTime, offset, unit string
	limit                                                                 int
}

// asked is what a request asks of this kind, worked out the first time.
func (m moments) asked(s Source, req generate.Request) dated {
	given := func(declared setting) string {
		if value, said := req.Setting(declared.name); said {
			return value
		}
		return declared.fallback
	}
	key := datedKey{kind: m.kind, format: given(m.format), firstDate: given(firstDate), lastDate: given(lastDate),
		dates: given(whichDates), firstTime: given(firstTime), lastTime: given(lastTime), offset: given(utcOffset)}
	if req.HasMaxLength {
		key.limit, key.unit = req.MaxLength, "in "+req.Unit
	}
	return s.dates.of(key, func() dated {
		read := m.read(s.locale, req)
		if read.refused == nil {
			read.refused = read.short(req)
		}
		return read
	})
}

// read takes the settings of a request, each checked and then together.
func (m moments) read(locale string, req generate.Request) dated {
	written, err := m.format.valueIn(req)
	if err != nil {
		return dated{refused: err, culprit: m.format.name}
	}
	pattern, err := dateform.Read(written, m.kind)
	if err != nil {
		return dated{refused: err, culprit: m.format.name}
	}
	read := dated{pattern: pattern}
	over := dateform.Range{}
	for _, step := range []struct {
		asked bool
		take  func() (string, error)
	}{
		{true, func() (string, error) { return m.speak(locale, &read) }},
		{m.days, func() (string, error) { return daysOf(req, &over) }},
		{m.hours, func() (string, error) { return hoursOf(req, &over) }},
		{m.offset, func() (string, error) { return m.offsetOf(req, &read) }},
	} {
		if !step.asked {
			continue
		}
		if culprit, err := step.take(); err != nil {
			return dated{refused: err, culprit: culprit}
		}
	}
	read.all = pattern.Over(over)
	return read
}

// speak settles the language of the names, and refuses a format with names in a
// locale whose language this build has none in.
func (m moments) speak(locale string, read *dated) (string, error) {
	language, known := dateform.LanguageOf(locale)
	read.voice.Language = language
	if known || !read.pattern.Names() {
		return "", nil
	}
	return m.format.name, fault.New(fault.Config, "the format "+strconv.Quote(read.pattern.String())+
		" writes names of months or of days, and this build has them in English and in Polish and not for "+locale).
		DoInstead("write numbers instead, such as MM for the month, or choose en-US or pl-PL")
}

// daysOf reads the days a request draws from.
func daysOf(req generate.Request, over *dateform.Range) (string, error) {
	first, err := firstDate.valueIn(req)
	if err != nil {
		return firstDate.name, err
	}
	last, err := lastDate.valueIn(req)
	if err != nil {
		return lastDate.name, err
	}
	which, err := whichDates.valueIn(req)
	if err != nil {
		return whichDates.name, err
	}
	from, _ := dateform.ParseDay(first)
	to, _ := dateform.ParseDay(last)
	over.FirstDay, over.LastDay, over.Edges = from.Number(), to.Number(), which == datesEdge
	if over.FirstDay > over.LastDay {
		return disordered(req, firstDate, lastDate)
	}
	return "", nil
}

// hoursOf reads the times of a day a request draws from.
func hoursOf(req generate.Request, over *dateform.Range) (string, error) {
	first, err := firstTime.valueIn(req)
	if err != nil {
		return firstTime.name, err
	}
	last, err := lastTime.valueIn(req)
	if err != nil {
		return lastTime.name, err
	}
	over.FirstSecond, _ = dateform.ParseClock(first)
	over.LastSecond, _ = dateform.ParseClock(last)
	if over.FirstSecond > over.LastSecond {
		culprit, err := disordered(req, firstTime, lastTime)
		return culprit, fault.New(fault.Config, err.Error()).DoInstead(fault.InsteadOf(err) +
			". A range of hours stays within one day, so 22:00 to 06:00 is 22:00 to 23:59:59 and 00:00 to 06:00 apart")
	}
	return "", nil
}

// offsetOf reads the offset from UTC, and refuses one the format does not write,
// which would otherwise be asked for and never seen.
func (m moments) offsetOf(req generate.Request, read *dated) (string, error) {
	written, err := utcOffset.valueIn(req)
	if err != nil {
		return utcOffset.name, err
	}
	read.voice.Offset, _ = dateform.ParseOffset(written)
	if read.voice.Offset == 0 || read.pattern.Offset() {
		return "", nil
	}
	why, instead := " does not write the offset", "add Z to "+m.format.name+" where the offset should stand, or leave "
	if read.pattern.String() == dateform.HTTP || read.pattern.Number() {
		why, instead = " is always in UTC", "leave "
	}
	return utcOffset.name, fault.New(fault.Config, utcOffset.name+" is "+written+", and the format "+
		strconv.Quote(read.pattern.String())+why).
		DoInstead(instead + utcOffset.name + " out")
}

// short refuses a field too short for the longest value of the range. Drawing
// only the ones that fit would leave some months out of the data and say
// nothing.
func (d dated) short(req generate.Request) error {
	if !req.HasMaxLength {
		return nil
	}
	widest := d.all.Widest(d.voice, func(value string) int { return measure(value, req.Unit) })
	if fits(widest, req) {
		return nil
	}
	return fault.New(fault.Config, fmt.Sprintf("a value written as %s, such as %s, is up to %d %s long, and %s accepts %d",
		d.pattern, widest, measure(widest, req.Unit), req.Unit, req.At.Field, req.MaxLength)).
		DoInstead("raise max_length to " + strconv.Itoa(measure(widest, req.Unit)) + " or more, or choose a shorter format")
}

// draw makes one value.
func (m moments) draw(s Source, req generate.Request) (string, error) {
	found := m.asked(s, req)
	if found.refused != nil {
		return "", found.refused
	}
	below := func(part string) func(int64) int64 {
		return func(bound int64) int64 { return s.seed.IntN(coordinate(req, part), bound) }
	}
	return found.pattern.Write(found.all.Draw(below(":day"), below(":time"), below(":milli")), found.voice), nil
}

// domain is every value of the range, the earliest first.
func (m moments) domain(s Source, req generate.Request) generate.Domain {
	key := string(m.kind)
	for _, given := range req.Settings {
		key += " " + given.Name + "=" + given.Value
	}
	found := m.asked(s, req)
	if found.refused != nil {
		return generate.Domain{Key: key}
	}
	return generate.Domain{Key: key, Size: found.all.Size(), At: func(index int64) string {
		return found.pattern.Write(found.all.At(index), found.voice)
	}}
}

// joined is the rule over the settings of this kind that none of them can see
// alone. blamed are the ones it can name.
func (m moments) joined(blamed ...string) *joint {
	return &joint{names: blamed, check: func(locale string, req generate.Request) (string, error) {
		read := m.read(locale, req)
		return read.culprit, read.refused
	}}
}

// DateFormatOf is the format the dates or times of a field are written in, and
// empty for a field that holds none or where nothing says which format they have:
// a list under values may write a time any way it likes. A list of dates is held
// to the one form a date is declared in (Accepts).
func (s Source) DateFormatOf(req generate.Request) string {
	generator := filling(req)
	switch {
	case generator == BirthDate, req.Type == TypeDate && len(req.Values) > 0:
		return dateFormat.fallback
	case generator == CardExpiry:
		if digits, _ := expiryYearDigits.valueIn(req); digits == expiryLongYear {
			return "MM/YYYY"
		}
		return "MM/YY"
	}
	kind, known := momentKinds[generator]
	if !known {
		return ""
	}
	// A format the plan refuses never reaches a run, and nothing is said about
	// it here.
	written, err := kind.format.valueIn(req)
	if err != nil {
		return ""
	}
	return written
}

// counted reports whether a format counts from 1970 instead of writing a date.
func counted(format string) bool {
	return format == dateform.UnixSeconds || format == dateform.UnixMillis
}

// digitsIn is how many digits the longest number of a field counted from 1970
// has.
func (m moments) digitsIn(s Source, req generate.Request) int {
	found := m.asked(s, req)
	if found.refused != nil {
		return widestDrawn
	}
	return len(strings.TrimPrefix(found.all.Widest(found.voice, utf8.RuneCountInString), "-"))
}
