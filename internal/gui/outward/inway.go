package outward

import (
	"errors"
	"slices"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
)

// InTheWay is what already stands where the next run of one screen would put
// its files, asked off the thread that draws (UX-GUI-014).
//
// # Why before the run
//
// Until 2026-12-01 a person learnt that the files were there by pressing the
// button: the run refused and said "allow replacing" about a box called
// something else (audit of 2026-11-25). The answer about what a run would do is
// where a person decides, so it says it there, naming the box.
//
// # Why off the thread that draws, and asked again at every look
//
// The folder is typed one letter at a time, and a path on a network share takes
// as long to answer as the share does. Asked on the thread that draws, every
// letter would stop the window for that long. Each screen asks through a queue
// of its own, which keeps one question in flight and the newest waiting
// (background.Latest), so typing costs one question rather than one a letter.
//
// It asks again whenever the screen looks, not only when the place changes,
// because the disk changes without the screen knowing: a run writes the very
// files this warns about, and a person deletes them in a file manager. An answer
// the same as the last draws nothing, so a look that asks never leads to
// another look by itself.
//
// # What it does not cover
//
// What stands there is a fact of one moment, and the run asks again when it
// takes each name, so a file that appears after the last look is still refused
// at the run. A directory under one of the names is not said here, because the
// run refuses it before writing anything, in words of its own.
type InTheWay struct {
	text    i18n.Catalogue
	manager FileManager
	queue   *background.Latest
	// dir and names are the place last looked at, and found what stands there
	// as far as an answer about that place has come back.
	dir   string
	names []string
	found []string
	// looking is true inside Look, so an answer that arrives before Look
	// returns, which a place of work answering at once makes it do, is kept
	// rather than drawn from inside the drawing that asked.
	looking bool
}

// InTheWay makes the question for one screen, with a queue of its own, so a
// folder typed on one screen never stops a question asked by the other.
func (f Folders) InTheWay() *InTheWay {
	return &InTheWay{text: f.text, manager: f.manager, queue: background.NewLatest(f.read)}
}

// Look says where the next run would write, and answers with the names already
// standing there as files, as far as that is known now. redraw is called on the
// thread that draws when a later answer differs from this one.
//
// A place with no folder or no names has nothing in its way and is not asked
// about. A place other than the last one answers nothing until its own answer
// arrives, rather than what stood in another folder.
func (w *InTheWay) Look(dir string, names []string, redraw func()) []string {
	if dir == "" || len(names) == 0 {
		w.dir, w.names, w.found = "", nil, nil
		return nil
	}
	if dir != w.dir || !slices.Equal(names, w.names) {
		w.dir, w.names, w.found = dir, slices.Clone(names), nil
	}
	// Taken by value for the goroutine that asks, which reads nothing else of
	// this. The names are a copy no later look writes into.
	asked, askedNames, manager := w.dir, w.names, w.manager
	w.looking = true
	w.queue.Ask(func(*background.Stopper) func() {
		found := manager.FilesThere(asked, askedNames)
		return func() { w.answered(asked, askedNames, found, redraw) }
	}, func(error) func() {
		// A question that came apart knows nothing, and nothing is said. The
		// run still asks for itself and refuses with its own words.
		return func() {}
	})
	w.looking = false
	return w.found
}

// answered keeps what was found at the place still looked at, and draws when it
// differs from what is drawn.
func (w *InTheWay) answered(dir string, names, found []string, redraw func()) {
	if dir != w.dir || !slices.Equal(names, w.names) || slices.Equal(found, w.found) {
		return
	}
	w.found = found
	if !w.looking {
		redraw()
	}
}

// Said is the sentence about the files found, naming box, the screen's own
// label of the setting that allows replacing them, so the two cannot drift
// apart. replacing says whether that box is ticked.
func (w *InTheWay) Said(found []string, replacing bool, box string) string {
	next := w.text.T(i18n.FolderThereStops) + " " + box + "."
	if replacing {
		next = w.text.T(i18n.FolderThereReplaces) + " " + box + "."
	}
	return w.text.T(i18n.FolderThere) + " " + fault.Listed(found) + ". " + next
}

// Failure is what the screen says about a run that failed: the words every
// surface prints, except that a file already there is answered with the
// screen's own box rather than with "allow replacing", which names no control
// of this window (fault.Error.Marked says why the words may differ).
func (w *InTheWay) Failure(err error, box string) string {
	if !errors.Is(err, store.ErrTaken) {
		return fault.Says(err)
	}
	return err.Error() + ". " + w.text.T(i18n.FolderTakenDo) + " " + box + "."
}
