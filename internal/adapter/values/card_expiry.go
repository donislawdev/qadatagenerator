package values

import (
	"fmt"
	"strconv"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// The date a payment card expires, written the way a card and a payment form
// write it: the month and then the year (DEC-380).
//
// # Why the years are a range the recipe can move, and never today
//
// A date counted from the day of the run would make the same seed give another
// dataset next year. So the years are fixed, 2030 to 2039 unless a recipe says
// otherwise, and a range in the past is how somebody asks for cards that have
// expired. The default stops being in the future in 2040, which is the price of
// a dataset that does not change, and it begins in 2030 so that it holds
// 03/2030, the date Adyen gives with its test cards (read on 2026-12-16).
//
// # The two ways of writing it
//
// MM/YY, which is what Stripe's test documentation writes and Checkout.com
// accepts, and MM/YYYY, which Checkout.com accepts as well (both read on
// 2026-12-16). The years stay between 2000 and 2099 in both, because 99 in two
// digits would read as 1999 or as 2099 and nothing in the value says which.
//
// It is text rather than a date: it names no day, and a column of dates here
// is one that holds year, month and day.

const (
	// expiryEarliest and expiryLatest bound the years an expiry can have.
	expiryEarliest, expiryLatest = 2000, 2099
	// expiryMonths is how many dates each year holds.
	expiryMonths = 12
	// expiryLongYear is the choice of year_digits that writes the whole year.
	expiryLongYear = "4"
)

// The settings of an expiry date. The two years bound the range it is drawn
// from, both included, and expiryYearsJoined is the rule that holds them in
// order.
var (
	expiryFirstYear = setting{name: SettingFirstYear, kind: SettingWhole, fallback: "2030",
		least: expiryEarliest, most: expiryLatest}
	expiryLastYear = setting{name: SettingLastYear, kind: SettingWhole, fallback: "2039",
		least: expiryEarliest, most: expiryLatest}
	expiryYearDigits = setting{name: SettingYearDigits, kind: SettingChoice, fallback: "2",
		choices: []string{"2", expiryLongYear}}
	expiryYearsJoined = joint{names: []string{SettingFirstYear, SettingLastYear}, check: expiryYearsInOrder}
)

// expiry is what one request asks for: the first year, how many dates follow
// from its January on, and whether the year is written whole.
type expiry struct {
	firstYear int
	dates     int64
	longYear  bool
}

// expiryOf reads the settings of a request, each checked and then together.
func expiryOf(req generate.Request) (expiry, error) {
	first, last, err := expiryYears(req)
	if err != nil {
		return expiry{}, err
	}
	if _, err := expiryYearsInOrder(req); err != nil {
		return expiry{}, err
	}
	digits, err := expiryYearDigits.valueIn(req)
	if err != nil {
		return expiry{}, err
	}
	return expiry{firstYear: first, dates: int64(last-first+1) * expiryMonths,
		longYear: digits == expiryLongYear}, nil
}

// expiryYears are the two years of a request, each inside its own bounds.
func expiryYears(req generate.Request) (first, last int, err error) {
	if first, err = expiryFirstYear.wholeIn(req); err != nil {
		return 0, 0, err
	}
	if last, err = expiryLastYear.wholeIn(req); err != nil {
		return 0, 0, err
	}
	return first, last, nil
}

// expiryYearsInOrder refuses a first year after the last one, which neither
// year can see alone. It names the setting to change: the last year when it was
// given, and the first when it alone was, because the other is then a default
// nobody wrote.
func expiryYearsInOrder(req generate.Request) (string, error) {
	first, last, err := expiryYears(req)
	if err != nil || first <= last {
		return "", err
	}
	said := func(declared setting, year int) string {
		if _, given := req.Setting(declared.name); given {
			return fmt.Sprintf("%s is %d", declared.name, year)
		}
		return fmt.Sprintf("%s is %d when it is not given", declared.name, year)
	}
	culprit := SettingFirstYear
	if _, given := req.Setting(SettingLastYear); given {
		culprit = SettingLastYear
	}
	return culprit, fault.New(fault.Config, said(expiryFirstYear, first)+" and "+said(expiryLastYear, last)+
		", so there is no year to draw from").
		DoInstead("write a " + SettingFirstYear + " that is not after " + SettingLastYear)
}

// at is the date at one place in the range, January of the first year first.
func (e expiry) at(index int64) string {
	year, month := e.firstYear+int(index/expiryMonths), index%expiryMonths+1
	if e.longYear {
		return fmt.Sprintf("%02d/%04d", month, year)
	}
	return fmt.Sprintf("%02d/%02d", month, year%100)
}

// cardExpiry draws one expiry date.
func (s Source) cardExpiry(req generate.Request) (string, error) {
	asked, err := expiryOf(req)
	if err != nil {
		return "", err
	}
	if err := asked.fits(req); err != nil {
		return "", err
	}
	return asked.at(s.seed.IntN(req.At, asked.dates)), nil
}

// fits refuses a field shorter than the date. Every date of a request is
// written at one length, so there is no shorter one to choose.
func (e expiry) fits(req generate.Request) error {
	written := e.at(0)
	if fits(written, req) {
		return nil
	}
	instead := "raise max_length to " + strconv.Itoa(len(written)) + " or more"
	if e.longYear {
		instead += ", or write the year in two digits with " + SettingYearDigits + ": 2"
	}
	return fault.New(fault.Config, fmt.Sprintf("an expiry date such as %s is %d characters long, and %s accepts %d",
		written, len(written), req.At.Field, req.MaxLength)).DoInstead(instead)
}

// cardExpiryDomain is every date of the range, so a unique column knows how
// many there are: twelve for each year. Years out of order and a field too
// short for a date leave none, which is the answer the draw gives.
func cardExpiryDomain(req generate.Request) (generate.Domain, bool) {
	asked, err := expiryOf(req)
	if err != nil || asked.fits(req) != nil {
		return generate.Domain{Key: CardExpiry}, true
	}
	return generate.Domain{Key: fmt.Sprintf("%s %+v", CardExpiry, asked), Size: asked.dates, At: asked.at}, true
}
