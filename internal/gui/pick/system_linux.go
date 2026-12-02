//go:build linux && !android

package pick

import (
	"context"
	"errors"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/portal"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
)

// The chooser of a Linux desktop is the one its file chooser portal shows
// (internal/adapter/portal, DEC-351). This file is the window's half: it covers
// the window while the question stands, says what came back, and hands the
// question to the fallback when no portal answers, so that a press never ends
// in nothing. That happens when no session bus is there, when no portal or no
// chooser behind it answers, when the portal is too old to choose a folder,
// and when it ends a question some way other than a person choosing or
// cancelling.
func systemChooser(text i18n.Catalogue, window fyne.Window) (func(ask Ask, everything string, answered Answer), bool) {
	return func(ask Ask, everything string, answered Answer) {
		throughThePortal(text, window, ask, everything, answered)
	}, true
}

// throughThePortal asks the portal off the thread that draws, with the window
// covered by Waiting until it answers.
func throughThePortal(text i18n.Catalogue, window fyne.Window, ask Ask, everything string, answered Answer) {
	question := portal.Question{Kind: onThePortal(ask.Kind), Parent: parentOf(window), Title: ask.Title,
		Everything: everything, In: ask.In, Name: ask.Name}
	for _, sort := range ask.Sorts {
		question.Sorts = append(question.Sorts, portal.Sort{Name: sort.Name, Patterns: sort.Patterns})
	}
	asked, stop := context.WithCancel(context.Background())
	waiting := Waiting(text, stop)
	waiting.Show(window, ask.Title)
	background.ReadInBackground(func() func() {
		got := portal.Ask(asked, question)
		stop()
		return func() {
			waiting.Withdraw()
			switch got.Outcome {
			case portal.Unanswered:
				fallback(text, window, ask, answered)
			case portal.Elsewhere:
				answered("", errors.New(got.Path+" "+text.T(i18n.PickNotHere)))
			default:
				answered(got.Path, nil)
			}
		}
	}, func(err error) func() {
		stop()
		return func() {
			waiting.Withdraw()
			answered("", err)
		}
	})
}

// onThePortal is the kind of question the portal is asked for a kind asked
// here. Written out rather than converted, so that a kind added on either side
// is a choice rather than a number that happens to match.
func onThePortal(kind Kind) portal.Kind {
	switch kind {
	case Folder:
		return portal.Folder
	case NewFile:
		return portal.NewFile
	default:
		return portal.File
	}
}

// parentOf is the window the chooser stands over, in the form the portal
// reads, and nothing on Wayland, where the chooser then may open behind this
// window, which is what Waiting tells a person.
func parentOf(window fyne.Window) string {
	native, ok := window.(driver.NativeWindow)
	if !ok {
		return ""
	}
	parent := ""
	native.RunNative(func(context any) {
		if x11, isX11 := context.(driver.X11WindowContext); isX11 && x11.WindowHandle != 0 {
			parent = portal.X11Parent(x11.WindowHandle)
		}
	})
	return parent
}
