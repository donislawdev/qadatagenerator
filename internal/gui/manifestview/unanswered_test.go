package manifestview

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
)

// 🔴 The records nobody answered for are named in the card, behind a button of
// their own in its heading that carries the count (DEC-350, UX-GUI-008).
//
// The audit answered 99 rows of 100 and the missing one, which carried no
// damage, was on no part of the screen. Here row 1 of three is answered, so
// rows 2 and 3 are the ones to name. The control is a response answering every
// row, after which the button is not in the heading at all.
func TestTheRowsNobodyAnsweredForAreNamedInTheCard(t *testing.T) {
	view, window := threeEntries(t)
	defer window.Close()
	points := rowPoints(t, view)
	view.entries.Tapped(&fyne.PointEvent{Position: points[0]})
	view.Compare(partlyAnswered(), "")

	want := i18n.English.T(i18n.ManifestHeadingUnanswered) + " (" + strconv.Itoa(view.screen.NeverAnswered) + ")"
	if !standsIn(view.head.box, view.head.unanswered) || view.head.unanswered.Text != want {
		t.Fatalf("the heading of the card offers %q (in it: %v), want %q", view.head.unanswered.Text,
			standsIn(view.head.box, view.head.unanswered), want)
	}
	view.head.unanswered.Tapped(&fyne.PointEvent{})
	if view.showing != cardUnanswered || !saying(view.detailBox, "Rows 2-3") {
		t.Fatalf("the button left the card showing %d and saying %q", view.showing, texts(view.detailBox))
	}
	if view.head.title != i18n.ManifestHeadingUnanswered {
		t.Errorf("the card names the rows nobody answered for under %q", view.head.title)
	}
	if view.head.unanswered.Text != i18n.English.T(i18n.ManifestShowEntry) {
		t.Errorf("while the card holds the rows its button says %q", view.head.unanswered.Text)
	}
	view.head.unanswered.Tapped(&fyne.PointEvent{})
	if view.showing != cardEntry || !saying(view.detailBox, "entry 1 of 3") {
		t.Errorf("the second press left the card showing %d and saying %q", view.showing, texts(view.detailBox))
	}

	view.ShowUnanswered()
	all := response.Record{SpecVersion: "0.1"}
	for number := 1; number <= 3; number++ {
		all.Rows = append(all.Rows, response.Row{Number: number, Verdict: response.Rejected})
	}
	view.Compare(all, "")
	if view.showing == cardUnanswered || standsIn(view.head.box, view.head.unanswered) {
		t.Errorf("a response answering every row leaves the card showing %d, button in the heading %v",
			view.showing, standsIn(view.head.box, view.head.unanswered))
	}
}

// The model names the rows table by table, with the table first when the
// dataset has several, and a manifest of 0.1 over several tables counts the
// records it cannot name.
func TestTheScreenNamesTheRowsOfEachTable(t *testing.T) {
	one := built(t, applied("d1", 1, catalog.Rejection, catalog.Hard))
	screen := Build(i18n.English, one, comparisonOf(t, one, response.Row{Number: 2, Verdict: response.Accepted}))
	if len(screen.Unanswered) != 1 || screen.Unanswered[0].Text != "Rows 1 and 3." {
		t.Errorf("one table answered for its second row names %+v", screen.Unanswered)
	}

	listed, problems := manifest.New("0.2", manifest.Run{
		GeneratedAt: "2026-08-17T10:00:00Z", Seed: "s", Locale: "pl-PL", CatalogVersion: "0.1",
		RowsTotal: 3, RowsMutated: 1,
		Entities: []manifest.Entity{{Name: "customer", Rows: 1}, {Name: "order", Rows: 2}},
	}, []manifest.Defect{applied("d1", 1, catalog.Rejection, catalog.Hard)})
	if len(problems) > 0 {
		t.Fatalf("the manifest of two tables is not valid: %v", problems)
	}
	screen = Build(i18n.English, listed, comparisonOf(t, listed,
		response.Row{Entity: "customer", Number: 1, Verdict: response.Rejected}))
	if len(screen.Unanswered) != 1 || !strings.HasPrefix(screen.Unanswered[0].Text, "order") ||
		!strings.HasSuffix(screen.Unanswered[0].Text, "rows 1-2") {
		t.Errorf("two tables, the second answered for nowhere, name %+v", screen.Unanswered)
	}

	twoNamed := built(t, applied("d1", 1, catalog.Rejection, catalog.Hard),
		manifest.Defect{ID: "o1", Location: manifest.Location{Entity: "order", Row: 1, Field: "id"},
			Mutator: "L3.checksum.off_by_one", Layer: catalog.Domain, Applied: true,
			Expectation: catalog.Rejection, Confidence: catalog.Hard, Rationale: "r"})
	screen = Build(i18n.English, twoNamed, comparisonOf(t, twoNamed,
		response.Row{Entity: "customer", Number: 1, Verdict: response.Rejected}))
	if screen.NeverAnswered == 0 || len(screen.Unanswered) != 0 {
		t.Errorf("tables without sizes counted %d and named %+v", screen.NeverAnswered, screen.Unanswered)
	}
}

