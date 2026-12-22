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
	"fmt"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/inspect"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// Row is one line of what a value is made of: the name of a part, the
// characters of the value it covers, and what those characters say beyond
// themselves (a date, a gender, the check digits the rest of the value calls
// for), or nothing.
type Row struct{ Name, Written, Says string }

// Rows is what one value is made of, a row a part in the order of the value,
// then its check digits where no part shows them.
//
// # Why the rows are chosen here rather than at each surface
//
// Which parts are shown, when the check digits get a row of their own and what
// a part of the date says are one rule, and the command line and the window
// printing it each their own way would part the first time either was edited.
// Each surface lays the rows out as it lays out everything else.
//
// A part reaching outside the value is left out rather than cut out of it: the
// guard beside the register of generators keeps every part inside, so this
// cannot happen today, and a row naming characters the value does not have is
// worse than a row less.
func Rows(text i18n.Catalogue, value string, broken inspect.Breakdown) []Row {
	var rows []Row
	digitsShown := false
	for _, part := range broken.Parts {
		if part.Start < 0 || part.Start > part.End || part.End > len(value) {
			continue
		}
		row := Row{Name: Part(text, part), Written: value[part.Start:part.End]}
		switch part.Role {
		case provider.PartBirthDate:
			if broken.HasBirthDate {
				row.Says = fmt.Sprintf("%04d-%02d-%02d",
					broken.BirthDate.Year, broken.BirthDate.Month, broken.BirthDate.Day)
			}
		case provider.PartGender:
			row.Says = gender(text, broken.Gender)
		case provider.PartCheckDigit:
			digitsShown = true
			row.Says = ShouldBe(text, broken.CheckDigits)
		case provider.PartSerial, provider.PartCountry, provider.PartBank, provider.PartAccount:
			// What is written is all there is to say about these.
		}
		rows = append(rows, row)
	}
	if !digitsShown && len(broken.CheckDigits.At) > 0 {
		name := text.T(i18n.InspectPartCheckDigit)
		if len(broken.CheckDigits.At) > 1 {
			name = text.T(i18n.InspectPartCheckDigits)
		}
		rows = append(rows, Row{Name: name, Written: broken.CheckDigits.Written,
			Says: ShouldBe(text, broken.CheckDigits)})
	}
	return rows
}

// ShouldBe says what check digits the rest of a value calls for, where they are
// not the ones written, and nothing where they are or cannot be worked out.
func ShouldBe(text i18n.Catalogue, digits inspect.CheckDigits) string {
	if digits.Correct == "" || digits.Correct == digits.Written {
		return ""
	}
	return fmt.Sprintf(text.T(i18n.InspectShouldBe), digits.Correct)
}

// genders are the words of every gender a value can carry. Unknown is left
// out on purpose: the mode does not hand it over (inspect.Break).
var genders = map[provider.Gender]i18n.Key{
	provider.Female: i18n.InspectGenderFemale,
	provider.Male:   i18n.InspectGenderMale,
}

// gender is the word for the gender a value carries, or nothing for one it
// carries none of.
func gender(text i18n.Catalogue, carried provider.Gender) string {
	if key, found := genders[carried]; found {
		return text.T(key)
	}
	return ""
}

// Sentence ends a reason with one full stop, whether the scheme wrote one or
// not, so that reasons placed side by side read as sentences. An empty reason
// stays empty.
func Sentence(reason string) string {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return ""
	}
	return strings.TrimRight(reason, ".") + "."
}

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
