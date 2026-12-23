package verifyreport

import (
	"encoding/xml"
	"strconv"
	"strings"
	"unicode"

	"github.com/donislawdev/qadatagenerator/internal/app/verify"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
)

// The JUnit form: one suite for each table, one case for each damage that was
// applied, and three cases about the table as a whole.
//
// # Why the text stands twice
//
// The readers differ. GitLab shows what an element holds and never its message
// attribute, and Jenkins shows the message and puts the rest behind a click
// (their parsers, read on 2026-12-23: lib/gitlab/ci/parsers/test/junit.rb and
// CaseResult.java of the junit plugin). So the sentence is in both places.
//
// # Why no two cases share a name
//
// GitLab keeps the first of two cases with one name and drops the others, so a
// failure behind an agreement of the same name would never be shown.
//
// # What fails a case
//
// A case is a failure or an error exactly where qadg verify ends with the
// expectation code, so a page of results and the job beside it never disagree.
// A soft disagreement and an entry that could not be judged are skipped with
// their reason: both have to be seen, and neither may turn a build red.
//
// Damage the manifest lists as not applied has no case. Nothing was sent for
// it, so there is nothing an application could pass or fail.

type suites struct {
	XMLName xml.Name `xml:"testsuites"`
	Name    string   `xml:"name,attr"`
	counts
	Suites []*suite `xml:"testsuite"`
}

type suite struct {
	Name string `xml:"name,attr"`
	counts
	Cases []testcase `xml:"testcase"`

	named map[string]int
}

// counts are the totals a suite carries. Time is nought because nothing here
// was timed: the application was exercised by somebody else, earlier.
type counts struct {
	Tests    int    `xml:"tests,attr"`
	Failures int    `xml:"failures,attr"`
	Errors   int    `xml:"errors,attr"`
	Skipped  int    `xml:"skipped,attr"`
	Time     string `xml:"time,attr"`
}

type testcase struct {
	Class   string  `xml:"classname,attr"`
	Name    string  `xml:"name,attr"`
	Time    string  `xml:"time,attr"`
	Failure *ending `xml:"failure"`
	Error   *ending `xml:"error"`
	Skipped *ending `xml:"skipped"`
}

// ending is what became of a case that did not pass.
type ending struct {
	Type    string `xml:"type,attr,omitempty"`
	Message string `xml:"message,attr"`
	Text    string `xml:",chardata"`
}

// The names of the cases about a whole table. They are the same in every
// report, so a CI server comparing two runs compares the same cases.
const (
	caseAnswered  = "every record was answered"
	caseVerdict   = "every answer takes or rejects the record"
	caseUndamaged = "undamaged records are accepted"
)

const (
	noTime = "0"
	// wholeDataset is the suite of what no table can be named for.
	wholeDataset = "dataset"
	// classPrefix keeps the tables apart from the tests of whoever collects the
	// report. Jenkins reads what stands before the last dot as a package.
	classPrefix = "qadg."
)

