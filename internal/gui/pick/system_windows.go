//go:build windows

package pick

import (
	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/chooser"
	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
)

// The chooser of Windows is the dialog of File Explorer (internal/adapter/
// chooser, DEC-351). This file is the window's half: it asks off the thread
// that draws and hands the question to the fallback when the dialog cannot be
// shown, which is what a computer without one, Windows Server without its
// desktop, has.
//
// Unlike Linux, nothing covers the window meanwhile. The dialog stands over it
// and Windows keeps it still until the dialog closes, as it does for every
// program, so the window has nothing to explain and nothing a person could
// press in the wrong place. A press in the moment before the dialog appears is
// the one Picker already refuses while a question stands.
func systemChooser(text i18n.Catalogue, window fyne.Window) (func(ask Ask, everything string, answered Answer), bool) {
	return func(ask Ask, everything string, answered Answer) {
		throughTheDialog(text, window, ask, everything, answered)
	}, true
}

// throughTheDialog asks the dialog off the thread that draws and says what it
// answered there.
func throughTheDialog(text i18n.Catalogue, window fyne.Window, ask Ask, everything string, answered Answer) {
	question := questionOf(ask, everything, window)
	background.ReadInBackground(func() func() {
		got := chooser.Ask(question)
		return func() {
			if got.Outcome == chooser.Unanswered {
				fallback(text, window, ask, answered)
				return
			}
			answered(got.Path, nil)
		}
	}, func(err error) func() {
		return func() { answered("", err) }
	})
}
