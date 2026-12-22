// Package running is one run of a screen that writes files: what it is doing,
// how somebody ends it, and what it left.
//
// The screen that damages a file and the screen that writes a recipe both run
// for as long as minutes, and what a person needs of either is the same: a count
// that moves, one button that stops, settings out of reach until it ends, the
// keyboard back where it stood, a window that waits, and the folder to open
// afterwards. Kept by each screen on its own it was the same dozen values and
// the same order of steps twice, and the order is the part that goes wrong.
//
// What a run says when it ends stays with the screen, because there the two
// differ: one counts damage and the other names files.
package running

import (
	"errors"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/damageparts"
	"github.com/donislawdev/qadatagenerator/internal/gui/outward"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// Stage is what a run is doing, and what came of the last one.
//
// # Why one value rather than a pair of flags
//
// A run going on, a run that has been asked to end, a run that wrote, one
// somebody stopped and one that failed are five things a person sees
// differently, and held as separate flags they can be set in combinations that
// mean nothing. Every drawing would then have to decide which flag wins.
type Stage int

const (
	// Ready is nothing run since what the screen shows last changed, which is
	// also where a screen with nothing on it stands.
	Ready Stage = iota
	// Going is a run going on.
	Going
	// Stopping is a run that has been asked to end and has not answered yet. It
	// is a stage of its own because the answer arrives after the record the run
	// is on, which is a moment a person can see, and a button that stayed
	// pressable would take a second press meaning nothing.
	Stopping
	// Wrote is a run that finished, whether or not everything ordered could be
	// done.
	Wrote
	// Stopped is a run somebody ended.
	Stopped
	// Failed is a run that ended on a failure.
	Failed
)

// Setup is what a run needs of the screen it belongs to.
type Setup struct {
	Text i18n.Catalogue
	Work background.Work
	// Folders makes the button that opens the folder a run wrote into.
	Folders outward.Folders
	// Start is the button that starts a run and Stop the one that ends it, of
	// which the screen shows one at a time (Run.Action).
	Start, Stop *parts.Button
	// Anchor is a control that is always on the screen, which the keyboard is
	// moved through (parts.Handover says why).
	Anchor parts.Anchor
	// Settings are what a run puts out of reach and gives back.
	//
	// Everything a run reads is taken by value before it starts, so this is not
	// what makes a run safe. It is what stops a person from believing they have
	// changed something that is about to be written.
	Settings []fyne.Disableable
	// Going and Stopping are the sentences said while a run goes on, and once it
	// has been asked to end.
	Going, Stopping i18n.Key
	// Draw draws everything that depends on the run.
	Draw func()
}

// Run is the run of one screen, whose result is a T.
//
// Everything here happens on the thread that draws. The work itself happens
// where background.Work puts it, and comes back through that thread.
type Run[T any] struct {
	setup  Setup
	stage  Stage
	result T
	failed error

	// into is the directory the last run was handed, and folder the button that
	// shows it once the run has ended (DEC-336). The directory is kept rather
	// than read from the field at the press, so the button names the folder of
	// the run whatever the field says by then.
	into   string
	folder *outward.Opener
	// keys moves the keyboard off the button a run takes away, and back when the
	// run ends.
	keys parts.Handover

	// The rest is there only while a run goes on. halt is how it is asked to
	// end, progress how much it has written, looking stops the count being
	// looked at (UX-GUI-005), and letGo gives back the window held for it.
	halt     *background.Stopper
	progress *damageparts.Progress
	looking  func()
	letGo    func()
}

// Over is the run of a screen, with nothing run yet.
func Over[T any](setup Setup) *Run[T] {
	r := &Run[T]{setup: setup, keys: parts.Handover{Anchor: setup.Anchor}}
	r.folder = setup.Folders.Opener(func() string { return r.into })
	return r
}

// Begin starts a run that writes records records into the folder into.
//
// hand gives the work to the place it is done in, with the way to ask it to end
// and where its answer goes. It is a call rather than the work itself, because
// each kind of run has a port of its own (background.Work says why).
//
// Whether a run may start is the question of the screen, asked before this.
func (r *Run[T]) Begin(into string, records int, hand func(halt *background.Stopper, done func(T, error))) {
	r.into = into
	r.folder.Forget()
	halt := background.NewStopper()
	r.halt = halt
	r.progress = damageparts.NewProgress(r.setup.Text, records)
	r.looking = r.progress.Follow(r.setup.Work.Every, halt)
	r.stage = Going
	r.reach(false)
	r.setup.Draw()
	// Before the work is handed over rather than after it, because a place of
	// work that answers straight away carries the run out inside this call and
	// the end of the run has a keyboard of its own to place.
	r.keys.Begin(r.setup.Stop, r.setup.Start)
	r.letGo = r.setup.Work.HoldWindow(r.Stop)
	hand(halt, r.finished)
}

// Stop asks a run in flight to end.
//
// A run stops between records and nowhere else, so this is an ask rather than
// an order, and the screen says so while it waits.
func (r *Run[T]) Stop() {
	if r.stage != Going {
		return
	}
	r.halt.Stop()
	r.stage = Stopping
	r.setup.Draw()
}

// finished is what a run answers with, back on the thread that draws.
func (r *Run[T]) finished(result T, err error) {
	r.looking()
	r.looking, r.progress, r.halt = nil, nil, nil
	r.result, r.failed = result, err
	switch {
	case err == nil:
		r.stage = Wrote
		r.folder.Wrote()
	case errors.Is(err, background.ErrStopped):
		r.stage = Stopped
		r.folder.Forget()
	default:
		r.stage = Failed
		r.folder.Failed(r.setup.Draw)
	}
	r.reach(true)
	r.setup.Draw()
	r.keys.End(r.setup.Start, r.setup.Stop)
	// Last, because letting go may give the window up when somebody asked for it
	// during the run, and nothing is drawn on a window that has gone.
	letGo := r.letGo
	r.letGo = nil
	letGo()
}

// reach puts every setting of a run out of reach, or gives them back.
func (r *Run[T]) reach(usable bool) {
	for _, control := range r.setup.Settings {
		if usable {
			control.Enable()
			continue
		}
		control.Disable()
	}
}

// Forget lets go of what the last run left, which a screen asks for the moment
// anything the run was made from changes: a result kept beside settings it was
// not made with would belong to neither (DEC-245, DEC-246). The files of that
// run are still on the disk.
//
// A run going on is not forgotten, because for as long as it goes on it is the
// newest thing there is to say.
func (r *Run[T]) Forget() {
	if r.Busy() {
		return
	}
	var nothing T
	r.stage, r.result, r.failed = Ready, nothing, nil
	r.folder.Forget()
}

// Stage is what the run is doing, or what came of the last one.
func (r *Run[T]) Stage() Stage { return r.stage }

// Busy reports whether a run is going on.
func (r *Run[T]) Busy() bool { return r.stage == Going || r.stage == Stopping }

// Result is what the last run produced, which is nothing worth reading after one
// that failed.
func (r *Run[T]) Result() T { return r.result }

// Failure is why the last run failed or that somebody stopped it, or nil.
func (r *Run[T]) Failure() error { return r.failed }

// Into is the folder the last run was handed.
func (r *Run[T]) Into() string { return r.into }

// Folder is the button that opens the folder of the last run.
func (r *Run[T]) Folder() fyne.CanvasObject { return r.folder.OnScreen() }

// WithFolder is what a screen says about a run that failed, followed by the
// button that opens its folder while there is one to open.
//
// # Why the folder opens after a run that failed as well as after one that wrote
//
// The reasons a run fails at the disk mostly tell a person to do something in
// that folder: a file already there to delete, a marker of a stopped run to
// delete, a directory standing where a file goes (DEC-336). The one that does
// not, a folder that could not be made, gets no button, and outward.Opener says
// how that is known. A run somebody stopped wrote nothing and gets none either.
func (r *Run[T]) WithFolder(said ...fyne.CanvasObject) []fyne.CanvasObject {
	if r.folder.Shown() {
		return append(said, r.folder.OnScreen())
	}
	return said
}

// Action is the one button a screen shows about a run: the one that starts it,
// pressable when ready says so, or the one that ends it.
//
// Never both, because a run in flight has one way out and a screen at rest has
// one way forward, and a person looks in one place for either. The button that
// cannot start anything is disabled rather than gone, with its reason in the
// card beside it: a control that vanishes leaves a person looking for it.
func (r *Run[T]) Action(ready bool) fyne.CanvasObject {
	shown, usable := r.setup.Start, ready
	if r.Busy() {
		shown, usable = r.setup.Stop, r.stage == Going
	}
	if usable {
		shown.Enable()
	} else {
		shown.Disable()
	}
	return shown.OnScreen()
}

// Says is what a screen says while a run goes on: that it does, and how many
// records are written so far.
//
// # Why there is nothing here that moves
//
// A bar that travels is what every other program shows. Both of the toolkit's
// endless indicators animate from the moment they are shown and take their
// geometry from a clock, so it would be part of the stored tree of every screen,
// and the guard comparing those trees would be red or green depending on when it
// ran. The count is what moves instead, and it moves only when records are
// written (damageparts.Progress).
func (r *Run[T]) Says() fyne.CanvasObject {
	said := r.setup.Going
	if r.stage == Stopping {
		said = r.setup.Stopping
	}
	lines := []fyne.CanvasObject{paint.Paragraph(r.setup.Text.T(said))}
	if r.progress != nil {
		lines = append(lines, r.progress.OnScreen())
	}
	// One column under the mark, so the count stands where the sentence starts.
	return paint.Marked(paint.IconInfo, palette.TextAccent,
		paint.Column(palette.NameStepTight, lines...))
}
