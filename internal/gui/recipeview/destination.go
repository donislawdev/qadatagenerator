package recipeview

import (
	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/gui/damageparts"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/gui/pick"
	"github.com/donislawdev/qadatagenerator/internal/gui/requestparts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
	"github.com/donislawdev/qadatagenerator/internal/produce"
)

// destination is the second step of the screen: where a run writes, whether it may
// replace what is there, the extra form of the manifest it exports, and the
// requests it writes the records as.
type destination struct {
	text i18n.Catalogue
	// changed is told whenever any of it changes.
	changed func()

	out      *parts.FieldEntry
	choose   *parts.Button
	replace  *parts.Check
	manifest *parts.Select
	sends    *requestparts.Sending
	// form is the extra form of the manifest a run exports, as the run takes it:
	// empty for none.
	form string
	// home is the folder a folder typed without its root goes inside (into), or
	// nothing, when such a folder is taken as typed.
	home string
}

// newDestination makes the controls once.
//
// Once rather than on each draw, because a control rebuilt under somebody is a
// control that loses what they typed and where their keyboard was standing.
func newDestination(text i18n.Catalogue, picker pick.Picker, changed, requested func()) *destination {
	d := &destination{text: text, changed: changed}
	d.out = parts.NewFieldEntry()
	// 🔴 A short hint rather than the sentence about the directory. Rendering
	// showed the two side by side saying the same thing twice, and a
	// placeholder is meant to be an example of what goes in the field rather
	// than a second copy of the instruction beside it.
	d.out.SetPlaceHolder(d.text.T(i18n.RecipeDirHint))
	d.out.OnChanged = func(string) { d.changed() }
	d.choose = parts.NewButton(d.text.T(i18n.RecipeChooseDir), func() { pick.FolderInto(picker, d.text, d.out) })
	d.choose.ShowIcon(paint.IconFolder)
	// Replacing what is already there is off until somebody says otherwise,
	// and that is the same answer the command line gives. A run that quietly
	// wrote over a file in somebody's working directory is the failure the
	// writer of files exists to prevent, and a window is where an accidental
	// second press is easiest.
	d.replace = parts.NewCheck(d.text.T(i18n.RecipeReplace), func(bool) { d.changed() })
	// The extra form of the manifest is the one setting of a run the recipe
	// does not carry: the form is a property of a run rather than of a recipe
	// (DEC-163), so the command line takes it as --manifest and this screen as
	// a choice. It is the same list the take screen offers (DEC-252), and it
	// stays alive on a recipe that orders no damage, where the card says that
	// there is nothing to export instead of the control going grey.
	d.manifest = parts.NewSelect(damageparts.FormChoices(d.text), func(picked string) {
		d.form = damageparts.FormNamed(d.text, picked)
		d.changed()
	})
	d.manifest.SetSelected(d.text.T(i18n.TakeSettingNone))
	d.sends = requestparts.New(d.text, requested)
	return d
}

// settings is what this step says about the next run, as the run takes it.
func (d *destination) settings() produce.Settings {
	return produce.Settings{Into: d.into(), Replace: d.replace.Checked, Manifest: d.form}
}

// controls are what a run puts out of reach.
func (d *destination) controls() []fyne.Disableable {
	return append([]fyne.Disableable{d.out, d.choose, d.replace, d.manifest}, d.sends.Controls()...)
}

// controlsColumn is the settings of the step, under one another: where the dataset
// goes, whether it may replace what is there, and the two lists of what else it
// writes. The button that generates stands under them (stepOverCard).
//
// The field takes what the button beside it leaves, because a path is the one
// value here nobody can retype from memory. Everything else takes the width it
// asks for.
func (d *destination) controlsColumn() fyne.CanvasObject {
	out := paint.Trail(paint.FieldLabel(d.text.T(i18n.RecipeWriteTo), parts.Standing(parts.Field(d.out))),
		paint.PadLeft(palette.NameStepRelated, paint.Unlabelled(d.choose.OnScreen())))
	return paint.Column(palette.NameStepRelated, out,
		paint.AtLeast(0, palette.ControlHeight, d.replace.OnScreen()),
		d.sends.Under(paint.Row(palette.NameStepGroup,
			paint.FieldLabel(d.text.T(i18n.TakeSettingManifest), d.manifest.OnScreen()),
			d.sends.Chooser())))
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
func (d *destination) into() string {
	if d.out.Text == "" {
		return ""
	}
	return store.Under(d.home, d.out.Text)
}

// countedAtHome says whether into put the folder inside the home folder,
// which the card then says in a sentence of its own.
func (d *destination) countedAtHome() bool {
	return d.home != "" && d.out.Text != "" && !store.Rooted(d.out.Text)
}
