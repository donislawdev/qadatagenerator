package quickview

import (
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// The fields every kind is asked for with, and the ones the screen offers only
// beside some: what each takes, what it says about it, and the row they stand in.

// buildChoosers makes the three lists of the screen: the kind of value, the
// locale it is drawn from and the gender.
//
// It and the two after it are apart from build because that function passed
// the limit on the length of a function. Each makes one family of controls and
// none of them lays anything out, so where things stand is still decided in one
// place, which is lay.
func (v *View) buildChoosers() {
	v.chooser = parts.NewSelect(v.generators, func(string) { v.draw() })
	v.chooser.SetChoices(v.choices(), v.panelWords())
	// The data locale, beside the interface language and never the same
	// control, which is the rule the screen next door already follows. It also
	// decides which values take account of a gender, so it sits above the two
	// fields it governs.
	v.locales = parts.NewSelect(quick.Locales(), func(picked string) {
		v.locale = picked
		v.reloadGenerators()
		v.own.speak()
		v.draw()
	})
	v.gender = parts.NewSelect(v.genderChoices(), func(string) { v.draw() })
}

// buildFields makes the three fields somebody types into: how many values, the
// date of birth and the seed. None of them produces while being typed into.
func (v *View) buildFields() {
	// Typed, so it waits for the button like the seed does (DEC-235). Without
	// that, typing 500 would produce at 5, at 50 and at 500.
	v.howMany = parts.NewFieldEntry()
	v.howMany.OnSubmitted = func(string) { v.apply() }
	// 🔴 Judged on every keystroke and NOT produced on any (DEC-235): the field
	// turns red the moment it holds a number Generate would refuse (B-363), and
	// the note under it, which says the ceiling all along, turns red with it
	// (DEC-335). The sentence saying why in full still waits for the press. Set
	// before Bounded, which keeps whatever was set here and calls it after its
	// own filter.
	v.howMany.OnChanged = func(typed string) { v.howMany.SetInvalid(v.countIsWrong(typed)) }
	// 🔴 The field will not take a character that could never be a count, and
	// it will not take more digits than the ceiling has. Added on 2026-09-09
	// after the owner typed a thirty seven digit number into the real window:
	// the screen answered that it was not a whole number, which is not what was
	// wrong with it, and the command at the foot offered the same number to
	// copy into a terminal.
	//
	// The length comes from the ceiling rather than from a number written here,
	// so a decision that moves the ceiling moves this with it. A paste that
	// does not fit is left out whole and the screen says why (UX-GUI-007).
	parts.Bounded(&v.howMany.Entry, countDigits, parts.Digits, v.countPasteRefused)
	v.born = parts.NewFieldEntry()
	// The characters a date is made of, for the same reason. The SHAPE is
	// still the mode's to refuse, since 9999-99-99 is made of these characters
	// and is not a date.
	parts.Bounded(&v.born.Entry, len(quick.DateShape), parts.DigitsAndDashes,
		func(parts.PasteRefusal) { v.pasteRefused(v.text.T(i18n.QuickRefusedDate)) })
	// The shape of the date is on the field rather than only in the refusal
	// that follows getting it wrong, which is the same reason the seed field
	// shows the seed that was used.
	v.born.SetPlaceHolder(quick.DateShape)
	// A date is typed, so it waits like the seed does (DEC-235). Half a date is
	// a refusal, and a refusal shown while somebody is still typing the year is
	// the screen arguing with a person mid sentence.
	v.born.OnSubmitted = func(string) { v.apply() }
	// The seed is a field rather than a line of text, and that is what makes
	// this screen able to do what the flag does. The screen fills it with the
	// one it used when nobody said, so asking for the same value again is
	// reading it off the screen rather than out of a log.
	v.seedBox = parts.NewFieldEntry()
	// A seed the surfaces will take, with the limit and the measurement behind
	// it in the domain, so this field and the --seed flag of three verbs cannot
	// come to accept different things. No filter on the characters: a seed is
	// any text at all, and narrowing that here would refuse a seed the command
	// line takes.
	parts.Bounded(&v.seedBox.Entry, seed.Longest, nil, func(parts.PasteRefusal) {
		v.pasteRefused(strconv.Itoa(seed.Longest) + " " + v.text.T(i18n.QuickRefusedSeedLong))
	})
	// 🔴 NOTHING happens while somebody types, and that is DEC-235.
	//
	// Until 2026-09-09 this produced on every keystroke, so a thirty two
	// character seed regenerated the set thirty two times and a person watched
	// values from seeds they never asked for go by. With a list of four counts
	// that was merely odd. The moment the count becomes a field somebody types
	// a number into, typing 10000 would regenerate at 1, 10, 100, 1000 and
	// 10000, on the thread that draws - so the button is what makes that
	// change safe rather than a decoration beside it.
	//
	// Enter does the same as the button, because a person who typed a seed
	// has their hands on the keyboard.
	v.seedBox.OnSubmitted = func(string) { v.apply() }
	v.own = &kindSettings{
		text: v.text, kind: func() string { return v.chooser.Selected }, shown: v.Shows,
		locale: func() string { return v.locale },
		enter:  v.apply, pick: v.draw, leftOut: v.pasteRefused,
	}
	v.own.build()
}

// genderChoices are the spellings the mode takes, with the absence of a choice
// named rather than left blank.
func (v *View) genderChoices() []string {
	return append([]string{v.text.T(i18n.QuickGenderAny)}, quick.Genders()...)
}

// reloadGenerators puts the list of values back in step with the locale.
//
// Every locale of this build carries every generator today, so this changes
// nothing that can be seen. It is here because the mode answers the question
// per locale and a screen that asked once at build time would be right by
// coincidence, which is the shape of defect this project keeps finding.
func (v *View) reloadGenerators() {
	v.generators = quick.Generators(v.locale)
	v.chooser.SetChoices(v.choices(), v.panelWords())
}

// pasteRefused says that a field left out what was pasted into it, and the
// rule of that field. Nothing else changes, because nothing was asked for.
func (v *View) pasteRefused(rule string) {
	v.told.SetText(v.text.T(i18n.QuickPastedNone) + " " + rule)
	v.settle()
}

// countPasteRefused names the rule a paste into the count field broke: a
// character that is not a digit, or more digits than any count this screen
// shows.
func (v *View) countPasteRefused(why parts.PasteRefusal) {
	if why == parts.PasteTooLong {
		v.pasteRefused(v.ceilingSays())
		return
	}
	v.pasteRefused(v.text.T(i18n.QuickRefusedCountShape))
}

// ceilingSays is the refusal of more values than this screen shows at once.
//
// The number is put into the sentence here rather than into the catalogue, the
// same way the heading of the card carries its count: a translated sentence
// must not have to be edited when a measurement moves the ceiling.
func (v *View) ceilingSays() string {
	return strconv.Itoa(mostShown) + " " + v.text.T(i18n.QuickRefusedCountMany)
}

// countIsWrong reports whether a press of Generate would refuse the count
// field as it now stands, asked while somebody types so that the field can say
// so at once (B-363).
//
// It asks what the press asks: the shape (quick.CountFrom, trimmed as the
// press trims it, because a field is pasted into and the flag is not), the
// mode's own rule that a count is at least one, and this screen's ceiling. The
// guard beside this file types numbers, presses, and holds the two answers
// equal.
//
// An empty field is not wrong here, although the press refuses it and then
// marks it (produce). Somebody who has just deleted the old number is half way
// to typing the new one, and a field turning red under a deleted digit argues
// with them mid sentence.
func (v *View) countIsWrong(typed string) bool {
	if strings.TrimSpace(typed) == "" {
		return false
	}
	wanted, refused := quick.CountFrom(strings.TrimSpace(typed))
	return refused.Refused() || quick.CheckCount(wanted).Refused() || wanted > mostShown
}

// CountNote is the line under the count field saying the range of values this
// screen draws at once, the fewest and the most, exported so that the catalogue
// of controls shows the very words the screen does.
//
// The numbers are put into the words here rather than written in the
// catalogue, for the reason the refusal of a count over the ceiling carries its
// own: a translated sentence must not have to be edited when a measurement
// moves the ceiling.
func CountNote(text i18n.Catalogue) string {
	return fmt.Sprintf(text.T(i18n.QuickCountNote), quick.FewestAtOnce, mostShown)
}

// countDigits is how many digits the count field takes: ONE MORE than the
// ceiling has.
//
// 🔴 One more since 2026-10-21. With exactly as many, a number over the ceiling
// could not be typed at all, and the owner typing a million got the first five
// digits of it - ten thousand values, and not a word about the zeros that went.
// One digit more lets every number over the ceiling reach the screen, which
// then refuses it in words and points at the command line, which takes any.
var countDigits = len(strconv.Itoa(mostShown)) + 1

// countSample is the SHAPE of the longest count the field takes, used to size
// the field: the ceiling with one more digit. The guard beside this file keeps
// it in step with countDigits.
var countSample = strconv.Itoa(mostShown) + strconv.Itoa(0)

// mostShown is the largest number of values this screen draws at once.
//
// 🔴 It is the mode's number rather than one written here, and that move was
// forced by a guard rather than chosen: the register of literals in
// internal/guard refuses any bare number inside the window, because a number
// there is almost always a distance and distances come from the scale. This one
// is a COUNT and the guard has no way to tell the two apart - so the honest
// place for it is beside the mode that produces the values, where what bounds
// it is written out.
const mostShown = quick.MostShownAtOnce

// MostShown is the largest number of values this screen draws at once, so that
// a guard asks the screen rather than repeating the number.
//
// It replaces CountChoices, which handed out the four options the list used to
// offer. There is no list any more: the field takes a number and the ceiling is
// the only thing left that a guard could disagree with.
func MostShown() int { return mostShown }

// showRows puts a field on screen only where the chosen value takes account of
// it.
//
// 🔴 Which values do is asked of the mode rather than written here, and the
// difference is measured: the design of this screen said the answer was one
// generator, and a measurement on 2026-09-05 found three, one of them only in
// Polish. A list written here would have hidden the gender beside a first name,
// which is the most obvious use this screen has.
//
// # Why the seed is given the room that is left over
//
// A seed is thirty two characters and the four fields before it are a word
// each, so a row that shared its width equally would cut the one value nobody
// can retype from memory. The layout gives the fixed fields what they ask for
// and the seed everything else, which is what the accepted drawing does and
// what stops this row needing a width written into it.
func (v *View) showRows(generator string) {
	showing := map[string]bool{}
	// 🔴 The locale only where another locale gives something else, asked of
	// the mode for the reason the roles below are. Until 2026-11-12 it stood
	// beside every kind, and for thirteen of eighteen it changed nothing a
	// person could see (B-367).
	if quick.DependsOnLocale(generator) {
		showing[settingLocale] = true
	}
	if quick.Reads(generator, quick.RoleGender, v.locale) {
		showing[quick.RoleGender] = true
	}
	if quick.Reads(generator, quick.RoleBirthDate, v.locale) {
		showing[quick.RoleBirthDate] = true
	}
	v.own.show(generator, showing)

	// 🔴 The panel is settled BEFORE the check below, and it was settled after
	// it for as long as it took to render the screen once.
	//
	// That check asks whether the same optional FIELDS are already on screen,
	// and the panel does not depend on the fields at all: it depends on the
	// KIND. Choosing a kind that reads the same settings as the last one, which
	// is most of them, left the check true and the panel describing whatever was
	// chosen before. Opening the window hit exactly that path, so the panel was
	// simply not there. One condition cannot guard two things that change at
	// different moments, and the render is what said so.
	v.describe(generator)

	// 🔴 NOTHING is built before this line, and until 2026-09-14 the row of
	// fixed fields was built above it, on every draw, whether or not the return
	// below then threw it away.
	//
	// Building it dressed the count field again each time, and dressing a field
	// hands its focus to the grounds of THAT dressing. Opening the window draws
	// three times and rebuilds the row once, so the grounds on the screen were
	// the first dressing's and the focus went to the third's: the keyboard
	// arrived on the count field and not one pixel changed, measured by
	// tools/ognisko.py on the real window (B-279). The seed field, dressed below
	// this line and therefore only when the row is really rebuilt, showed its
	// ring the whole time, which is what narrowed it to the order of these
	// lines. A field is dressed once now, so the fault cannot come back by this
	// door, and this line is here so that it cannot come back by a similar one.
	if sameFields(v.showing, showing) && len(v.settings.Objects) > 0 {
		return
	}
	v.showing = showing
	v.placeSettings(v.settingsRow(showing))
}

// settingsRow is the row of settings: the three every kind reads, the one
// action of the screen, and after it the settings only the chosen kind reads.
//
// It is apart from showRows because that function passed the limit on the
// length of a function. The seam is the early return in showRows: everything
// after it builds, and runs only when the fields on screen have to change.
//
// # 🔴 Why the settings of a kind stand AFTER Generate (UX-GUI-019)
//
// They stood between how many and the seed until 2026-12-07, so choosing an
// email put a locale into the middle of the row and the seed and Generate
// jumped about 130 units to the right. What every kind reads now keeps its
// place, and what comes and goes does so at the end, where nothing stands after
// it to be pushed. A locale and a gender are lists, and choosing from a list
// produces at once, so neither needs the button before it. A date of birth is
// typed and is applied by Enter as well as by the button.
//
// The objects are handed over in the order the keyboard should walk them, which
// is the order they are read in (shape says why that matters).
func (v *View) settingsRow(showing map[string]bool) fyne.CanvasObject {
	steady := paint.Row(palette.NameStepRelated,
		labelled(v.text.T(i18n.QuickLabelValue), v.chooser.OnScreen()),
		// The note under it says the range from the start and turns red with
		// the field, so the limit is known before Generate is pressed (DEC-335).
		labelled(v.text.T(i18n.QuickLabelCount),
			paint.AtLeast(paint.FieldWidth(countSample), 0, parts.Noted(v.howMany, CountNote(v.text)))),
		// As wide as the wider of a seed somebody types and one the screen
		// draws, so the seed on screen is read whole (UX-GUI-020). Measured from
		// the face rather than written down, so it follows the type ladder, and
		// as wide as the value it takes rather than as the room left over,
		// which the owner asked for on 2026-10-21 (DEC-261).
		labelled(v.text.T(i18n.QuickLabelSeed),
			paint.AtLeast(seedWidth(), 0, parts.Standing(parts.Field(v.seedBox)))))
	// The button stands beside the fields rather than under a label of its
	// own, so it drops by the height of the label it does not have, measured on
	// the label itself (B-310).
	row := []fyne.CanvasObject{steady, paint.PadLeft(palette.NameStepGroup, paint.Unlabelled(v.action))}

	written := v.own.fields(settingsWritten, showing)
	var chosen, locale []fyne.CanvasObject
	if showing[settingLocale] {
		locale = append(locale, labelled(v.text.T(i18n.QuickLabelLocale), v.locales.OnScreen()))
	}
	if len(written) == 0 {
		// Before the gender, because the locale decides whether a surname reads
		// one. Beside a format it stands after it instead, because there it is
		// the format that decides whether the locale changes anything.
		chosen, locale = locale, nil
	}
	if showing[quick.RoleGender] {
		chosen = append(chosen, labelled(v.text.T(i18n.QuickLabelGender), v.gender.OnScreen()))
	}
	if showing[quick.RoleBirthDate] {
		chosen = append(chosen, labelled(v.text.T(i18n.QuickLabelBorn), dated(parts.Field(v.born))))
	}
	chosen = append(chosen, v.own.fields(settingsBeside, showing)...)
	if len(chosen) > 0 {
		row = append(row, paint.PadLeft(palette.NameStepSection, paint.Row(palette.NameStepRelated, chosen...)))
	}
	return withRowsUnder(container.NewHBox(row...),
		append(written, locale...), v.own.fields(settingsDrawn, showing))
}

// withRowsUnder is the first row with those of these rows that hold anything
// under it, and the first row alone where none does.
func withRowsUnder(first fyne.CanvasObject, under ...[]fyne.CanvasObject) fyne.CanvasObject {
	rows := []fyne.CanvasObject{first}
	for _, fields := range under {
		if len(fields) > 0 {
			rows = append(rows, paint.Row(palette.NameStepRelated, fields...))
		}
	}
	if len(rows) == 1 {
		return first
	}
	return paint.Column(palette.NameStepRelated, rows...)
}

// seedWidth is how wide the seed field is: the wider of a seed somebody types
// (paint.SeedSample) and a seed the screen draws for itself.
func seedWidth() float32 {
	return max(paint.FieldWidth(paint.SeedSample), paint.FieldWidth(quick.DrawnSeedShape))
}

// placeSettings puts the row of settings in the band.
//
// 🔴 ONE object for the button, handed to the layout once. It was once built
// twice, as the edge a border layout was told about and as the object in its
// list, and a border layout finds its edges by COMPARING objects: the button
// was laid out as a second centre and drew across the whole band over the
// fields. Nothing fell over, because Fyne does not clip, and neither the gap
// probe nor the overflow probe saw it. The owner saw it.
//
// The room after the row is left empty, so that no field is handed width it
// has no value for.
func (v *View) placeSettings(row fyne.CanvasObject) {
	v.settings.Objects = []fyne.CanvasObject{paint.Lead(row, paint.Spacer())}
	v.settings.Refresh()
}

// labelled names a control, above it rather than beside it.
//
// It is one call to the drawing next door, named here so that the row above
// reads as a list of settings rather than as a list of layout instructions.
func labelled(name string, control fyne.CanvasObject) fyne.CanvasObject {
	return paint.FieldLabel(name, control)
}

// sameFields reports whether the same optional settings are already on screen,
// so that a redraw on every keystroke does not rebuild a row that has not
// changed.
//
// 🔴 It compares the ROLES rather than the labels, which is the correction that
// came with the row. The old one compared the words in a form, so two settings
// renamed to the same word in some future translation would have read as one
// unchanged row. A role is the thing the mode answers about and cannot collide.
func sameFields(held, wanted map[string]bool) bool {
	if len(held) != len(wanted) {
		return false
	}
	for role := range wanted {
		if !held[role] {
			return false
		}
	}
	return true
}

// settingLocale is the key the choice of locale is held under in v.showing,
// beside the roles. It cannot be mistaken for one, because a role is a name the
// mode reads and the mode has no role of this name.
const settingLocale = "locale"

// Shows reports whether the field for that role is on screen, for a test that
// asks the screen rather than counting pixels.
func (v *View) Shows(role string) bool { return v.showing[role] }
