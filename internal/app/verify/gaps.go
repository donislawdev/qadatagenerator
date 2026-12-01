package verify

import (
	"sort"
	"strconv"
	"strings"
)

// Unanswered is the rows of one table that the response record answers for
// none of, so that whoever reads the report can go and look at them.
//
// # Why the rows are named and not only counted
//
// Until 2026-12-01 the report said how many records went missing and not which.
// A record skipped in the middle of a dataset, row 50 of 100 and undamaged, was
// then on no screen and in no line of the command line: the count said one
// thing was missing and nothing said where to look (UX-GUI-008 in the audit of
// 2026-11-25, DEC-350).
type Unanswered struct {
	// Entity is the table, named only when the dataset has several, as the
	// entity of a finding is.
	Entity string
	// Spans are the rows, in runs of consecutive numbers, from the lowest.
	Spans []Span
}

// Span is a run of consecutive row numbers, the first and the last included.
//
// Runs rather than numbers, because what goes missing is usually a run: a
// receiver stopping at a limit drops every record after it, and a dataset
// answered for none of its rows is one run from the first row to the last. Four
// hundred thousand numbers would say less than "rows 1-400000" does.
type Span struct{ From, To int }

// Rows is how many rows the run holds.
func (s Span) Rows() int { return s.To - s.From + 1 }

// String is the run as a sentence names it: one number, or the first and the
// last with a hyphen between them.
func (s Span) String() string {
	if s.From == s.To {
		return strconv.Itoa(s.From)
	}
	return strconv.Itoa(s.From) + "-" + strconv.Itoa(s.To)
}

// Shown is the first runs a surface names and how many rows the rest hold.
//
// One rule for both surfaces, which differ only in how many runs they have room
// for: the command line puts them in one sentence, the window in a card that
// scrolls. A pattern of every other row answered is half a dataset of runs, and
// no sentence of that length helps anybody find anything.
func Shown(spans []Span, most int) (shown []Span, moreRows int) {
	if most < 0 {
		most = 0
	}
	if len(spans) <= most {
		return spans, 0
	}
	for _, rest := range spans[most:] {
		moreRows += rest.Rows()
	}
	return spans[:most], moreRows
}

// gaps is every row from one to total that is not among the numbers answered,
// as runs.
//
// It walks the answered numbers rather than every row of the table, so that a
// table of millions answered but for one row costs the sort of what was
// answered and not a lookup per row. A number outside one to total cannot
// reach here, since such a row refuses the record, and is passed over all the
// same rather than trusted.
func gaps(total int, answered []int) []Span {
	sort.Ints(answered)
	var spans []Span
	next := 1
	for _, number := range answered {
		if number < next || number > total {
			continue
		}
		if number > next {
			spans = append(spans, Span{From: next, To: number - 1})
		}
		next = number + 1
	}
	if next <= total {
		spans = append(spans, Span{From: next, To: total})
	}
	return spans
}

// shownInSentence is how many runs the sentence of a shortfall names before it
// counts the rest. Five, because the sentence is one line of the command line
// and a few runs are enough to see the pattern, a tail cut off at a limit is
// one, and a scatter is never read run by run anyway.
const shownInSentence = 5

// Words are the words a list of rows is said with: the noun for one row and
// for several, the word before the last of a list, and the word after the
// count of rows it leaves out.
//
// The window says the list in its own language with the rule the command line
// says it with, and the rule is here once rather than in both.
type Words struct{ Row, Rows, And, More string }

// english is how the report itself says it, for the command line.
var english = Words{Row: "row", Rows: "rows", And: "and", More: "more"}

// Said names runs of rows, at most the number given: "row 50", "rows 61-90",
// "rows 3, 9 and 12-14", or "rows 3, 9, 12-14, 20, 25 and 40 more" when there
// are more runs than it names. Nothing for no runs.
func Said(spans []Span, most int, words Words) string {
	shown, more := Shown(spans, most)
	if len(shown) == 0 {
		return ""
	}
	if len(shown) == 1 && more == 0 && shown[0].Rows() == 1 {
		return words.Row + " " + shown[0].String()
	}
	named := make([]string, 0, len(shown)+1)
	for _, span := range shown {
		named = append(named, span.String())
	}
	if more > 0 {
		named = append(named, strconv.Itoa(more)+" "+words.More)
	}
	if len(named) == 1 {
		return words.Rows + " " + named[0]
	}
	last := len(named) - 1
	return words.Rows + " " + strings.Join(named[:last], ", ") + " " + words.And + " " + named[last]
}

// rowsSaid is the list as the sentence of a shortfall ends with it.
func rowsSaid(spans []Span) string { return Said(spans, shownInSentence, english) }
