package takeview

import (
	"strings"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
)

// buildCommand makes the line that would do this in a terminal, once.
//
// # Why this screen carries one at all
//
// docs/08 asks for it on every screen that produces something, and gives the
// reason in the same breath: without it the window and the command line stop
// being one product. Measured on 2026-09-08, nothing in internal/gui contained
// the words, so the rule had been written down for as long as the window had
// existed and nothing had ever held it.
//
// This screen is the one where it matters most. It carries ten settings, and
// somebody who has just worked out the ten they want is exactly the person who
// then has to put them into a pipeline.
//
// The band is parts.CommandLine, the one every screen with a command carries,
// and the line stands whole in it rather than cut (UX-GUI-028). This screen
// has the longest line of them, with ten settings and two paths.
func (v *View) buildCommand() {
	v.commandBar = parts.NewCommandLine(v.text.T(i18n.CommandCopy), v.text.T(i18n.CommandCopied),
		v.putCommandInClipboard, nil)
	v.command, v.copyCommand = v.commandBar.Line, v.commandBar.Copy
}

// commandBand is the band at the foot of the screen holding the line and the
// button that copies it.
func (v *View) commandBand() fyne.CanvasObject { return v.commandBar.OnScreen() }

// drawCommand writes the line out again, and hides the band while there is
// no file to write it about.
//
// A command with no file is a command that refuses, and a band offering one
// to copy would be offering exactly the thing the mode turns down.
func (v *View) drawCommand() {
	if v.terminal == nil {
		// Asked while the controls are still being built: choosing the
		// default of a list runs its callback, and the band does not exist
		// until every control does. Nothing to draw into yet.
		return
	}
	if v.path == "" {
		v.commandBar.SetText("")
		v.terminal.Hide()
		return
	}
	v.commandBar.SetText(v.commandLine())
	v.terminal.Show()
}

// commandLine writes out what a terminal would be asked for.
//
// # What is written and what is left out
//
// A setting the person did not touch is left out, because a flag carrying an
// empty value is not the same request as no flag: the first is refused and the
// second is what this screen actually did.
//
// The seed is the exception worth naming. It is written whenever there is one,
// because without it a run draws a fresh seed, and a line copied from here
// would then damage different rows from the ones this screen said it would.
// That is one way this bridge could quietly lie.
//
// The folder is the other, and is written for the same reason. With the field
// left empty this screen writes beside the file, while a terminal given no
// folder writes where it stands, so the line always carries the folder the
// screen would use (B-302).
func (v *View) commandLine() string {
	asked := v.asked()
	line := commandline.New(commandline.Corrupt).
		Flag(commandline.Layers, strings.Join(asked.Layers, ",")).
		Flag(commandline.Rows, asked.Rows).
		Flag(commandline.PerRow, asked.PerRow).
		Flag(commandline.ExcludeFields, strings.Join(asked.ExcludeFields, ",")).
		Flag(commandline.Delimiter, asked.Delimiter).
		Flag(commandline.Locale, asked.Locale).
		Flag(commandline.Seed, asked.Seed).
		Flag(commandline.Out, asked.Out).
		Flag(commandline.Manifest, asked.Manifest).
		Switch(commandline.Overwrite, asked.Overwrite)
	return line.Argument(v.path).String()
}

// putCommandInClipboard copies the line and says that it did.
//
// Saying so is not decoration, for the reason the screen next door gives: a
// clipboard cannot be seen, so a button that silently succeeded and one that
// silently did nothing look the same.
func (v *View) putCommandInClipboard() {
	if v.clipboard == nil || v.command.Text == "" {
		return
	}
	v.clipboard.SetContent(v.command.Text)
	v.copyCommand.Confirm()
}
