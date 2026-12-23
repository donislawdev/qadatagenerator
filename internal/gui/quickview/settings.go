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

// The settings of a kind on this screen (DEC-363): one control for each setting
// a generator of this build declares, shown after Generate or in the rows under
// it (settings_words.go) and only beside a kind that takes it (UX-GUI-019 says
// why after).
//
// What each of them says is next door in settings_words.go, and a setting with
// values ready to pick, such as the format of a date, in settings_format.go.

// kindSettings is the controls of the settings only some kinds take, by the name
// of the setting. A setting offered as a choice has a list, one with values ready
// to pick has a list and a box for any other, and the rest have a box.
type kindSettings struct {
	text i18n.Catalogue
	// kind is the kind of value on screen, shown says whether the control of a
	// setting is on screen beside it, and locale is the locale chosen.
	kind   func() string
	shown  func(name string) bool
	locale func() string
	// enter carries out what the fields ask for, pick does so for a choice from a
	// list, and leftOut is told the rule of a field that left out a paste.
	enter, pick func()
	leftOut     func(rule string)

	boxes map[string]*parts.FieldEntry
	lists map[string]*parts.Select
	// picked is the last value picked from a list that also has a box, which
	// the box opens with (settings_format.go).
	picked map[string]string
}

// build makes the controls of every setting this build declares, once, like every
// other field here. settingsRow puts one on screen only beside a kind that takes
// that setting.
func (k *kindSettings) build() {
	k.boxes = map[string]*parts.FieldEntry{}
	k.lists = map[string]*parts.Select{}
	k.picked = map[string]string{}
	for _, name := range quick.SettingNames() {
		switch shape := settingShape(name); {
		case shape.Kind == quick.SettingChoice:
			k.lists[name] = k.list(name)
		case len(shape.Suggested) > 0:
			k.lists[name], k.boxes[name] = k.suggested(name), k.box(name)
		default:
			k.boxes[name] = k.box(name)
		}
	}
}

// box makes the field a setting is typed into.
func (k *kindSettings) box(name string) *parts.FieldEntry {
	box := parts.NewFieldEntry()
	// Typed, so it waits for the button like the seed does (DEC-235).
	box.OnSubmitted = func(string) { k.enter() }
	// A refusal marks the field and the next key takes the mark off. It is
	// not judged while typed, as the count is, because a pattern half
	// written has no # yet: a field turning red at the first letter of a
	// prefix would argue with a person mid sentence. Set before Bounded,
	// which calls it after its own filter.
	box.OnChanged = func(string) { box.SetInvalid(false) }
	shape := settingShape(name)
	parts.Bounded(&box.Entry, shape.Longest, shape.Takes, func(parts.PasteRefusal) {
		k.leftOut(k.refusedSays(name))
	})
	return box
}

// list makes the list of a setting offered as a choice, its words
// in the order the declaration gives the choices and the default of the first
// generator taking it chosen.
//
// Chosen through Selected rather than SetSelected, because SetSelected runs the
// callback and the callback draws, and this runs before anything a drawing
// reads exists (New says what that cost the gender once). Choosing from it
// produces at once, as the locale and the gender do.
func (k *kindSettings) list(name string) *parts.Select {
	shape := settingShape(name)
	choices := make([]parts.Choice, len(shape.Choices))
	for i, choice := range shape.Choices {
		choices[i] = parts.Choice{Value: k.choiceWords(name, choice), Detail: k.explained(name, choice)}
	}
	list := parts.NewSelect(nil, func(string) { k.pick() })
	list.SetChoices(choices, parts.PanelWords{})
	list.Selected = k.choiceWords(name, quick.SettingDefault(quick.TakersOf(name)[0], name))
	return list
}

// choiceWords is how the list of a setting shows one of its choices.
func (k *kindSettings) choiceWords(name, choice string) string {
	return k.text.T(settingFields[name].choices[choice])
}

// explained is what stands beside a choice in the open list, and nothing for one
// whose own words are enough.
func (k *kindSettings) explained(name, choice string) string {
	if means, worded := settingFields[name].explains[choice]; worded {
		return k.text.T(means)
	}
	return ""
}

// chosen is the choice the list of a setting has selected, as the command line
// writes it, and empty when nothing is.
func (k *kindSettings) chosen(name string) string {
	selected := k.lists[name].Selected
	for _, choice := range settingShape(name).Choices {
		if k.choiceWords(name, choice) == selected {
			return choice
		}
	}
	return ""
}

// show marks which settings the kind takes as shown, and puts the
// generator's own default in each of their fields as the placeholder, so an
// empty field says what it will be drawn in. A list keeps what it shows,
// which is always a choice the generator takes.
//
// The placeholder is set on every draw rather than when the row is built,
// because two kinds taking the same setting keep the same row and may fall back
// to different defaults.
//
// A choice that would change nothing while the others stand as they do is taken
// off again, the locale among them: a date in numbers is the same in every
// locale, and an offset is refused until the format writes one. While a format
// cannot be read such a choice stays as it was, so a letter typed by mistake
// does not make a field beside it come or go.
func (k *kindSettings) show(generator string, showing map[string]bool) {
	for _, name := range quick.SettingsOf(generator) {
		showing[name] = true
		if box, held := k.boxes[name]; held {
			box.SetPlaceHolder(quick.SettingDefault(generator, name))
		}
		if k.opened(name) {
			showing[ownOf(name)] = true
		}
	}
	idle, known := quick.Idle(generator, k.askedOf(generator, func(name string) bool { return showing[name] }))
	for _, name := range idle {
		if known || !k.shown(name) {
			delete(showing, name)
		}
	}
}

