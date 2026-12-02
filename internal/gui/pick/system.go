//go:build (linux && !android) || windows || (darwin && !ios)

package pick

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"

	"github.com/donislawdev/qadatagenerator/internal/adapter/chooser"
)

// What every system with a chooser of its own shares: the question it is
// asked, and the window it stands over. How each one is asked, and what the
// window does meanwhile, is in the file of that system.

// questionOf is the question the system's chooser is asked for an Ask over a
// window.
func questionOf(ask Ask, everything string, window fyne.Window) chooser.Question {
	question := chooser.Question{Kind: kindOf(ask.Kind), Parent: parentOf(window), Title: ask.Title,
		Everything: everything, In: ask.In, Name: ask.Name}
	for _, sort := range ask.Sorts {
		question.Sorts = append(question.Sorts, chooser.Sort{Name: sort.Name, Patterns: sort.Patterns})
	}
	return question
}

// kindOf is the kind of question the system is asked for a kind asked here.
// Written out rather than converted, so that a kind added on either side is a
// choice rather than a number that happens to match.
func kindOf(kind Kind) chooser.Kind {
	switch kind {
	case Folder:
		return chooser.Folder
	case NewFile:
		return chooser.NewFile
	default:
		return chooser.File
	}
}

// parentOf is the window the chooser stands over, as the system names it, and
// nothing on Wayland, which names a window to no other program the toolkit
// speaks to. Nothing on macOS either, whose panel waits on the thread that
// draws rather than over one window.
func parentOf(window fyne.Window) uintptr {
	native, ok := window.(driver.NativeWindow)
	if !ok {
		return 0
	}
	var parent uintptr
	native.RunNative(func(context any) {
		switch system := context.(type) {
		case driver.X11WindowContext:
			parent = system.WindowHandle
		case driver.WindowsWindowContext:
			parent = system.HWND
		}
	})
	return parent
}
