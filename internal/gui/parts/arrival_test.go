package parts

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// 🔴 A button that has just taken the place of another takes no press until its
// pause is over, by pointer or by keyboard, and looks disabled for as long
// (UX-GUI-004).
//
// The pause is set by hand, because the test driver ends the animation behind
// it the moment it starts (the reason is beside arrival). Set by hand it is the
// state a person meets between Arrive and the last tick of that animation.
func TestAButtonThatHasJustArrivedTakesNoPressUntilItsPauseIsOver(t *testing.T) {
	presses := 0
	button := NewPrimaryButton("Generate this dataset", func() { presses++ })
	press := func() {
		test.Tap(button)
		button.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
		button.TypedRune(' ')
	}
	// The canary: the same three presses count on a button at rest, so a button
	// that ignored every press could not pass what follows.
	press()
	if presses != 3 {
		t.Fatalf("a button at rest took %d of three presses, so the rest proves nothing", presses)
	}

	button.arrival.on = true
	button.Refresh()
	press()
	if presses != 3 {
		t.Errorf("a button that had just arrived took %d presses meant for the one it replaced", presses-3)
	}
	if fills, _ := drawnBy(button); holds(fills, palette.Ink(palette.FillPrimary)) {
		t.Error("a button that takes no press is still painted as the action of the screen")
	}
	if button.Disabled() {
		t.Error("the pause disabled the button, and the toolkit gives no keyboard to a disabled control")
	}

	button.Arrive()
	before := presses
	press()
	if presses != before+3 {
		t.Errorf("once its pause was over the button took %d of three presses", presses-before)
	}
	if fills, _ := drawnBy(button); !holds(fills, palette.Ink(palette.FillPrimary)) {
		t.Error("once its pause was over the button still looks disabled")
	}
}

// The button that takes the place of the other at either end of a run waits,
// whether or not anybody was at the keyboard. The handover is built with no
// anchor, so it finds no canvas and has no keyboard to move, which is how a run
// started with the mouse looks to it.
func TestTheButtonsOfARunWaitWheneverTheyTradePlaces(t *testing.T) {
	stop := NewButton("Stop this run", nil)
	generate := NewPrimaryButton("Generate this dataset", nil)
	if stop.arrival.wait != nil || generate.arrival.wait != nil {
		t.Fatal("a fresh button has already arrived, so the rest proves nothing")
	}
	var keys Handover

	keys.Begin(stop, generate)
	if stop.arrival.wait == nil {
		t.Error("the button that stops a run took the place of the other without waiting")
	}
	keys.End(generate, stop)
	if generate.arrival.wait == nil {
		t.Error("the button that starts a run took the place of the other without waiting")
	}
}
