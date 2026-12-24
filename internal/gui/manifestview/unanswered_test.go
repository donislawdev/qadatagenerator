package manifestview

import (
	"errors"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/app/verify"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
)

// 🔴 The records nobody answered for are named in the card, behind the button
// leading to the problems with the response (DEC-350, UX-GUI-008, DEC-397).
//
// The audit answered 99 rows of 100 and the missing one, which carried no
// damage, was on no part of the screen. Here row 1 of three is answered, so
// rows 2 and 3 are the ones to name. The control is a response answering every
// row soundly, after which the button is not in the heading at all.
func TestTheRowsNobodyAnsweredForAreNamedInTheCard(t *testing.T) {
	view, window := threeEntries(t)
	defer window.Close()
	points := rowPoints(t, view)
	view.entries.Tapped(&fyne.PointEvent{Position: points[0]})
	view.Compare(partlyAnswered(), "")

	want := i18n.English.T(i18n.ManifestHeadingWhole) + " (1)"
	problems := view.head.compared[cardWhole]
	if !standsIn(view.head.box, problems) || problems.Text != want {
		t.Fatalf("the heading of the card offers %q (in it: %v), want %q", problems.Text,
			standsIn(view.head.box, problems), want)
	}
	problems.Tapped(&fyne.PointEvent{})
	if view.showing != cardWhole || !saying(view.detailBox, "Rows 2-3") {
		t.Fatalf("the button left the card showing %d and saying %q", view.showing, texts(view.detailBox))
	}
	if view.head.title != i18n.ManifestHeadingWhole {
		t.Errorf("the card names the rows nobody answered for under %q", view.head.title)
	}
	if problems.Text != i18n.English.T(i18n.ManifestShowEntry) {
		t.Errorf("while the card holds the rows its button says %q", problems.Text)
	}
	problems.Tapped(&fyne.PointEvent{})
	if view.showing != cardEntry || !saying(view.detailBox, "entry 1 of 3") {
		t.Errorf("the second press left the card showing %d and saying %q", view.showing, texts(view.detailBox))
	}

	view.ShowWhole()
	view.Compare(verdicts("", response.Rejected, response.Rejected, response.Accepted), "")
	if view.showing == cardWhole || standsIn(view.head.box, problems) {
		t.Errorf("a response answering every row leaves the card showing %d, button in the heading %v",
			view.showing, standsIn(view.head.box, problems))
	}
}

// neverAnswered is what a screen says about the records nobody answered for:
// how many there are, and the lines after the one that says what it means.
func neverAnswered(screen Screen) (records int, named []Line) {
	for _, one := range screen.Whole {
		if one.Kind == verify.Missing {
			return one.Records, one.Details[1:]
		}
	}
	return 0, nil
}

// The model names the rows table by table, with the table first when the
// dataset has several, and a manifest of 0.1 over several tables counts the
// records it cannot name.
func TestTheScreenNamesTheRowsOfEachTable(t *testing.T) {
	one := built(t, applied("d1", 1, catalog.Rejection, catalog.Hard))
	screen := Build(i18n.English, one, comparisonOf(t, one, response.Row{Number: 2, Verdict: response.Accepted}))
	if count, named := neverAnswered(screen); count != 2 || len(named) != 1 || named[0].Text != "Rows 1 and 3." {
		t.Errorf("one table answered for its second row counts %d and names %+v", count, named)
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
	if _, named := neverAnswered(screen); len(named) != 1 || !strings.HasPrefix(named[0].Text, "order") ||
		!strings.HasSuffix(named[0].Text, "rows 1-2") {
		t.Errorf("two tables, the second answered for nowhere, name %+v", named)
	}

	twoNamed := built(t, applied("d1", 1, catalog.Rejection, catalog.Hard),
		manifest.Defect{ID: "o1", Location: manifest.Location{Entity: "order", Row: 1, Field: "id"},
			Mutator: "L3.checksum.off_by_one", Layer: catalog.Domain, Applied: true,
			Expectation: catalog.Rejection, Confidence: catalog.Hard, Rationale: "r"})
	screen = Build(i18n.English, twoNamed, comparisonOf(t, twoNamed,
		response.Row{Entity: "customer", Number: 1, Verdict: response.Rejected}))
	if count, named := neverAnswered(screen); count == 0 || len(named) != 1 ||
		named[0].Text != i18n.English.T(i18n.ManifestUnansweredUncounted) {
		t.Errorf("tables without sizes counted %d and said %+v", count, named)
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
	view.startReading(view.reads.load, "/runs/answers.json", theResponse, func() func() {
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
	view.startReading(view.reads.load, "/runs/broken.json", theManifest, func() func() {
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
