package inspectview

import (
	"fmt"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// buildCommand makes the band at the foot: the line that checks the same values
// in a terminal, the button that copies it, and the sentence under it, which
// stands there only when the line reads the values from standard input.
func (v *View) buildCommand(clipboard parts.Clipboard) {
	v.commandBar = parts.NewCommandLine(v.text.T(i18n.CommandCopy), v.text.T(i18n.CommandCopied),
		clipboard, paint.Text("", palette.TypeLabel, palette.TextSecondary))
}

// drawCommand writes the line for the answers on the screen, the values and the
// kind they were checked with, rather than for what the field holds this
// moment: a check still going on is about text the screen has not answered,
// and a line that ran it would print something the screen does not show.
//
// The band is not there while there are no answers, as on the Quick value
// screen, because a line checking nothing is a line nobody can use.
func (v *View) drawCommand() {
	if !v.answered || v.found.Empty() || v.found.Refused.Refused() || v.crashed != nil {
		v.commandBar.SetText("")
		return
	}
	line, fromInput := Command(v.found.Values(), v.foundKind)
	note := v.commandBar.Note
	if fromInput {
		note.Text = fmt.Sprintf(v.text.T(i18n.InspectCommandStdin), CommandValues)
		note.Show()
	} else {
		note.Text = ""
		note.Hide()
	}
	note.Refresh()
	v.commandBar.SetText(line)
}
