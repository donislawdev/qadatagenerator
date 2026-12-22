package values

import (
	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/intl"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
)

// codeFormat is the form a country code is written in. Two letters by default,
// the form ISO recommends for general use.
var codeFormat = setting{name: SettingCodeFormat, kind: SettingChoice, fallback: intl.CountryAlpha2,
	choices: intl.Country{}.Forms()}

// countryEntries are the codes of every form, read once from the provider,
// which says where they come from and under what right they are here.
var countryEntries = countryLists()

func countryLists() map[string][]string {
	lists := map[string][]string{}
	for _, form := range codeFormat.choices {
		lists[form] = intl.Country{}.Codes(form)
	}
	return lists
}

// countries names the codes a country code is drawn from, in the form the
// request gives.
//
// The same in every locale and drawn evenly, as the currency is (DEC-363).
// Drawing them as a word list is drawn is what lets a unique column count them
// and a limit on length refuse a field too short for a code before a row is
// written. Each form is a list of its own under a key of its own, or one form
// would be handed the entries remembered for another (fitted.go).
func countries(_ Source, req generate.Request) (listing, error) {
	form, err := codeFormat.valueIn(req)
	if err != nil {
		return listing{}, err
	}
	return listing{entries: countryEntries[form], list: "the ISO 3166-1 country codes written " + form,
		key: CountryCode + " " + form, everywhere: true}, nil
}
