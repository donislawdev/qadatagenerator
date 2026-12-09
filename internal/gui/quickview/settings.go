package quickview

import (
	"fmt"
	"maps"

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
type settingField struct {
	// label names the field and note stands under it. refused answers a value
	// the generator refused or a paste the field left out, with the most
	// characters the field takes put in where it says %d.
	label, note, refused i18n.Key
	// longest is the most characters the field takes and takes is which
	// characters it takes at all, both read from the mode so the field keeps
	// out exactly what the generator would refuse.
	longest int
	takes   func(rune) bool
	// sample is the shape of a value the field is as wide as.
	sample string
}

// settingFields is the register, one entry per setting name.
var settingFields = map[string]settingField{
	quick.SettingPattern: {
		label: i18n.QuickLabelPattern, note: i18n.QuickNotePattern, refused: i18n.QuickRefusedPattern,
		longest: quick.PatternLongest, takes: quick.PatternTakes, sample: patternSample,
	},
}

// patternSample is a pattern as long as the ones a person writes for a stock
// code: the default with a prefix and a suffix of its own. A longer one scrolls
// inside the field, which takes up to quick.PatternLongest.
const patternSample = "PL-???-#####-**"

// buildSettingFields makes the field of every setting this build declares,
// once, like every other field here. settingsRow puts one on screen only
// beside a kind that takes that setting.
func (v *View) buildSettingFields() {
	v.settingBoxes = map[string]*parts.FieldEntry{}
	for _, name := range quick.SettingNames() {
		words := settingFields[name]
		box := parts.NewFieldEntry()
		// Typed, so it waits for the button like the seed does (DEC-235).
		box.OnSubmitted = func(string) { v.apply() }
		// A refusal marks the field and the next key takes the mark off. It is
		// not judged while typed, as the count is, because a pattern half
		// written has no # yet: a field turning red at the first letter of a
		// prefix would argue with a person mid sentence. Set before Bounded,
		// which calls it after its own filter.
		box.OnChanged = func(string) { box.SetInvalid(false) }
		parts.Bounded(&box.Entry, words.longest, words.takes, func(parts.PasteRefusal) {
			v.pasteRefused(v.settingRefusedSays(name))
		})
		v.settingBoxes[name] = box
	}
}

// showSettings marks which settings the kind takes as shown, and puts the
// generator's own default in each of their fields as the placeholder, so an
// empty field says what it will be drawn in.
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
		shown = append(shown, labelled(v.text.T(words.label),
			paint.AtLeast(paint.FieldWidth(words.sample), 0,
				parts.Noted(v.settingBoxes[name], v.text.T(words.note)))))
	}
	return shown
}

// settingsAsked are the settings the request carries: one for each field that
// is on screen and holds something. An empty field asks for the generator's
// default, so it is left out of the request and of the line at the foot, and a
// field the kind does not take is not on screen and asks for nothing (B-365).
//
// Taken as typed rather than trimmed, because a space is a character a pattern
// keeps, and the command line takes it the same way.
func (v *View) settingsAsked() map[string]string {
	asked := map[string]string{}
	for name, box := range v.settingBoxes {
		if v.showing[name] && box.Text != "" {
			asked[name] = box.Text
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
func (v *View) wordRefusal(refusal quick.Refusal) string {
	if refusal.Kind == quick.SettingRefused {
		if box, held := v.settingBoxes[refusal.Setting]; held {
			box.SetInvalid(true)
			return v.settingRefusedSays(refusal.Setting)
		}
	}
	return v.text.T(refusedSays[refusal.Kind])
}

// settingRefusedSays is the refusal of what a setting's field holds, with the
// most characters it takes put into the words rather than written in the
// catalogue, for the reason the count's ceiling is (ceilingSays).
func (v *View) settingRefusedSays(name string) string {
	words := settingFields[name]
	return fmt.Sprintf(v.text.T(words.refused), words.longest)
}

// SetSetting types a value into the field of that setting and applies it, the
// field plus the button, as SetBorn does for the date.
func (v *View) SetSetting(name, value string) {
	if box, held := v.settingBoxes[name]; held {
		box.SetText(value)
	}
	v.draw()
}
