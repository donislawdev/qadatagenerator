package parts

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// spaceBar presses the space bar the way the window's driver does: the key to
// whatever holds the keyboard, then the character it types to whatever holds
// the keyboard after that (processKeyPressed, then processCharInput, in
// internal/driver/glfw/window.go of Fyne v2.8.4).
func spaceBar(t *testing.T, window fyne.Window) {
	t.Helper()
	focused := window.Canvas().Focused()
	if focused == nil {
		t.Fatal("nothing holds the keyboard, so the space bar would go nowhere")
	}
	focused.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	if focused = window.Canvas().Focused(); focused != nil {
		focused.TypedRune(' ')
	}
}

// answersBoth is a control that acts on the key of the space bar and on its
// character as well, which is what every control here did until 2026-12-08.
type answersBoth struct {
	widget.BaseWidget
	acted int
}

func (a *answersBoth) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack())
}
func (a *answersBoth) FocusGained() {}
func (a *answersBoth) FocusLost()   {}
func (a *answersBoth) TypedRune(r rune) {
	if r == ' ' {
		a.acted++
	}
}
func (a *answersBoth) TypedKey(event *fyne.KeyEvent) {
	if event.Name == fyne.KeySpace {
		a.acted++
	}
}

// focusedOn puts a control on a window and the keyboard on it.
func focusedOn(t *testing.T, control fyne.Focusable, content fyne.CanvasObject) fyne.Window {
	t.Helper()
	window := test.NewWindow(content)
	window.Resize(fyne.NewSize(900, 700))
	t.Cleanup(window.Close)
	window.Canvas().Focus(control)
	return window
}

// TestOnePressOfTheSpaceBarActsOnce holds that the space bar presses a button,
// ticks a box and opens a chooser once, as the pointer does.
//
// The live window of 2026-12-08 showed the space bar leaving the box that
// allows replacing files exactly as it was, because the press toggled it twice.
func TestOnePressOfTheSpaceBarActsOnce(t *testing.T) {
	// The canary: a control acting on both the key and the character is
	// counted twice by this press, so the press below delivers both.
	both := &answersBoth{}
	both.ExtendBaseWidget(both)
	spaceBar(t, focusedOn(t, both, both))
	if both.acted != 2 {
		t.Fatalf("a control answering the key and the character acted %d times, "+
			"so the press here does not deliver both and proves nothing", both.acted)
	}

	t.Run("button", func(t *testing.T) {
		presses := 0
		button := NewButton("Open...", func() { presses++ })
		spaceBar(t, focusedOn(t, button, button))
		if presses != 1 {
			t.Errorf("one press of the space bar pressed the button %d times", presses)
		}
	})
	t.Run("check box", func(t *testing.T) {
		check := NewCheck("Replace files already there", func(bool) {})
		spaceBar(t, focusedOn(t, check, check))
		if !check.Checked {
			t.Error("one press of the space bar left the box unticked")
		}
	})
	t.Run("chooser", func(t *testing.T) {
		chooser := NewSelect(nil, func(string) {})
		chooser.SetChoices(kinds(), words())
		window := focusedOn(t, chooser, chooser)
		spaceBar(t, window)
		if !chooser.IsOpen() {
			t.Fatal("the space bar left the chooser closed")
		}
		// The panel of grouped choices opens with the keyboard in its search
		// field, which is where the character of the press would land.
		if search, ok := window.Canvas().Focused().(*searchEntry); !ok || search.Text != "" {
			t.Errorf("the search field holds %q after the press that opened it", searchText(window))
		}
	})
}

// TestThePressThatMovesTheKeyboardLeavesNothingWhereItLands holds that a press
// whose button puts the keyboard in a field types nothing into it.
//
// Seen in the live window on 2026-12-08: the space bar on an example filled the
// editor and then typed a space in front of its first line.
func TestThePressThatMovesTheKeyboardLeavesNothingWhereItLands(t *testing.T) {
	press := func(t *testing.T, button func(field *Editor, window *fyne.Window) fyne.Focusable) string {
		t.Helper()
		field := NewEditor(func(string) {})
		var window fyne.Window
		control := button(field, &window)
		content := container.NewVBox(control.(fyne.CanvasObject), field.Framed())
		window = focusedOn(t, control, content)
		spaceBar(t, window)
		return field.Text
	}

	// The canary: the toolkit's own button acts on the key, and the character
	// that follows lands in the field it moved the keyboard to.
	leaked := press(t, func(field *Editor, window *fyne.Window) fyne.Focusable {
		return widget.NewButton("people-pl.yaml", func() { (*window).Canvas().Focus(field) })
	})
	if leaked != " " {
		t.Fatalf("the toolkit's button left %q in the field, so this press does not deliver the "+
			"character after the keyboard moved and proves nothing", leaked)
	}

	if typed := press(t, func(field *Editor, window *fyne.Window) fyne.Focusable {
		return NewButton("people-pl.yaml", func() { (*window).Canvas().Focus(field) })
	}); typed != "" {
		t.Errorf("the press of the button left %q in the field it moved the keyboard to", typed)
	}
}

// searchText is what the field holding the keyboard holds, for a message.
func searchText(window fyne.Window) string {
	if search, ok := window.Canvas().Focused().(*searchEntry); ok {
		return search.Text
	}
	return "(the keyboard is not in the search field)"
}
