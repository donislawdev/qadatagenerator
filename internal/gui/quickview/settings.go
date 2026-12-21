package quickview

import (
	"fmt"
	"maps"
	"strings"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// The settings of a kind on this screen (DEC-363): one field for each setting
// a generator of this build declares, shown after Generate and only beside a
// kind that takes it (UX-GUI-019 says why after).
//
// # Why the words live here and the rule does not
//
// What a setting is called in a recipe, what it falls back to and what it
// refuses belong to the generator that declares it, and the screen asks the
// mode for each. What the FIELD says belongs to the language of the interface,
// so this register holds the words and the size of the field and nothing of
// the rule. The guard beside this file holds it to quick.SettingNames in both
// directions, so a setting declared tomorrow turns it red until its field is
// worded.

// settingField is how the field of one setting is worded and sized.
//
// How many characters the field takes and which ones are not here: they come
// from the declaration (quick.SettingNamed), so the field keeps out exactly
// what the generator would refuse, and a whole number gets a field of digits
// without a line of this file (DEC-367).
type settingField struct {
	// label names the field and note stands under it. refused answers a value
	// the generator refused or a paste the field left out, with the most
	// characters the field takes put in where it says %d.
	label, note, refused i18n.Key
	// noteBounds says that the note takes the bounds of a whole number where
	// it says %d. They are read when the row is built and the row is kept
	// between two kinds taking the same settings, so every kind taking such a
	// setting has to have the same bounds, which the guard beside this file
	// holds.
	noteBounds bool
	// together answers a value that is fine alone and does not fit the field
	// beside it, such as a first year after the last one. Only a setting that
	// can be refused that way has one (quick.SettingsJoined).
	together i18n.Key
	// sample is the shape of a value the field is as wide as, for a setting
	// of text. A whole number is as wide as its upper bound (fieldSample).
	sample string
	// choices word every choice of a setting offered as a list, by the choice
	// as a recipe and the command line write it. Such a setting is chosen like
	// the locale and the gender: it has a label and no note, and no refusal,
	// because a list offers only what the generator takes.
	choices map[string]i18n.Key
}

// settingFields is the register, one entry per setting name.
var settingFields = map[string]settingField{
	quick.SettingPattern: {
		label: i18n.QuickLabelPattern, note: i18n.QuickNotePattern, refused: i18n.QuickRefusedPattern,
		sample: patternSample,
	},
	quick.SettingCost: {
		label: i18n.QuickLabelCost, note: i18n.QuickNoteCost, refused: i18n.QuickRefusedCost,
	},
	quick.SettingBrand: {label: i18n.QuickLabelBrand, choices: map[string]i18n.Key{
		"any": i18n.QuickBrandAny, "visa": i18n.QuickBrandVisa, "mastercard": i18n.QuickBrandMastercard,
		"amex": i18n.QuickBrandAmex, "discover": i18n.QuickBrandDiscover, "jcb": i18n.QuickBrandJCB,
		"unionpay": i18n.QuickBrandUnionPay,
	}},
	quick.SettingGrouping: {label: i18n.QuickLabelGrouping, choices: map[string]i18n.Key{
		"none": i18n.QuickGroupingNone, "spaces": i18n.QuickGroupingSpaces, "hyphens": i18n.QuickGroupingHyphens,
	}},
	quick.SettingFirstYear: {
		label: i18n.QuickLabelFirstYear, note: i18n.QuickNoteFirstYear, refused: i18n.QuickRefusedFirstYear,
		noteBounds: true, together: i18n.QuickRefusedYears,
	},
	quick.SettingLastYear: {
		label: i18n.QuickLabelLastYear, note: i18n.QuickNoteLastYear, refused: i18n.QuickRefusedLastYear,
		together: i18n.QuickRefusedYears,
	},
	quick.SettingYearDigits: {label: i18n.QuickLabelYearDigits, choices: map[string]i18n.Key{
		"2": i18n.QuickYearDigitsTwo, "4": i18n.QuickYearDigitsFour,
	}},
}

// fieldSample is what the field of a setting is as wide as: the sample its
// words give, or for a whole number as many digits as the longest value any
// generator taking it accepts, so that a number setting needs no sample
// written for it.
func fieldSample(name string) string {
	if shape := settingShape(name); shape.Kind == quick.SettingWhole {
		return strings.Repeat("0", shape.Longest)
	}
	return settingFields[name].sample
}

// patternSample is a pattern as long as the ones a person writes for a stock
// code: the default with a prefix and a suffix of its own. A longer one scrolls
// inside the field, which takes as many characters as the declaration says.
const patternSample = "PL-???-#####-**"

// settingShape is what the field of a setting takes, from the declaration
// every generator taking it shares.
func settingShape(name string) quick.Setting {
	shape, _ := quick.SettingNamed(name)
	return shape
}

// buildSettingFields makes the field of every setting this build declares,
// once, like every other field here. settingsRow puts one on screen only
// beside a kind that takes that setting.
func (v *View) buildSettingFields() {
	v.settingBoxes = map[string]*parts.FieldEntry{}
	v.settingLists = map[string]*parts.Select{}
	for _, name := range quick.SettingNames() {
		if settingShape(name).Kind == quick.SettingChoice {
			v.settingLists[name] = v.buildSettingList(name)
			continue
		}
		box := parts.NewFieldEntry()
		// Typed, so it waits for the button like the seed does (DEC-235).
		box.OnSubmitted = func(string) { v.apply() }
		// A refusal marks the field and the next key takes the mark off. It is
		// not judged while typed, as the count is, because a pattern half
		// written has no # yet: a field turning red at the first letter of a
		// prefix would argue with a person mid sentence. Set before Bounded,
		// which calls it after its own filter.
		box.OnChanged = func(string) { box.SetInvalid(false) }
		shape := settingShape(name)
		parts.Bounded(&box.Entry, shape.Longest, shape.Takes, func(parts.PasteRefusal) {
			v.pasteRefused(v.settingRefusedSays(name))
		})
		v.settingBoxes[name] = box
	}
}

// buildSettingList makes the list of a setting offered as a choice, its words
// in the order the declaration gives the choices and the default of the first
// generator taking it chosen.
//
// Chosen through Selected rather than SetSelected, because SetSelected runs the
// callback and the callback draws, and this runs before anything a drawing
// reads exists (New says what that cost the gender once). Choosing from it
// produces at once, as the locale and the gender do.
func (v *View) buildSettingList(name string) *parts.Select {
	shape := settingShape(name)
	words := make([]string, len(shape.Choices))
	for i, choice := range shape.Choices {
		words[i] = v.choiceWords(name, choice)
	}
	list := parts.NewSelect(words, func(string) { v.draw() })
	list.Selected = v.choiceWords(name, quick.SettingDefault(quick.TakersOf(name)[0], name))
	return list
}

// choiceWords is how the list of a setting shows one of its choices.
func (v *View) choiceWords(name, choice string) string {
	return v.text.T(settingFields[name].choices[choice])
}

// chosen is the choice the list of a setting has selected, as the command line
// writes it, and empty when nothing is.
func (v *View) chosen(name string) string {
	selected := v.settingLists[name].Selected
	for _, choice := range settingShape(name).Choices {
		if v.choiceWords(name, choice) == selected {
			return choice
		}
	}
	return ""
}

// showSettings marks which settings the kind takes as shown, and puts the
// generator's own default in each of their fields as the placeholder, so an
// empty field says what it will be drawn in. A list keeps what it shows,
// which is always a choice the generator takes.
//
// The placeholder is set on every draw rather than when the row is built,
// because two kinds taking the same setting keep the same row and may fall back
// to different defaults.
func (v *View) showSettings(generator string, showing map[string]bool) {
	for _, name := range quick.SettingsOf(generator) {
		showing[name] = true
		if box, held := v.settingBoxes[name]; held {
			box.SetPlaceHolder(quick.SettingDefault(generator, name))
		}
	}
}

// settingFieldsShown are the fields of the settings marked as shown, labelled
// and noted, in the order of their names.
func (v *View) settingFieldsShown(showing map[string]bool) []fyne.CanvasObject {
	var shown []fyne.CanvasObject
	for _, name := range quick.SettingNames() {
		if !showing[name] {
			continue
		}
		words := settingFields[name]
		if list, chosen := v.settingLists[name]; chosen {
			shown = append(shown, labelled(v.text.T(words.label), list.OnScreen()))
			continue
		}
		shown = append(shown, labelled(v.text.T(words.label),
			paint.AtLeast(paint.FieldWidth(fieldSample(name)), 0,
				parts.Noted(v.settingBoxes[name], v.settingNote(name)))))
	}
	return shown
}

// settingNote is the line under the field of a setting, with the bounds of the
// kind on screen put in where the note asks for them.
func (v *View) settingNote(name string) string {
	words := settingFields[name]
	if !words.noteBounds {
		return v.text.T(words.note)
	}
	own, _ := quick.SettingOf(v.chooser.Selected, name)
	return fmt.Sprintf(v.text.T(words.note), own.Least, own.Most)
}

// settingsAsked are the settings the request carries: one for each field that
// is on screen and holds something. An empty field asks for the generator's
// default, so it is left out of the request and of the line at the foot, and a
// field the kind does not take is not on screen and asks for nothing (B-365).
//
// Taken as typed rather than trimmed, because a space is a character a pattern
// keeps, and the command line takes it the same way. A list showing the
// default of the kind on screen is left out for the reason an empty field is.
func (v *View) settingsAsked() map[string]string {
	asked := map[string]string{}
	for name, box := range v.settingBoxes {
		if v.showing[name] && box.Text != "" {
			asked[name] = box.Text
		}
	}
	for name := range v.settingLists {
		choice := v.chosen(name)
		if v.showing[name] && choice != "" && choice != quick.SettingDefault(v.chooser.Selected, name) {
			asked[name] = choice
		}
	}
	return asked
}

// sameSettings reports whether two requests carry the same settings.
func sameSettings(one, other quick.Request) bool {
	return maps.Equal(one.Settings, other.Settings)
}

// wordRefusal is a refusal of the mode in this screen's words. A setting the
// generator refused is said in that setting's own words, and its field is
// marked, so the sentence and the field that has to change are read together.
// Settings that do not fit each other are said in the words of the pair.
func (v *View) wordRefusal(refusal quick.Refusal) string {
	box, held := v.settingBoxes[refusal.Setting]
	if held {
		box.SetInvalid(true)
	}
	together := settingFields[refusal.Setting].together
	switch {
	case held && refusal.Kind == quick.SettingRefused:
		return v.settingRefusedSays(refusal.Setting)
	case held && refusal.Kind == quick.SettingsDisagree && together != "":
		return v.text.T(together)
	}
	return v.text.T(refusedSays[refusal.Kind])
}

// unmarkSettings takes the mark of a refusal off every field of a setting,
// before a press judges them all again. The next key does it for the field it
// is typed into, and a pair out of order is put right in either of its two
// fields, so the one that was marked could stay red over a value that is fine.
func (v *View) unmarkSettings() {
	for _, box := range v.settingBoxes {
		box.SetInvalid(false)
	}
}

// settingRefusedSays is the refusal of what a setting's field holds, with the
// numbers put into the words rather than written in the catalogue, for the
// reason the count's ceiling is (ceilingSays). Which numbers follows from the
// kind (DEC-367): a whole number is told its bounds and its default, and text
// the most characters it takes.
//
// The bounds and the default are those of the kind on screen, read through
// SettingOf, because they belong to each generator and SettingNamed leaves them
// out. A render caught the first version reading them from there and saying
// "from 0 to 0".
func (v *View) settingRefusedSays(name string) string {
	shape := settingShape(name)
	if shape.Kind == quick.SettingWhole {
		own, _ := quick.SettingOf(v.chooser.Selected, name)
		return fmt.Sprintf(v.text.T(settingFields[name].refused), own.Least, own.Most, own.Default)
	}
	return fmt.Sprintf(v.text.T(settingFields[name].refused), shape.Longest)
}

// SetSetting types a value into the field of that setting and applies it, the
// field plus the button, as SetBorn does for the date. For a setting offered as
// a list it chooses that value, as the command line writes it, and choosing
// draws on its own.
func (v *View) SetSetting(name, value string) {
	if list, held := v.settingLists[name]; held {
		list.SetSelected(v.choiceWords(name, value))
		return
	}
	if box, held := v.settingBoxes[name]; held {
		box.SetText(value)
	}
	v.draw()
}
