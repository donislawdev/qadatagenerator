package mutators

import (
	"fmt"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
)

// dateExpiredID is the catalog entry this implements.
const dateExpiredID catalog.ID = "L3.date.expired"

// yearParameter is the knob the entry declares: the year the date is moved to.
// Its default lives in the catalog.
const yearParameter = "year"

// firstYearLeft is the year this was written in, so every year before it has
// passed whenever a run happens.
//
// 🔴 A constant and not a clock. The same seed has to give the same file next
// year, and a run that asked what day it is would not.
const firstYearLeft = 2026

// dateExpired moves the expiry date of a payment card into the past.
//
// The month stays and so does the way the year is written, so the value is a
// date any form accepts and the only thing wrong with it is that it has passed.
type dateExpired struct{}

// ID is the catalog identifier.
func (dateExpired) ID() catalog.ID { return dateExpiredID }

// Damage writes the date in a year that has passed.
func (dateExpired) Damage(target mutator.Target) mutator.Outcome {
	year, given := target.Params.Whole(yearParameter)
	if !given || year < century || year >= firstYearLeft {
		return mutator.Skipped(fmt.Sprintf("no %s from %d to %d was given, so nothing says which year that "+
			"has passed to write", yearParameter, century, firstYearLeft-1))
	}
	expiry, reads := monthYearOf(target.Value)
	if !reads {
		return mutator.Unfit("the value is not a month and a year written as 03/31 or 03/2031, which are the " +
			"forms this build reads, so nothing says when the card expires")
	}
	if expiry.fullYear() < firstYearLeft {
		return mutator.Unfit(fmt.Sprintf("the card expired in %d already, so this damage would not be what "+
			"makes an application refuse it", expiry.fullYear()))
	}
	return mutator.Done(expiry.in(year).String())
}
