package intl

import (
	"fmt"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// BIC is the business identifier code of ISO 9362, the address of a bank on
// the SWIFT network, and this build writes it only in the form SWIFT keeps for
// its test and training service.
//
// # Where the rules come from
//
// SWIFT is the registration authority of the standard and publishes the rules
// it applies. Three of its documents were read on 2026-12-09.
//
//   - The BIC Policy, version 9.0 of 31 March 2026, topic BIC Structure. A BIC
//     is eight characters, or eleven with a branch. The standard allows digits
//     in the first four, and SWIFT has implemented a narrower pattern: four
//     letters for the party, two letters for the country, two letters or
//     digits for the location and three optional letters or digits for the
//     branch, all in capitals. An eight character BIC is the same as the
//     eleven character one with the branch XXX, the head office.
//   - The SWIFT Glossary 21.0 of 5 November 2026, which says a test and
//     training destination is identified by a zero in the eighth place.
//   - The information paper "ISO 9362 BIC implementation: changes and impact"
//     of December 2018, page 7, which says that only addresses of the test and
//     training service end with a zero in the eighth place and that this
//     convention will not change.
//
// Both rules are held in internal/oracle/bic.go as SWIFT writes them, and the
// tests beside this file compare the constants here against that reading.
//
// # Why every value is a test address
//
// No block of BICs is set aside that SWIFT never issues from. The test and
// training addresses are issued, to the institutions that test with them, so
// this scheme has no harbour and does not declare one. What it does have is a
// form SWIFT uses for nothing live, and the owner of this project chose to
// generate in that form only (DEC-363). A value from here may be the test
// address of a real bank, but it is never a live address.
//
// The price is named rather than hidden. The policy says the digits 0 and 1
// are not used in the eighth place, so an application that applies it word for
// word refuses every value this writes. Validate below is wider for that
// reason: a test address is still a BIC.
//
// # What this scheme does not claim
//
// No check digit. One wrong character cannot be caught by the value itself, so
// the mode that reads somebody else's file does not recognise a column of BICs.
// The country is checked for its shape only, two capital letters. The list of
// ISO 3166-1 is in this package (Country) and is left out of it on purpose: a
// code the standard gives to no country can still be in use, as XK is for
// Kosovo, and a bank there would be told its own code is wrong.
type BIC struct {
	// Country is the code of the country the institution is placed in, two
	// capital letters. The register of generators fills it from the locale of
	// the data, so a Polish dataset gets Polish banks.
	Country string
}

// Contract checks.
var (
	_ provider.Provider = BIC{}
	_ provider.Shaped   = BIC{}
	_ provider.TestForm = BIC{}
)

const (
	// The four parts of the pattern SWIFT implements, in the order they are
	// written.
	bicPartyLength    = 4
	bicCountryLength  = 2
	bicLocationLength = 2
	bicBranchLength   = 3
	// bicShortLength is the business party identifier on its own, and
	// bicLongLength the same with a branch.
	bicShortLength = bicPartyLength + bicCountryLength + bicLocationLength
	bicLongLength  = bicShortLength + bicBranchLength
	// bicCountryAt and bicLocationAt are where the country and the location
	// begin.
	bicCountryAt  = bicPartyLength
	bicLocationAt = bicCountryAt + bicCountryLength
	// bicTestMarkAt is the eighth place, and bicTestMark the character that
	// makes an address one of the test and training service.
	bicTestMarkAt = bicShortLength - 1
	bicTestMark   = '0'
	// bicHeadOffice is the branch that names the head office, the one an
	// eight character BIC stands for.
	bicHeadOffice = "XXX"
	// bicLetters is the size of the alphabet of the letter places.
	bicLetters = 26
	// bicParties is how many four letter parties there are, 26 to the fourth.
	bicParties = bicLetters * bicLetters * bicLetters * bicLetters
	// bicForms is how many lengths are drawn between: eight and eleven.
	bicForms = 2
)

// ID names this provider. A BIC belongs to no one country, so the name carries
// no prefix (DEC-47).
func (BIC) ID() string { return "bic" }

// Capabilities are what this provider brings, and it brings none: there is no
// check digit, and the test form is not a harbour (provider.TestForm says why).
func (BIC) Capabilities() []capability.Name { return nil }

// Masks are the two forms, eight places and eleven. The first six take a
// letter and the rest a letter or a digit, which is the pattern SWIFT
// implements rather than the narrower set this generates, because a mask says
// what a value of the scheme looks like.
func (BIC) Masks() []string {
	letters := strings.Repeat(string(provider.MaskLetter), bicPartyLength+bicCountryLength)
	short := letters + strings.Repeat(string(provider.MaskAlnum), bicLocationLength)
	return []string{short, short + strings.Repeat(string(provider.MaskAlnum), bicBranchLength)}
}

// InTestForm reports whether a value is an address of the test and training
// service: a BIC by the pattern Validate checks, with a zero in the eighth
// place. A string that is not a BIC at all is not a test address of anything.
func (b BIC) InTestForm(value string) bool {
	return b.Validate(value).Valid && value[bicTestMarkAt] == bicTestMark
}

// HasCountry says whether there is a country to place the bank in, two capital
// letters. Generate refuses without one, and a caller that has to know before
// anything is drawn asks here rather than keep the rule a second time.
func (b BIC) HasCountry() bool { return bicCountryShape(b.Country) }

// Generate produces one BIC for the place described by the request.
//
// The agreement is not read. A BIC names a bank, not the person in the row, so
// nothing in it could be made to agree with another column.
//
// Three draws. The party takes any of the four letter combinations, because
// SWIFT says nothing about which ones it has issued beyond that about a quarter
// are, and narrowing on a guess would be a rule nobody can check. The seventh
// character is a letter, which every reading of the pattern allows. Half the
// values carry the branch of the head office, so a column holds both lengths
// an application has to accept.
func (b BIC) Generate(req provider.Request) (string, error) {
	if !b.HasCountry() {
		return "", fmt.Errorf("bic: %s is not a country code of two capital letters, "+
			"so there is no country to place the bank in", provider.Show(b.Country))
	}
	draw := func(purpose string, bound int64) int64 {
		return req.Source.IntN(seed.Coordinate{
			Entity:  req.At.Entity,
			Row:     req.At.Row,
			Field:   req.At.Field,
			Purpose: req.At.Purpose + purpose,
		}, bound)
	}

	var characters [bicLongLength]byte
	party := draw(":bic-party", bicParties)
	for at := bicPartyLength - 1; at >= 0; at-- {
		characters[at] = byte('A' + party%bicLetters)
		party /= bicLetters
	}
	copy(characters[bicCountryAt:], b.Country)
	characters[bicLocationAt] = byte('A' + draw(":bic-location", bicLetters))
	characters[bicTestMarkAt] = bicTestMark
	if draw(":bic-form", bicForms) == 0 {
		return string(characters[:bicShortLength]), nil
	}
	copy(characters[bicShortLength:], bicHeadOffice)
	return string(characters[:]), nil
}

// Validate answers whether a value is a BIC by the pattern SWIFT implements.
//
// It is written from the pattern rather than from what Generate produces, and
// it is wider on purpose. Any letter or digit is accepted in the eighth place:
// the zero is a test address, which is what this build writes, and the one
// stayed on the BICs issued before November 2018, which were kept unchanged.
// Small letters are refused, because the policy writes capitals only.
func (BIC) Validate(value string) provider.Verdict {
	if len(value) != bicShortLength && len(value) != bicLongLength {
		return provider.Invalid(fmt.Sprintf(
			"a BIC is 8 or 11 characters, and %s is %d. %s",
			provider.Show(value), len(value), bicShape))
	}
	for at := range len(value) {
		character := value[at]
		if at < bicLocationAt {
			if !isCapital(character) {
				return provider.Invalid(fmt.Sprintf(
					"character %d of %s should be a capital letter. %s",
					at+1, provider.Show(value), bicShape))
			}
			continue
		}
		if !isCapital(character) && !isDigit(character) {
			return provider.Invalid(fmt.Sprintf(
				"character %d of %s should be a capital letter or a digit. %s",
				at+1, provider.Show(value), bicShape))
		}
	}
	return provider.Valid()
}

// bicShape is the sentence every refusal ends with, so a person reading one
// learns the whole pattern rather than the one place that broke.
const bicShape = "A BIC is four capital letters for the bank, two for the country, " +
	"two letters or digits for the location and, optionally, three letters or digits for the branch."

// bicCountryShape says whether a country code has the shape the pattern asks
// for, two capital letters.
func bicCountryShape(country string) bool {
	return len(country) == bicCountryLength && isCapital(country[0]) && isCapital(country[1])
}

// isCapital is the letter alphabet of the pattern, A to Z. The digits are the
// ones isDigit in iban.go reads.
func isCapital(character byte) bool { return character >= 'A' && character <= 'Z' }
