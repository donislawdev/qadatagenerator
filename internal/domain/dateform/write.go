package dateform

import (
	"strconv"
	"strings"
)

// Moment is a day and a time of it, as a clock on a wall and a calendar beside
// it show them.
type Moment struct {
	// Day is the day counted from 1 January 1970 (Calendar.Number).
	Day int
	// Second is the second of the day, and Milli the thousandth of that second.
	Second, Milli int
}

// Voice is what a value needs beside its moment: the language of the names and
// how far the clock stands from UTC, in minutes.
type Voice struct {
	Language Language
	Offset   int
}

// Write writes a moment by the pattern.
func (p Pattern) Write(at Moment, voice Voice) string {
	day := DayOf(at.Day)
	if p.english {
		voice.Language = English
	}
	var built strings.Builder
	for _, held := range p.pieces {
		switch held.part {
		case literal:
			built.WriteString(held.text)
		case Month, Weekday:
			if held.named() {
				built.WriteString(p.nameOf(held, day.Month, weekdayOf(at.Day), voice.Language))
				continue
			}
			built.WriteString(held.digits(day.Month))
		case HalfDay:
			built.WriteString(halves[at.Second/(secondsDay/2)])
		case offset:
			built.WriteString(offsetText(voice.Offset))
		case sinceSeconds:
			built.WriteString(strconv.FormatInt(at.sinceEpoch(), 10))
		case sinceMillis:
			built.WriteString(strconv.FormatInt(at.sinceEpoch()*1000+int64(at.Milli), 10))
		case Year, Day, Hour, Minute, Second, Milli:
			built.WriteString(held.digits(at.number(held.part, day)))
		}
	}
	return built.String()
}

// sinceEpoch is the seconds from the first moment of 1970, reading the clock as
// one that shows UTC.
func (at Moment) sinceEpoch() int64 { return int64(at.Day)*secondsDay + int64(at.Second) }

// number is a part of a moment that is written in digits.
func (at Moment) number(part Part, day Calendar) int {
	switch part {
	case Year:
		return day.Year
	case Month:
		return day.Month
	case Day:
		return day.Day
	case Hour:
		return at.Second / 3600
	case Minute:
		return at.Second / 60 % 60
	case Second:
		return at.Second % 60
	case Milli:
		return at.Milli
	case literal, Weekday, HalfDay, offset, sinceSeconds, sinceMillis:
	}
	return 0
}

// halves are the two halves of a day on a clock of twelve hours. They are
// written the same in both languages this build has names in.
var halves = [2]string{"AM", "PM"}

// digits writes a number the way the piece asks for it. An hour is handed over
// counted to twenty three whichever clock it is written for.
func (held piece) digits(value int) string {
	switch held.style {
	case bare:
		return strconv.Itoa(value)
	case short:
		return zeros(value%100, 2)
	case padded12:
		return zeros(twelve(value), 2)
	case bare12:
		return strconv.Itoa(twelve(value))
	case padded, long:
	}
	return zeros(value, held.width())
}

// width is how many digits a padded number has.
func (held piece) width() int {
	switch {
	case held.part == Year && held.style == padded:
		return 4
	case held.part == Milli:
		return 3
	}
	return 2
}

// twelve is an hour as a clock of twelve hours shows it: midnight and noon are
// both twelve.
func twelve(hour int) int {
	if hour%12 == 0 {
		return 12
	}
	return hour % 12
}

// zeros writes a number with noughts in front of it, up to a width. A number
// wider than that keeps all its digits.
func zeros(value, width int) string {
	written := strconv.Itoa(value)
	if missing := width - len(written); missing > 0 {
		return strings.Repeat("0", missing) + written
	}
	return written
}

// Widest is the longest of the values, by a measure the caller counts text in.
//
// # Why it need not write every one
//
// The date and the time are measured apart, because neither changes the length
// of the other. A date is as long as its names and its digits make it, and the
// first thousand days hold every one of those: nearly three years where each day
// counts, and over forty where only edge days do, so every month has met every
// day of the week on a day of two digits. A time is as long as its hour, so one
// second of each hour is asked. A number counted from 1970 is longest at an end.
func (d Distinct) Widest(voice Voice, measure func(string) int) string {
	first := d.At(0)
	widest := d.pattern.Write(first, voice)
	try := func(at Moment) {
		if value := d.pattern.Write(at, voice); measure(value) > measure(widest) {
			widest, first = value, at
		}
	}
	try(d.At(d.Size() - 1))
	if d.pattern.Number() {
		return widest
	}
	const enoughDays = 1000
	for index := range min(d.days.count, enoughDays) {
		try(Moment{Day: d.days.at(index), Second: first.Second})
	}
	for index := int64(0); index < d.seconds.count; index += d.anHour() {
		try(Moment{Day: first.Day, Second: d.seconds.at(index)})
	}
	// The steps can pass over the last hour when the range ends early in it.
	try(Moment{Day: first.Day, Second: d.seconds.at(d.seconds.count - 1)})
	return widest
}

// anHour is how many of the seconds to pass over to meet every hour there is.
// Where they are a list each one is asked, because the list keeps no order an
// hour could be counted by.
func (d Distinct) anHour() int64 {
	if d.seconds.listed != nil {
		return 1
	}
	return max(1, int64(3600/d.seconds.step))
}
