package verify_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/app/verify"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
)

// answers is one answer with the same verdict and code for each row given.
func answers(verdict response.Verdict, code string, rows ...int) []response.Row {
	made := make([]response.Row, 0, len(rows))
	for _, row := range rows {
		made = append(made, response.Row{Number: row, Verdict: verdict, Code: code})
	}
	return made
}

// only is the one finding of a kind, and nothing when the report has none or
// several.
func only(report verify.Report, kind verify.Kind) (verify.Finding, bool) {
	var found []verify.Finding
	for _, finding := range report.Findings {
		if finding.Kind == kind {
			found = append(found, finding)
		}
	}
	if len(found) != 1 {
		return verify.Finding{}, false
	}
	return found[0], true
}

// 🔴 An application that rejects every record has shown nothing about the
// damaged ones, and until 2026-12-23 such a run ended as a full agreement: every
// damaged record had been rejected, and nobody looked at the others (B-496).
//
// The last case is the canary. One undamaged record taken is what a working
// application looks like, and a check that fails it fails everybody.
func TestAnApplicationRejectingEverythingDoesNotAgreeWithTheManifest(t *testing.T) {
	dataset := promised(t, 4, damage(1, catalog.Rejection, catalog.Hard))
	for _, given := range []struct {
		what   string
		rows   []response.Row
		kind   verify.Kind
		failed bool
		says   []string
	}{
		{"every record rejected", answers(response.Rejected, "401", 1, 2, 3, 4), verify.Blind, true,
			[]string{"took none of them", "rows 2-4 were rejected with 401", "Check the address, the token"}},
		{"one undamaged record rejected", append(answers(response.Rejected, "E9", 1, 3),
			answers(response.Accepted, "", 2, 4)...), verify.Refused, false,
			[]string{"row 3 was rejected with E9", "Nothing in them was damaged"}},
		{"every undamaged record taken", append(answers(response.Rejected, "E9", 1),
			answers(response.Accepted, "", 2, 3, 4)...), "", false, nil},
	} {
		t.Run(given.what, func(t *testing.T) {
			report := compare(t, dataset, answered(given.rows...))
			if report.Failed() != given.failed {
				t.Errorf("failed %t, want %t: %+v", report.Failed(), given.failed, report.Findings)
			}
			if given.kind != "" {
				saysOfTheWholeFile(t, report, given.kind, given.says)
			} else if len(report.Findings) != 0 {
				t.Errorf("a clean run found %+v", report.Findings)
			}
		})
	}
}

// saysOfTheWholeFile requires one finding of the kind given and no other, about
// no row in particular, in a sentence with the words given.
func saysOfTheWholeFile(t *testing.T, report verify.Report, kind verify.Kind, says []string) {
	t.Helper()
	finding, one := only(report, kind)
	if !one || len(report.Findings) != 1 || finding.Row != 0 {
		t.Fatalf("want one finding of kind %q about the whole file, got %+v", kind, report.Findings)
	}
	for _, words := range says {
		if !strings.Contains(finding.Detail, words) {
			t.Errorf("the detail is %q and should say %q", finding.Detail, words)
		}
	}
}

// Rejected records of a file somebody handed over may have been wrong in it,
// and the report says so, while a file this tool made has no such excuse.
func TestARejectedRecordOfSomebodysOwnFileMayHaveBeenWrongThere(t *testing.T) {
	for source, said := range map[string]bool{"contacts.csv": true, "": false} {
		made, problems := manifest.New("0.2", manifest.Run{GeneratedAt: "2026-12-23T00:00:00Z", Seed: "s",
			Locale: "pl-PL", CatalogVersion: "0.1", Source: source, RowsTotal: 3, RowsMutated: 1,
			Entities: []manifest.Entity{{Name: "customer", Rows: 3}}},
			[]manifest.Defect{damage(1, catalog.Rejection, catalog.Hard)})
		if len(problems) > 0 {
			t.Fatal(problems)
		}
		finding, one := only(compare(t, made, answered(append(answers(response.Rejected, "", 1, 2),
			answers(response.Accepted, "", 3)...)...)), verify.Refused)
		if !one || strings.Contains(finding.Detail, "in your file") != said {
			t.Errorf("with the source %q the detail is %q, want the file blamed %t", source, finding.Detail, said)
		}
	}
}

