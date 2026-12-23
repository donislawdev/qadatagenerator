package verifyreport_test

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/verifyreport"
	"github.com/donislawdev/qadatagenerator/internal/app/verify"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
)

// page is a JUnit file as a CI server reads it.
type page struct {
	Tests    int `xml:"tests,attr"`
	Failures int `xml:"failures,attr"`
	Errors   int `xml:"errors,attr"`
	Skipped  int `xml:"skipped,attr"`
	Suites   []struct {
		Name  string `xml:"name,attr"`
		Tests int    `xml:"tests,attr"`
		Cases []test `xml:"testcase"`
	} `xml:"testsuite"`
}

type test struct {
	Class   string `xml:"classname,attr"`
	Name    string `xml:"name,attr"`
	Failure *said  `xml:"failure"`
	Error   *said  `xml:"error"`
	Skipped *said  `xml:"skipped"`
}

type said struct {
	Type    string `xml:"type,attr"`
	Message string `xml:"message,attr"`
	Text    string `xml:",chardata"`
}

type script struct {
	Passed        bool `json:"passed"`
	Compared      int  `json:"compared"`
	NotApplied    int  `json:"not_applied"`
	NeverAnswered int  `json:"never_answered"`
	Findings      []struct {
		Kind, Confidence, Entity, Field, Mutator, Message string
		Row, Records                                      int
	} `json:"findings"`
	Unsettled []struct {
		Entity, Field, Mutator, Reason string
		Row                            int
	} `json:"unsettled"`
	Limits []string `json:"limits"`
}

func pageOf(t *testing.T, promised manifest.Manifest, report verify.Report) page {
	t.Helper()
	written, err := verifyreport.JUnit(promised, report)
	if err != nil {
		t.Fatal(err)
	}
	var read page
	if err := xml.Unmarshal(written, &read); err != nil {
		t.Fatalf("the page is not XML: %v\n%s", err, written)
	}
	return read
}

func scriptOf(t *testing.T, promised manifest.Manifest, report verify.Report) script {
	t.Helper()
	written, err := verifyreport.JSON(promised, report)
	if err != nil {
		t.Fatal(err)
	}
	var read script
	if err := json.Unmarshal(written, &read); err != nil {
		t.Fatalf("the report is not JSON: %v\n%s", err, written)
	}
	return read
}

func manifestOf(t *testing.T, tables []manifest.Entity, defects ...manifest.Defect) manifest.Manifest {
	t.Helper()
	rows, applied := 0, 0
	for _, table := range tables {
		rows += table.Rows
	}
	for _, defect := range defects {
		if defect.Applied {
			applied++
		}
	}
	made, problems := manifest.New("0.2", manifest.Run{GeneratedAt: "2026-12-23T00:00:00Z", Seed: "s",
		Locale: "pl-PL", CatalogVersion: "0.1", RowsTotal: rows, RowsMutated: min(applied, rows), Entities: tables}, defects)
	if len(problems) > 0 {
		t.Fatalf("the test built a manifest the model refuses: %v", problems)
	}
	return made
}

func damage(id int, entity string, row int, field string, mutator catalog.ID,
	expectation catalog.Expectation, confidence catalog.Confidence) manifest.Defect {
	return manifest.Defect{ID: fmt.Sprintf("d-%d", id), Mutator: mutator, Layer: catalog.Layer("L3"),
		Location: manifest.Location{Entity: entity, Row: row, Field: field}, Applied: true,
		ValueAfter: "sent", HasValueAfter: true, Expectation: expectation, Confidence: confidence,
		Rationale: "the check digit no longer agrees"}
}

func compared(t *testing.T, promised manifest.Manifest, rows ...response.Row) verify.Report {
	t.Helper()
	report, err := verify.Compare(promised, response.Record{SpecVersion: "0.3", HasRows: true, Rows: rows})
	if err != nil {
		t.Fatal(err)
	}
	return report
}

const offByOne = catalog.ID("L3.checksum.off_by_one")

