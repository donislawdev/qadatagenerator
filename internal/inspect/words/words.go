// Package words is what the surfaces say about one value the mode inspecting
// values took apart: the name of each part and whether the value could belong
// to somebody (DEC-379).
//
// The choice of words is made here once, from the catalogue the caller hands
// in, for the reason quick/words gives: the command line and the window saying
// the same fact in their own words would part the first time one was edited.
// Nothing here draws or prints.
package words

import (
	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// parts are the words of every role a part can have. A map rather than a
// switch, so the test beside this file can hold it to every role the domain
// declares, in both directions.
var parts = map[provider.PartRole]i18n.Key{
	provider.PartBirthDate:  i18n.InspectPartBirthDate,
	provider.PartSerial:     i18n.InspectPartSerial,
	provider.PartGender:     i18n.InspectPartGender,
	provider.PartCheckDigit: i18n.InspectPartCheckDigit,
	provider.PartCountry:    i18n.InspectPartCountry,
	provider.PartBank:       i18n.InspectPartBank,
	provider.PartAccount:    i18n.InspectPartAccount,
}

// Part is the name of one part of a value. A check digit part longer than one
// character is called by the plural, as an account number's two are.
//
// A role this file has no words for answers with the role itself rather than
// nothing, because a part with no name under it reads as a fault of the
// drawing. The test beside this file keeps that branch unreachable.
func Part(text i18n.Catalogue, part provider.Part) string {
	if part.Role == provider.PartCheckDigit && part.End-part.Start > 1 {
		return text.T(i18n.InspectPartCheckDigits)
	}
	if key, found := parts[part.Role]; found {
		return text.T(key)
	}
	return string(part.Role)
}

// harbours are the sentences about one value, by the answer the mode gives.
var harbours = map[quick.Harbour]i18n.Key{
	quick.HarbourNone:     i18n.InspectHarbourNone,
	quick.HarbourReserved: i18n.InspectHarbourReserved,
	quick.HarbourUnissued: i18n.InspectHarbourUnissued,
	quick.HarbourTestOnly: i18n.InspectHarbourTestOnly,
	quick.HarbourPublic:   i18n.InspectHarbourPublic,
}

// Harbour is the sentence saying whether one valid value could belong to
// somebody. An answer this file has no words for says that nothing marks the
// value as never issued, the answer that asks the most care, rather than
// nothing, for the reason quick/words gives.
func Harbour(answer quick.Harbour) i18n.Key {
	if key, found := harbours[answer]; found {
		return key
	}
	return harbours[quick.HarbourNone]
}
