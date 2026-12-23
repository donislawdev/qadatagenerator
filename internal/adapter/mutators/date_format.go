package mutators

import (
	"github.com/donislawdev/qadatagenerator/internal/domain/dateform"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
)

// dated is a value of a column of dates or times, taken apart by the format it
// is written in.
type dated struct {
	pattern dateform.Pattern
	reading dateform.Reading
	// rest is what follows the date where only the date was read, such as
	// T10:15:00 after a day.
	rest string
}

// guessed are the forms a value is tried in when nothing says how its column is
// written, which is a file somebody brings and a list a recipe wrote itself.
//
// They are the ones no other reading competes with. 0331 is a month and a year
// or a day and a month, and nothing in the value says which.
var guessed = []struct {
	text string
	kind dateform.Kind
	// begins says that something may follow, a time after a T or a space.
	begins bool
}{
	{"MM/YY", dateform.Date, false}, {"MM-YY", dateform.Date, false},
	{"MM/YYYY", dateform.Date, false}, {"MM-YYYY", dateform.Date, false},
	{"HH:mm", dateform.Time, false}, {"HH:mm:ss", dateform.Time, false},
	{"YYYY-MM-DD", dateform.Date, true},
}

// datedOf reads a value as a real date or time, by the format its column has or
// by the first guess that takes it.
func datedOf(target mutator.Target) (dated, bool) {
	if format := target.Field.DateFormat; format != "" {
		return readAs(target.Value, format, kindOfColumn(target.Field.Type), false)
	}
	for _, guess := range guessed {
		if read, is := readAs(target.Value, guess.text, guess.kind, guess.begins); is {
			return read, true
		}
	}
	return dated{}, false
}

// readAs reads a value by one format, the whole of it or only its beginning.
func readAs(value, format string, kind dateform.Kind, begins bool) (dated, bool) {
	pattern, err := dateform.Read(format, kind)
	if err != nil {
		return dated{}, false
	}
	written, rest := value, ""
	if begins && len(value) > len(format) && (value[len(format)] == 'T' || value[len(format)] == ' ') {
		written, rest = value[:len(format)], value[len(format):]
	}
	reading, is := pattern.ReadValue(written)
	return dated{pattern: pattern, reading: reading, rest: rest}, is
}

// kindOfColumn is what a column of a type holds. The expiry date of a payment
// card stands in a column of text and is a date.
func kindOfColumn(fieldType string) dateform.Kind {
	switch fieldType {
	case string(dateform.Time):
		return dateform.Time
	case string(dateform.DateTime):
		return dateform.DateTime
	}
	return dateform.Date
}

// notADate is the refusal of a value that is no date in a form this build
// reads, which is also what a date that never existed gets.
func notADate(target mutator.Target) mutator.Outcome {
	if format := target.Field.DateFormat; format != "" {
		return mutator.Unfit("the value is not a real date or time written as " + format +
			", which is how this column is written, so its date cannot be damaged")
	}
	return mutator.Unfit("the value is not a real date written as 2025-02-28, 03/31 or 03/2031 or a time " +
		"written as 14:05 or 14:05:09, which are the forms this build reads where nothing says how a column " +
		"is written, so its date cannot be damaged")
}