// Every ending a case can have, each from an answer that leads to it, read back
// the way a CI server reads it.
func TestEveryEndingOfAnEntryIsACaseOfItsOwn(t *testing.T) {
	promised := manifestOf(t, []manifest.Entity{{Name: "customer", Rows: 7}},
		damage(1, "customer", 1, "pesel", offByOne, catalog.Rejection, catalog.Hard),
		damage(2, "customer", 2, "pesel", offByOne, catalog.Rejection, catalog.Hard),
		damage(3, "customer", 3, "pesel", offByOne, catalog.Rejection, catalog.Soft),
		damage(4, "customer", 4, "pesel", offByOne, catalog.Warning, catalog.Hard),
		damage(5, "customer", 5, "pesel", offByOne, catalog.Rejection, catalog.Hard),
		damage(6, "customer", 6, "pesel", offByOne, catalog.Rejection, catalog.Hard))
	report := compared(t, promised,
		response.Row{Number: 1, Verdict: response.Rejected},
		response.Row{Number: 2, Verdict: response.Accepted},
		response.Row{Number: 3, Verdict: response.Accepted},
		response.Row{Number: 4, Verdict: response.Accepted},
		response.Row{Number: 5, Verdict: response.Errored, Code: "500"},
		response.Row{Number: 7, Verdict: response.Accepted})
	read := pageOf(t, promised, report)

	if len(read.Suites) != 1 || read.Suites[0].Name != "customer" {
		t.Fatalf("a dataset of one table made %d suites", len(read.Suites))
	}
	got := map[string]string{}
	for _, held := range read.Suites[0].Cases {
		if held.Class != "qadg.customer" {
			t.Errorf("%s is in the class %q", held.Name, held.Class)
		}
		got[held.Name] = endingOf(held)
	}
	want := map[string]string{
		"every record was answered":                "error never_answered",
		"every answer takes or rejects the record": "error no_verdict",
		"undamaged records are accepted":           "passed",
		"row 1, pesel: L3.checksum.off_by_one":     "passed",
		"row 2, pesel: L3.checksum.off_by_one":     "failure wrongly_accepted",
		"row 3, pesel: L3.checksum.off_by_one":     "skipped",
		"row 4, pesel: L3.checksum.off_by_one":     "skipped",
		"row 5, pesel: L3.checksum.off_by_one":     "error no_verdict",
		"row 6, pesel: L3.checksum.off_by_one":     "error never_answered",
	}
	for name, ending := range want {
		if got[name] != ending {
			t.Errorf("%s ended as %q, want %q", name, got[name], ending)
		}
	}
	if len(got) != len(want) {
		t.Errorf("the page holds %d cases, want %d: %v", len(got), len(want), got)
	}
	if read.Failures != 1 || read.Errors != 4 || read.Skipped != 2 || read.Tests != 9 {
		t.Errorf("the page counts %d failures, %d errors and %d skipped of %d", read.Failures, read.Errors,
			read.Skipped, read.Tests)
	}
}

// endingOf is what became of a case, and refuses one whose reason one of the
// two readers would not show: GitLab reads the text and Jenkins the message.
func endingOf(held test) string {
	for word, ending := range map[string]*said{"failure": held.Failure, "error": held.Error, "skipped": held.Skipped} {
		if ending == nil {
			continue
		}
		if ending.Message == "" || ending.Text != ending.Message {
			return fmt.Sprintf("%s with the message %q and the text %q", word, ending.Message, ending.Text)
		}
		return strings.TrimSpace(word + " " + ending.Type)
	}
	return "passed"
}

// The three documents about one comparison say the same thing about it: the
// page is red, the JSON says it did not pass and qadg verify ends with the
// expectation code all together or not at all. Asked of six hundred datasets
// drawn from every verdict, expectation and confidence, over one table and
// over two, some with rows nobody answered for.
func TestEveryFormAgreesWithTheRunOnWhetherItPassed(t *testing.T) {
	// A fixed sequence, so that a failure can be run again.
	draw := rand.New(rand.NewPCG(7, 23))
	passed, failed := 0, 0
	for range 600 {
		promised, report := drawn(t, draw)
		read, told := pageOf(t, promised, report), scriptOf(t, promised, report)
		if red := read.Failures+read.Errors > 0; red != report.Failed() || told.Passed == report.Failed() {
			t.Fatalf("the run failed: %v, the page is red: %v, the JSON passed: %v\n%+v",
				report.Failed(), red, told.Passed, report.Findings)
		}
		if problem := mismatch(read, told, promised, report); problem != "" {
			t.Fatal(problem)
		}
		if report.Failed() {
			failed++
		} else {
			passed++
		}
	}
	if passed < 20 || failed < 20 {
		t.Errorf("%d datasets passed and %d failed, so one of the two was hardly asked about", passed, failed)
	}
}

