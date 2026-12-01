package parts

import (
	"fyne.io/fyne/v2"

	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// arrival is a button that has just taken the place of another in the same
// spot, waiting palette.SwapPause before a press means anything (UX-GUI-004).
//
// # Why a button waits at all
//
// The two buttons of a run stand in one place and mean opposite things, so a
// press aimed at one can land on the other. Seen in the audit of 2026-11-25: a
// press meant to stop a run arrived after the run had ended, on the button that
// starts one, and a second run began writing over the first. With replacing
// allowed it would have replaced what the first run had just written. The other
// way round is a double press on the button that starts a run, whose second half
// lands on the button that stops it.
//
// # Why it looks disabled while it waits
//
// A press that does nothing on a button that looks pressable is the silence this
// window refuses everywhere else. It is not Disable, though. The keyboard is
// handed to the arriving button in the same moment (Handover), and the toolkit
// does not give the keyboard to a disabled control, so a person working by
// keyboard would be thrown off the button they are about to need.
//
// # Why the wait ends on an animation of the toolkit
//
// For the reason confirmation gives: it ends on the thread that draws, where
// every other change to the button happens, and nothing here starts concurrent
// work. The animation runs once and ends on its tick at one, which the toolkit
// always sends last (internal/animation/runner.go:145 of v2.8.3), and the curve
// is linear so that no earlier tick can reach one. The test driver ticks such an
// animation at one as soon as it starts (test/driver.go:120), so the stored
// states of every screen show the button after its wait rather than during it.
type arrival struct {
	on bool
	// wait is the animation that ends the last wait. It stays after the wait is
	// over, so a test can tell a button that arrived from one that never did.
	wait *fyne.Animation
}

// start begins a wait, drawing through redraw at both ends. A second start
// before the end begins the wait again, because the button has arrived again.
func (a *arrival) start(redraw func()) {
	if a.wait != nil {
		a.wait.Stop()
	}
	a.on = true
	redraw()
	var wait *fyne.Animation
	wait = fyne.NewAnimation(palette.SwapPause, func(done float32) {
		// Only the current wait ends it, in case a tick of one stopped by a
		// newer arrival were still on its way.
		if done == 1 && a.wait == wait && a.on {
			a.on = false
			redraw()
		}
	})
	wait.Curve = fyne.AnimationLinear
	a.wait = wait
	wait.Start()
}