// With every answered record damaged and rejected there is nothing to hold the
// rejections against, and the report says that rather than nothing.
func TestARunWithoutAnUndamagedRecordSaysWhatItCannotShow(t *testing.T) {
	dataset := promised(t, 2, damage(1, catalog.Rejection, catalog.Hard), damage(2, catalog.Rejection, catalog.Soft))
	const said = "nothing here shows that it would take a good record"
	for _, given := range []struct {
		what string
		rows []response.Row
		want bool
	}{
		{"both rejected", answers(response.Rejected, "", 1, 2), true},
		{"one taken", append(answers(response.Rejected, "", 1), answers(response.Accepted, "", 2)...), false},
	} {
		report := compare(t, dataset, answered(given.rows...))
		if got := strings.Contains(strings.Join(report.Limits, ". "), said); got != given.want {
			t.Errorf("%s: said %t, want %t: %v", given.what, got, given.want, report.Limits)
		}
	}
}

// 🔴 A record rejected for one damage says nothing about another damage in it
// that should have been taken (B-497). An application doing exactly what the
// manifest said was reported with 55 errors and 1081 warnings on 2026-12-23.
//
// The canary is the same entry alone in its record, where the rejection is
// about it and is reported.
func TestDamageThatShouldBeTakenIsNotJudgedByARejectionOfAnother(t *testing.T) {
	taken := func(row int, expectation catalog.Expectation) manifest.Defect {
		made := damage(row, expectation, catalog.Hard)
		made.ID += "-name"
		made.Location.Field = "name"
		return made
	}
	for _, expectation := range []catalog.Expectation{catalog.Acceptance, catalog.Warning} {
		together := compare(t, promised(t, 2, damage(1, catalog.Rejection, catalog.Hard), taken(1, expectation)),
			answered(append(answers(response.Rejected, "422", 1), answers(response.Accepted, "", 2)...)...))
		if len(together.Findings) != 0 || len(together.Unsettled) != 1 || together.Unsettled[0].Field != "name" {
			t.Errorf("%s beside a rejection found %+v and left open %+v", expectation, together.Findings, together.Unsettled)
		}
		alone := compare(t, promised(t, 2, taken(1, expectation)),
			answered(append(answers(response.Rejected, "422", 1), answers(response.Accepted, "", 2)...)...))
		if _, one := only(alone, verify.Overzealous); !one {
			t.Errorf("the canary, %s alone in a rejected record, found %+v", expectation, alone.Findings)
		}
	}
}

// An answer that is neither verdict is one finding for each answer the
// application gave, fails the run and says what to do about it. Nothing is said
// about the entries of those records, since nobody judged them.
func TestAnAnswerWithoutAVerdictIsReportedOnceForEveryRecordThatGotIt(t *testing.T) {
	for _, given := range []struct {
		code string
		says string
	}{
		{"401", "Check the token"},
		{"403", "Check the token"},
		{"404", "Check the address"},
		{"405", "Check the address and the method"},
		{"409", "generate with another seed"},
		{"429", "Send them more slowly"},
		{"302", "a page for signing in"},
		{"503", "The application failed instead of taking"},
		{response.NoAnswer, "got no answer. The request was sent and nothing came back"},
		{"", "got an answer without a code"},
		{"ERR_SESSION", "got ERR_SESSION"},
	} {
		report := compare(t, promised(t, 3, damage(1, catalog.Rejection, catalog.Hard), damage(2, catalog.Acceptance, catalog.Hard)),
			answered(answers(response.Errored, given.code, 1, 2, 3)...))
		finding, one := only(report, verify.Errored)
		if !one || len(report.Findings) != 1 || !report.Failed() || finding.Records != 3 {
			t.Errorf("three answers of %q found %+v", given.code, report.Findings)
			continue
		}
		if !strings.HasPrefix(finding.Detail, "rows 1-3 got ") || !strings.Contains(finding.Detail, given.says) {
			t.Errorf("the detail about %q is %q and should say %q", given.code, finding.Detail, given.says)
		}
	}
}

