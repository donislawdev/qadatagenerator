package oracle

import (
	"regexp"
	"strings"
)

// The rule this file implements.
//
// ISO 3166-1 leaves some of its codes to whoever needs one for a place the
// standard does not name, and gives none of them to a country. The series are
// held below as the glossary ISO publishes for ISO 3166 writes them, read on
// 2026-12-22.
//
// The provider looks at the first two characters of a code. This reads the
// series in the notation of the glossary and compares a code with both ends of
// every range in it, so a range ended one code early on one side is not ended
// one code early on the other.

// countryUserAssignedAsPublished are the three series, one for each form of a
// code, in the words and the order of the glossary. The two letter one is the
// series the currency oracle already holds.
var countryUserAssignedAsPublished = []string{
	currencyUserAssignedAsPublished,
	"AAA to AAZ, QMA to QZZ, XAA to XZZ, and ZZA to ZZZ",
	"900 to 999",
}

// countryForms are the three ways a code is written: two capital letters, three
// capital letters or three digits.
var countryForms = regexp.MustCompile(`^([A-Z]{2}|[A-Z]{3}|[0-9]{3})$`)

// CountryFinding is one reason a value is not the code of a country. An empty
// list means nothing in the rule read here refuses it, which is not the same as
// saying a country has it.
type CountryFinding string

// The findings this oracle can return.
const (
	CountryNotACode         CountryFinding = "neither two capital letters, nor three, nor three digits"
	CountryLeftToUsers      CountryFinding = "in a series ISO 3166-1 leaves to its users"
	CountrySeriesUnreadable CountryFinding = "the series held here could not be read"
)

// CheckCountry returns every reason a value could not be the code of a country
// under the rule read here.
//
// Whether a country has the code today is not answered. That is a list rather
// than a rule, and the provider holds it.
func CheckCountry(value string) []CountryFinding {
	if !countryForms.MatchString(value) {
		return []CountryFinding{CountryNotACode}
	}
	ranges, ok := CountryUserAssignedRanges()
	if !ok {
		return []CountryFinding{CountrySeriesUnreadable}
	}
	for _, ends := range ranges {
		if len(value) == len(ends[0]) && ends[0] <= value && value <= ends[1] {
			return []CountryFinding{CountryLeftToUsers}
		}
	}
	return nil
}

// CountryUserAssignedRanges reads the three series into pairs of ends, both
// included. A code standing alone is a range of one. It answers false when a
// series cannot be read, so that a test can fail on that rather than on an empty
// list.
func CountryUserAssignedRanges() ([][2]string, bool) {
	var ranges [][2]string
	for _, series := range countryUserAssignedAsPublished {
		for _, part := range strings.Split(series, ",") {
			first, last, isRange := strings.Cut(strings.TrimPrefix(strings.TrimSpace(part), "and "), " to ")
			if !isRange {
				last = first
			}
			if !countryForms.MatchString(first) || !countryForms.MatchString(last) || len(first) != len(last) || first > last {
				return nil, false
			}
			ranges = append(ranges, [2]string{first, last})
		}
	}
	return ranges, len(ranges) > 0
}
