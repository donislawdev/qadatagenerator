package oracle

import (
	"regexp"
	"strings"
)

// The rules this file implements.
//
// ISO 3166-1 leaves a series of its two letter codes to its users and its
// maintenance agency never gives them to a country. The series is held below
// as ISO 3166-1 writes it, read on 2026-12-15 in the article ISO 3166-1
// alpha-2 of the English Wikipedia, which cites the standard, and found in the
// same words in the glossary ISO publishes for ISO 3166. The pages of iso.org
// stopped an automated reader that day, so the glossary was seen as a search
// result rather than read in full.
//
// ISO 4217 builds the code of a national currency from the two letters of its
// country and takes the codes beginning with X for itself, as the article ISO
// 4217 of the English Wikipedia gives it, citing the page ISO publishes for
// the standard, read the same day.
//
// The provider decides with three comparisons of letters. This reads the
// series in the notation of the standard, expands every range in it and
// takes the X pairs out, so a range ended one letter early on one side is not
// ended one letter early on the other (DEC-375).

// currencyUserAssignedAsPublished is the series of two letter codes ISO 3166-1
// leaves to its users, in the words and the order the standard writes them.
const currencyUserAssignedAsPublished = "AA, QM to QZ, XA to XZ, and ZZ"

// currencyOwnSeries is the first letter of the codes ISO 4217 allocates for
// itself rather than from a country.
//
// Ours rather than a quotation, a rune and not a string, because what the
// source says is a sentence about metals and supranational units and the
// only part of it this needs is the letter.
const currencyOwnSeries = 'X'

// currencyRange is one range of the series, such as QM to QZ.
var currencyRange = regexp.MustCompile(`^([A-Z])([A-Z]) to ([A-Z])([A-Z])$`)

// currencyPair is one code of the series written alone, such as AA.
var currencyPair = regexp.MustCompile(`^[A-Z]{2}$`)

// CurrencyFinding is one reason a value is not a currency code. An empty list
// means nothing in the rules read here refuses it, which is not the same as
// saying a currency has it.
type CurrencyFinding string

// The findings this oracle can return.
const (
	CurrencyNotThreeCapitals CurrencyFinding = "not three capital letters"
	CurrencyNeverGiven       CurrencyFinding = "begins with a pair ISO 3166-1 leaves to its users, outside the X series"
	CurrencySeriesUnreadable CurrencyFinding = "the series held here could not be read"
)

// CheckCurrency returns every reason a value could not be the code of a
// currency under the two rules read here.
//
// # What it deliberately does not answer
//
// Whether a currency has the code today. That is a list rather than a rule, it
// changes when a country changes its money, and the provider holds it. Asked
// about ABC, a code no currency has and one could, this returns nothing.
func CheckCurrency(value string) []CurrencyFinding {
	if len(value) != 3 || strings.Trim(value, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
		return []CurrencyFinding{CurrencyNotThreeCapitals}
	}
	pairs, ok := CurrencyNeverGivenPairs()
	if !ok {
		return []CurrencyFinding{CurrencySeriesUnreadable}
	}
	for _, pair := range pairs {
		if value[:2] == pair {
			return []CurrencyFinding{CurrencyNeverGiven}
		}
	}
	return nil
}

// CurrencyNeverGivenPairs reads the series ISO 3166-1 leaves to its users,
// expands every range in it and leaves out the pairs beginning with the letter
// ISO 4217 keeps for itself. It answers false when the series cannot be read,
// so that a test can fail on that rather than on an empty list.
func CurrencyNeverGivenPairs() ([]string, bool) {
	var pairs []string
	for _, part := range strings.Split(currencyUserAssignedAsPublished, ",") {
		part = strings.TrimPrefix(strings.TrimSpace(part), "and ")
		switch {
		case currencyPair.MatchString(part):
			pairs = append(pairs, part)
		case currencyRange.MatchString(part):
			bounds := currencyRange.FindStringSubmatch(part)
			if bounds[1] != bounds[3] || bounds[2] > bounds[4] {
				return nil, false
			}
			for second := bounds[2][0]; second <= bounds[4][0]; second++ {
				pairs = append(pairs, bounds[1]+string(second))
			}
		default:
			return nil, false
		}
	}
	kept := pairs[:0]
	for _, pair := range pairs {
		if pair[0] != currencyOwnSeries {
			kept = append(kept, pair)
		}
	}
	return kept, len(kept) > 0
}
