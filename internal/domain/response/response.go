// Package response is what the application under test did with a dataset.
//
// # The one file this project reads rather than writes
//
// Everything else here is ours: we write it, and a model refuses a shape that
// would lie. This one arrives from outside, produced by somebody's import loop
// or by a query run after their test. So the rules here are not about keeping
// ourselves honest, they are about refusing an input that cannot support the
// comparison it is offered for, and saying which part of it was missing.
//
// # Why the unit is a row
//
// A row can carry several defects. An application does not react to a defect,
// it reacts to a record, and asking which of three defects caused a rejection
// is a question nobody can answer, including the application. Recorded as
// DEC-166 with what was rejected.
package response

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// Verdict is what the application did with one row.
//
// "Did not react" is not a verdict, because an application that never saw a row
// has nothing to say about it: that case is carried by the row being absent,
// which is what a receiver silently dropping everything past a limit actually
// produces.
//
// # Why there is a third value
//
// An application can answer a request without judging the record in it: it is
// not signed in, there is nothing at that address, it failed. Written down as
// a rejection, such an answer passes for validation that works, and a run
// behind an expired token ended as a full agreement (B-496). Left out, the row
// reads as one the application never saw. Neither is what happened.
type Verdict string

const (
	Accepted Verdict = "accepted"
	Rejected Verdict = "rejected"
	// Errored is an answer that is neither, from version 0.3 of the format.
	Errored Verdict = "error"
)

// NoAnswer is the code of a request nothing came back from, which is how curl
// writes the status of one.
const NoAnswer = "000"

// verdicts is the closed set written out for a refusal.
var verdicts = []string{string(Accepted), string(Rejected), string(Errored)}

// known reports whether this is a verdict of the format.
func (v Verdict) known() bool { return slices.Contains(verdicts, string(v)) }

// Row is what happened to one record.
type Row struct {
	// Entity is the table the record belongs to, as the producer wrote it, and
	// empty when they did not say. Empty means the only entity of the dataset,
	// and whether the dataset has only one is a question for the manifest,
	// which this model does not hold.
	Entity string
	// Row is the record, counting the first one after the header as one.
	Number  int
	Verdict Verdict
	// Code and Message are the application's own, kept as it wrote them.
	Code    string
	Message string
	// Stored is what the application holds now, by column, and HasStored says
	// whether the producer answered that question at all.
	//
	// 🔴 The pair, rather than an empty map meaning no, because the two are
	// different answers and the difference is the whole reason this member
	// exists. A producer that read nothing back has not told us the row is
	// unchanged, and treating silence as agreement is what this file is for.
	Stored    map[string]Held
	HasStored bool
	// Warnings and HasWarnings are the same pair for anything the application
	// said without refusing the row.
	Warnings    []string
	HasWarnings bool
	// Request is whatever the producer calls the request the record was sent in,
	// and empty when it did not say. Rows with the same one were sent together,
	// so the application gave all of them one answer.
	Request string
}

// Record is one run of a dataset through an application.
type Record struct {
	SpecVersion string
	// RowsTotal is what the producer believes it sent, and HasRowsTotal says
	// whether it claimed anything. It is a cross check rather than a source:
	// the manifest knows how many rows there were.
	RowsTotal    int
	HasRowsTotal bool
	// Rows is every row the application reacted to, and HasRows says whether
	// the producer wrote the list at all, which only matters when it holds
	// nothing.
	//
	// 🔴 The pair for the reason Stored has one. An empty list says that the
	// application reacted to none of the rows it was sent, which is every row
	// going missing, and for a dataset of no rows it is the only true answer
	// there is. A list left out says nothing, and until 2026-11-03 the two were
	// one refusal, so a dataset of no rows could not be compared at all (B-338,
	// DEC-271).
	Rows    []Row
	HasRows bool
	// Originals are the answers to damaged records sent once more as they were
	// before the damage. They stand apart from Rows because they are about
	// other records: the dataset holds the damaged one.
	Originals []Row
	// ByStatus says the verdicts were read off HTTP statuses, so another Reading
	// of the same file can give other ones.
	ByStatus bool
	// Unread is what the producer wrote that this build does not read, by name.
	// A table of results often carries more than the answers, the dataset itself
	// for one, and passing over a column without a word would leave its producer
	// believing it was compared.
	Unread []string
}

// Problems is everything wrong with a record, all of it at once.
//
// All of it at once rather than the first, because whoever produced this file
// is going to run the tool again after fixing what it named, and a reader that
// stops at the first fault turns one mistake into as many runs as there are
// mistakes.
func (r Record) Problems() []string {
	var problems []string
	if strings.TrimSpace(r.SpecVersion) == "" {
		problems = append(problems, "the record does not say which version of the format it is "+
			"written to, so nothing can tell it from a later one")
	}
	if !r.HasRows && len(r.Rows) == 0 {
		problems = append(problems, "the record carries no list of rows, and the format asks for "+
			"one. A run where the application reacted to nothing is written as an empty list, so "+
			"that leaving the list out is never read as every row going missing")
	}
	// Grouped by reason since 2026-11-03 (B-339), the way the rows the manifest
	// cannot place already were. The likely mistake repeats on every row, and a
	// record of four hundred thousand rows answering each one twice was four
	// hundred thousand sentences in one message.
	grouped := fault.Grouped{}
	unnumbered := map[int]int{}
	for _, sent := range []struct {
		rows []Row
		as   string
	}{{r.Rows, ""}, {r.Originals, "sent as original "}} {
		seen := map[Place]bool{}
		for _, row := range sent.rows {
			row.problems(sent.as, seen, grouped, unnumbered)
		}
		answersDiffer(sent.rows, grouped)
	}
	problems = append(problems, grouped.Said()...)
	problems = append(problems, belowOne(unnumbered)...)
	sort.Strings(problems)
	return problems
}

