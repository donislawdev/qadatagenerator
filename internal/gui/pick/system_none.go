//go:build !windows && (!linux || android) && (!darwin || ios)

package pick

import (
	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
)

// systemChooser is the chooser of the system this was built for, ready to ask
// over this window, or nothing when this build has none.
//
// None on a system the window is not released for, so every question there
// goes to the fallback. Linux, Windows and macOS have their own, in
// system_linux.go, system_windows.go and system_darwin.go.
func systemChooser(i18n.Catalogue, fyne.Window) (func(ask Ask, everything string, answered Answer), bool) {
	return nil, false
}
