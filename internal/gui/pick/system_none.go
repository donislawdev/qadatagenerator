package pick

import "fyne.io/fyne/v2"

// systemChooser is the chooser of the system this was built for, when it has
// one that answers, ready to ask over this window.
//
// None yet on any system: the choosers of Linux, Windows and macOS come in
// their own parts of DEC-351, each in a file built for its system alone, and
// until then every question goes to the fallback.
func systemChooser(fyne.Window) (func(ask Ask, everything string, answered Answer), bool) {
	return nil, false
}
