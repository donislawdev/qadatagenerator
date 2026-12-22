package takeview

import (
	"path/filepath"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
)

// dropping is a file dropped onto the window while it is read, and what the
// screen goes back to if it cannot be read.
//
// # Why a drop that cannot be read leaves the open file in place
//
// The whole window takes a drop, so a drop reaches this screen wherever it
// lands, and a folder or a picture let go of over the window is an ordinary
// slip. Read the way a chosen file is read, a drop that could not be read let
// go of the file that was open and of what its last run did, and the screen
// was left saying only that something else could not be read (reported by
// the owner on 2026-12-08). A drop that cannot be read now changes nothing and
// says why over the window.
//
// A file the person chose is still read the way it was, because choosing a
// file is a decision rather than a slip, and the screen with nothing open
// still says in its band why a file could not be read. A drop of the file
// that is open is reading it again, and a file that is no longer readable is
// said as any other, because what the screen showed of it is no longer true.
type dropping struct {
	// path is the dropped file, and nothing when no drop is being read.
	path string
	// back is the file whose reading the drop stopped, and nothing when no
	// file was being read. The person asked for it last, so a drop that
	// cannot be read reads it again rather than leaving the screen on the
	// file before it, read under settings the fields may no longer show.
	back string
}

// Dropped takes a file dropped onto the window.
//
// Only the first is taken, and a drop of several says so by acting on one
// rather than by damaging whichever the system happened to list last. This mode
// works on one file at a time, which is a property of the mode rather than of
// the screen.
func (v *View) Dropped(dropped []fyne.URI) {
	if len(dropped) == 0 || v.run.Busy() {
		// Nothing may take the file away from a run that is walking it, and
		// a drop is not even remembered then, so that nothing of it is left
		// to meet the next read.
		return
	}
	// The path of a dropped file comes with forward slashes on Windows, where
	// a chosen file has the separator of the system. Cleaned, the open file
	// dropped again is recognised as that file, and the line for a terminal
	// names it the way the system does.
	path := filepath.Clean(dropped[0].Path())
	back := v.reading
	if back == v.drop.path {
		// The read going on is an earlier drop, so what it stopped is what
		// this one stops as well.
		back = v.drop.back
	}
	v.drop = dropping{path: path, back: back}
	v.Open(path)
}

// leavesInPlace reports whether a read of path that failed is this drop, and
// there is something on the screen it should not take away.
func (d dropping) leavesInPlace(path string, v *View) bool {
	if d.path == "" || path != d.path || path == v.path {
		return false
	}
	return v.opened != nil || d.back != ""
}

// refuseDrop puts back what the drop would have replaced and says why the
// dropped file was not opened.
func (v *View) refuseDrop(d dropping, err error) {
	v.unread = nil
	stays := v.path
	if d.back != "" {
		stays = d.back
		v.Open(d.back)
	} else {
		v.redraw()
	}
	// What stays comes first, since that is what a person who let go of the
	// wrong thing wants to know, and the reason after it ends the way the
	// failure words it.
	v.asking.Ask(v.text.T(i18n.TakeDropNotOpened),
		filepath.Base(stays)+" "+v.text.T(i18n.TakeDropKept)+" "+fault.Says(err),
		parts.Reply{Words: v.text.T(i18n.ToolkitOK)})
}

// Asked is what the screen says over the window and waits for an answer to,
// or nothing, so that a test can answer it the way a person would.
func (v *View) Asked() *parts.Question { return v.asking.Open() }
