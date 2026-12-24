package takeview

import (
	"fmt"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/infer"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/damageparts"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/gui/pick"
	"github.com/donislawdev/qadatagenerator/internal/gui/requestparts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
	"github.com/donislawdev/qadatagenerator/internal/take"
)

// perRowDefault is the setting a run has when nobody names one.
//
// The mode reads an empty setting as one defect per record, and this screen
// says that out loud instead of offering a blank choice. A list whose first
// entry is empty asks a person to work out what empty means, and the answer
// here is a real option with a name of its own.
const perRowDefault = "exactly_one"

// Samples the width of a field is measured from, so that no width is written
// as a number here. Each is the longest value the field is for: a share is at
// most a hundred percent, and a separator is one character with room to see it.
const (
	shareSample     = "100%"
	delimiterSample = ",,"
)

// settings is what a person sets for a run and the controls they set it with: the
// kinds of damage, where the damaged copy goes, and what a first run does not need.
type settings struct {
	text      i18n.Catalogue
	described catalog.Catalog
	// changed is told whenever a setting changes, reread whenever one changes
	// that decides how the file is read, and declared whenever one says what a
	// column of it holds.
	changed, reread, declared func()

	// chosen is what the controls say, as a run takes it.
	chosen take.Settings

	kinds     kindBoxes
	share     *parts.FieldEntry
	perRow    *parts.Select
	exclude   *parts.FieldEntry
	delimiter *parts.FieldEntry
	locale    *parts.Select
	seed      *parts.FieldEntry
	out       *parts.FieldEntry
	manifest  *parts.Select
	overwrite *parts.Check
	types     *parts.FieldEntry
	// typesRefused is why what was typed about the columns cannot be read.
	typesRefused requestparts.Refusal
	sends        *requestparts.Sending
	// options folds away the settings a first run does not need (DEC-261).
	options *parts.Disclosure
	// chooseOut asks the system for the directory the copy goes to, beside the
	// field a path can be typed or pasted into.
	chooseOut *parts.Button
}

// newSettings makes every setting a control, once.
//
// Once rather than on each draw, because a control rebuilt under somebody is a
// control that loses what they typed and where their keyboard was standing.
//
// 🔴 Every setting is alive from the moment the screen opens (DEC-245). Until
// 2026-09-15 all of them were dead until a file had been read, with a sentence
// saying so, and nothing was protected by that: the plan needs the file, the
// settings do not, and the command line takes its flags in any order. The one
// thing that waits for the file is the button that damages it.
func newSettings(text i18n.Catalogue, picker pick.Picker, described catalog.Catalog,
	changed, reread, declared func()) *settings {
	s := &settings{text: text, described: described, changed: changed, reread: reread, declared: declared,
		chosen: take.Defaults()}
	s.chosen.PerRow = perRowDefault
	s.kinds = s.buildKinds()

	// 🔴 The share starts at the share a run takes when nobody names one, in
	// the field rather than behind it, and the same value stands faintly in the
	// field emptied (B-303). Until 2026-11-30 the field was empty, empty meant
	// five percent, and nothing on the screen said so.
	s.share = s.entry(s.chosen.Rows, func(typed string) { s.chosen.Rows = typed }, s.changed)
	s.share.SetPlaceHolder(take.Defaults().Rows)
	s.exclude = s.entry("", func(typed string) { s.chosen.ExcludeFields = take.NamesIn(typed) }, s.changed)
	// A list of the locales this build has data for, as on the Quick screen,
	// rather than a field taking any text (UX-GUI-027).
	s.locale = parts.NewSelect(take.Locales(), func(picked string) {
		s.chosen.Locale = picked
		s.changed()
	})
	s.locale.SetSelected(s.chosen.Locale)
	// The seed decides which records a run chooses, and the plan counts them
	// from draws made while the file is read (DEC-345), so a new seed reads the
	// file again, the way a new separator does, rather than drawing over every
	// record while the keyboard waits.
	s.seed = s.entry(s.chosen.Seed, func(typed string) { s.chosen.Seed = typed }, s.reread)
	s.buildOut()

	// The separator is the one setting that decides how the file is read, so
	// changing it reads the file again. Everything else only changes what a run
	// would do with what has already been read.
	s.delimiter = s.entry(s.chosen.Delimiter, func(typed string) { s.chosen.Delimiter = typed }, s.reread)

	s.perRow = parts.NewSelect(s.perRowLabels(), func(picked string) {
		s.chosen.PerRow = s.valueOfPerRowLabel(picked)
		s.changed()
	})
	s.perRow.SetSelected(s.labelOfPerRow(perRowDefault))
	s.manifest = parts.NewSelect(damageparts.FormChoices(s.text), func(picked string) {
		s.chosen.Manifest = damageparts.FormNamed(s.text, picked)
		s.changed()
	})
	s.manifest.SetSelected(s.text.T(i18n.TakeSettingNone))
	// Replacing what is already there is off until somebody says otherwise, and
	// that is the same answer the command line gives. A run that quietly wrote
	// over a file in somebody's working directory is the failure the writer of
	// files exists to prevent, and a window is where an accidental second press
	// is easiest.
	s.overwrite = parts.NewCheck(s.text.T(i18n.TakeSettingOverwrite), func(ticked bool) {
		s.chosen.Overwrite = ticked
		s.changed()
	})

	s.buildTypes()
	s.sends = requestparts.New(s.text, func() {
		s.chosen.Requests = s.sends.Wanted()
		s.changed()
	})

	// Built after every control it holds, since the body is laid out once.
	s.options = parts.NewDisclosure(s.text.T(i18n.TakeMoreOptions), s.optionsBody())

	// The same words the recipe screen puts on its button for the same job.
	s.chooseOut = parts.NewButton(s.text.T(i18n.RecipeChooseDir), func() { pick.FolderInto(picker, s.text, s.out) })
	s.chooseOut.ShowIcon(paint.IconFolder)
	return s
}