// JUnit is the report as JUnit XML.
func JUnit(promised manifest.Manifest, report verify.Report) ([]byte, error) {
	made := &junit{report: report, at: map[string]*suite{}}
	for _, table := range report.Entities {
		made.wholeTable(table)
	}
	made.namelessFindings()
	entries := report.ByEntry()
	for _, defect := range promised.Defects() {
		if defect.Applied {
			made.entry(defect, entries.Of(defect))
		}
	}

	document := suites{Name: "qadg verify", Suites: made.suites}
	document.Time = noTime
	for _, table := range made.suites {
		document.add(table.counts)
	}
	written, err := xml.MarshalIndent(document, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(append([]byte(xml.Header), written...), '\n'), nil
}

// junit is a report being written.
type junit struct {
	report verify.Report
	suites []*suite
	at     map[string]*suite
}

// suiteOf is the suite of one table, made the first time it is asked for.
func (j *junit) suiteOf(table string) *suite {
	if held, known := j.at[table]; known {
		return held
	}
	name := table
	if name == "" {
		name = wholeDataset
	}
	made := &suite{Name: clean(name), counts: counts{Time: noTime}, named: map[string]int{}}
	j.at[table] = made
	j.suites = append(j.suites, made)
	return made
}

// wholeTable adds the three cases about one table.
func (j *junit) wholeTable(table string) {
	into := j.suiteOf(table)
	if !j.countedTogether() {
		into.add(caseAnswered, broken(j.about(table, verify.Missing)))
	}
	into.add(caseVerdict, broken(j.about(table, verify.Errored)))
	into.add(caseUndamaged, j.undamaged(table))
}

// undamaged is what became of the case about the records nothing was done to.
func (j *junit) undamaged(table string) testcase {
	if found := j.about(table, verify.Blind); len(found) > 0 {
		return disagreed(found[0])
	}
	if found := j.about(table, verify.Refused); len(found) > 0 {
		return disagreed(found[0])
	}
	for _, held := range j.report.Controls {
		if held.Entity == table && held.Accepted == 0 {
			return skipped("no undamaged record was taken or rejected, so nothing here shows that the " +
				"application takes a good record")
		}
	}
	return testcase{}
}

// about is the findings of one kind that are about a table and not about an
// entry in it.
func (j *junit) about(table string, kind verify.Kind) []verify.Finding {
	var found []verify.Finding
	for _, finding := range j.report.Findings {
		if finding.Row == 0 && finding.Kind == kind && tableOf(j.report, finding.Entity) == table {
			found = append(found, finding)
		}
	}
	return found
}

// countedTogether reports whether the records that went missing were counted
// over several tables at once, because the manifest does not say how many each
// of them had.
func (j *junit) countedTogether() bool {
	return len(j.report.Entities) > 1 && len(j.about("", verify.Missing)) > 0
}

// namelessFindings adds the one case that belongs to no table.
func (j *junit) namelessFindings() {
	if j.countedTogether() {
		j.suiteOf("").add(caseAnswered, broken(j.about("", verify.Missing)))
	}
}

// entry adds the case of one damage.
func (j *junit) entry(defect manifest.Defect, outcome verify.Outcome) {
	where := defect.Location
	name := "row " + strconv.Itoa(where.Row)
	if where.Field != "" {
		name += ", " + where.Field
	}
	j.suiteOf(tableOf(j.report, where.Entity)).add(name+": "+string(defect.Mutator), ended(outcome))
}

// ended is a case holding what became of one entry.
func ended(outcome verify.Outcome) testcase {
	switch {
	case !outcome.Answered:
		return errored(verify.Missing, "the response record says nothing about this record")
	case outcome.Answer.Verdict == response.Errored:
		return errored(verify.Errored, "the record "+verify.Unjudged(outcome.Answer.Code))
	case outcome.Finding != nil:
		return disagreed(*outcome.Finding)
	case outcome.Open != nil:
		return skipped("not settled: " + outcome.Open.Reason)
	}
	return testcase{}
}

func disagreed(finding verify.Finding) testcase {
	if !finding.Hard() {
		return skipped(finding.Said() + ". The right answer depends on the rules of the application, so " +
			"this does not fail the run")
	}
	return testcase{Failure: &ending{Type: finding.Kind.Name(), Message: finding.Said(), Text: finding.Said()}}
}

// broken is the case of findings that say the dataset did not get its answers,
// or a passed case when there are none.
func broken(found []verify.Finding) testcase {
	if len(found) == 0 {
		return testcase{}
	}
	said := make([]string, 0, len(found))
	for _, finding := range found {
		said = append(said, finding.Said())
	}
	return errored(found[0].Kind, strings.Join(said, "\n"))
}

func errored(kind verify.Kind, said string) testcase {
	return testcase{Error: &ending{Type: kind.Name(), Message: said, Text: said}}
}

func skipped(why string) testcase {
	return testcase{Skipped: &ending{Message: why, Text: why}}
}

// add puts one case in the suite under a name no other case in it has.
func (s *suite) add(name string, held testcase) {
	name = clean(name)
	s.named[name]++
	if again := s.named[name]; again > 1 {
		name += " (" + strconv.Itoa(again) + ")"
	}
	held.Class, held.Name, held.Time = classPrefix+s.Name, name, noTime
	s.Cases = append(s.Cases, held)
	s.Tests++
	switch {
	case held.Failure != nil:
		s.Failures++
	case held.Error != nil:
		s.Errors++
	case held.Skipped != nil:
		s.Skipped++
	}
}

func (c *counts) add(more counts) {
	c.Tests += more.Tests
	c.Failures += more.Failures
	c.Errors += more.Errors
	c.Skipped += more.Skipped
}

// clean is a name with everything a line of text cannot show replaced. The
// names come from a recipe or from the header of somebody's file. XML has no
// way to write most control characters, and the writer would replace them after
// two names had been told apart by them.
func clean(name string) string {
	return strings.Map(func(symbol rune) rune {
		if unicode.IsControl(symbol) {
			return unicode.ReplacementChar
		}
		return symbol
	}, name)
}
