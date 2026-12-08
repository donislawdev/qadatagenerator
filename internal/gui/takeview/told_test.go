package takeview

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/donislawdev/qadatagenerator/internal/gui/prose"
)

// The panel about a file says what each column holds in words a person seeing
// the screen for the first time reads, and what the values alone cannot tell
// stands as a list under a heading, closed until opened and still open after
// the panel is drawn again (UX-GUI-021).
func TestThePanelSaysWhatTheValuesCannotTellAsAListThatStaysOpen(t *testing.T) {
	window := test.NewWindow(nil)
	defer window.Close()
	view, _ := ready(t, window, sourceFile(t, t.TempDir()))

	if said := strings.Join(texts(view.panel), " "); !strings.Contains(said, takenFor+" plain text") {
		t.Errorf("a column with no numbering scheme is not said to hold plain text: %q", said)
	}

	told := view.notWorkedOut
	if told == nil {
		t.Fatal("the panel about a file has no section on what the values cannot tell")
	}
	if told.IsOpen() {
		t.Error("the section on what the values cannot tell is open before anybody opened it")
	}
	told.Open()
	view.drawFile()
	if view.notWorkedOut != told || !told.IsOpen() {
		t.Error("drawing the panel again closed the section somebody opened")
	}

	listed := texts(told.OnScreen())
	for _, item := range view.opened.NotInferred() {
		if want := prose.Standalone(item); !slices.Contains(listed, want) {
			t.Errorf("%q is not a line of its own in the list: %q", want, listed)
		}
	}
}

// A refusal for the kinds of damage names them the way the tick boxes do, and
// not by the codes alone (UX-GUI-021).
func TestARefusalForTheKindsNamesThemTheWayTheTickBoxesDo(t *testing.T) {
	window := test.NewWindow(nil)
	defer window.Close()
	view, _ := ready(t, window, sourceFile(t, t.TempDir()))
	view.ChooseLayers(nil)

	said := strings.Join(texts(view.planBox), " ")
	if !strings.Contains(said, "What can be chosen: File bytes (L0), ") {
		t.Errorf("the refusal for no kind of damage does not name the kinds: %q", said)
	}
}
