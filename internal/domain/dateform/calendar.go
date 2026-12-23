package dateform

import (
	"fmt"
	"strconv"
)

// The years a date here can have. Four digits hold them all, and the databases
// this program writes for take no other.
const (
	FirstYear = 1
	LastYear  = 9999
)

const (
	// cycle is how many days pass before the Gregorian calendar repeats
	// itself, the days of the week included: 400 years.
	cycle       = 146097
	yearsInTurn = 400
	// epoch is how many days stand between 1 March of the year 0, where the
	// count below begins, and 1 January 1970.
	epoch      = 719468
	secondsDay = 24 * 60 * 60
	// LastSecond is the last second of a day, counted from its first one.
	LastSecond = secondsDay - 1
)

// Calendar is one day by its year, month and day.
type Calendar struct{ Year, Month, Day int }

// DaysIn is how many days a month of a year has.
func DaysIn(year, month int) int {
	switch month {
	case 2:
		if leap(year) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	}
	return 31
}

func leap(year int) bool { return year%4 == 0 && (year%100 != 0 || year%400 == 0) }

// Real reports whether a day exists, in a year this package writes.
func (c Calendar) Real() bool {
	return c.Year >= FirstYear && c.Year <= LastYear && c.Month >= 1 && c.Month <= 12 &&
		c.Day >= 1 && c.Day <= DaysIn(c.Year, c.Month)
}

// Number is the day counted from 1 January 1970, which is 0.
//
// The year is taken to begin in March, so that a leap day is the last one of
// it, and the days before a month are then one formula with no table.
func (c Calendar) Number() int {
	year, month := c.Year, c.Month-3
	if month < 0 {
		year, month = year-1, month+12
	}
	turn := year / yearsInTurn
	inTurn := year - turn*yearsInTurn
	before := (153*month+2)/5 + c.Day - 1
	return turn*cycle + inTurn*365 + inTurn/4 - inTurn/100 + before - epoch
}

// DayOf is the day a number counts to.
func DayOf(number int) Calendar {
	days := number + epoch
	turn := days / cycle
	inTurn := days - turn*cycle
	year := (inTurn - inTurn/1460 + inTurn/36524 - inTurn/146096) / 365
	rest := inTurn - (365*year + year/4 - year/100)
	month := (5*rest + 2) / 153
	found := Calendar{Year: year + turn*yearsInTurn, Month: month + 3, Day: rest - (153*month+2)/5 + 1}
	if found.Month > 12 {
		found.Year, found.Month = found.Year+1, found.Month-12
	}
	return found
}

// weekdayOf is the day of the week a number falls on, Monday first.
func weekdayOf(number int) int { return ((number+3)%7 + 7) % 7 }

// ParseDay reads a day written YYYY-MM-DD, and says whether it is one.
func ParseDay(text string) (Calendar, bool) {
	if len(text) != len("2006-01-02") || text[4] != '-' || text[7] != '-' {
		return Calendar{}, false
	}
	year, month, day := text[:4], text[5:7], text[8:]
	if !digitsOnly(year) || !digitsOnly(month) || !digitsOnly(day) {
		return Calendar{}, false
	}
	read := Calendar{Year: number(year), Month: number(month), Day: number(day)}
	return read, read.Real()
}

// String writes the day as YYYY-MM-DD.
func (c Calendar) String() string { return fmt.Sprintf("%04d-%02d-%02d", c.Year, c.Month, c.Day) }

// ParseClock reads a time of day written HH:mm or HH:mm:ss as the second of the
// day it is, and says whether it is one.
func ParseClock(text string) (int, bool) {
	if len(text) != len("15:04") && len(text) != len("15:04:05") {
		return 0, false
	}
	second := 0
	for at := 0; at < len(text); at += 3 {
		part := text[at : at+2]
		if !digitsOnly(part) || at > 0 && text[at-1] != ':' {
			return 0, false
		}
		most := 60
		if at == 0 {
			most = 24
		}
		if number(part) >= most {
			return 0, false
		}
		second = second*60 + number(part)
	}
	if len(text) == len("15:04") {
		second *= 60
	}
	return second, true
}

// The furthest a clock anywhere stands from UTC, in minutes.
const (
	leastOffset = -12 * 60
	mostOffset  = 14 * 60
)

// ParseOffset reads how far a clock stands from UTC, written +01:00, in
// minutes, and says whether it is a distance some clock has.
func ParseOffset(text string) (int, bool) {
	if len(text) != len("+01:00") || text[0] != '+' && text[0] != '-' || text[3] != ':' ||
		!digitsOnly(text[1:3]) || !digitsOnly(text[4:]) || number(text[4:]) >= 60 {
		return 0, false
	}
	minutes := number(text[1:3])*60 + number(text[4:])
	if text[0] == '-' {
		minutes = -minutes
	}
	return minutes, minutes >= leastOffset && minutes <= mostOffset
}

// offsetText writes the distance from UTC the way a value carries it: Z for
// none, which is how RFC 3339 writes UTC.
func offsetText(minutes int) string {
	if minutes == 0 {
		return "Z"
	}
	sign := "+"
	if minutes < 0 {
		sign, minutes = "-", -minutes
	}
	return fmt.Sprintf("%s%02d:%02d", sign, minutes/60, minutes%60)
}

// number reads digits the caller has checked, few enough for an int.
func number(digits string) int {
	read, err := strconv.Atoi(digits)
	if err != nil {
		return -1
	}
	return read
}