// controls are what a run puts out of reach.
func (s *settings) controls() []fyne.Disableable {
	return append([]fyne.Disableable{s.kinds, s.share, s.perRow, s.exclude, s.delimiter, s.locale, s.seed,
		s.types, s.out, s.chooseOut, s.manifest, s.overwrite}, s.sends.Controls()...)
}

// whatToDamage is the second step of the screen: the kinds of damage, and under
// them the settings a first run does not need.
func (s *settings) whatToDamage() fyne.CanvasObject {
	return paint.Column(palette.NameStepRelated, s.kindsGrid(), s.options.OnScreen())
}

// whereItGoes is the third step above its button: the folder of the damaged copy,
// whether it may replace what is there, and whether its records are written as
// requests too.
func (s *settings) whereItGoes() []fyne.CanvasObject {
	return []fyne.CanvasObject{
		paint.Trail(paint.FieldLabel(s.text.T(i18n.TakeSettingOut), parts.Standing(parts.Field(s.out))),
			paint.PadLeft(palette.NameStepRelated, paint.Unlabelled(s.chooseOut.OnScreen()))),
		s.sends.Under(paint.Row(palette.NameStepGroup,
			paint.Unlabelled(paint.AtLeast(0, palette.ControlHeight, s.overwrite.OnScreen())),
			s.sends.Chooser())),
	}
}

// buildTypes makes the field that says which columns are numbers, or true and
// false.
//
// It is typed rather than chosen beside every column, because a file has as many
// columns as somebody gave it, and what a person has to say is about a few.
func (s *settings) buildTypes() {
	s.types = s.entry("", func(typed string) {
		said, err := infer.DeclaredIn(typed)
		s.chosen.Types, s.typesRefused = said, requestparts.Refused(err)
	}, func() { s.declared() })
	s.types.SetPlaceHolder(s.text.T(i18n.TakeSettingTypesHint))
}

// buildOut makes the field naming the folder the damaged copy goes to.
//
// 🔴 Empty rather than the "." of the command line, with a hint saying what
// empty means (B-302). The dot is where the person typing stands, and a window
// has no such place: started from a file manager it is the folder of the
// program, and the copy landed there while the sentence at the top of this
// screen promised it beside the file. Empty is the folder of the file, filled
// in by asked at every question rather than typed into the field, so choosing
// another file moves it and a folder somebody named stays named.
func (s *settings) buildOut() {
	s.chosen.Out = ""
	s.out = s.entry(s.chosen.Out, func(typed string) { s.chosen.Out = typed }, s.changed)
	s.out.SetPlaceHolder(s.text.T(i18n.TakeSettingOutHint))
}

