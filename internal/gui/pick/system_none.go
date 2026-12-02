//go:build !windows && (!linux || android)

package pick

import (
	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
)

// systemChooser is the chooser of the system this was built for, ready to ask
// over this window, or nothing when this build has none.
//
// None yet on macOS: its chooser comes in its own part of DEC-351, in a file
// built for it alone, and until then every question there goes to the
// fallback. Linux and Windows have their own, in system_linux.go and
// system_windows.go.
func systemChooser(i18n.Catalogue, fyne.Window) (func(ask Ask, everything string, answered Answer), bool) {
	return nil, false
}
