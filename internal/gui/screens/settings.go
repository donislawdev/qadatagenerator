package screens

// The states of the Quick value screen beside a kind that declares a setting:
// the field or the list of the setting, and a value of it refused.
//
// Apart from the other states of that screen in quick.go, because every
// generator that declares a setting brings a state here.

import (
	"slices"

	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// quickStatesOfASetting are that screen beside a kind that takes a setting.
func quickStatesOfASetting() []State {
	return slices.Concat(
		quickStatesOfASettingTyped(),
		quickStatesOfASettingChosen(),
		quickStatesOfASettingRefused(),
	)
}

// quickStatesOfASettingTyped are the kinds whose setting is a field.
func quickStatesOfASettingTyped() []State {
	return []State{
		{
			// The first kind with a setting of its own (DEC-363).
			Name: "quick-sku",
			Purpose: "a kind that takes a pattern, with the pattern field after Generate, " +
				"its default as the placeholder and the language of a pattern under it",
			Screen: screenQuick,
			Quick:  Quick{Generator: "sku", Seed: "for-the-picture"},
		},
		{
			// The first setting that takes a whole number (DEC-367, DEC-368).
			Name: "quick-bcrypt",
			Purpose: "a kind that takes a cost, with a field of digits as wide as the highest " +
				"cost, the default as the placeholder and what a higher cost does under it",
			Screen: screenQuick,
			Quick:  Quick{Generator: "bcrypt", Seed: "for-the-picture", HowMany: "3"},
		},
	}
}

// quickStatesOfASettingChosen are the kinds with a setting offered as a list.
func quickStatesOfASettingChosen() []State {
	return []State{
		{
			// The first settings offered as lists (DEC-380).
			Name: "quick-card-grouped",
			Purpose: "a card with the brand and the grouping chosen, two lists after Generate, the " +
				"brand named as it writes itself and the numbers in groups of four, six and five",
			Screen: screenQuick,
			Quick: Quick{Generator: "card", Seed: "for-the-picture", HowMany: "4",
				Settings: map[string]string{quick.SettingBrand: "amex", quick.SettingGrouping: "spaces"}},
		},
		{
			// One setting offered as a list, with nothing beside it.
			Name: "quick-card-cvc",
			Purpose: "security codes of American Express cards, with the list of brands alone after " +
				"Generate and codes of four digits, a nought in front kept",
			Screen: screenQuick,
			Quick: Quick{Generator: "card_cvc", Seed: "for-the-picture",
				Settings: map[string]string{quick.SettingBrand: "amex"}},
		},
		{
			// Codes nobody issues to a person, in a form other than the default.
			Name: "quick-country-code",
			Purpose: "country codes in three letters, with the list of the three forms alone after " +
				"Generate, each form with Poland as its example",
			Screen: screenQuick,
			Quick: Quick{Generator: "country_code", Seed: "for-the-picture",
				Settings: map[string]string{quick.SettingCodeFormat: "alpha-3"}},
		},
		{
			// The first kind with three settings, two typed and one chosen.
			Name: "quick-card-expiry",
			Purpose: "expiry dates of one year with the year written whole: two fields of years " +
				"with their notes and the list of the ways of writing a date after Generate",
			Screen: screenQuick,
			Quick: Quick{Generator: "card_expiry", Seed: "for-the-picture",
				Settings: map[string]string{quick.SettingLastYear: "2031", quick.SettingYearDigits: "4"}},
		},
	}
}

// quickStatesOfASettingRefused are a value of a setting the kind cannot use,
// with its field marked.
func quickStatesOfASettingRefused() []State {
	return []State{
		{
			// Two settings that pass alone and not together.
			Name: "quick-card-expiry-refused",
			Purpose: "a first year after the last one, refused in a sentence about both, with the " +
				"last year marked",
			Screen: screenQuick,
			Quick: Quick{Generator: "card_expiry", Seed: "for-the-picture",
				Settings: map[string]string{quick.SettingFirstYear: "2035", quick.SettingLastYear: "2031"}},
		},
		{
			// A cost outside the format, refused with its bounds and the field marked.
			Name:    "quick-bcrypt-refused",
			Purpose: "a cost of 32, refused with the bounds of the format and the cost field marked",
			Screen:  screenQuick,
			Quick: Quick{Generator: "bcrypt", Seed: "for-the-picture", HowMany: "3",
				Settings: map[string]string{quick.SettingCost: "32"}},
		},
		{
			Name: "quick-pattern-refused",
			Purpose: "a pattern with nothing to draw, refused in the words of its field, which " +
				"turns red with its note while the values from before stay",
			Screen: screenQuick,
			Quick: Quick{Generator: "sku", Seed: "for-the-picture",
				Settings: map[string]string{quick.SettingPattern: "SKU"}},
		},
	}
}