// answersDiffer finds rows said to be sent in one request and given different
// verdicts. One of the two is not what happened, and the comparison would have
// to pick.
func answersDiffer(rows []Row, grouped fault.Grouped) {
	given := map[string]Verdict{}
	for _, row := range rows {
		if row.Request == "" {
			continue
		}
		first, known := given[row.Request]
		if !known {
			given[row.Request] = row.Verdict
			continue
		}
		if first != row.Verdict {
			const why = " another verdict than a row sent in the same request, and one request gets one answer"
			grouped.Add(fault.Reason{One: "has" + why, Many: "have" + why}, row.Number)
		}
	}
}

// belowOne says once for each number below one how many rows carried it.
//
// Apart from the grouped reasons because such a row has no number a reader
// could look for, and a reason names rows by their numbers.
func belowOne(unnumbered map[int]int) []string {
	said := make([]string, 0, len(unnumbered))
	for number, rows := range unnumbered {
		lead := "a row is numbered " + strconv.Itoa(number)
		if rows > 1 {
			lead = strconv.Itoa(rows) + " rows are numbered " + strconv.Itoa(number)
		}
		said = append(said, lead+", and rows count from one because the header is not a record")
	}
	return said
}

// Place is a record as the producer named it: an entity, or none, and a row.
type Place struct {
	Entity string
	Number int
}

// Place is where the producer said this row is.
func (row Row) Place() Place { return Place{Entity: row.Entity, Number: row.Number} }

// Name is the row as a reader finds it in a sentence: its number, and the
// entity when the producer named one.
func (p Place) Name() string {
	if p.Entity == "" {
		return "row " + strconv.Itoa(p.Number)
	}
	return "row " + strconv.Itoa(p.Number) + " of " + p.Entity
}

// problems records everything wrong with one row, grouped with the rows that
// are wrong the same way, and counts the rows numbered below one by number. as
// is what a sentence adds about how the rows were sent.
func (row Row) problems(as string, seen map[Place]bool, grouped fault.Grouped, unnumbered map[int]int) {
	of := as
	if row.Entity != "" {
		of = "of " + row.Entity + " " + as
	}
	switch {
	case row.Number < 1:
		unnumbered[row.Number]++
	case seen[row.Place()]:
		// 🔴 Two verdicts about one row is the one fault a reader cannot work
		// around by choosing, because choosing is what would make the answer
		// depend on the order of somebody else's file.
		//
		// The same number under two entities is two rows, which is what a
		// dataset of two tables has. A row named once with its entity and once
		// without it is a question for the manifest, which knows whether the
		// dataset has one entity or several, so it is asked where the two are
		// put side by side.
		twice := fault.Reason{
			One:  of + "is answered twice, and the two answers cannot both be what happened",
			Many: of + "are each answered twice, and two answers about one row cannot both be what happened",
		}
		// Once per record, and grouping is what keeps it once. A number
		// repeated without an entity is most likely a producer of two tables
		// numbering each from one, which is right, and naming neither, which is
		// not. Measured on 2026-10-27: that record met this sentence before
		// anything could say the entity was missing, because the manifest that
		// knows there are two tables is not read here.
		if row.Entity == "" {
			twice.One += ". Rows of different entities each name their entity"
			twice.Many += ". Rows of different entities each name their entity"
		}
		grouped.Add(twice, row.Number)
	default:
		seen[row.Place()] = true
	}
	if !row.Verdict.known() {
		claimed := fmt.Sprintf("the verdict %q, and a row can have one of %s",
			fault.Shorten(string(row.Verdict)), fault.Listed(verdicts))
		verdict := fault.Reason{One: of + "has " + claimed, Many: of + "have " + claimed}
		// A row below one has no number for the group to lead with, so its
		// sentence has to stand on its own words.
		if row.Number < 1 {
			alone := fmt.Sprintf("a row numbered %d %s", row.Number, verdict.One)
			verdict = fault.Reason{One: alone, Many: alone}
		}
		grouped.Add(verdict, row.Number)
	}
}

// Marked reports whether the application said anything about a row without
// refusing it, and whether the producer answered that question.
func (row Row) Marked() (marked, known bool) {
	if !row.HasWarnings {
		return false, false
	}
	return len(row.Warnings) > 0, true
}

// Changed reports whether a field holds something other than what was sent,
// and whether the producer answered that question.
//
// A field the producer did not mention is not a field that survived. It is a
// field nobody looked at, and the difference is the measured one: a database
// taking a row, turning text into zero and cutting a string to the column
// width reports no error at all.
func (row Row) Changed(field, sent string) (changed, known bool) {
	if !row.HasStored {
		return false, false
	}
	held, mentioned := row.Stored[field]
	if !mentioned {
		return false, false
	}
	return !held.is(sent), true
}