// An application putting something of its own in every answer gives a different
// code to every record, and the report stays a report.
func TestADifferentAnswerToEveryRecordIsNotAFindingEach(t *testing.T) {
	rows := make([]response.Row, 0, 100)
	for row := 1; row <= 100; row++ {
		rows = append(rows, response.Row{Number: row, Verdict: response.Errored, Code: fmt.Sprintf("trace-%03d", row)})
	}
	report := compare(t, promised(t, 100, damage(1, catalog.Rejection, catalog.Hard)), answered(rows...))
	if len(report.Findings) != 6 {
		t.Fatalf("a hundred different answers made %d findings", len(report.Findings))
	}
	said := ""
	records := 0
	for _, finding := range report.Findings {
		said += finding.Detail + "\n"
		records += finding.Records
	}
	if !strings.Contains(said, "got 95 other answers") || records != 100 {
		t.Errorf("the findings cover %d records and say %q", records, said)
	}
}

// Each table is held to its own undamaged records, so a table whose address is
// wrong is not excused by the one beside it.
func TestEachTableIsHeldToItsOwnUndamagedRecords(t *testing.T) {
	dataset := listing(t, []manifest.Entity{{Name: "customer", Rows: 2}, {Name: "order", Rows: 2}},
		damageIn("customer", 1, catalog.Rejection, catalog.Hard), damageIn("order", 1, catalog.Rejection, catalog.Hard))
	report := compare(t, dataset, answered(
		response.Row{Entity: "customer", Number: 1, Verdict: response.Rejected},
		response.Row{Entity: "customer", Number: 2, Verdict: response.Accepted},
		response.Row{Entity: "order", Number: 1, Verdict: response.Rejected},
		response.Row{Entity: "order", Number: 2, Verdict: response.Rejected}))
	finding, one := only(report, verify.Blind)
	if !one || len(report.Findings) != 1 || finding.Entity != "order" || !strings.Contains(finding.Detail, "row 2 of order was rejected") {
		t.Errorf("a table rejecting everything beside one that does not found %+v", report.Findings)
	}
}

// What could not be settled for one reason is one question with its rows.
func TestEntriesOpenForOneReasonAreOneQuestion(t *testing.T) {
	defects := make([]manifest.Defect, 0, 4)
	rows := make([]response.Row, 0, 5)
	for _, row := range []int{1, 2, 3, 5} {
		defects = append(defects, damage(row, catalog.Warning, catalog.Hard))
	}
	for row := 1; row <= 5; row++ {
		rows = append(rows, response.Row{Number: row, Verdict: response.Accepted})
	}
	asked := compare(t, promised(t, 5, defects...), answered(rows...)).Questions()
	if len(asked) != 1 || len(asked[0].Entries) != 4 || asked[0].Rows() != "rows 1-3 and 5" {
		t.Errorf("four entries open for one reason came back as %+v", asked)
	}
}

func TestSpansAreRunsOfConsecutiveNumbers(t *testing.T) {
	got := verify.Spans([]int{9, 1, 2, 2, 3, 7})
	if !sameSpans(got, []verify.Span{{From: 1, To: 3}, {From: 7, To: 7}, {From: 9, To: 9}}) {
		t.Errorf("came back as %v", got)
	}
	if len(verify.Spans(nil)) != 0 {
		t.Error("no numbers made a run")
	}
}
