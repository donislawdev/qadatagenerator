package damageparts

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/app/corrupt"
	"github.com/donislawdev/qadatagenerator/internal/damage"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
)

// words is every text a piece of a screen draws, in one line.
func words(objects ...fyne.CanvasObject) string {
	var found []string
	for _, object := range objects {
		switch typed := object.(type) {
		case *widget.Label:
			found = append(found, typed.Text)
		case *canvas.Text:
			found = append(found, typed.Text)
		case *widget.RichText:
			found = append(found, typed.String())
		case *container.Scroll:
			found = append(found, words(typed.Content))
		case *fyne.Container:
			found = append(found, words(typed.Objects...))
		case fyne.Widget:
			found = append(found, words(test.WidgetRenderer(typed).Objects()...))
		}
	}
	return strings.Join(found, " ")
}

// says holds one drawn text to the sentences it should carry and to every other
// one of the same question that it should not.
func says(t *testing.T, drawn string, all, wanted []i18n.Key) {
	t.Helper()
	for _, key := range all {
		sentence := i18n.English.T(key)
		if carried := strings.Contains(drawn, sentence); carried != slices.Contains(wanted, key) {
			t.Errorf("carries %q: %v, in %q", sentence, carried, drawn)
		}
	}
}

// Before a run the screen says how many records would be damaged, and when the
// answer is none it gives the one reason that is true.
//
// 🔴 The order of the reasons is the point. A policy of which nothing is
// possible chooses no record either, so asking about the share first would tell
// somebody to raise it, and raising it would change nothing.
func TestThePlanGivesTheReasonThatIsTrueWhenNothingWouldBeDamaged(t *testing.T) {
	asked := ChoiceWords{
		Data: i18n.TakePlanFile, Chosen: i18n.TakePlanChosen,
		None: i18n.TakePlanNoRecords, NoneChosen: []i18n.Key{i18n.TakePlanNoneChosen},
	}
	reasons := []i18n.Key{asked.None, i18n.TakePlanNonePossible, asked.NoneChosen[0], i18n.TakeResultOrdered}
	possible := damage.Planned{Ordered: 5, Possible: 2}
	for _, given := range []struct {
		what    string
		planned damage.Planned
		rows    corrupt.Expected
		wanted  i18n.Key
		figure  string
	}{
		{"no records at all", possible, corrupt.Expected{}, asked.None, "0 of 0"},
		{"nothing possible", damage.Planned{Ordered: 5}, corrupt.Expected{Rows: 40}, i18n.TakePlanNonePossible, "0 of 40"},
		{"nobody chosen", possible, corrupt.Expected{Rows: 40}, asked.NoneChosen[0], "0 of 40"},
		{"some chosen", possible, corrupt.Expected{Rows: 40, Chosen: 4, Defects: 9}, i18n.TakeResultOrdered, "4 of 40"},
	} {
		t.Run(given.what, func(t *testing.T) {
			given.planned.Expected = given.rows
			drawn := words(Choice(i18n.English, given.planned, asked))
			says(t, drawn, reasons, []i18n.Key{given.wanted})
			if !strings.Contains(drawn, given.figure) {
				t.Errorf("does not say %q: %q", given.figure, drawn)
			}
		})
	}
}

// After a run the screen says how many kinds of damage were skipped, and a run
// that could do nothing at all says that instead of offering a higher share.
func TestTheResultSaysWhatWasSkippedAndWhenNothingWasPossible(t *testing.T) {
	skipped := func(count int) []manifest.Skipped { return make([]manifest.Skipped, count) }
	sentences := []i18n.Key{i18n.TakeResultNonePossible, i18n.TakeResultSkippedWhy, i18n.TakePlanNoneChosen}
	for _, given := range []struct {
		what   string
		counts damage.Counts
		wanted []i18n.Key
		figure string
	}{
		{"everything possible", damage.Counts{Requested: 4, Applied: 4, Kinds: 3}, nil, ""},
		{"some skipped", damage.Counts{Requested: 4, Applied: 4, Kinds: 9, Skipped: skipped(6)},
			[]i18n.Key{i18n.TakeResultSkippedWhy}, "6 of 9"},
		{"nobody chosen", damage.Counts{Kinds: 9, Skipped: skipped(6)},
			[]i18n.Key{i18n.TakeResultSkippedWhy, i18n.TakePlanNoneChosen}, "6 of 9"},
		{"nothing possible", damage.Counts{Kinds: 9, Skipped: skipped(9)},
			[]i18n.Key{i18n.TakeResultNonePossible}, ""},
	} {
		t.Run(given.what, func(t *testing.T) {
			drawn := words(Counts(i18n.English, given.counts, nil, i18n.TakePlanNoneChosen)...)
			says(t, drawn, sentences, given.wanted)
			if !strings.Contains(drawn, given.figure) {
				t.Errorf("does not say %q: %q", given.figure, drawn)
			}
		})
	}
}

// The plan lists each group with how much of it is possible here.
func TestThePlanCountsWhatIsPossibleInEachGroup(t *testing.T) {
	drawn := words(PlanRows(i18n.English, damage.Planned{
		Ordered: 12, Possible: 5,
		ByLayer: []damage.LayerPlan{
			{Layer: string(catalog.FieldShape), Ordered: 8, Possible: 5},
			{Layer: string(catalog.Domain), Ordered: 4},
		},
	}, 0))
	for _, wanted := range []string{"5 of 8", "0 of 4"} {
		if !strings.Contains(drawn, wanted) {
			t.Errorf("does not say %q: %q", wanted, drawn)
		}
	}
}
