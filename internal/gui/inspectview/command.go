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
func (v *View) buildCommand() {
	v.stdinNote = paint.Text("", palette.TypeLabel, palette.TextSecondary)
	v.commandBar = parts.NewCommandLine(v.text.T(i18n.CommandCopy), v.text.T(i18n.CommandCopied),
		v.copyCommand, v.stdinNote)
	v.command = v.commandBar.OnScreen()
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
		v.command.Hide()
		return
	}
	line, fromInput := Command(v.found.Values(), v.foundKind)
	v.commandBar.SetText(line)
	if fromInput {
		v.stdinNote.Text = fmt.Sprintf(v.text.T(i18n.InspectCommandStdin), CommandValues)
		v.stdinNote.Show()
	} else {
		v.stdinNote.Text = ""
		v.stdinNote.Hide()
	}
	v.stdinNote.Refresh()
	v.command.Show()
}

// copyCommand puts the line in the clipboard, and the button says so for a
// moment, for the reason the Quick value screen gives: a clipboard cannot be
// seen, so a button that filled it and one that did nothing look the same.
func (v *View) copyCommand() {
	if v.clipboard == nil || v.commandBar.Line.Text == "" {
		return
	}
	v.clipboard.SetContent(v.commandBar.Line.Text)
	v.commandBar.Copy.Confirm()
}
