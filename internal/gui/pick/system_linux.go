//go:build linux && !android

package pick

import (
	"context"
	"errors"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/chooser"
	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
)

// The chooser of a Linux desktop is the one its file chooser portal shows
// (internal/adapter/chooser, DEC-351). This file is the window's half: it
// covers the window while the question stands, says what came back, and hands
// the question to the fallback when no portal answers, so that a press never
// ends in nothing. That happens when no session bus is there, when no portal
// or no chooser behind it answers, when the portal is too old to choose a
// folder, and when it ends a question some way other than a person choosing or
// cancelling.
func systemChooser(text i18n.Catalogue, window fyne.Window) (func(ask Ask, everything string, answered Answer), bool) {
	return func(ask Ask, everything string, answered Answer) {
		throughThePortal(text, window, ask, everything, answered)
	}, true
}

// throughThePortal asks the portal off the thread that draws, with the window
// covered by Waiting until it answers.
func throughThePortal(text i18n.Catalogue, window fyne.Window, ask Ask, everything string, answered Answer) {
	question := questionOf(ask, everything, window)
	asked, stop := context.WithCancel(context.Background())
	waiting := Waiting(text, stop)
	waiting.Show(window, ask.Title)
	background.ReadInBackground(func() func() {
		got := chooser.Ask(asked, question)
		stop()
		return func() {
			waiting.Withdraw()
			switch got.Outcome {
			case chooser.Unanswered:
				fallback(text, window, ask, answered)
			case chooser.Elsewhere:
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
