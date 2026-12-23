package mutators

import (
	"fmt"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/dateform"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
)

// dateWrongFormatID is the catalog entry this implements.
const dateWrongFormatID catalog.ID = "L2.date.wrong_format"

const (
	// formatParameter is the knob the entry declares: the format written.
	formatParameter = "format"
	// dayFirst is written into a column whose own format is the one the knob
	// names, where writing that one would change nothing.
	dayFirst = "DD/MM/YYYY"
)

// dateWrongFormat writes the same day in a format the column does not have.
//
// # What it leaves alone
//
// 03/04/2026 is a real date to whoever writes the month first and to whoever
// writes the day first. Put into a column of either, it is accepted, stored as
// another day, and nothing about it breaks a rule. The entry promises a hard
// rejection, so a value that still reads as a date in the format of its column
// is not damaged that way.
type dateWrongFormat struct{}

// ID is the catalog identifier.
func (dateWrongFormat) ID() catalog.ID { return dateWrongFormatID }

// Damage writes the date the other way.
func (dateWrongFormat) Damage(target mutator.Target) mutator.Outcome {
	asked, _ := target.Params.Text(formatParameter)
	other, err := dateform.Read(asked, dateform.Date)
	if err != nil {
		return mutator.Skipped("no date can be written that way: " + err.Error())
	}
	read, is := datedOf(target)
	if !is {
		return notADate(target)
	}
	written, can := read.reading.DateBy(other)
	if !can {
		return mutator.Unfit(fmt.Sprintf("a value written as %s does not show a day, a month and a year one after "+
			"another, so its date cannot be written as %s", read.pattern, other))
	}
	if written == read.reading.String() {
		if other, err = dateform.Read(dayFirst, dateform.Date); err != nil {
			return mutator.Skipped("no date can be written that way: " + err.Error())
		}
		written, _ = read.reading.DateBy(other)
	}
	if _, taken := read.pattern.ReadValue(written); taken {
		return mutator.Unfit(fmt.Sprintf("the date written as %s is also a real date written as %s, which is how "+
			"this column is written, so nothing about it would be wrong", other, read.pattern))
	}
	return mutator.Done(written + read.rest)
}
