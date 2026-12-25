package verify_test

import (
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/app/verify"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/request"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
)

func sentIn(request, entity string, row int, verdict response.Verdict) response.Row {
	return response.Row{Entity: entity, Number: row, Verdict: verdict, Request: request}
}

// orders is a dataset of three orders with four lines, sent as three requests:
// order 1 with lines 1 and 2, order 2 with line 3, order 3 with line 4.
func orders(verdicts ...response.Verdict) response.Record {
	return answered(sentIn("1", "order", 1, verdicts[0]), sentIn("1", "line", 1, verdicts[0]),
		sentIn("1", "line", 2, verdicts[0]), sentIn("2", "order", 2, verdicts[1]),
		sentIn("2", "line", 3, verdicts[1]), sentIn("3", "order", 3, verdicts[2]),
		sentIn("3", "line", 4, verdicts[2]))
}

func orderTables() []manifest.Entity {
	return []manifest.Entity{{Name: "order", Rows: 3}, {Name: "line", Rows: 4}}
}

// TestOneAnswerStandsForEveryRecordOfItsRequest holds that a good order refused
// for a damaged line inside it is what the manifest asked for, and that a good
// one refused with nothing damaged beside it is not.
func TestOneAnswerStandsForEveryRecordOfItsRequest(t *testing.T) {
	const yes, no = response.Accepted, response.Rejected
	line := damageIn("line", 2, catalog.Rejection, catalog.Hard)
	beside := damageIn("order", 1, catalog.Acceptance, catalog.Hard)
	for _, c := range []struct {
		name      string
		defects   []manifest.Defect
		actual    response.Record
		kinds     []verify.Kind
		unsettled string
	}{
		{"the request with the damage refused", []manifest.Defect{line}, orders(no, yes, yes), nil, ""},
		{"the damage let through", []manifest.Defect{line}, orders(yes, yes, yes), []verify.Kind{verify.Hole}, ""},
		{"a good request refused", []manifest.Defect{line}, orders(no, no, yes),
			[]verify.Kind{verify.Refused, verify.Refused}, ""},
		{"every request refused", []manifest.Defect{line}, orders(no, no, no),
			[]verify.Kind{verify.Blind, verify.Blind}, ""},
		{"a value to be taken beside damage in another record", []manifest.Defect{beside, line}, orders(no, yes, yes),
			nil, "damage in another record of the same request"},
	} {
		t.Run(c.name, func(t *testing.T) {
			report := compare(t, listing(t, orderTables(), c.defects...), c.actual)
			found := kindsIn(report)
			if len(found) != len(c.kinds) {
				t.Fatalf("found %v, want %v", found, c.kinds)
			}
			for at, want := range c.kinds {
				if found[at] != want {
					t.Errorf("found %v, want %v", found, c.kinds)
				}
			}
			holdsQuestion(t, report, c.unsettled)
		})
	}
	// The canary: the same answers without the requests are read row by row.
	apart := orders(no, yes, yes)
	for at := range apart.Rows {
		apart.Rows[at].Request = ""
	}
	if report := compare(t, listing(t, orderTables(), line), apart); !has(report, verify.Refused) {
		t.Error("without the requests the good order is not reported, so this test cannot fail")
	}
}

func holdsQuestion(t *testing.T, report verify.Report, says string) {
	t.Helper()
	switch {
	case says == "" && len(report.Unsettled) > 0:
		t.Errorf("left unsettled: %+v", report.Unsettled)
	case says != "" && (len(report.Unsettled) != 1 || !strings.Contains(report.Unsettled[0].Reason, says)):
		t.Errorf("unsettled is %+v, want one saying %q", report.Unsettled, says)
	}
}

// TestARefusalIsHeldAgainstTheRecordWithoutItsDamage holds the one thing an
// original is sent for.
func TestARefusalIsHeldAgainstTheRecordWithoutItsDamage(t *testing.T) {
	const doubt = "does not show the damage was noticed"
	for _, c := range []struct {
		name            string
		damaged         response.Verdict
		original        response.Row
		says            string
		failed, limited bool
	}{
		{"taken without the damage", response.Rejected, response.Row{Number: 1, Verdict: response.Accepted}, "", false, false},
		{"refused without the damage as well", response.Rejected,
			response.Row{Number: 1, Verdict: response.Rejected, Code: "422"}, doubt, false, true},
		{"already there without the damage", response.Rejected,
			response.Row{Number: 1, Verdict: response.Errored, Code: "409"}, "sent without the damage got 409", false, true},
		// The damaged record was stored, so the original meets it there. That
		// says nothing beside the hole already found.
		{"let through and then already there", response.Accepted,
			response.Row{Number: 1, Verdict: response.Errored, Code: "409"}, "", true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			actual := answered(response.Row{Number: 1, Verdict: c.damaged})
			actual.Originals = []response.Row{c.original}
			report := compare(t, promised(t, 1, damage(1, catalog.Rejection, catalog.Hard)), actual)
			holdsQuestion(t, report, c.says)
			if report.Failed() != c.failed {
				t.Errorf("the run failed: %v, want %v. %+v", report.Failed(), c.failed, report.Findings)
			}
			if limited := strings.Contains(strings.Join(report.Limits, "\n"), "would take a good record"); limited != c.limited {
				t.Errorf("says that nothing shows it takes a good record: %v, want %v", limited, c.limited)
			}
		})
	}
}

