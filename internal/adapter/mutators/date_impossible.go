package mutators

import (
	"fmt"
	"time"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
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

// isoDay is how a calendar date is written, and what a date with a time begins
// with.
const isoDay = "2006-01-02"

// februaryNever is the first day no February has. The 29th is a day in every
// leap year, so a February has to go past it to be impossible whatever the year.
const februaryNever = 30

// dateImpossible writes a date that is formatted correctly and does not exist.
//
// # What it does to a date without a day
//
// The expiry of a payment card is a month and a year, so there is no day to put
// out of its month. The month goes out of the year instead, to 13 or to 00,
// whichever kind was asked for. Both are drawn, because a check for more than
// twelve is easy to remember and the one for less than one is not.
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
	if expiry, reads := monthYearOf(target.Value); reads {
		expiry.month = noSuchMonth(target)
		return mutator.Done(expiry.String())
	}
	if len(target.Value) < len(isoDay) {
		return notADate()
	}
	written, rest := target.Value[:len(isoDay)], target.Value[len(isoDay):]
	day, err := time.Parse(isoDay, written)
	if err != nil || (rest != "" && rest[0] != 'T' && rest[0] != ' ') {
		return notADate()
	}
	if kind == monthOutOfRange {
		return mutator.Done(written[:len("2006-")] + noSuchMonth(target) + written[len("2006-01"):] + rest)
	}
	return mutator.Done(fmt.Sprintf("%s%02d%s", written[:len("2006-01-")], dayAfterTheLast(day), rest))
}

// notADate is the refusal of a value that is no date in a form this build
// reads, which is also what a date that never existed gets.
func notADate() mutator.Outcome {
	return mutator.Unfit("the value is not a real date written as 2025-02-28, 03/31 or 03/2031, which are " +
		"the forms this build reads, so nothing in it can be made impossible")
}

// noSuchMonth draws one of the two months just outside the year.
func noSuchMonth(target mutator.Target) string {
	outside := [...]string{"13", "00"}
	at := target.At
	at.Purpose += ":impossible-month"
	return outside[target.Source.IntN(at, int64(len(outside)))]
}

// dayAfterTheLast is the first day the month of a date never has.
func dayAfterTheLast(date time.Time) int {
	last := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	return max(last+1, februaryNever)
}
