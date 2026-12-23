package manifestview

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/app/verify"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// verdicts is a response giving rows 1, 2 and so on these verdicts with one
// code, which is what an application that answers everything the same way sends.
func verdicts(code string, given ...response.Verdict) response.Record {
	record := response.Record{SpecVersion: "0.3"}
	for at, verdict := range given {
		record.Rows = append(record.Rows, response.Row{Number: at + 1, Verdict: verdict, Code: code})
	}
	return record
}

// 🔴 A response worth nothing as a whole is said in the band and explained in
// the card, although every line of the table agrees with the manifest (B-496).
//
// The rows of threeEntries that carry damage are the first two and both should
// be rejected, so an application rejecting everything agrees with each of them.
// The last case is the canary: the one undamaged row taken, after which nothing
// is said and the button is not there.
func TestAResponseWorthNothingAsAWholeIsSaidAndExplained(t *testing.T) {
	for _, given := range []struct {
		what   string
		record response.Record
		band   string
		card   string
		kind   verify.Kind
	}{
		{"every row rejected", verdicts("401", response.Rejected, response.Rejected, response.Rejected),
			"1 " + i18n.English.T(i18n.ManifestFactsUndamaged), "Check the address, the token", verify.Blind},
		{"no row judged", verdicts("401", response.Errored, response.Errored, response.Errored),
			"3 " + i18n.English.T(i18n.ManifestFactsNoVerdict), "Rows 1-3 got 401", verify.Errored},
		{"a sound answer", verdicts("", response.Rejected, response.Rejected, response.Accepted), "", "", ""},
	} {
		t.Run(given.what, func(t *testing.T) {
			view, window := threeEntries(t)
			defer window.Close()
			view.Compare(given.record, "")
			if given.kind != "" {
				saidOfTheWhole(t, view, given.kind, given.band, given.card)
			} else if len(view.screen.Whole) != 0 || standsIn(view.head.box, view.head.compared[cardWhole]) {
				t.Fatalf("an application that judged every row has %+v against it", view.screen.Whole)
			}
		})
	}
}

// saidOfTheWhole requires one finding about the whole response: its words in
// the band, its explanation in the card its button opens, and neither left once
// another manifest is open.
func saidOfTheWhole(t *testing.T, view *View, kind verify.Kind, band, card string) {
	t.Helper()
	if len(view.screen.Whole) != 1 || view.screen.Whole[0].Kind != kind {
		t.Fatalf("the screen holds %+v, want one finding of kind %q", view.screen.Whole, kind)
	}
	if !saying(view.responseFacts, band) || saying(view.responseFacts, i18n.English.T(i18n.ManifestFactsAgreed)) {
		t.Errorf("the band says %q and should say %q", texts(view.responseFacts), band)
	}
	button := view.head.compared[cardWhole]
	button.Tapped(&fyne.PointEvent{})
	if view.showing != cardWhole || !saying(view.detailBox, card) {
		t.Errorf("the button left the card showing %d and saying %q", view.showing, texts(view.detailBox))
	}
	view.Open(view.promised, "")
	if view.showing == cardWhole || standsIn(view.head.box, button) {
		t.Errorf("another manifest left the card showing %d", view.showing)
	}
}

// Undamaged rows rejected by an application that took others are a warning, and
// not the failure the same answer is when it took none.
func TestAnUndamagedRowRejectedBesideOneTakenIsAWarning(t *testing.T) {
	promised := built(t, applied("d1", 1, catalog.Rejection, catalog.Hard))
	screen := Build(i18n.English, promised, comparisonOf(t, promised,
		response.Row{Number: 1, Verdict: response.Rejected},
		response.Row{Number: 2, Verdict: response.Rejected},
		response.Row{Number: 3, Verdict: response.Accepted}))
	if len(screen.Whole) != 1 || screen.Whole[0].Kind != verify.Refused || screen.Whole[0].Said.Color != palette.StateWarning {
		t.Fatalf("one undamaged row rejected beside one taken reads %+v", screen.Whole)
	}
	if undamaged := "1 " + i18n.English.T(i18n.ManifestFactsUndamaged); !saying(wholeFact(i18n.English, screen.Whole), undamaged) {
		t.Errorf("the band says %q", texts(wholeFact(i18n.English, screen.Whole)))
	}
}

// The finding that matters most is first whatever order the report has them in,
// because the first is the one the band has room for, and it counts the
// records of that kind over every table.
func TestTheFindingThatMattersMostIsFirst(t *testing.T) {
	report := verify.Report{NeverReacted: 3, Findings: []verify.Finding{
		{Kind: verify.Refused, Records: 1}, {Kind: verify.Hole, Row: 1}, {Kind: verify.Errored, Records: 2},
		{Kind: verify.Missing, Records: 3}, {Kind: verify.Missing, Row: 2}, {Kind: verify.Errored, Records: 5}}}
	whole := wholeOf(i18n.English, report)
	kinds := make([]verify.Kind, 0, len(whole))
	for _, one := range whole {
		kinds = append(kinds, one.Kind)
	}
	if !slices.Equal(kinds, []verify.Kind{verify.Errored, verify.Errored, verify.Missing, verify.Refused}) {
		t.Errorf("the findings about the whole response stand as %q", kinds)
	}
	if want := "7 " + i18n.English.T(i18n.ManifestFactsNoVerdict); !saying(wholeFact(i18n.English, whole), want) {
		t.Errorf("the band says %q and should say %q", texts(wholeFact(i18n.English, whole)), want)
	}
}

// An entry whose row got no verdict is counted with the ones that need
// attention and says what came back, the way a row nobody answered for is.
func TestAnEntryWhoseRowGotNoVerdictSaysWhatCameBack(t *testing.T) {
	promised := built(t, applied("d1", 1, catalog.Rejection, catalog.Hard))
	screen := Build(i18n.English, promised, comparisonOf(t, promised,
		response.Row{Number: 1, Verdict: response.Errored, Code: "401"},
		response.Row{Number: 2, Verdict: response.Accepted},
		response.Row{Number: 3, Verdict: response.Accepted}))
	if screen.Disagreed != 1 {
		t.Errorf("an entry without a verdict leaves %d entries needing attention", screen.Disagreed)
	}
	said := ""
	for _, line := range screen.Rows[0].Detail() {
		said += line.Text + "\n"
	}
	if !strings.Contains(said, i18n.English.T(i18n.VerifyVerdictErrored)) || !strings.Contains(said, "got 401") {
		t.Errorf("the entry says %q", said)
	}
}
