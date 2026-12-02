// Package chooser asks the file chooser of the system for a file or a folder:
// the dialog every other program on that computer opens (DEC-351).
//
// It knows the system and nothing of the window. The window says what it asks
// for, hands the question to another chooser when the system does not answer,
// and words what it heard (internal/gui/pick). The question and its answer are
// the same on every system (question.go). How it is asked is not, so each
// system has a file of its own, and on a system with none this package holds
// only the question.
//
// # Linux: the file chooser portal (portal_linux.go)
//
// The dialog of GNOME, of KDE, or of whatever the desktop put behind
// xdg-desktop-portal, asked over the session bus.
//
// The toolkit carries a client of the portal, github.com/rymdport/portal, and
// uses its file chooser only in a flatpak build. Read for this at v0.4.2, it
// does two things a chooser cannot afford. It decodes the address it is
// answered with as a query rather than a path, so a plus in the name of a file
// comes back as a space and names a file that is not there. And it takes the
// first signal the shared connection to the bus delivers as the answer, of any
// kind and from anybody, so the desktop changing its colours while the chooser
// is open ends the question with an error. So the question is asked here, on
// godbus, which the toolkit already brings into the window on Linux: on a
// connection of its own, listening for the one answer to the one request it
// made, and reading the address as the path it is.
//
// # Windows: the common item dialog (dialog_windows.go)
//
// The dialog of File Explorer, asked through COM. COM calls the methods of an
// object through a table of functions the object carries, and cgo calls only
// functions with a name, so a few lines of C name each method this package
// uses, and the guard holds that C to a list of its words (guard.CgoOwnC).
//
// # macOS: the open and save panels (panel_darwin.go)
//
// The panels of AppKit, asked in Objective-C, which the guard holds to its
// words the same way. A panel is shown with runModal on the thread that
// draws, and the window waits until it closes.
//
// It is not a sheet over the window, which would leave the window drawing.
// AppKit gives an open panel no list of kinds of file, so this package puts
// one under the files, and a list tells which kind was picked only to an
// object of a class written here. A sheet answers through a function Go
// exports, and cgo copies the C of a file that exports into two files, which
// a class cannot be in twice. A panel that waits on the thread that draws
// lets work in the background go on, since the toolkit queues what it hands
// to the window without a limit (fyne.Do, Fyne v2.8.3).
package chooser
