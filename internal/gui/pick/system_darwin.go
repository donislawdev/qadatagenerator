//go:build !ios

package pick

import (
	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/chooser"
	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
)

// The chooser of macOS is the open or save panel of AppKit (internal/adapter/
// chooser, DEC-351). This file is the window's half: it asks on the thread
// that draws, which is where AppKit shows a panel, and hands the question to
// the fallback when no panel was shown.
//
// Nothing covers the window meanwhile, and nothing has to. The panel runs on
// that thread until it closes, so the window waits for it as every program's
// window waits for a panel shown that way, and no press reaches it.
func systemChooser(text i18n.Catalogue, window fyne.Window) (func(ask Ask, everything string, answered Answer), bool) {
	return func(ask Ask, everything string, answered Answer) {
		got := chooser.Ask(questionOf(ask, everything, window))
		if got.Outcome == chooser.Unanswered {
			fallback(text, window, ask, answered)
			return
		}
		answered(got.Path, nil)
	}, true
}