// mismatch is the first count or name that does not hold, or nothing.
func mismatch(read page, told script, promised manifest.Manifest, report verify.Report) string {
	cases, problem := casesOf(read)
	if problem != "" {
		return problem
	}
	applied := 0
	for _, defect := range promised.Defects() {
		if defect.Applied {
			applied++
		}
	}
	if want := applied + 3*len(report.Entities); cases != want || read.Tests != want {
		return fmt.Sprintf("the page holds %d cases and counts %d, want %d", cases, read.Tests, want)
	}
	if told.Compared != applied || told.NotApplied != len(promised.Defects())-applied ||
		len(told.Findings) != len(report.Findings) || len(told.Unsettled) != len(report.Unsettled) {
		return fmt.Sprintf("the JSON does not count what the comparison found: %+v", told)
	}
	for _, found := range told.Findings {
		if found.Kind == "" || found.Entity == "" || found.Message == "" || (found.Row == 0) == (found.Records == 0) {
			return fmt.Sprintf("a finding a program cannot place: %+v", found)
		}
	}
	return ""
}

// casesOf is how many cases a page holds, with the first suite that counts
// itself wrong or the first name two cases share.
func casesOf(read page) (int, string) {
	names := map[string]bool{}
	for _, suite := range read.Suites {
		if suite.Tests != len(suite.Cases) {
			return 0, fmt.Sprintf("the suite %s counts %d cases and holds %d", suite.Name, suite.Tests, len(suite.Cases))
		}
		for _, held := range suite.Cases {
			name := held.Class + "/" + held.Name
			if names[name] {
				return 0, "two cases are called " + name
			}
			names[name] = true
		}
	}
	return len(names), ""
}

// drawn is a dataset with damage and an answer to it, both drawn at random.
// Half of the answers are what the manifest expects, so that a good share of
// the comparisons agree.
func drawn(t *testing.T, draw *rand.Rand) (manifest.Manifest, verify.Report) {
	t.Helper()
	tables := []manifest.Entity{{Name: "customer", Rows: 1 + draw.IntN(5)}, {Name: "order", Rows: 1 + draw.IntN(4)}}
	tables = tables[:1+draw.IntN(2)]
	honest := draw.IntN(2) == 0
	var defects []manifest.Defect
	var rows []response.Row
	for _, table := range tables {
		for row := 1; row <= table.Rows; row++ {
			carried := drawnDamage(draw, len(defects), table.Name, row)
			defects = append(defects, carried...)
			answer := response.Row{Entity: table.Name, Number: row, Verdict: drawnVerdict(draw, honest, carried)}
			if honest || draw.IntN(6) > 0 {
				rows = append(rows, answer)
			}
		}
	}
	promised := manifestOf(t, tables, defects...)
	return promised, compared(t, promised, rows...)
}

// drawnDamage is up to two defects of one row, one in five of them not carried
// out, numbered from the first given.
func drawnDamage(draw *rand.Rand, first int, entity string, row int) []manifest.Defect {
	var carried []manifest.Defect
	for field := range draw.IntN(3) {
		expectation := []catalog.Expectation{catalog.Rejection, catalog.Acceptance, catalog.Warning}[draw.IntN(3)]
		defect := damage(first+field, entity, row, fmt.Sprintf("field%d", field), offByOne,
			expectation, []catalog.Confidence{catalog.Hard, catalog.Soft}[draw.IntN(2)])
		if draw.IntN(5) == 0 {
			defect.Applied, defect.HasValueAfter, defect.ValueAfter = false, false, ""
			defect.FailureKind, defect.FailureReason = manifest.DeclinedByMutator, "the value is too short"
		}
		carried = append(carried, defect)
	}
	return carried
}

// drawnVerdict is what the application did with a row: what the damage on it
// asks for when the application is honest, and anything at all when it is not.
func drawnVerdict(draw *rand.Rand, honest bool, carried []manifest.Defect) response.Verdict {
	if !honest {
		return []response.Verdict{response.Accepted, response.Rejected, response.Errored}[draw.IntN(3)]
	}
	for _, defect := range carried {
		if defect.Applied && defect.Expectation == catalog.Rejection {
			return response.Rejected
		}
	}
	return response.Accepted
}

