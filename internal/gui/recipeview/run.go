package recipeview

import (
	"strconv"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/damageparts"
	"github.com/donislawdev/qadatagenerator/internal/gui/outward"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/gui/requestparts"
	"github.com/donislawdev/qadatagenerator/internal/gui/running"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
	"github.com/donislawdev/qadatagenerator/internal/produce"
)

// Write produces the dataset a recipe describes and says what it left behind.
//
// It takes the bytes on screen rather than anything this screen worked out from
// them, so that the run reads the recipe the same way the check did and the
// window holds no half decoded state between the two. The settings are the
// ones that belong to a run rather than to the recipe: where it goes, whether
// it may replace what is there, and the extra form of the manifest. wanted is the
// requests the records are written as too.
type Write func(recipe []byte, settings produce.Settings, wanted requests.Wanted,
	stop generate.Halt) (produce.Written, error)

// Start writes the dataset, off the thread that draws.
//
// # Why the reasons are checked here as well as at the button
//
// The button is disabled whenever a run would be refused, so none of this can
// be reached by a person. It is checked anyway, so that the sentence "this
// screen never starts a run it said it would refuse" is true of the screen
// rather than of one control on it. The screen next door says the same about
// its own button and for the same reason.
func (v *View) Start() {
	if !v.canRun() {
		return
	}
	// Everything the run reads is taken now and by value, so that nothing it
	// reads can be changed while it is going on. The settings are frozen for
	// the same reason one level up, and this is the half that does not depend
	// on a control staying disabled.
	recipe := []byte(v.editor.Text)
	settings, wanted := v.goes.settings(), v.goes.sends.Wanted()
	// The total is the one the preview of this same recipe worked out from the
	// same plan, which the button is only offered beside.
	v.run.Begin(settings.Into, v.verdict.answer.Sample.Total,
		func(halt *background.Stopper, done func(produce.Written, error)) {
			v.work.Produce(func() (produce.Written, error) {
				return v.write(recipe, settings, wanted, halt)
			}, done)
		})
}

// Stop asks a run in flight to end, which is what the other button does.
func (v *View) Stop() { v.run.Stop() }

// buildRun makes the run of this screen, once its settings are there.
//
// The field the recipe is written in stays alive during one: what was taken is
// on its way to the disk, and the next run takes what is in the field then.
func (v *View) buildRun(folders outward.Folders) {
	// The one action this screen is for, and the only filled button on it. Its
	// fill stands 4.99 against the window ground, so unlike every outlined
	// button beside it, it needs nothing added to be found.
	v.generate = parts.NewPrimaryButton(v.text.T(i18n.RecipeGenerate), v.Start)
	v.run = running.Over[produce.Written](running.Setup{
		Text: v.text, Work: v.work, Folders: folders,
		Start: v.generate, Stop: parts.NewButton(v.text.T(i18n.RecipeStopRun), v.Stop),
		// The button that chooses a directory is always in the tree.
		Anchor:   v.goes.choose,
		Settings: v.goes.controls(),
		Going:    i18n.RecipeWriting, Stopping: i18n.RecipeStopping,
		Draw: v.draw,
	})
}

// canRun reports whether pressing the button now would produce anything.
func (v *View) canRun() bool {
	return !v.run.Busy() && v.verdict.usable() && v.goes.out.Text != "" &&
		v.goes.sends.Ready() && v.verdict.answer.Unsent == nil
}

// drawAction puts in the band the button that generates or the button that stops.
//
// 🔴 A disabled button carries its reason in the card beside it rather than
// under itself (DEC-246). Point seven of the way this project writes for
// people still holds - a control that can do nothing here has to say what to
// do instead - and the card is where that is said: the empty screen says what
// to do, a problem is its own reason, and the directory is asked for under the
// files a run would write.
func (v *View) drawAction() {
	v.action.Objects = []fyne.CanvasObject{v.run.Action(v.canRun())}
	v.action.Refresh()
}

// runContent is what the card says about a run: that one is going on, or what the
// last one left.
func (v *View) runContent() []fyne.CanvasObject {
	if v.run.Busy() {
		return []fyne.CanvasObject{v.run.Says()}
	}
	return v.outcome()
}

// outcome is what the last run left behind.
func (v *View) outcome() []fyne.CanvasObject {
	switch v.run.Stage() {
	case running.Wrote:
		return v.wrote()
	case running.Stopped:
		return []fyne.CanvasObject{
			paint.Marked(paint.IconInfo, palette.TextAccent, paint.Paragraph(v.text.T(i18n.RecipeRunStopped)))}
	case running.Failed:
		return v.run.WithFolder(
			paint.Marked(paint.IconWarn, palette.StateWarning,
				paint.Paragraph(v.inTheWay.Failure(v.run.Failure(), v.text.T(i18n.RecipeReplace)))),
			paint.Paragraph(v.text.T(i18n.RecipeRunFailed)))
	default:
		return nil
	}
}

// wrote says what the run left and where, and the where is the path as it was
// typed, because that is the name a person will look for it under.
//
// The names come from the run rather than from the sample, for the reason the
// sample gets them from the writer: which files a form produces is the writer's
// decision, and a screen listing them from the recipe would be right about one
// form and wrong about the next.
//
// A run of a recipe with a policy then says what the damage did, in the block
// the take screen shows after its run, because the counts are the same facts
// from the same engine (DEC-252). A run that was asked for an extra form of the
// manifest and wrote none says so, the way the command line does.
func (v *View) wrote() []fyne.CanvasObject {
	written := v.run.Result()
	lines := []fyne.CanvasObject{
		paint.Headline(paint.IconCheck, palette.StateSuccess, v.text.T(i18n.RecipeResultWritten)),
		paint.Paragraph(fault.Listed(written.Files) + " " + v.text.T(i18n.RecipeIn) + " " + v.run.Into()),
		// Under the sentence naming the folder, which is what it opens, and
		// above the counts, which grow with the damage a recipe orders.
		v.run.Folder(),
		paint.Fact(v.text.T(i18n.RecipeResultRows), strconv.Itoa(written.Rows)),
	}
	if written.Damaged {
		lines = append(lines, paint.Column(palette.NameStepTight,
			damageparts.Counts(v.text, written.Counts, written.Oversized, i18n.RecipeResultNone)...))
	} else if v.goes.form != "" {
		lines = append(lines, v.formUnused())
	}
	return append(lines, v.goes.sends.After(requestparts.Made{Sends: written.Sends, Dir: v.run.Into(),
		All: written.Requests, Originals: written.Originals, Damaged: written.Damaged})...)
}

// Written is what the last run left, for a caller with nobody looking at the
// screen, and whether there has been one since the recipe last changed.
func (v *View) Written() (produce.Written, error, bool) {
	return v.run.Result(), v.run.Failure(), v.run.Stage() != running.Ready && !v.run.Busy()
}
