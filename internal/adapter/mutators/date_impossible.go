package mutators

import (
	"fmt"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/dateform"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
)

// dateImpossibleID is the catalog entry this implements.
const dateImpossibleID catalog.ID = "L2.date.impossible"

// The knob the entry declares, and the kinds of impossible date this build
// writes. The entry names one more, the 29 February of a year without one,
// which is refused by name until something can ask for it.
const (
	kindParameter   = "kind"
	dayOutOfMonth   = "day_out_of_month"
	monthOutOfRange = "month_out_of_range"
)

// dateImpossible writes a date that is formatted correctly and does not exist.
//
// # What it does to a date without a day
//
// The expiry of a payment card is a month and a year, so there is no day to put
// out of its month. The month goes out of the year instead, to 13 or to 00,
// whichever kind was asked for. Both are drawn, because a check for more than
// twelve is easy to remember and the one for less than one is not.
//
// # What it does to a time of day
//
// A time has neither, so its hour goes past the end of the day, to 25. Not to
// 24, because 24:00 is a way of writing midnight that some programs take.
type dateImpossible struct{}

// ID is the catalog identifier.
func (dateImpossible) ID() catalog.ID { return dateImpossibleID }

// Damage writes the date that does not exist.
func (dateImpossible) Damage(target mutator.Target) mutator.Outcome {
	kind, _ := target.Params.Text(kindParameter)
	if kind != dayOutOfMonth && kind != monthOutOfRange {
		return mutator.Skipped(fmt.Sprintf("%q is not a kind of impossible date this build writes, "+
			"which are %s and %s", kind, dayOutOfMonth, monthOutOfRange))
	}
	read, is := datedOf(target)
	if !is {
		return notADate(target)
	}
	part, digits := outOfRange(target, read.reading, kind)
	if digits == "" {
		return mutator.Unfit("a value written as " + read.pattern.String() + " has no day, month, hour or minute " +
			"in digits, so nothing in it can be put out of range")
	}
	return mutator.Done(read.reading.With(part, digits).String() + read.rest)
}

// outOfRange is the part of a value to change and the digits that cannot stand
// there, or no digits when the value has no such part.
func outOfRange(target mutator.Target, read dateform.Reading, kind string) (dateform.Part, string) {
	_, hasDay := read.Number(dateform.Day)
	_, hasMonth := read.Number(dateform.Month)
	_, hasHour := read.Number(dateform.Hour)
	_, hasMinute := read.Number(dateform.Minute)
	switch {
	case hasDay && (kind == dayOutOfMonth || !hasMonth):
		return dateform.Day, fmt.Sprintf("%02d", read.DayPastMonth())
	case hasMonth:
		return dateform.Month, noSuchMonth(target)
	case hasHour && read.TwelveHours():
		// Not 00, which is no hour of this clock either: the standard library
		// of Go takes 00:46 PM (measured on 2026-12-23), so an application may.
		return dateform.Hour, "13"
	case hasHour:
		return dateform.Hour, "25"
	case hasMinute:
		return dateform.Minute, "60"
	}
	return dateform.Day, ""
}

// noSuchMonth draws one of the two months just outside the year.
func noSuchMonth(target mutator.Target) string {
	outside := [...]string{"13", "00"}
	at := target.At
	at.Purpose += ":impossible-month"
	return outside[target.Source.IntN(at, int64(len(outside)))]
}
