package recipeview

import (
	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// buildCommand makes the line that would do this in a terminal, once.
//
// # Why this screen carries one at all, and the way it differs from the others
//
// docs/08 asks for it on every screen that produces something. The other two
// produce from what is ON them: the quick screen has a generator and a locale,
// the take screen has a file it was handed. This one produces from a FILE, and
// the file is the thing it does not have. What a person types here is text in a
// field, and the command line takes a path.
//
// The owner settled it on 2026-09-08: the line is always there, with the name
// of the file left as a filled in example until there is a file, and the copy
// beside it cannot be pressed until then. Turned down was hiding the line until
// there is a path, which takes the bridge away from exactly the person who is
// learning what a recipe is, and turned down was writing a path this window
// guessed, which hands somebody a command naming a file that may not exist.
//
// Since 2026-11-25 the screen opens and saves recipe files (file.go), so the
// line names the real file once there is one and the copy can be pressed. The
// sentence under it says which of the three it is: an example, the file as it
// is on the screen, or the file without the changes not saved yet.
//
// The band is parts.CommandLine, with the line whole in it rather than cut
// (UX-GUI-028), and the sentence is its note.
func (v *View) buildCommand() {
	v.commandBar = parts.NewCommandLine(v.text.T(i18n.CommandCopy), v.text.T(i18n.CommandCopied),
		nil, paint.Text("", palette.TypeLabel, palette.TextSecondary))
	v.commandBar.Copy.Disable()
}

// CopyCommandTo is where the copy buttons put a command, the one at the foot and
// the one beside the command that sends the requests, handed in after the
// screen is built, like the layers it offers, so that the many callers that
// build this screen to look at it need not name a clipboard they never use.
func (v *View) CopyCommandTo(clipboard parts.Clipboard) {
	v.commandBar.Clipboard, v.goes.sends.Clipboard = clipboard, clipboard
}

// drawCommand writes the terminal line out again.
//
// The settings that ARE real here are written as they stand: the directory
// somebody typed, whether they ticked replace, and the extra form of the
// manifest they picked, which is --manifest in a terminal and is left out when
// they picked none. The file is the one the recipe came from or was saved to,
// and an example name while there is none. It moves with the settings, so it
// is written on every draw rather than once when the screen is built - a bridge
// showing the directory somebody typed two edits ago is worse than none.
func (v *View) drawCommand() {
	file, note := v.text.T(i18n.RecipeCommandFile), i18n.RecipeCommandExample
	switch {
	case v.file.kept.Path != "" && v.file.unsaved():
		file, note = v.file.kept.Path, i18n.RecipeCommandUnsaved
	case v.file.kept.Path != "":
		file, note = v.file.kept.Path, i18n.RecipeCommandSaved
	}
	line := commandline.New(commandline.Generate).
		Flag(commandline.Out, v.goes.into()).
		Switch(commandline.Overwrite, v.goes.replace.Checked).
		Flag(commandline.Manifest, v.goes.form)
	v.commandBar.SetText(v.goes.sends.Flags(line).Argument(file).String())
	v.commandBar.Note.Text = v.text.T(note)
	v.commandBar.Note.Refresh()
	// Alive once there is a file, whether or not a clipboard was handed in, so
	// a picture of the screen shows the button a person sees.
	if v.file.kept.Path != "" {
		v.commandBar.Copy.Enable()
	} else {
		v.commandBar.Copy.Disable()
	}
}
