package manifestview

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
)

// byStatus is a screen comparing a file whose only answer is the status 409, in a
// place of work that keeps every read until the test carries it out.
func byStatus(t *testing.T) (view *View, answer func()) {
	t.Helper()
	var waiting []func() func()
	view = New(i18n.English, nil, Files{
		Response: func(_ string, statuses response.Reading) (response.Record, error) {
			return response.Record{SpecVersion: "0.3", ByStatus: true, Rows: []response.Row{
				{Number: 1, Verdict: statuses.VerdictOf(409)},
			}}, nil
		},
	}, func(read func() func(), _ func(error) func()) { waiting = append(waiting, read) }, nil)
	view.Content()
	view.Open(built(t, applied("d1", 1, catalog.Rejection, catalog.Hard)), "/runs/one.json")
	answer = func() {
		t.Helper()
		if len(waiting) != 1 {
			t.Fatalf("%d reads wait where one is expected", len(waiting))
		}
		read := waiting[0]
		waiting = nil
		read()()
	}
	view.readResponse("/runs/results.csv")
	answer()
	return view, answer
}

// 🔴 Saying that another status means a rejection compares the open file again,
// and the card with the two fields stays under the keyboard meanwhile.
func TestAnotherMeaningOfAStatusComparesTheFileAgain(t *testing.T) {
	view, answer := byStatus(t)
	if view.screen.Disagreed != 1 {
		t.Fatalf("a status that says nothing of the data left %d entries disagreeing", view.screen.Disagreed)
	}
	if !standsIn(view.responseFacts, view.means) {
		t.Fatalf("no button beside the file leads to the statuses: %q", texts(view.responseFacts))
	}
	view.means.Tapped(&fyne.PointEvent{})
	if view.showing != cardStatuses {
		t.Fatalf("the button put %d in the card", view.showing)
	}

	view.Statuses().Type("2xx", "409")
	if !view.Reading() || view.held() != cardStatuses {
		t.Errorf("reading %v, and the card holds %d", view.Reading(), view.held())
	}
	answer()
	if view.screen.Disagreed != 0 || view.showing != cardStatuses {
		t.Errorf("%d entries disagree and the card holds %d", view.screen.Disagreed, view.showing)
	}
	if line := view.commandBar.Line.Text; !strings.Contains(line, commandline.Reject+" 409") {
		t.Errorf("the line for a terminal does not carry the statuses: %q", line)
	}

	view.Statuses().Type("2xx", "4")
	if view.Reading() || view.screen.Disagreed != 0 {
		t.Errorf("a status that cannot be read: reading %v, %d disagree", view.Reading(), view.screen.Disagreed)
	}
	if !saying(view.detailBox, i18n.English.T(i18n.ManifestStatusesKept)) {
		t.Errorf("the card does not say what the comparison stands on: %q", texts(view.detailBox))
	}
	// The line for a terminal is the comparison on the screen, so it keeps to them too.
	if line := view.commandBar.Line.Text; !strings.Contains(line, commandline.Reject+" 409 ") {
		t.Errorf("the line for a terminal does not repeat the comparison on the screen: %q", line)
	}
}

// Statuses typed one after another are read one at a time, and the newest wins.
func TestStatusesTypedDuringAReadWaitForIt(t *testing.T) {
	view, answer := byStatus(t)
	view.ShowStatuses()
	view.Statuses().Type("2xx", "500")
	view.Statuses().Type("2xx", "409")
	answer()
	if view.screen.Disagreed != 1 {
		t.Error("the answer read with statuses typed over since was put on the screen")
	}
	answer()
	if view.Reading() || view.screen.Disagreed != 0 {
		t.Errorf("after both reads: reading %v, %d disagree where 409 is a rejection",
			view.Reading(), view.screen.Disagreed)
	}
}

// A response that carries verdicts has no statuses to give a meaning to, so there
// is no button, the card lets go of the fields, and the line has no flags.
func TestAResponseWithVerdictsHasNoStatuses(t *testing.T) {
	view, _ := byStatus(t)
	view.ShowStatuses()
	view.Compare(response.Record{SpecVersion: "0.3",
		Rows: []response.Row{{Number: 1, Verdict: response.Rejected}}}, "/runs/answers.json")
	if standsIn(view.responseFacts, view.means) || view.showing != cardEntry {
		t.Errorf("the button is there %v and the card holds %d",
			standsIn(view.responseFacts, view.means), view.showing)
	}
	view.ShowStatuses()
	if view.showing != cardEntry {
		t.Error("the statuses can be put in the card of a response that has none")
	}
}

// 🔴 The keyboard gets to the two fields by pressing the button, because the table
// between the button and the card would put an entry in place of them.
func TestTheKeyboardReachesTheStatusesThroughTheirButton(t *testing.T) {
	view, _ := byStatus(t)
	window := test.NewWindow(view.Content())
	defer window.Close()
	window.Resize(fyne.NewSize(1342, 800))
	canvas := window.Canvas()

	canvas.Focus(view.means)
	view.means.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	field, isField := canvas.Focused().(*parts.FieldEntry)
	if !isField || field.Text != response.UsualAcceptances {
		t.Fatalf("after the press the keyboard stands on %T", canvas.Focused())
	}
	canvas.FocusNext()
	if field, isField := canvas.Focused().(*parts.FieldEntry); !isField || field.Text != response.UsualRefusals {
		t.Errorf("the stop after the first field is %T", canvas.Focused())
	}
	if view.showing != cardStatuses {
		t.Errorf("walking between the fields put %d in the card", view.showing)
	}
}
