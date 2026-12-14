package quickview

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// Where values are worked out, and what the screen says while they are
// (DEC-368).
//
// # Why off the thread that draws
//
// Values of most kinds take microseconds. Measured on 2026-12-14, a hundred
// thousand of the slowest of them, passwords, took about 0.6 seconds with the
// start of the process included. A bcrypt hash takes as long as its cost asks,
// about a millisecond at the lowest cost and a third of a second at cost 12
// (DEC-363), so ten of them worked out where they were asked for would stop the
// window repainting and answering the keyboard for seconds. Every question goes
// to a place of work through background.Latest, the queue the recipe screen
// judges through, so a newer question stops the one in flight and only the
// newest answer reaches the screen.
//
// # Why the screen says nothing for the first quarter of a second
//
// Most answers arrive within a frame. A screen that swapped Generate for Stop
// at every press would flash the button on some of them, which reads as a
// fault. So the screen first looks when background.Every first looks, a
// quarter of a second in, and says it is working only if the answer has still
// not come.
//
// # Why the values stay while it works
//
// Nothing on a screen disappears while it refreshes (docs/17). The values stay
// until their replacement arrives, unless they are no longer an answer to what
// is being asked, which is the rule a refusal keeps them by (keepsValues).

// actionOf is the place of the one action: Generate, or Stop while values are
// still coming.
//
// One object holding both, so the row it stands in has one place for it, and
// as wide as the wider of the two at all times. A stack measures only what is
// shown, so without the floor every field after the button would move sideways
// each time one button took the place of the other.
func actionOf(generate, stop *parts.Button) *fyne.Container {
	stop.Hide()
	wide := max(generate.MinSize().Width, stop.MinSize().Width)
	return container.NewStack(paint.AtLeast(wide, 0, generate), paint.AtLeast(wide, 0, stop))
}

// ask hands a request to the place of work and puts the answer on the screen,
// unless a later question has asked again meanwhile.
//
// The look starts only when an answer is still coming once the question has
// been handed over. A place of work that answers where it is asked has already
// answered by then, which is every stored state and every test that does not
// hold the answer back on purpose.
func (v *View) ask(asked quick.Request) {
	v.waitingFor = asked.Count
	v.queue.Ask(func(stale *background.Stopper) func() {
		produced, err := quick.RunUntil(asked, stale)
		return func() { v.answered(asked, produced, err) }
	}, func(err error) func() {
		return func() { v.answered(asked, nil, err) }
	})
	if v.queue.Asking() != nil && v.looking == nil && v.work.Every != nil {
		v.looking = v.work.Every(v.look)
	}
}

// look is what the screen does each time it is looked at while an answer is
// coming: it turns to working the first time and says how many values are
// ready, and it stops looking once no answer is coming.
func (v *View) look() {
	asking := v.queue.Asking()
	if asking == nil {
		v.stopLooking()
		return
	}
	if !v.working {
		v.startWorking()
	}
	// A question asked again is told to stop, and its count belongs to the
	// question nobody is waiting for any more.
	ready := asking.Written()
	if asking.Asked() {
		ready = 0
	}
	v.told.SetText(fmt.Sprintf(v.text.T(i18n.QuickWorking), ready, v.waitingFor))
	v.settle()
}

// startWorking swaps Generate for Stop, and lets go of values that answer
// another question than the one being worked out.
func (v *View) startWorking() {
	v.working = true
	if !v.keepsValues() {
		v.show(nil, quick.Request{}, "")
	}
	v.generate.Hide()
	v.stop.Show()
	v.keys.Begin(v.stop, v.generate)
}

// doneWorking ends the look and gives Generate back, whatever ended the work.
func (v *View) doneWorking() {
	v.stopLooking()
	if !v.working {
		return
	}
	v.working = false
	v.stop.Hide()
	v.generate.Show()
	v.keys.End(v.generate, v.stop)
}

// stopLooking ends the look, if there is one.
func (v *View) stopLooking() {
	if v.looking != nil {
		v.looking()
		v.looking = nil
	}
}

// letGo drops the question in flight, for a press that ends in a refusal or in
// nothing chosen. Its answer would otherwise arrive after the screen had said
// something else, and put values over the sentence saying why there are none.
func (v *View) letGo() {
	v.queue.Forget()
	v.doneWorking()
}

// Stop drops the values still being worked out and keeps the ones on screen,
// which is what the button in place of Generate does.
//
// Exported for the reason Generate is: the stored states of this screen reach
// a stopped screen through the same call a person makes.
//
// The fields are left as they are, the seed included, because they say what
// the next press asks for and a person may have typed them. The line at the
// foot still reproduces the values on screen.
func (v *View) Stop() {
	if !v.working {
		return
	}
	v.letGo()
	said := v.text.T(i18n.QuickStopped)
	if len(v.values) > 0 {
		said += " " + v.text.T(i18n.QuickRefusedKept)
	}
	v.told.SetText(said)
	v.settle()
}

// Working reports whether the screen says that values are still coming, for a
// caller with nobody looking at the screen.
func (v *View) Working() bool { return v.working }

// Again draws new values of the same kind, which is what the Again button does,
// exported for the stored states the way Generate is.
func (v *View) Again() { v.again.Tapped(nil) }
