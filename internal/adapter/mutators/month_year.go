package mutators

import (
	"fmt"
	"strconv"
)

// century is what the two digits of a year on a payment card leave out.
const century = 2000

// monthYear is a date written without a day, the way a payment card shows the
// one it expires in, kept as it was written so that damage to one part leaves
// the rest alone.
type monthYear struct {
	month, between, year string
}

// monthYearOf reads a date such as 03/31, 03-31 or 03/2031, and says whether the
// value is one.
//
// Other ways of writing it are left alone rather than guessed at. 0331 is a
// month and a year or a day and a month, and nothing in the value says which.
func monthYearOf(value string) (monthYear, bool) {
	const month, short, long = 2, 5, 7
	if len(value) != short && len(value) != long {
		return monthYear{}, false
	}
	read := monthYear{month: value[:month], between: value[month : month+1], year: value[month+1:]}
	if read.between != "/" && read.between != "-" {
		return monthYear{}, false
	}
	if !digitsOnly(read.month) || !digitsOnly(read.year) || read.month < "01" || read.month > "12" {
		return monthYear{}, false
	}
	return read, true
}

// String writes the date back the way it was read.
func (d monthYear) String() string { return d.month + d.between + d.year }

// fullYear is the year with its century.
func (d monthYear) fullYear() int {
	year, err := strconv.Atoi(d.year)
	if err != nil {
		return 0
	}
	if len(d.year) == len("31") {
		return century + year
	}
	return year
}

// in is the same date moved to another year, written with as many digits.
func (d monthYear) in(year int) monthYear {
	if len(d.year) == len("31") {
		d.year = fmt.Sprintf("%02d", year%100)
		return d
	}
	d.year = fmt.Sprintf("%04d", year)
	return d
}

// digitsOnly reports whether a text is digits of ASCII and nothing else.
func digitsOnly(text string) bool {
	for at := range len(text) {
		if !isDigit(text[at]) {
			return false
		}
	}
	return text != ""
}
