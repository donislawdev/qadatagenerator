package manifestview

import (
	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/manifestjson"
	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// buildCommand makes the line that would do this in a terminal, once.
//
// # Why this screen carries one at all
//
// docs/08 asks for it on every screen with an equivalent at the other surface,
// and gives the reason in the same breath: without it the window and the
// command line stop being one product. This screen does not produce anything,
// but its second state IS a verb: a manifest beside a response record is what
// qadg verify reads, and the person who has just seen where the two disagree
// is exactly the person who then has to put that comparison into a pipeline.
//
// The line is hidden while there is no manifest, the way the take screen hides
// its line while there is no file: a command naming no file is a command that
// refuses. With a manifest and no response the response is an example, the
// copy cannot be pressed, and the sentence under the line says which part is
// the example, which is what the owner settled for the recipe screen on
// 2026-09-08 and for the same reason: a command carrying an example name fails
// when pasted, and saying which part is the example turns a line nobody can
// run into a line somebody can finish.
//
// The band is parts.CommandLine, with the line whole in it rather than cut
// (UX-GUI-028), and the sentence is its note.
//
// # Why saving the result stands here
//
// It stood in the band at the top beside the response first, and the render of
// 2026-12-23 put it over the verdict there: that row is full once a response is
// compared, and it widened the window by 44 units. This one always has room,
// because the line in it moves sideways, and both buttons take the same
// comparison out of the window.
func (v *View) buildCommand(clipboard parts.Clipboard) {
	v.buildSave()
	v.commandBar = parts.NewCommandLine(v.text.T(i18n.CommandCopy), v.text.T(i18n.CommandCopied),
		clipboard,
		paint.Text(v.text.T(i18n.ManifestCommandExample), palette.TypeLabel, palette.TextSecondary),
		v.save)
}

// drawCommand writes the line out again, and hides the band while there is
// no manifest to write it about.
//
// The manifest is named by its path when it came from one, so that the line
// can be pasted as it stands, and by the name a run gives the file when it
// arrived already parsed, which is what the pictures of this screen are of.
func (v *View) drawCommand() {
	if !v.hasPromise {
		v.commandBar.SetText("")
		return
	}
	manifestName := v.manifestPath
	if manifestName == "" {
		manifestName = manifestjson.Name
	}
	responseName := v.responsePath
	if !v.hasResponse || responseName == "" {
		responseName = v.text.T(i18n.ManifestCommandResponse)
	}
	line := commandline.New(commandline.Verify)
	if v.screen.ByStatus {
		// Said of a file that carries verdicts, they would change nothing.
		line = v.statuses.Flags(line)
	}
	v.commandBar.SetText(line.Argument(manifestName).Argument(responseName).String())
	if v.hasResponse && v.responsePath != "" {
		v.commandBar.Copy.Enable()
		v.commandBar.Note.Hide()
	} else {
		v.commandBar.Copy.Disable()
		v.commandBar.Note.Show()
	}
	// There is no result to save until a response is compared.
	if v.hasResponse {
		v.save.Show()
	} else {
		v.save.Hide()
	}
}
