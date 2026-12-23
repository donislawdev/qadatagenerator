// Package csvfault words what the standard parser found wrong with a file of
// comma separated values.
//
// Two readers of this project hand such a file to that parser: the one that
// reads a dataset to damage and the one that reads a table of results. Both are
// answered by the same three refusals, and the person holding the file needs
// the same words for them.
package csvfault

import (
	"encoding/csv"
	"errors"
	"strconv"
)

// Said is what the parser found, in words for somebody who has the file open in
// an editor: the line, the column and what is wrong there.
//
// The three refusals a reader with strict quotes can give are worded here.
// Anything else keeps the wording of the library, which still names the line.
func Said(refusal *csv.ParseError) string {
	at := "line " + strconv.Itoa(refusal.Line) + ", column " + strconv.Itoa(refusal.Column)
	switch {
	case errors.Is(refusal.Err, csv.ErrBareQuote):
		return at + " has a quotation mark inside a field that does not start with one. A " +
			"field holding a quotation mark has to be wrapped in quotation marks, with the " +
			"one inside written twice"
	case errors.Is(refusal.Err, csv.ErrQuote):
		return at + " has a quoted field that does not end where it should. A quotation mark " +
			"is missing there, or there is one too many"
	case errors.Is(refusal.Err, csv.ErrFieldCount):
		return "line " + strconv.Itoa(refusal.Line) + " has a different number of fields " +
			"from the header row"
	}
	return refusal.Error()
}
