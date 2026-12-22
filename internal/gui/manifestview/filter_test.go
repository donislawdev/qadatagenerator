package manifestview

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
)

// choose makes one choice in the chooser over the table the way a person's
// pick reaches the screen, by the words the chooser shows.
func choose(t *testing.T, view *View, show Show) {
	t.Helper()
	words := view.showLabel(show)
	if !slices.Contains(view.filter.list.Options, words) {
		t.Fatalf("the chooser offers %q and not %q", view.filter.list.Options, words)
	}
	view.filter.list.SetSelected(words)
	if view.filter.chosen != show {
		t.Fatalf("picking %q left the table listing choice %d", words, view.filter.chosen)
	}
}

// 🔴 The chooser over the table narrows the table to one kind of entry, with
// the count of each kind written in its choices (DEC-350, UX-GUI-008).
//
// The audit had to scroll through every entry to find the red ones, and the
// counts in the tally did nothing when clicked. Here entry 1 is answered and
// agrees, and entries 2 and 3 share a record nobody answered for, so Disagree
// lists two. The card goes on saying an entry by its number in the manifest
// whatever row of the table it stands on, an entry the choice leaves out stops
// being read out without being forgotten, and a choice that lists nothing says
// so in place of an empty table.
func TestTheChooserOverTheTableListsOneKindOfEntry(t *testing.T) {
	view, window := threeEntries(t)
	defer window.Close()
	alone := []string{view.showLabel(ShowAll), view.showLabel(ShowProblemsFirst), view.showLabel(ShowNotApplied)}
	if !view.filter.row.Visible() || !slices.Equal(view.filter.list.Options, alone) {
		t.Fatalf("beside a manifest alone the chooser offers %q (shown: %v), want %q",
			view.filter.list.Options, view.filter.row.Visible(), alone)
	}
	// The points are found while every entry is listed, so they are the rows of
	// the table: under a choice, row 0 is the first entry the choice lists.
	rows := rowPoints(t, view)
	view.entries.Tapped(&fyne.PointEvent{Position: rows[0]})
	view.Compare(partlyAnswered(), "")

	want := withCount(i18n.English.T(i18n.ManifestFilterDisagree), view.screen.Disagreed)
	if len(view.filter.list.Options) != len(showsCompared) || view.filter.list.Options[2] != want || view.screen.Disagreed != 2 {
		t.Fatalf("beside a comparison the chooser offers %q, want %q third and 2 in the tally (%d)",
			view.filter.list.Options, want, view.screen.Disagreed)
	}

	choose(t, view, ShowDisagree)
	if rows, _ := view.entries.Length(); rows != 2 {
		t.Errorf("Disagree lists %d rows, want the 2 entries nobody answered for", rows)
	}
	if !view.hasSelected || view.selected != 0 || !saying(view.detailBox, i18n.English.T(i18n.ManifestDetailSelect)) {
		t.Errorf("with entry 1 left out the card says %q, and entry %d chosen: %v",
			texts(view.detailBox), view.selected, view.hasSelected)
	}
	view.entries.Tapped(&fyne.PointEvent{Position: rows[0]})
	if !saying(view.detailBox, "entry 2 of 3") {
		t.Errorf("the first row under Disagree is read out as %q, want entry 2 of the manifest", texts(view.detailBox))
	}

	choose(t, view, ShowNotSettled)
	if standsIn(view.entriesBox, view.framed) ||
		!saying(view.entriesBox, i18n.English.T(i18n.ManifestFilterNoneNotSettled)) {
		t.Errorf("a choice listing nothing shows %q, the table still in place: %v",
			texts(view.entriesBox), standsIn(view.entriesBox, view.framed))
	}

	choose(t, view, ShowProblemsFirst)
	if !standsIn(view.entriesBox, view.framed) || !slices.Equal(view.listing.order, []int{1, 2, 0}) {
		t.Errorf("problems first lists %v, the table back in place: %v",
			view.listing.order, standsIn(view.entriesBox, view.framed))
	}
	if position, _ := view.listing.position(1); view.highlight.Row != position || !saying(view.detailBox, "entry 2 of 3") {
		t.Errorf("entry 2 stands on row %d and the mark on row %d, the card saying %q",
			position, view.highlight.Row, texts(view.detailBox))
	}

	// Another manifest closes the response, and with it the choices about an
	// answer. Problems first is still offered and stays.
	view.Open(built(t, applied("d1", 1, catalog.Rejection, catalog.Hard)), "")
	if view.filter.chosen != ShowProblemsFirst {
		t.Errorf("opening another manifest changed problems first to choice %d", view.filter.chosen)
	}
	view.Compare(partlyAnswered(), "")
	choose(t, view, ShowDisagree)
	view.Open(built(t, applied("d1", 1, catalog.Rejection, catalog.Hard)), "")
	if view.filter.chosen != ShowAll || view.filter.list.Selected != view.showLabel(ShowAll) {
		t.Errorf("without a response the table lists choice %d and the chooser says %q",
			view.filter.chosen, view.filter.list.Selected)
	}
}
