//go:build !linux || android

package pick

import (
	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
)

// systemChooser is the chooser of the system this was built for, ready to ask
// over this window, or nothing when this build has none.
//
// None yet on Windows and macOS: their choosers come in their own parts of
// DEC-351, each in a file built for its system alone, and until then every
// question there goes to the fallback. Linux has its own in system_linux.go.
func systemChooser(i18n.Catalogue, fyne.Window) (func(ask Ask, everything string, answered Answer), bool) {
	return nil, false
}
