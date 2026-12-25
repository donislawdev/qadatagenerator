package manifestview

import (
	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/pick"
)

// document says which of the two files a read or a failure was about.
type document int

const (
	theManifest document = iota
	theResponse
)

// reads is what is known about reading the two documents: the one being read now,
// and what the last attempt ended with.
type reads struct {
	// load is where a document is read, so that the thread which draws is free
	// while it happens.
	//
	// 🔴 It was read where the chooser answered until 2026-09-01, which is on
	// the thread that draws. This screen reads manifests of up to 48 MB and
	// then compares one against a record of what an application did, so the
	// window stopped repainting and stopped answering the keyboard for the
	// length of both. The file next door explains at length why a run may not
	// happen there. Nothing had applied the same sentence to a read.
	load background.Read
	// path is the file being read right now and what which of the two it is,
	// and nothing while none is. It is a state of its own because point eight
	// of the GUI checklist asks for a sentence rather than an unchanged
	// screen: a window that has not answered yet and one that has nothing to
	// say look alike, and telling them apart is the one thing a person cannot
	// do.
	path string
	what document
	// failed is what the last attempt to read ended with, nil when it worked,
	// and tried the file it was about, so that the band can name it after the
	// path has been let go of.
	failed    error
	tried     string
	triedWhat document
	// asked counts the reads, so that an answer which is no longer the latest
	// question is dropped rather than drawn over a newer one.
	asked int
}

// begin records that a file is being read, and returns the number end is asked
// about when the answer comes.
func (r *reads) begin(path string, what document) int {
	r.asked++
	r.path, r.what = path, what
	r.failed, r.tried, r.triedWhat = nil, path, what
	return r.asked
}

// end records that the read of that number is over, and reports whether it is
// still the one the screen waits for.
func (r *reads) end(wanted int) bool {
	if wanted != r.asked {
		return false
	}
	r.path = ""
	return true
}

// fail records why a file could not be read. The path is empty when it was the
// chooser that failed, before there was a file.
func (r *reads) fail(path string, what document, err error) {
	r.failed, r.tried, r.triedWhat = err, path, what
}

// going reports whether this one of the two documents is being read.
func (r *reads) going(what document) bool { return r.path != "" && r.what == what }

// lost reports whether the last attempt to read ended in a failure about this
// one of the two documents.
func (r *reads) lost(what document) bool { return r.failed != nil && r.triedWhat == what }

func (v *View) chooseManifest() {
	v.picker.Pick(pick.Ask{Kind: pick.File, Title: v.text.T(i18n.PickManifestTitle),
		Sorts: []pick.Sort{pick.JSON(v.text)}}, func(path string, err error) {
		if v.picked(path, err, theManifest) {
			v.readManifest(path)
		}
	})
}

func (v *View) chooseResponse() {
	v.picker.Pick(pick.Ask{Kind: pick.File, Title: v.text.T(i18n.PickResponseTitle),
		Sorts: []pick.Sort{pick.Answers(v.text)}}, func(path string, err error) {
		if v.picked(path, err, theResponse) && v.hasPromise {
			v.readResponse(path)
		}
	})
}

// picked reads the answer of a chooser for one of the two documents, and
// reports whether there is a file to read.
//
// A cancelled chooser hands back nothing and no error, and it leaves the screen
// exactly as it was. Turning a cancellation into an error message would tell a
// person something went wrong when they were the one who decided nothing
// should. A chooser that failed is said at the step it was opened from.
func (v *View) picked(path string, err error, what document) bool {
	if err != nil {
		v.unreadable("", what, err)
		return false
	}
	return path != ""
}

// readManifest reads a manifest and builds its screen off the thread that
// draws, and opens it there.
//
// Apart from the chooser so that a test can ask for it with no dialog, which
// cannot be answered without a person.
func (v *View) readManifest(path string) {
	text := v.text
	v.startReading(v.reads.load, path, theManifest, func() func() {
		promised, readErr := v.files.Manifest(path)
		if readErr != nil {
			return func() {
				v.hasPromise = false
				v.respond.Disable()
				v.unreadable(path, theManifest, readErr)
			}
		}
		// Built here, where the file was read, for the reason comparedWith
		// gives: on the thread that draws this is a window standing still for
		// as long as a large manifest takes to put into sentences.
		screen := Build(text, promised, nil)
		return func() { v.showManifest(promised, screen, path) }
	})
}