// TestDamageNoFileHoldsIsNotJudgedByAnAnswerToTheFile holds that a record whole
// in the file and damaged in its request is not a hole when nobody said that the
// request was what the application read.
func TestDamageNoFileHoldsIsNotJudgedByAnAnswerToTheFile(t *testing.T) {
	only := damage(1, catalog.Rejection, catalog.Hard)
	only.OnlyIn = manifest.InRequests
	run := promised(t, 1, only)
	fromFile := compare(t, run, answered(response.Row{Number: 1, Verdict: response.Accepted}))
	holdsQuestion(t, fromFile, "only in the request")
	if len(fromFile.Findings) != 0 {
		t.Errorf("an answer that may be about the file gave %+v", fromFile.Findings)
	}
	inRequest := compare(t, run, answered(sentIn("1", "customer", 1, response.Accepted)))
	if !has(inRequest, verify.Hole) || len(inRequest.Unsettled) != 0 {
		t.Errorf("an answer to the request gave %+v and left %+v", inRequest.Findings, inRequest.Unsettled)
	}
	unanswered := compare(t, run, answered(response.Row{Number: 1, Verdict: response.Errored, Code: "401"}))
	if !has(unanswered, verify.Errored) || len(unanswered.Unsettled) != 0 {
		t.Errorf("no verdict gave %+v and left %+v", unanswered.Findings, unanswered.Unsettled)
	}
}

// TestAnOriginalOfARowNobodyHasIsRefused holds that the second list is placed by
// the rules of the first.
func TestAnOriginalOfARowNobodyHasIsRefused(t *testing.T) {
	actual := answered(response.Row{Number: 1, Verdict: response.Rejected})
	actual.Originals = []response.Row{{Number: 2, Verdict: response.Accepted}}
	_, err := verify.Compare(promised(t, 1, damage(1, catalog.Rejection, catalog.Hard)), actual)
	if err == nil || !strings.Contains(err.Error(), "row 2 is past the end") {
		t.Errorf("an original past the end came back as %v", err)
	}
}

// 🔴 A request checks its own answer, and the comparison judges the same answer
// afterwards. The two must not disagree about one record on one day, so every
// pair of expectations is put to both.
func TestTheCheckInARequestAgreesWithTheComparison(t *testing.T) {
	type said struct {
		expects catalog.Expectation
		sure    catalog.Confidence
	}
	var all []said
	for _, expects := range catalog.Expectations() {
		all = append(all, said{expects, catalog.Hard}, said{expects, catalog.Soft})
	}
	passes := map[request.Want]map[response.Verdict]bool{
		request.Taken:   {response.Accepted: true},
		request.Refused: {response.Rejected: true},
		request.Either:  {response.Accepted: true, response.Rejected: true},
	}
	seen := map[request.Want]bool{}
	for _, one := range all {
		for _, other := range all {
			first, second := damage(1, one.expects, one.sure), damage(1, other.expects, other.sure)
			second.ID, second.Location.Field = "second", "nip"
			want := request.Request{Outlook: manifest.Outlook{}.With(first).With(second)}.Want()
			seen[want] = true
			for _, answer := range []response.Verdict{response.Accepted, response.Rejected} {
				// The second record is whole and taken, so the answers show the
				// application takes a good one.
				report := compare(t, promised(t, 2, first, second),
					answered(response.Row{Number: 1, Verdict: answer}, response.Row{Number: 2, Verdict: response.Accepted}))
				if report.Failed() == passes[want][answer] {
					t.Errorf("%v beside %v answered %s: the request passes with %s, and the comparison failed: %v",
						one, other, answer, want, report.Failed())
				}
			}
		}
	}
	if len(seen) != len(request.Wants()) {
		t.Errorf("only %v were asked about, so a way to pass is not being tested", seen)
	}
}
