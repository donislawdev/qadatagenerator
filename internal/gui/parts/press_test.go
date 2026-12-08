package parts

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// pressable is a field the pointer presses, as the driver reaches it.
type pressable interface {
	fyne.Widget
	desktop.Mouseable
	fyne.DoubleTappable
	SelectedText() string
}

// wordsField is a field of words in a window, so that a press anywhere near
// its top left lands on a word.
func wordsField(t *testing.T, field pressable, setText func(string)) {
	t.Helper()
	setText(strings.Repeat("alpha beta gamma delta\n", 10))
	window := test.NewWindow(field)
	t.Cleanup(window.Close)
	window.Resize(fyne.NewSize(400, 300))
}

// click is one press of the primary button at a place on the field, and its
// release, as the driver hands them over.
func click(field pressable, at fyne.Position) {
	event := &desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: at, AbsolutePosition: at},
		Button:     desktop.MouseButtonPrimary,
	}
	field.MouseDown(event)
	field.MouseUp(event)
}

// doubleClick is what the driver does after two clicks inside the double press
// time: it hands the field the event of the first click as a double press.
func doubleClick(field pressable, first, second fyne.Position) {
	click(field, first)
	click(field, second)
	field.DoubleTapped(&fyne.PointEvent{Position: first, AbsolutePosition: first})
}

// 🔴 Two clicks in two places of the editor are two clicks, and so is a third
// one after them, while two clicks in one place select the word under them.
//
// The driver hands the field a double press for any two presses inside the
// system's double press time, wherever they land (Editor.DoubleTapped). The
// owner met it on 2026-12-08 as a click selecting a piece of a line, or all of
// it. The canary hands the same two clicks to the toolkit's own field and has
// to find a word selected, so the day the toolkit weighs the distance itself
// it says that DoubleTapped can be the toolkit's again.
func TestTwoClicksInTwoPlacesAreTwoClicks(t *testing.T) {
	here := fyne.NewPos(30, 15)
	near := here.Add(fyne.NewPos(palette.DoublePressReach, palette.DoublePressReach))
	far := fyne.NewPos(30, 80)
	further := fyne.NewPos(120, 130)

	t.Run("canary", func(t *testing.T) {
		theirs := widget.NewMultiLineEntry()
		wordsField(t, theirs, theirs.SetText)
		doubleClick(theirs, here, far)
		if theirs.SelectedText() == "" {
			t.Fatal("the toolkit's own field selects nothing for two clicks in two places, so it " +
				"weighs the distance itself and Editor.DoubleTapped can hand every double press to it")
		}
	})

	t.Run("apart", func(t *testing.T) {
		editor := NewEditor(nil)
		wordsField(t, editor, editor.SetText)
		doubleClick(editor, here, far)
		if got := editor.SelectedText(); got != "" {
			t.Errorf("two clicks in two places selected %q, want nothing", got)
		}
		click(editor, further)
		if got := editor.SelectedText(); got != "" {
			t.Errorf("a third click after two in two places selected %q, want nothing", got)
		}
	})

	t.Run("together", func(t *testing.T) {
		editor := NewEditor(nil)
		wordsField(t, editor, editor.SetText)
		doubleClick(editor, here, near)
		if got := editor.SelectedText(); got == "" || strings.ContainsAny(got, " \n") {
			t.Errorf("two clicks %v apart selected %q, want one word", palette.DoublePressReach, got)
		}
	})
}
