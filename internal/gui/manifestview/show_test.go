package manifestview

import (
	"fmt"
	"slices"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// troubled is a screen whose entries need what the list says, in that order.
func troubled(troubles ...Trouble) Screen {
	screen := Screen{}
	for _, trouble := range troubles {
		screen.Rows = append(screen.Rows, Row{Trouble: trouble})
	}
	return screen
}

// wrongWith says what is wrong with one listing of a screen under one choice,
// and nothing when the listing keeps every promise the choice makes.
//
// It knows the promises rather than the answer, so it can be run on every
// choice: a narrowing choice lists every entry of its trouble and nothing
// else, in the order of the manifest, and the other two list every entry once,
// problems first ranking them by troubleFirst and keeping the order of the
// manifest inside a rank.
func wrongWith(screen Screen, show Show, order []int) string {
	seen := map[int]bool{}
	for at, entry := range order {
		if entry < 0 || entry >= len(screen.Rows) || seen[entry] {
			return fmt.Sprintf("entry %d is listed twice or is not an entry", entry)
		}
		seen[entry] = true
		if at > 0 && show != ShowProblemsFirst && order[at-1] > entry {
			return fmt.Sprintf("entry %d comes after entry %d", entry, order[at-1])
		}
	}
	if trouble, narrows := troubleShown[show]; narrows {
		for _, entry := range order {
			if screen.Rows[entry].Trouble != trouble {
				return fmt.Sprintf("entry %d is listed and its trouble is %d", entry, screen.Rows[entry].Trouble)
			}
		}
		if len(order) != screen.Counted(trouble) {
			return fmt.Sprintf("%d entries are listed of %d with that trouble", len(order), screen.Counted(trouble))
		}
		return ""
	}
	if len(order) != len(screen.Rows) {
		return fmt.Sprintf("%d entries are listed of %d", len(order), len(screen.Rows))
	}
	if show == ShowProblemsFirst {
		rank := func(entry int) int { return slices.Index(troubleFirst, screen.Rows[entry].Trouble) }
		for at := 1; at < len(order); at++ {
			before, now := order[at-1], order[at]
			if rank(before) > rank(now) || (rank(before) == rank(now) && before > now) {
				return fmt.Sprintf("entry %d comes after entry %d", now, before)
			}
		}
	}
	return ""
}

// 🔴 Every choice over the table lists what it says it lists, in the order it
// promises (DEC-350, UX-GUI-008).
//
// The screen has every trouble, two entries of one of them and two that need
// nothing, out of order, so that a choice listing the wrong trouble, losing
// one of two, or putting the manifest's order in place of problems first is
// wrong here. The order of problems first is also written out by hand.
//
// The canary hands the checker listings that break each promise and needs
// every one refused, which is the proof that a green run checked something.
func TestEachChoiceListsWhatItSaysInTheOrderItPromises(t *testing.T) {
	screen := troubled(NoTrouble, NotApplied, Disagrees, NotSettled, Disagrees, NoTrouble)
	for _, show := range append(slices.Clone(showsCompared), Show(99)) {
		if wrong := wrongWith(screen, show, screen.Order(show)); wrong != "" {
			t.Errorf("choice %d: %s", show, wrong)
		}
	}
	if got, want := screen.Order(ShowProblemsFirst), []int{2, 4, 3, 1, 0, 5}; !slices.Equal(got, want) {
		t.Errorf("problems first lists %v, want %v", got, want)
	}
	if got := screen.Order(Show(99)); len(got) != len(screen.Rows) {
		t.Errorf("a choice nobody defined lists %v rather than every entry", got)
	}

	for name, broken := range map[string]struct {
		show  Show
		order []int
	}{
		"an entry of another trouble":     {ShowDisagree, []int{2, 3, 4}},
		"one of two left out":             {ShowDisagree, []int{2}},
		"the manifest's order":            {ShowProblemsFirst, []int{0, 1, 2, 3, 4, 5}},
		"a rank in the order of the rest": {ShowProblemsFirst, []int{4, 2, 3, 1, 0, 5}},
		"an entry twice":                  {ShowAll, []int{0, 1, 2, 3, 4, 4}},
	} {
		if wrongWith(screen, broken.show, broken.order) == "" {
			t.Errorf("canary: a listing with %s passes the checker", name)
		}
	}
}

// A row of the table and the entry it shows are found from each other, and a
// row or an entry the listing does not have is said not to be there rather than
// answered with somebody else's.
func TestTheListingFindsTheRowOfAnEntryAndTheEntryOfARow(t *testing.T) {
	screen := troubled(NoTrouble, Disagrees, NoTrouble, Disagrees)
	disagree := listed(screen, ShowDisagree)
	if disagree.rows() != 2 {
		t.Fatalf("two entries disagree and the listing has %d rows", disagree.rows())
	}
	for position, want := range []int{1, 3} {
		entry, ok := disagree.entry(position)
		back, found := disagree.position(want)
		if !ok || entry != want || !found || back != position {
			t.Errorf("row %d shows entry %d (%v), and entry %d stands on row %d (%v)",
				position, entry, ok, want, back, found)
		}
	}
	for _, missing := range []int{0, 2, -1, 4} {
		if _, found := disagree.position(missing); found {
			t.Errorf("entry %d is said to stand in a table that leaves it out", missing)
		}
	}
	for _, missing := range []int{-1, 2} {
		if _, ok := disagree.entry(missing); ok {
			t.Errorf("row %d of a table of two rows is said to show an entry", missing)
		}
	}
	if !disagree.same(listed(screen, ShowDisagree)) || disagree.same(listed(screen, ShowAll)) {
		t.Error("two listings of one choice differ, or listings of two choices are the same")
	}
}

// 🔴 The trouble of an entry is the one its row is painted with: red under
// Disagree, amber under Not settled or Not applied, and nothing in the quiet
// ink. A row the chooser files under a trouble its colour does not show would
// be listed where nobody looking at the table would look for it.
//
// An entry nobody answered for is red, and listed under Disagree, because the
// tally counts it there (Trouble says why).
func TestTheTroubleOfAnEntryIsTheOneItsRowIsPaintedWith(t *testing.T) {
	inks := map[Trouble][]string{
		NoTrouble:  {palette.TextSecondary},
		Disagrees:  {palette.StateDanger},
		NotSettled: {palette.StateWarning},
		NotApplied: {palette.StateWarning},
	}
	seen := map[Trouble]bool{}
	for _, screen := range everyKindOfScreen(t) {
		for at, row := range screen.Rows {
			seen[row.Trouble] = true
			if !slices.Contains(inks[row.Trouble], row.Outcome().Color) {
				t.Errorf("entry %d is filed under trouble %d and its outcome %q is painted %q",
					at, row.Trouble, row.Outcome().Text, row.Outcome().Color)
			}
			if (row.Trouble == NotApplied) == row.Applied {
				t.Errorf("entry %d is applied %v and filed under trouble %d", at, row.Applied, row.Trouble)
			}
		}
		if screen.Disagreed != screen.Counted(Disagrees) {
			t.Errorf("the tally says %d disagree and the chooser %d", screen.Disagreed, screen.Counted(Disagrees))
		}
	}
	for trouble := range inks {
		if !seen[trouble] {
			t.Errorf("no screen of every kind has an entry of trouble %d, so its colour went unchecked", trouble)
		}
	}
}

// A record with two damages and no answer is two entries that disagree, in the
// tally and in the chooser alike. The tally counted it once until 2026-12-01,
// because verify reports the record once.
func TestARecordNobodyAnsweredForCountsEachOfItsEntries(t *testing.T) {
	two := built(t,
		applied("d1", 1, catalog.Rejection, catalog.Hard),
		applied("d2", 2, catalog.Rejection, catalog.Hard),
		applied("d3", 2, catalog.Rejection, catalog.Soft))
	screen := Build(i18n.English, two, comparisonOf(t, two, response.Row{Number: 1, Verdict: response.Rejected}))
	if screen.Disagreed != 2 || screen.Counted(Disagrees) != 2 {
		t.Errorf("row 2 with two damages and no answer is %d in the tally and %d in the chooser, want 2",
			screen.Disagreed, screen.Counted(Disagrees))
	}
}
