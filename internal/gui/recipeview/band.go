package recipeview

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/gui/damageparts"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/gui/pick"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// The band along the top: where a run writes, whether it may replace what is
// there, and the one action of the screen.
//
// # Why along the top rather than under the answer
//
// The answer grows with the recipe. A table of a wide entity, eleven problems,
// two lists of what will not happen: all of them push whatever is under them
// further down, and the one thing a person came to press would be the thing
// furthest away. That is where it was until 2026-09-15, and at the size the
// owner keeps the window it was below the fold (B-280). The band is where the
// Quick screen keeps what a run needs and its action, and the take screen the
// file and its action, so the three screens that produce read the same way.

// buildBand makes the controls once.
//
// Once rather than on each draw, because a control rebuilt under somebody is a
// control that loses what they typed and where their keyboard was standing.
func (v *View) buildBand() {
	v.out = parts.NewFieldEntry()
	// 🔴 A short hint rather than the sentence about the directory. Rendering
	// showed the two side by side saying the same thing twice, and a
	// placeholder is meant to be an example of what goes in the field rather
	// than a second copy of the instruction beside it.
	v.out.SetPlaceHolder(v.text.T(i18n.RecipeDirHint))
	v.out.OnChanged = func(string) { v.settingChanged() }
	v.choose = parts.NewButton(v.text.T(i18n.RecipeChooseDir), v.chooseDirectory)
	v.choose.ShowIcon(paint.IconFolder)
	// Replacing what is already there is off until somebody says otherwise,
	// and that is the same answer the command line gives. A run that quietly
	// wrote over a file in somebody's working directory is the failure the
	// writer of files exists to prevent, and a window is where an accidental
	// second press is easiest.
	v.replace = parts.NewCheck(v.text.T(i18n.RecipeReplace), func(bool) { v.settingChanged() })
	// The extra form of the manifest is the one setting of a run the recipe
	// does not carry: the form is a property of a run rather than of a recipe
	// (DEC-163), so the command line takes it as --manifest and this screen as
	// a choice. It is the same list the take screen offers (DEC-252), and it
	// stays alive on a recipe that orders no damage, where the card says that
	// there is nothing to export instead of the control going grey.
	v.manifest = parts.NewSelect(damageparts.FormChoices(v.text), func(picked string) {
		v.form = damageparts.FormNamed(v.text, picked)
		v.settingChanged()
	})
	v.manifest.SetSelected(v.text.T(i18n.TakeSettingNone))
	// The one action this screen is for, and the only filled button on it. Its
	// fill stands 4.99 against the window ground, so unlike every outlined
	// button beside it, it needs nothing added to be found.
	v.generate = parts.NewPrimaryButton(v.text.T(i18n.RecipeGenerate), v.Start)
	v.stop = parts.NewButton(v.text.T(i18n.RecipeStopRun), v.Stop)
	// The button that chooses a directory is the one control of the band
	// always in the tree, which is what the keyboard needs to find the canvas
	// through and to fall back onto.
	v.keys = parts.Handover{Anchor: v.choose}
}

// purposeBand is the header under the name of the screen: what the screen is
// for, and nothing else.
//
// # Why the directory and the button left it on 2026-10-21 (DEC-261)
//
// The band asked where to write before anybody had written a recipe, and the
// one action of the screen stood in its top right corner, where a person seeing
// the window for the first time read it as part of the header. The recipe is
// now the first step and where it goes the second, with the button after it.
func (v *View) purposeBand() fyne.CanvasObject {
	// The sentence wraps, because it is the longest line on this screen and a
	// piece of canvas text would otherwise decide how narrow the window may be.
	return paint.Band(paint.BandBelow, palette.NameStepGroup, palette.NameStepMajor,
		v.paragraph(v.text.T(i18n.PurposeRecipe)))
}