// Two entries that would share a name are told apart, because GitLab keeps the
// first case of a name and drops the rest. The second pair differs only in a
// character XML cannot carry, which the writer would have made one.
func TestNoCaseHidesBehindAnotherOfItsName(t *testing.T) {
	promised := manifestOf(t, []manifest.Entity{{Name: "customer", Rows: 2}},
		damage(1, "customer", 1, "pesel", offByOne, catalog.Rejection, catalog.Hard),
		damage(2, "customer", 1, "pesel", offByOne, catalog.Rejection, catalog.Hard),
		damage(3, "customer", 2, "na\x01me", offByOne, catalog.Rejection, catalog.Hard),
		damage(4, "customer", 2, "na\x02me", offByOne, catalog.Rejection, catalog.Hard))
	read := pageOf(t, promised, compared(t, promised,
		response.Row{Number: 1, Verdict: response.Rejected}, response.Row{Number: 2, Verdict: response.Rejected}))
	var names []string
	for _, held := range read.Suites[0].Cases {
		names = append(names, held.Name)
	}
	slices.Sort(names)
	if apart := slices.Compact(slices.Clone(names)); len(names) != 7 || len(apart) != 7 {
		t.Errorf("four entries and three cases about the table are called %q", names)
	}
}

// Every kind a comparison can report has a name for a program, and no two share
// one, so a kind added without a name fails here rather than in a pipeline.
func TestEveryKindHasANameOfItsOwn(t *testing.T) {
	names := map[string]verify.Kind{}
	for _, kind := range verify.Kinds() {
		name := kind.Name()
		if other, taken := names[name]; name == "" || taken {
			t.Errorf("%q is named %q, which %q has", kind, name, other)
		}
		if strings.Trim(name, "abcdefghijklmnopqrstuvwxyz_") != "" {
			t.Errorf("%q is named %q, want lower case letters and _", kind, name)
		}
		names[name] = kind
	}
	if verify.Kind("something nobody reports").Name() != "" {
		t.Error("a kind nobody reports has a name, so the check above cannot fail")
	}
}

// Records counted over two tables at once belong to neither, and neither table
// says that every one of its records was answered.
func TestRecordsCountedOverEveryTableAreInNone(t *testing.T) {
	older, problems := manifest.New("0.1", manifest.Run{GeneratedAt: "2026-12-23T00:00:00Z", Seed: "s", Locale: "pl-PL",
		CatalogVersion: "0.1", RowsTotal: 5, RowsMutated: 2}, []manifest.Defect{
		damage(1, "customer", 1, "pesel", offByOne, catalog.Rejection, catalog.Hard),
		damage(2, "order", 1, "pesel", offByOne, catalog.Rejection, catalog.Hard)})
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	read := pageOf(t, older, compared(t, older,
		response.Row{Entity: "customer", Number: 1, Verdict: response.Rejected},
		response.Row{Entity: "order", Number: 1, Verdict: response.Rejected}))
	var asked []string
	for _, suite := range read.Suites {
		for _, held := range suite.Cases {
			if held.Name == "every record was answered" {
				asked = append(asked, suite.Name+" "+endingOf(held))
			}
		}
	}
	if len(asked) != 1 || asked[0] != "dataset error never_answered" {
		t.Errorf("the records nobody answered for are said in %q", asked)
	}
}

// Whatever a column, a table or an answer is called, both forms can be read
// back. The names come out of somebody's file and the code and the message out
// of somebody's application.
func FuzzAnyNameCanBeReadBack(f *testing.F) {
	for _, seed := range []string{"pesel", "a<b>&\"'", "]]>", "\x00\x1b[31m", "\xff\xfe", "żółć\u2028", "a\nb", ""} {
		f.Add(seed, seed, seed)
	}
	f.Fuzz(func(t *testing.T, entity, field, code string) {
		if strings.TrimSpace(entity) == "" || strings.TrimSpace(field) == "" {
			t.Skip("the model of a manifest refuses a place without a name")
		}
		promised := manifestOf(t, []manifest.Entity{{Name: entity, Rows: 2}},
			damage(1, entity, 1, field, offByOne, catalog.Acceptance, catalog.Hard))
		report := compared(t, promised, response.Row{Number: 1, Verdict: response.Rejected, Code: code, Message: field},
			response.Row{Number: 2, Verdict: response.Errored, Code: code})
		read, told := pageOf(t, promised, report), scriptOf(t, promised, report)
		if read.Tests != 4 || read.Failures != 1 || read.Errors != 1 || told.Passed || len(told.Findings) != 2 {
			t.Errorf("one wrong rejection and one answer without a verdict read back as %+v and %+v", read, told)
		}
	})
}