// comparisonOf is a comparison the test expects to be made.
func comparisonOf(t *testing.T, promised manifest.Manifest, rows ...response.Row) *Comparison {
	t.Helper()
	comparison := compared(t, promised, response.Record{SpecVersion: "0.2", Rows: rows})
	return &comparison
}

// 🔴 A failed read has a heading of its own, names the file it was about, and
// lets go of the card when something else is chosen (DEC-350, UX-GUI-022).
//
// The failure used to be read out under the heading of a chosen entry, said of
// a response record that it could not be read "as a manifest", and stayed in
// the card through every click until the next read.
func TestAFailedReadHasItsOwnHeadingAndLetsGoOfTheCard(t *testing.T) {
	view, window := threeEntries(t)
	defer window.Close()
	view.startReading("/runs/answers.json", theResponse, func() func() {
		return func() {
			view.unreadable("/runs/answers.json", theResponse,
				errors.New("row 9 is past the end of the dataset"))
		}
	})

	if view.head.title != i18n.ManifestHeadingUnread {
		t.Errorf("the failure is read out under %q", view.head.title)
	}
	if !saying(view.detailBox, i18n.English.T(i18n.ManifestUnreadableResponse)) ||
		saying(view.detailBox, i18n.English.T(i18n.ManifestUnreadable)) {
		t.Errorf("a response that could not be used is explained as %q", texts(view.detailBox))
	}
	if !saying(view.responseFacts, "row 9 is past the end") || !saying(view.responseFacts, "answers.json") {
		t.Errorf("the band beside the response says %q, without the file or why", texts(view.responseFacts))
	}

	view.entries.Tapped(&fyne.PointEvent{Position: rowPoints(t, view)[0]})
	if view.showing != cardEntry || !saying(view.detailBox, "entry 1 of 3") {
		t.Errorf("a click on an entry left the card showing %d and saying %q", view.showing, texts(view.detailBox))
	}
	if !saying(view.responseFacts, i18n.English.T(i18n.ManifestFactsUnreadable)) {
		t.Error("choosing an entry took the failure out of the band as well")
	}

	// A manifest that could not be read is said to be one.
	view.startReading("/runs/broken.json", theManifest, func() func() {
		return func() { view.unreadable("/runs/broken.json", theManifest, errors.New("not JSON")) }
	})
	if !saying(view.detailBox, i18n.English.T(i18n.ManifestUnreadable)) {
		t.Errorf("a manifest that could not be read is explained as %q", texts(view.detailBox))
	}
}

// What a response file holds is offered beside the button that opens one while
// none is open, and read out in the card with a record somebody can copy
// (DEC-350, UX-GUI-009). Once a response is open the offer goes, since the
// slot carries what is known about the file.
func TestTheFormatOfAResponseIsOfferedWhileNoneIsOpen(t *testing.T) {
	view, window := threeEntries(t)
	defer window.Close()
	if !standsIn(view.responseFacts, view.format) ||
		!saying(view.responseFacts, i18n.English.T(i18n.ManifestFormatAbout)) {
		t.Fatalf("beside the button that opens a response stands %q, the format offered: %v",
			texts(view.responseFacts), standsIn(view.responseFacts, view.format))
	}
	view.format.Tapped(&fyne.PointEvent{})
	if view.showing != cardFormat || view.head.title != i18n.ManifestHeadingFormat ||
		!saying(view.detailBox, `"verdict": "rejected"`) {
		t.Fatalf("the format left the card showing %d under %q and saying %q", view.showing,
			view.head.title, texts(view.detailBox))
	}
	view.format.Tapped(&fyne.PointEvent{})
	if view.showing != cardEntry {
		t.Errorf("the second press left the card showing %d", view.showing)
	}

	view.Compare(partlyAnswered(), "")
	if standsIn(view.responseFacts, view.format) {
		t.Error("with a response open the slot beside it still offers the format")
	}
}