// generateStep is the second step under its heading, under the recipe: where
// the dataset goes, whether it may replace what is there, the extra form of the
// manifest, and the button that generates.
//
// The field takes what the button beside it leaves, because a path is the one
// value here nobody can retype from memory. Everything else takes the width it
// asks for, and the button stands at its own width at the start of the last
// line, where the eye arrives after the last setting.
func (v *View) generateStep(heading fyne.CanvasObject) fyne.CanvasObject {
	out := paint.Trail(labelled(v.text.T(i18n.RecipeWriteTo), parts.Standing(parts.Field(v.out))),
		paint.PadLeft(palette.NameStepRelated, paint.Unlabelled(v.choose.OnScreen())))
	how := paint.Row(palette.NameStepGroup,
		paint.Unlabelled(paint.AtLeast(0, palette.ControlHeight, v.replace.OnScreen())),
		labelled(v.text.T(i18n.TakeSettingManifest), v.manifest.OnScreen()))
	return paint.Column(palette.NameStepRelated, heading, out, how,
		container.New(layout.NewBorderLayout(nil, nil, v.action, nil), v.action))
}

// labelled names a control, above it rather than beside it.
//
// It is one call to the drawing next door, named here so that the band reads
// as a list of settings rather than as layout instructions.
func labelled(name string, control fyne.CanvasObject) fyne.CanvasObject {
	return paint.FieldLabel(name, control)
}

// settingChanged redraws what depends on the directory and on whether files
// may be replaced: the card, the button and the terminal line.
//
// 🔴 What the last run did is let go of the moment a setting changes, the way
// the take screen lets go of it (DEC-245, DEC-246). The card says one thing:
// what pressing the button now would do, or what the last press did, whichever
// is newer, and a result kept beside settings it was not made with would
// belong to neither.
func (v *View) settingChanged() {
	if v.cardBox == nil {
		// Asked while the controls are still being built, before there is a
		// card to draw into.
		return
	}
	if !v.busy() {
		v.forgetLastRun()
	}
	v.draw()
}

// chooseDirectory asks for a directory the way the system asks for one.
//
// A field alone would be enough for somebody who knows the path they want, and
// is a poor answer for the person this screen was built for. The field stays,
// because a path pasted from somewhere else is the fastest way in for the other
// half of the people who use this.
//
// It starts in the folder the field names, when that is a whole path.
func (v *View) chooseDirectory() {
	if v.busy() {
		return
	}
	v.picker.Pick(pick.Ask{Kind: pick.Folder, Title: v.text.T(i18n.PickOutTitle), In: v.out.Text},
		func(path string, _ error) {
			// A chooser the system could not show leaves the field as it
			// was, where the folder can still be typed.
			if path != "" {
				v.out.SetText(path)
			}
		})
}

// SetOut puts a directory in the field, without anybody typing it.
//
// Exported for the reason SetRecipe is: the guard holding what every screen
// draws and the probe that photographs each one both have to reach the state
// where the button can be pressed, and reaching it through the field a person
// types into is what keeps those pictures pictures of a state somebody can get
// to.
func (v *View) SetOut(into string) { v.out.SetText(into) }

// CountFrom names the folder a folder typed without its root goes inside: the
// home folder of the person at the window, handed in by the window. Until it
// is called such a folder is taken as typed, which is what a test and a
// picture of this screen want, since a real home folder in a stored tree
// would differ between two machines and put somebody's name in the
// repository.
func (v *View) CountFrom(home string) {
	v.home = home
	v.settingChanged()
}

// into is the directory a run writes to: nothing while the field is empty,
// the field as typed when it says where it starts, and otherwise the folder
// it names inside the home folder (store.Under, UX-GUI-006).
//
// # Why the home folder and not the folder of the recipe
//
// The screen across the sidebar counts from the folder of the file it
// damages, because the copy belongs beside it. A recipe describes data rather
// than holding it, and is often in no file at all while somebody writes it,
// so counting from its folder would move the target the moment it was saved.
// The home folder is the one place every person at the window knows and that
// stays put. The card shows the whole path either way.
//
// The preview, the button, the run, the folder the result opens and the line
// for a terminal all ask here and never read the field, so the screen cannot
// promise one folder and write into another.
func (v *View) into() string {
	if v.out.Text == "" {
		return ""
	}
	return store.Under(v.home, v.out.Text)
}

// countedAtHome says whether into put the folder inside the home folder,
// which the card then says in a sentence of its own.
func (v *View) countedAtHome() bool {
	return v.home != "" && v.out.Text != "" && !store.Rooted(v.out.Text)
}

// ChooseForm picks an extra form of the manifest, the way a person picking it
// from the list would, for the same callers and the same reason as SetOut.
func (v *View) ChooseForm(form string) { v.manifest.SetSelected(form) }
