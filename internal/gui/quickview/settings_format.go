package quickview

import (
	"slices"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// A setting with values ready to pick that takes any other as well, which is
// what the format of a date is (DEC-396): a list of the formats, each beside the
// same moment written by it, and a last choice that opens a field.
//
// # Why a list and a field rather than a field that suggests
//
// Most people want one of a dozen formats and do not know the letters. A list
// shows what each of them gives before it is picked, and somebody who needs
// another starts from the one picked last rather than from an empty field.

// ownOf is the key the field for a value of one's own is held under among the
// controls on screen, beside the list of the same setting. No setting has a
// space in its name.
func ownOf(name string) string { return name + " own" }

// suggested makes the list of a setting that has values ready to pick, the
// default first and chosen.
func (k *kindSettings) suggested(name string) *parts.Select {
	list := parts.NewSelect(nil, func(selected string) {
		if selected != k.text.T(i18n.QuickFormatOwn) {
			k.picked[name] = selected
		} else if k.boxes[name].Text == "" {
			k.boxes[name].SetText(k.picked[name])
		}
		k.pick()
	})
	list.SetChoices(k.formats(name), parts.PanelWords{})
	list.Selected = settingShape(name).Suggested[0]
	k.picked[name] = list.Selected
	return list
}

// formats are the choices of such a list, each with its example in the language
// of the locale chosen.
func (k *kindSettings) formats(name string) []parts.Choice {
	offered := settingShape(name).Suggested
	choices := make([]parts.Choice, 0, len(offered)+1)
	for _, format := range offered {
		example, _ := quick.FormatExample(name, format, k.locale())
		choices = append(choices, parts.Choice{Value: format, Detail: example, Note: k.explained(name, format)})
	}
	return append(choices, parts.Choice{
		Value: k.text.T(i18n.QuickFormatOwn), Detail: k.text.T(i18n.QuickFormatOwnMeans),
	})
}

// speak writes the examples again in the language of the locale chosen.
func (k *kindSettings) speak() {
	for name, list := range k.lists {
		if _, typed := k.boxes[name]; typed {
			list.SetChoices(k.formats(name), parts.PanelWords{})
		}
	}
}

// opened reports whether a setting has a list and its last choice is chosen,
// so that the value is the one typed beside it.
func (k *kindSettings) opened(name string) bool {
	list, listed := k.lists[name]
	_, typed := k.boxes[name]
	return listed && typed && list.Selected == k.text.T(i18n.QuickFormatOwn)
}

// setSuggested picks a value of such a setting from its list, or types one the
// list does not offer into the field beside it. Nothing at all is the default.
func (k *kindSettings) setSuggested(name, value string) (carriedOut bool) {
	offered := settingShape(name).Suggested
	if value == "" {
		value = offered[0]
	}
	if slices.Contains(offered, value) {
		k.lists[name].SetSelected(value)
		return true
	}
	k.boxes[name].SetText(value)
	if k.opened(name) {
		return false
	}
	k.lists[name].SetSelected(k.text.T(i18n.QuickFormatOwn))
	return true
}
