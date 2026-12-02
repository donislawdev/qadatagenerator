// Package portal asks the file chooser portal of a Linux desktop for a file or
// a folder: the dialog of GNOME, of KDE, or of whatever the desktop put behind
// xdg-desktop-portal, which every program asking the portal gets (DEC-351).
//
// It knows the bus and the portal and nothing of the window. The window covers
// itself while a question stands, hands it to the fallback when the portal does
// not answer, and words what it heard (internal/gui/pick). On every other
// system this package is empty, because there the window asks the system's
// chooser another way.
//
// # Why the portal is spoken to here rather than through a library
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
package portal
