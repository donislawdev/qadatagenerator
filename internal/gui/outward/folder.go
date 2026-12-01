package outward

import (
	"errors"
	"path/filepath"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
)

// The folder a run wrote into, shown in the file manager of the system when a
// person presses Open folder (DEC-336).
//
// # Why the system call is not in this package
//
// A folder is opened differently on each system, and on Windows not the way
// the toolkit opens a page: a folder under a Polish or Japanese name did not
// open that way and nothing said so (measured 2026-11-24). The call for each system
// lives in the program that opens the window, under the guards that allow it
// (cmd/qadg-gui, folder_*.go), and this package is handed the result as a
// FileManager. Asking whether the folder is there belongs with that call too:
// no package of the window reads the disk itself.

// FileManager shows a folder in the file manager of the system.
//
// The path handed in is whole. A path that names no folder is answered with
// ErrNoFolder rather than handed on, so the window says in its own words that
// the folder is gone, instead of whatever each system answers about a path it
// cannot find.
type FileManager interface {
	ShowFolder(path string) error
	// HasFolder reports whether there may be a folder at path to show. It is
	// false exactly for a path ShowFolder would answer with ErrNoFolder, so the
	// button stands for every press that could open something.
	HasFolder(path string) bool
	// FilesThere is every name of names already standing in dir as a file, in
	// the order given, which a run into dir would refuse unless it may
	// replace them, and would replace if it may.
	FilesThere(dir string, names []string) []string
}

// ErrNoFolder is the answer of a file manager asked to show a folder that is
// not there, or a path that is a file.
var ErrNoFolder = errors.New("there is no folder at this path")

// Folders is the Open folder button of the two screens that write, and what
// pressing it does.
//
// One value handed to both screens, built once where the window is assembled,
// so the button looks and answers the same on both and a third screen that
// writes gets it by asking for it rather than by copying it.
type Folders struct {
	text    i18n.Catalogue
	manager FileManager
	read    background.Read
	refused Refused
}

// NewFolders is the button maker for one window: its words, the file manager
// of its system, its place of work off the thread that draws, and the dialog
// that says why a folder did not open.
func NewFolders(text i18n.Catalogue, manager FileManager, read background.Read, refused Refused) Folders {
	return Folders{text: text, manager: manager, read: read, refused: refused}
}

// Opener makes the button for one screen.
//
// where is asked at the press and when a run fails rather than at the making,
// because the button is made once with the screen and the folder is the one the
// last run wrote into.
func (f Folders) Opener(where func() string) *Opener {
	button := parts.NewButton(f.text.T(i18n.FolderOpen), func() { f.open(where()) })
	button.ShowIcon(paint.IconFolder)
	return &Opener{button: button, folders: f, where: where}
}

// Opener is the Open folder button of one screen, which stands after a run only
// while the folder of that run is there to open (UX-GUI-015).
//
// # Why a run that failed has to ask
//
// Most reasons a run fails at the disk ask a person to do something in its
// folder, which is why the button stands after a failure at all (DEC-336). One
// does not: a folder that could not be made, because the path runs through a
// file or through a place nobody may write. Until 2026-12-01 the button stood
// after that one too, and pressing it opened a dialog saying the folder is not
// there, which was the first thing the run had said (audit of 2026-11-25,
// /etc/passwd/x). So a failure asks, off the thread that draws, and the button
// stands once the answer is that the folder may be there.
//
// A run that wrote made its folder, so the button stands after it without
// asking. A run somebody stopped wrote nothing, and its screen offers no button.
type Opener struct {
	button  *parts.Button
	folders Folders
	where   func() string
	// there is whether the button stands after the last run.
	there bool
	// told counts the runs this opener heard about, so that an answer about
	// the folder of an earlier run is dropped rather than drawn.
	told int
}

// Wrote says the last run wrote into its folder, which is therefore there.
func (o *Opener) Wrote() {
	o.told++
	o.there = true
}

// Forget says the last run left nothing to open: one somebody stopped, or one
// going on.
func (o *Opener) Forget() {
	o.told++
	o.there = false
}

// Failed says the last run failed and asks whether its folder is there. known
// is called on the thread that draws when the answer is that it may be, so the
// screen draws the button, and not at all otherwise.
func (o *Opener) Failed(known func()) {
	o.Forget()
	run := o.told
	o.folders.has(o.where(), func(there bool) {
		if o.told != run || !there {
			return
		}
		o.there = true
		known()
	})
}

// Shown reports whether the button stands after the last run.
func (o *Opener) Shown() bool { return o.there }

// OnScreen is the button at its own width, at the start of its line.
func (o *Opener) OnScreen() fyne.CanvasObject {
	return paint.Lead(o.button.OnScreen(), paint.Spacer())
}

// has asks, off the thread that draws, whether dir may be a folder, and answers
// on that thread. A reading that comes apart answers that it may: the button
// then stands, and a press says why the folder did not open, which is the more
// useful of the two ways to be wrong.
func (f Folders) has(dir string, answer func(bool)) {
	whole := wholePath(dir)
	f.read(func() func() {
		there := f.manager.HasFolder(whole)
		return func() { answer(there) }
	}, func(error) func() { return func() { answer(true) } })
}

// wholePath is dir with its root, or dir as it was when no root can be found.
func wholePath(dir string) string {
	whole, err := filepath.Abs(dir)
	if err != nil {
		return dir
	}
	return whole
}

// open shows one folder, off the thread that draws.
//
// # Why off the thread that draws
//
// Asking whether a folder on a network share is there can take as long as the
// share takes to answer, and Windows may wait on the file manager it hands the
// folder to. Either on the thread that draws would stop the window answering.
//
// # Why the path is made whole here
//
// A run writes to the path in its field as it was typed, and a path without a
// root counts from where this program stands, so making it whole here names the
// same folder. The file manager is another program standing somewhere else, and
// the dialog shows the whole path because a part of one is no way to find a
// folder by hand.
func (f Folders) open(dir string) {
	whole := wholePath(dir)
	tell := func(reason error) func() {
		message := f.text.T(i18n.FolderRefusedBody) + paragraph + whole +
			paragraph + f.text.T(i18n.FolderRefusedReason) + line + reason.Error()
		if errors.Is(reason, ErrNoFolder) {
			message = f.text.T(i18n.FolderRefusedMissing) + paragraph + whole
		}
		return func() { f.refused(f.text.T(i18n.FolderRefusedTitle), message) }
	}
	f.read(func() func() {
		if err := f.manager.ShowFolder(whole); err != nil {
			return tell(err)
		}
		return nil
	}, tell)
}