// buildKinds makes one check box per kind of damage this build describes, in
// the order the catalogue gives them, each telling the same callback.
//
// Ticking one changes the whole set of chosen kinds rather than adding a code,
// so that the order of the codes is the catalogue's and not the order somebody
// clicked in. The command line and the manifest both list them that way.
func (s *settings) buildKinds() kindBoxes {
	var kinds kindBoxes
	for _, code := range s.layerCodes() {
		kinds = append(kinds, kindBox{code: code, box: parts.NewCheck(s.labelOfLayer(code), func(bool) {
			s.chosen.Layers = s.kinds.chosen()
			s.changed()
		})})
	}
	return kinds
}

// entry is a text setting that answers as it is typed into, dressed the way
// every field of this window is. then is told once what was typed is kept.
func (s *settings) entry(start string, keep func(string), then func()) *parts.FieldEntry {
	field := parts.NewFieldEntry()
	field.SetText(start)
	field.OnChanged = func(typed string) {
		keep(typed)
		then()
	}
	return field
}

// kindsGrid is the kinds of damage in a grid that wraps to the width it is
// given.
//
// # Why a grid for the kinds
//
// Eight kinds in one column took a quarter of the screen and pushed everything
// under them below the fold, measured on the render of 2026-09-15. A grid
// wraps them into as many columns as the width allows, two at the size the
// owner keeps the window, and the cell is measured from the longest name, so
// a translation that is longer costs a column rather than an overlap.
func (s *settings) kindsGrid() fyne.CanvasObject {
	labels := make([]string, 0, len(s.kinds))
	for _, kind := range s.kinds {
		labels = append(labels, kind.box.Text)
	}
	// The cell is the widest box plus a step of the scale, because the grid
	// puts its cells edge to edge and this window's padding is nought: without
	// the step the longest name touched the box of the next column, seen on
	// the first render.
	cell := fyne.NewSize(paint.CheckWidth(labels...)+palette.StepOf(palette.NameStepRelated),
		palette.ControlHeight)
	return paint.Grid(cell, s.kinds.controls()...)
}

// optionsBody is the settings a first run does not need, which the screen
// keeps folded under one heading until somebody opens it (DEC-261).
//
// # Why these and not the others
//
// Each of them has an answer that is right for somebody who has never run this
// before: every record may be damaged, one defect each, seed nought, no column
// spared, a comma between fields, the locale of the window, no extra form of
// the manifest. What a person has to decide is which file, what to break and
// where the copy goes, and those stay in sight. The separator is here as well,
// although it decides how the file is read, because the panel beside the steps
// says when a file looks as if it was read with the wrong one.
func (s *settings) optionsBody() fyne.CanvasObject {
	// Every field as wide as the value it takes (DEC-261), the seed and the
	// columns to spare measured from the samples the Quick screen shares, and
	// what is left of each line left empty rather than lent to a field.
	howMuch := paint.Row(palette.NameStepRelated,
		paint.FieldLabel(s.text.T(i18n.TakeSettingRows),
			paint.AtLeast(paint.FieldWidth(shareSample), 0, parts.Standing(parts.Field(s.share)))),
		paint.FieldLabel(s.text.T(i18n.TakeSettingPerRow), s.perRow.OnScreen()),
		paint.FieldLabel(s.text.T(i18n.TakeSettingSeed),
			paint.AtLeast(paint.FieldWidth(paint.SeedSample), 0, parts.Standing(parts.Field(s.seed)))))
	leaveAlone := paint.Lead(paint.FieldLabel(s.text.T(i18n.TakeSettingExclude),
		paint.AtLeast(paint.FieldWidth(paint.NamesSample), 0, parts.Standing(parts.Field(s.exclude)))),
		paint.Spacer())
	reading := paint.Row(palette.NameStepRelated,
		paint.FieldLabel(s.text.T(i18n.TakeSettingDelimiter),
			paint.AtLeast(paint.FieldWidth(delimiterSample), 0, parts.Standing(parts.Field(s.delimiter)))),
		paint.FieldLabel(s.text.T(i18n.TakeSettingLocale), s.locale.OnScreen()),
		paint.FieldLabel(s.text.T(i18n.TakeSettingManifest), s.manifest.OnScreen()))
	types := paint.Column(palette.NameStepHairline,
		paint.FieldLabel(s.text.T(i18n.TakeSettingTypes), parts.Standing(parts.Field(s.types))),
		paint.Paragraph(fmt.Sprintf(s.text.T(i18n.TakeSettingTypesNote), fault.Listed(infer.Declarable()))))
	return paint.Pad(palette.NameStepTight, palette.NameStepHairline,
		palette.NameStepHairline, palette.NameStepHairline,
		paint.Column(palette.NameStepGroup, howMuch, leaveAlone, reading, types))
}
