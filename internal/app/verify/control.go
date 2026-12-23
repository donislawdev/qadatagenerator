package verify

import (
	"cmp"
	"slices"
	"strconv"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// The records nothing was damaged in are the control group of the dataset.
//
// # Why the comparison reads them at all
//
// A rejection shows that a damaged value was caught only when a sound record
// would have been taken. An application behind an expired token refuses every
// record it is sent, and measured on 2026-12-23 such a run ended with the exit
// code of success and the sentence that the application did what the manifest
// said, because every damaged record had indeed been refused (B-496). The
// undamaged records are the only ones that can tell those two apart.
//
// # Why one of them being refused does not fail the run and all of them does
//
// The manifest promises nothing about a record it did not damage. One of them
// refused may be a rule of the application this tool knows nothing about, or a
// row of somebody's own file that was wrong before anything touched it. All of
// them refused leaves no rejection in the table that means anything.

// Control is how many undamaged records of one table the application accepted
// and how many it rejected. Both are nought for a table with no undamaged
// record, or with none that got a verdict, and then nothing shows whether the
// application takes a good record at all.
type Control struct {
	Entity             string
	Accepted, Rejected int
}

// control is what became of the undamaged records of one table.
type control struct {
	accepted int
	rejected []response.Row
}

// addControl reports the undamaged records the application refused, table by
// table, and says so when there was none to hold the damaged ones against.
func (r *Report) addControl(damaged map[response.Place]damage, fromFile bool) {
	controls := map[string]*control{}
	for _, entity := range r.tables.names() {
		controls[entity] = &control{}
	}
	accepted, rejected, undamaged := 0, 0, 0
	for at, answer := range r.answers {
		switch answer.Verdict {
		case response.Accepted:
			accepted++
		case response.Rejected:
			rejected++
		case response.Errored:
			// Said by addErrors, and no evidence either way here.
			continue
		}
		if _, hurt := damaged[at]; hurt {
			continue
		}
		undamaged++
		controls[at.Entity].take(answer)
	}
	for _, entity := range r.tables.names() {
		held := controls[entity]
		r.Controls = append(r.Controls,
			Control{Entity: entity, Accepted: held.accepted, Rejected: len(held.rejected)})
		if finding := held.finding(r.nameOf(entity), fromFile); finding != nil {
			r.Findings = append(r.Findings, *finding)
		}
	}
	// Said only where it decides something. An application that took one record
	// of the dataset is not one that refuses everything.
	if undamaged == 0 && accepted == 0 && rejected > 0 {
		r.Limits = append(r.Limits, "every record the application answered for was rejected and every "+
			"one of them is damaged, so nothing here shows that it would take a good record. An "+
			"expired token or a wrong address looks the same. Send undamaged records as well")
	}
}

func (c *control) take(answer response.Row) {
	if answer.Verdict == response.Accepted {
		c.accepted++
		return
	}
	c.rejected = append(c.rejected, answer)
}

// finding is what the undamaged records of one table have to say, or nothing
// when the application took every one of them.
func (c *control) finding(entity string, fromFile bool) *Finding {
	if len(c.rejected) == 0 {
		return nil
	}
	which := rowsOf(c.rejected, entity) + " " + wereOf(len(c.rejected)) + " rejected" +
		answersSaid(c.rejected)
	if c.accepted == 0 {
		return &Finding{Kind: Blind, Entity: entity, Confidence: catalog.Hard,
			Records: len(c.rejected),
			Detail: "the application took none of them, so its rejections say nothing about the " +
				"damage: " + which + ". Check the address, the token and that the application takes " +
				"a record of this shape at all"}
	}
	why := ". Nothing in them was damaged"
	if fromFile {
		why += ", so they stand as they did in your file and may have been wrong there"
	}
	return &Finding{Kind: Refused, Entity: entity, Confidence: catalog.Soft,
		Records: len(c.rejected), Detail: which + why}
}

// rowsOf names records the way the sentence of a shortfall does, with their
// table when the dataset has several.
func rowsOf(rows []response.Row, entity string) string {
	numbers := make([]int, 0, len(rows))
	for _, row := range rows {
		numbers = append(numbers, row.Number)
	}
	said := rowsSaid(Spans(numbers))
	if entity != "" {
		said += " of " + entity
	}
	return said
}

func wereOf(count int) string {
	if count == 1 {
		return "was"
	}
	return "were"
}

// Spans is row numbers as runs of consecutive ones, from the lowest, with a
// number given twice counted once.
func Spans(numbers []int) []Span {
	sorted := slices.Clone(numbers)
	slices.Sort(sorted)
	var spans []Span
	for _, number := range sorted {
		last := len(spans) - 1
		switch {
		case last >= 0 && number == spans[last].To:
		case last >= 0 && number == spans[last].To+1:
			spans[last].To = number
		default:
			spans = append(spans, Span{From: number, To: number})
		}
	}
	return spans
}

// answersSaid is the code the application gave, how many records got the
// commonest one when they did not all get it, and nothing when it gave none.
func answersSaid(rows []response.Row) string {
	counts := map[string]int{}
	for _, row := range rows {
		if row.Code != "" {
			counts[row.Code]++
		}
	}
	codes := commonest(counts)
	if len(codes) == 0 {
		return ""
	}
	with := " with " + fault.Shorten(codes[0])
	if counts[codes[0]] == len(rows) {
		return with
	}
	return ", " + strconv.Itoa(counts[codes[0]]) + " of them" + with
}

// answersNamed is how many different answers without a verdict one table is
// reported with. The rest are one finding, because an application that puts an
// identifier of the request in its code gives a different one to every record.
const answersNamed = 5

// addErrors reports the records the application answered without a verdict, one
// finding for each answer it gave, table by table.
//
// Hard whatever the entries of those records expected, for the reason a record
// nobody answered for is: the dataset did not get its answer, and a run that
// called itself finished without one would be counting the gap as agreement.
func (r *Report) addErrors() {
	byTable := map[string]map[string][]response.Row{}
	for at, row := range r.answers {
		if row.Verdict != response.Errored {
			continue
		}
		if byTable[at.Entity] == nil {
			byTable[at.Entity] = map[string][]response.Row{}
		}
		byTable[at.Entity][row.Code] = append(byTable[at.Entity][row.Code], row)
	}
	for _, entity := range r.tables.names() {
		answers := byTable[entity]
		counts := map[string]int{}
		for code, rows := range answers {
			counts[code] = len(rows)
		}
		codes := commonest(counts)
		var rest []response.Row
		for at, code := range codes {
			if at >= answersNamed {
				rest = append(rest, answers[code]...)
				continue
			}
			r.addError(entity, answers[code], Unjudged(code))
		}
		if len(rest) > 0 {
			r.addError(entity, rest, "got "+strconv.Itoa(len(codes)-answersNamed)+" other answers")
		}
	}
}

func (r *Report) addError(entity string, rows []response.Row, got string) {
	r.Findings = append(r.Findings, Finding{Kind: Errored, Entity: r.nameOf(entity),
		Confidence: catalog.Hard, Records: len(rows),
		Detail: rowsOf(rows, r.nameOf(entity)) + " " + got})
}

// Unjudged is what came back in place of a verdict and what that usually means,
// written to follow the records that got it. The window reads one entry out with
// the same words the report uses for all of them.
func Unjudged(code string) string {
	said := "got " + answerCalled(code)
	if meaning := meaningOf(code); meaning != "" {
		said += ". " + meaning
	}
	return said
}

// nameOf is the table as a finding about the whole file names it, which is not
// at all in a dataset of one.
func (r *Report) nameOf(entity string) string {
	if !r.tables.several() {
		return ""
	}
	return entity
}

// commonest is the keys of a count, the largest first and then by name, so that
// one record always makes one report.
func commonest(counts map[string]int) []string {
	all := make([]string, 0, len(counts))
	for key := range counts {
		all = append(all, key)
	}
	slices.SortFunc(all, func(left, right string) int {
		return cmp.Or(cmp.Compare(counts[right], counts[left]), cmp.Compare(left, right))
	})
	return all
}

// answerCalled is an answer without a verdict, in a sentence.
func answerCalled(code string) string {
	switch code {
	case "":
		return "an answer without a code"
	case response.NoAnswer:
		return "no answer"
	}
	return fault.Shorten(code)
}

// httpMeanings is what the answers people meet most say about a request rather
// than about the record in it, and what to do about each.
var httpMeanings = map[int]string{
	401: "The application did not let the request in, so it never judged the data. Check the token",
	403: "The application did not let the request in, so it never judged the data. Check the token",
	404: "There is nothing at that address, so nothing judged the data. Check the address",
	405: "The address does not take this kind of request. Check the address and the method",
	409: "This usually means the record is already there. The same seed gives the same values, so " +
		"clear what the last run left or generate with another seed",
	429: "The application asked for fewer requests. Send them more slowly",
}

// meaningOf explains an HTTP status, and says nothing about a code of the
// application's own.
func meaningOf(code string) string {
	if code == response.NoAnswer {
		return "The request was sent and nothing came back. Check that the application is running"
	}
	status, err := strconv.Atoi(code)
	if err != nil {
		return ""
	}
	if known, listed := httpMeanings[status]; listed {
		return known
	}
	switch {
	case status >= 300 && status < 400:
		return "The application sent the request somewhere else, often to a page for signing in"
	case status >= 500 && status < 600:
		return "The application failed instead of taking or rejecting what it was sent"
	}
	return ""
}