// fields are the controls of these settings that are marked as shown, labelled
// and noted, in the order given.
func (k *kindSettings) fields(names []string, showing map[string]bool) []fyne.CanvasObject {
	var shown []fyne.CanvasObject
	for _, name := range names {
		if !showing[name] {
			continue
		}
		label := k.text.T(settingFields[name].label)
		list, listed := k.lists[name]
		_, typed := k.boxes[name]
		switch {
		case listed && typed:
			// The note stands under the list whether or not the field beside it
			// is open, so the row keeps its height when the field comes and goes.
			shown = append(shown, labelled(label, parts.WithNote(list.OnScreen(), k.text.T(i18n.QuickNoteFormat))))
			label, typed = k.text.T(i18n.QuickLabelOwnFormat), showing[ownOf(name)]
		case listed:
			shown = append(shown, labelled(label, list.OnScreen()))
		}
		if typed {
			shown = append(shown, labelled(label, paint.AtLeast(paint.FieldWidth(fieldSample(name)), 0,
				parts.Noted(k.boxes[name], k.note(name)))))
		}
	}
	return shown
}

// note is the line under the field of a setting, with the bounds of the
// kind on screen put in where the note asks for them.
func (k *kindSettings) note(name string) string {
	words := settingFields[name]
	if !words.noteBounds {
		return k.text.T(words.note)
	}
	own, _ := quick.SettingOf(k.kind(), name)
	return fmt.Sprintf(k.text.T(words.note), own.Least, own.Most)
}

// asked are the settings the request carries: one for each control that
// is on screen and holds something. An empty field asks for the generator's
// default, so it is left out of the request and of the line at the foot, and a
// field the kind does not take is not on screen and asks for nothing (B-365).
func (k *kindSettings) asked() map[string]string { return k.askedOf(k.kind(), k.shown) }

// askedOf is asked for a kind and the controls shown beside it, which the screen
// asks once before it has settled what to show.
//
// Taken as typed rather than trimmed, because a space is a character a pattern
// keeps, and the command line takes it the same way. A list showing the
// default of the kind is left out for the reason an empty field is.
func (k *kindSettings) askedOf(generator string, shown func(name string) bool) map[string]string {
	asked := map[string]string{}
	for _, name := range quick.SettingsOf(generator) {
		if !shown(name) {
			continue
		}
		value := ""
		switch list, listed := k.lists[name]; {
		case !listed || k.opened(name):
			value = k.boxes[name].Text
		case k.boxes[name] != nil:
			value = list.Selected
		default:
			value = k.chosen(name)
		}
		if _, listed := k.lists[name]; listed && value == quick.SettingDefault(generator, name) {
			value = ""
		}
		if value != "" {
			asked[name] = value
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
func (k *kindSettings) wordRefusal(refusal quick.Refusal) string {
	box, held := k.boxes[refusal.Setting]
	if held {
		box.SetInvalid(true)
	}
	together := settingFields[refusal.Setting].together
	switch {
	case held && refusal.Kind == quick.SettingRefused:
		return k.refusedSays(refusal.Setting)
	case held && refusal.Kind == quick.SettingsDisagree && together != "":
		return k.text.T(together)
	}
	return k.text.T(refusedSays[refusal.Kind])
}

// unmark takes the mark of a refusal off every field of a setting,
// before a press judges them all again. The next key does it for the field it
// is typed into, and a pair out of order is put right in either of its two
// fields, so the one that was marked could stay red over a value that is fine.
func (k *kindSettings) unmark() {
	for _, box := range k.boxes {
		box.SetInvalid(false)
	}
}

// refusedSays is the refusal of what a setting's field holds, with the
// numbers put into the words rather than written in the catalogue, for the
// reason the count's ceiling is (ceilingSays). Which numbers follows from the
// kind (DEC-367): a whole number is told its bounds and its default, and text
// the most characters it takes, where its words have a place for them. A date
// has one length and its words show it written.
//
// The bounds and the default are those of the kind on screen, read through
// SettingOf, because they belong to each generator and SettingNamed leaves them
// out. A render caught the first version reading them from there and saying
// "from 0 to 0".
func (k *kindSettings) refusedSays(name string) string {
	shape, said := settingShape(name), k.text.T(settingFields[name].refused)
	switch {
	case shape.Kind == quick.SettingWhole:
		own, _ := quick.SettingOf(k.kind(), name)
		return fmt.Sprintf(said, own.Least, own.Most, own.Default)
	case strings.Contains(said, "%d"):
		return fmt.Sprintf(said, shape.Longest)
	}
	return said
}

// set puts a value in the control of a setting and reports whether that carried
// it out already, which choosing from a list does and typing does not.
func (k *kindSettings) set(name, value string) (carriedOut bool) {
	list, listed := k.lists[name]
	box, typed := k.boxes[name]
	switch {
	case listed && typed:
		return k.setSuggested(name, value)
	case listed:
		list.SetSelected(k.choiceWords(name, value))
		return true
	case typed:
		box.SetText(value)
	}
	return false
}