// readResponse reads a response record and compares it with the manifest open,
// both off the thread that draws, and puts the comparison on the screen there.
func (v *View) readResponse(path string) { v.compareWith(v.reads.load, path) }

// statusesChanged follows a change to what an HTTP status means. A response read
// off statuses is read again, because its verdicts are other ones now, and while
// a field cannot be read the comparison stays as it was.
func (v *View) statusesChanged() {
	path := v.responsePath
	if v.reads.going(theResponse) {
		path = v.reads.path
	}
	if path != "" && !v.reads.going(theManifest) && !v.statuses.Refusal().Refused() {
		v.compareWith(func(read func() func(), crashed func(error) func()) {
			v.again.Ask(func(*background.Stopper) func() { return read() }, crashed)
		}, path)
	}
	v.drawDetail()
	v.drawCommand()
}

// compareWith reads the response at a path in the given place of work and compares
// it with the manifest open.
func (v *View) compareWith(load background.Read, path string) {
	// Taken here, on the thread that draws, and handed to the read by value,
	// so that the comparison never reads the screen while it is worked out
	// somewhere else.
	text, promised, opened, statuses := v.text, v.promised, v.opened, v.statuses.Reading()
	v.startReading(load, path, theResponse, func() func() {
		actual, readErr := v.files.Response(path, statuses)
		if readErr != nil {
			return func() { v.unreadable(path, theResponse, readErr) }
		}
		screen, err := comparedWith(text, promised, actual)
		return func() {
			if opened != v.opened {
				// Another manifest was opened while this one was being
				// compared with the manifest before it.
				return
			}
			v.showCompared(actual, screen, err, path)
		}
	})
}

// startReading hands a read to the place of work, says on screen that it is
// going on, and puts the controls out of reach until it answers.
//
// # Why the answer is checked against a counter before it is used
//
// The buttons are disabled for the length of a read, so two reads cannot be
// asked for by anybody clicking. The counter is here anyway, because that
// sentence is about the controls and this one is about the screen: the day
// something else opens a document, an answer about the document before last
// would otherwise arrive second and be drawn over a newer one.
//
// The read itself builds what to do about it, on the goroutine that read, out
// of values it made there. Nothing is shared between the two threads.
func (v *View) startReading(load background.Read, path string, what document, read func() func()) {
	wanted := v.reads.begin(path, what)
	if v.showing == cardUnread {
		v.showing = cardEntry
	}
	v.freeze()
	v.drawBand()
	v.drawDetail()
	answered := func(act func()) func() {
		return func() {
			if !v.reads.end(wanted) {
				return
			}
			v.thaw()
			act()
		}
	}
	load(func() func() { return answered(read()) }, func(err error) func() {
		// A read that came apart goes where a read that failed goes. The
		// band names the file, and the failure names itself as a defect of
		// this build, so the two together say whose fault it is without this
		// screen having to decide.
		return answered(func() { v.unreadable(path, what, err) })
	})
}

// Reading reports whether a document is being read, for a caller with nobody
// looking at the screen.
func (v *View) Reading() bool { return v.reads.path != "" }

// unreadable puts a failed read in the band and in the card under the table.
func (v *View) unreadable(path string, what document, err error) {
	v.reads.fail(path, what, err)
	v.showing = cardUnread
	v.detail.ScrollToTop()
	v.drawBand()
	v.drawDetail()
	// The card is where the failure is said in full, so it is shown even with
	// no manifest open, when it is otherwise put away.
	v.foot.Show()
}

// freeze puts the two buttons out of reach for the length of a read.
//
// A control that cannot do anything yet says so by being unavailable rather
// than by being pressable and ignored. The button for a response record goes
// back to whatever it was, because whether it may be used at all is decided by
// there being a manifest open and not by this.
func (v *View) freeze() {
	v.open.Disable()
	v.respond.Disable()
}

func (v *View) thaw() {
	v.open.Enable()
	if v.hasPromise {
		v.respond.Enable()
	}
}

// Unread is what the last attempt to read a document ended with, or nothing.
func (v *View) Unread() error { return v.reads.failed }
