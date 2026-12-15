package intl

import (
	"fmt"
	"sort"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
)

// Currency is the alphabetic code of a currency, as ISO 4217 gives it.
//
// # Which codes this build writes, and why
//
// The codes of the currencies in circulation, as List One, published by SIX as
// the maintenance agency of the standard, gives them on 2026-09-17. List One
// carries 178 distinct codes and these are the 155 of currencies. Left out are
// the ten List One marks as funds, such as CLF, and the thirteen it gives no
// minor unit: precious metals, bond market units, the special drawing right,
// XTS, which the standard keeps for testing, and XXX, which means no currency.
// None of them is money a person pays a bill with. Compared with the list SIX
// served on 2026-12-15, still dated 2026-09-17, and the two were the same 155
// codes (DEC-375).
//
// # What is copied, and under what right
//
// The codes and nothing else. ISO allows free use of its currency codes, and
// the terms of the SIX website forbid reproducing its texts, so no name of a
// currency or a country, no numeric code and nothing of the layout of the file
// is here (DEC-363 step 3).
//
// # Where a code is never given out
//
// The code of a national currency is the two letters ISO 3166-1 gives the
// country, followed by a letter for the currency, and ISO 4217 takes the codes
// beginning with X for itself: metals, supranational units, XTS and XXX.
// ISO 3166-1 leaves the pairs AA, QM to QZ, XA to XZ and ZZ to its users and
// never gives them to a country. So a code beginning with AA, QM to QZ or ZZ is
// neither a national code nor one of the X codes, and nothing in either
// standard as read on 2026-12-15 would give it to a currency. That is a
// conclusion drawn from two rules and not a sentence either standard prints,
// which is why the damage aimed at it expects a rejection softly rather than
// firmly. Neither List One nor List Three, the historical codes, held a single
// code in that block on that day.
//
// # When this goes stale
//
// The standard is amended when a country changes its currency, and List One
// carries the date of its latest amendment. A code added or withdrawn after
// the date above is not reflected here until the list is read again. The rows
// are sixteen codes each, in the order of the alphabet, so that the list can
// be compared with a fresh reading by eye as well as by a script.
type Currency struct{}

// Contract checks. There is deliberately no RangeAware and no TestForm: every
// code is really issued and in use, and that is fine, because none of them is
// about anybody (provider.Public).
var (
	_ provider.Provider           = Currency{}
	_ provider.Shaped             = Currency{}
	_ provider.UnassignedWritable = Currency{}
	_ provider.Public             = Currency{}
)

// currencyCodes are the codes this build writes, sorted, because Validate
// finds a code by halving the list rather than through a map built when the
// program starts.
var currencyCodes = []string{
	"AED", "AFN", "ALL", "AMD", "AOA", "ARS", "AUD", "AWG", "AZN", "BAM", "BBD", "BDT", "BHD", "BIF", "BMD", "BND",
	"BOB", "BRL", "BSD", "BTN", "BWP", "BYN", "BZD", "CAD", "CDF", "CHF", "CLP", "CNY", "COP", "CRC", "CUP", "CVE",
	"CZK", "DJF", "DKK", "DOP", "DZD", "EGP", "ERN", "ETB", "EUR", "FJD", "FKP", "GBP", "GEL", "GHS", "GIP", "GMD",
	"GNF", "GTQ", "GYD", "HKD", "HNL", "HTG", "HUF", "IDR", "ILS", "INR", "IQD", "IRR", "ISK", "JMD", "JOD", "JPY",
	"KES", "KGS", "KHR", "KMF", "KPW", "KRW", "KWD", "KYD", "KZT", "LAK", "LBP", "LKR", "LRD", "LSL", "LYD", "MAD",
	"MDL", "MGA", "MKD", "MMK", "MNT", "MOP", "MRU", "MUR", "MVR", "MWK", "MXN", "MYR", "MZN", "NAD", "NGN", "NIO",
	"NOK", "NPR", "NZD", "OMR", "PAB", "PEN", "PGK", "PHP", "PKR", "PLN", "PYG", "QAR", "RON", "RSD", "RUB", "RWF",
	"SAR", "SBD", "SCR", "SDG", "SEK", "SGD", "SHP", "SLE", "SOS", "SRD", "SSP", "STN", "SVC", "SYP", "SZL", "THB",
	"TJS", "TMT", "TND", "TOP", "TRY", "TTD", "TWD", "TZS", "UAH", "UGX", "USD", "UYU", "UZS", "VED", "VES", "VND",
	"VUV", "WST", "XAF", "XCD", "XCG", "XOF", "XPF", "YER", "ZAR", "ZMW", "ZWG",
}

// currencyListPublished is the date List One carried when it was read.
const currencyListPublished = "2026-09-17"

const (
	// currencyLength is how many letters every alphabetic code has.
	currencyLength = 3
	// currencyTarget is the one block a code can be moved into. The name is
	// the default the catalog gives every scheme, so a recipe that names no
	// block gets this one.
	currencyTarget = "structurally_never_issued"
	// currencyMovedInto are the two letters a code moved out of the list
	// begins with.
	//
	// AA rather than another pair of the block, because the sources read on
	// 2026-12-15 name other systems that use QM, QO, XZ and ZZ for purposes of
	// their own, and none that uses AA. An application that took one of those
	// conventions over is the one place a code from the block could be
	// accepted on purpose.
	currencyMovedInto = "AA"
)

// ID names this provider.
//
// No country prefix, because a currency code is given out under an
// international standard rather than by a country.
func (Currency) ID() string { return "currency" }

// Capabilities are what this provider brings.
//
// One: a block a code can be moved into that no currency is ever given. There
// is no check digit, and no claim about dates or gender, because a currency
// code holds neither.
func (Currency) Capabilities() []capability.Name {
	return []capability.Name{capability.IdentifierUnassignedTarget}
}

// Masks is the one form, three letters.
func (Currency) Masks() []string {
	return []string{strings.Repeat(string(provider.MaskLetter), currencyLength)}
}

// Public says that a currency code names a currency and never anybody.
func (Currency) Public() bool { return true }

// Codes returns the codes this build writes, in a copy the caller may keep.
//
// The registry of generators draws from this rather than through Generate, so
// that a unique column can count the codes and a limit on length can refuse a
// field too short for three letters. Both read this one list, so the two cannot
// part company.
func (Currency) Codes() []string {
	return append([]string(nil), currencyCodes...)
}

// Generate picks one of the codes.
//
// The draw is made at the address of the request itself, which is the draw the
// registry of generators makes from Codes, so this and a recipe produce the
// same code for the same row.
func (Currency) Generate(req provider.Request) (string, error) {
	return currencyCodes[req.Source.IntN(req.At, int64(len(currencyCodes)))], nil
}

// Validate answers whether a value is the code of a currency in circulation.
//
// Three answers, because the list here is not the whole standard. A code that
// is not three capital letters, or that begins with a pair no currency is ever
// given, is wrong. A code on the list is right. Anything else is passed over: it
// may be a fund, a precious metal, the code for testing, a withdrawn currency or
// one added after the list was read, and calling it wrong would report a defect
// in a value that may have none.
func (Currency) Validate(value string) provider.Verdict {
	if value == "" {
		return provider.Invalid("an empty value is not a currency code")
	}
	if !currencyShaped(value) {
		return provider.Invalid(fmt.Sprintf(
			"%s is not three capital letters, and every currency code is", provider.Show(value)))
	}
	if currencyNeverGiven(value) {
		return provider.Invalid(fmt.Sprintf(
			"%s begins with %s, a pair of letters ISO 3166-1 leaves to its users, so no country "+
				"and no currency is ever given it", provider.Show(value), value[:2]))
	}
	if at := sort.SearchStrings(currencyCodes, value); at < len(currencyCodes) && currencyCodes[at] == value {
		return provider.Valid()
	}
	return provider.Unsupported(fmt.Sprintf(
		"%s is not one of the %d currencies in circulation on the list of %s. It may be a fund, a "+
			"precious metal, the code for testing, a withdrawn currency or a newer one, so it is passed "+
			"over rather than called wrong", provider.Show(value), len(currencyCodes), currencyListPublished))
}

// UnassignedTargets names the one block a code can be moved into.
func (Currency) UnassignedTargets() []string { return []string{currencyTarget} }

// WithUnassigned returns the code with its first two letters replaced by a pair
// no currency is ever given, keeping the third.
//
// It refuses when the code already begins with such a pair, and that refusal is
// the applicability answer rather than a guard. It can only happen to a value
// somebody else supplied, because pillar one writes only codes from the list.
func (Currency) WithUnassigned(value, target string) (string, error) {
	if !currencyShaped(value) {
		return "", fmt.Errorf("currency: %s is not three capital letters", provider.Show(value))
	}
	if target != currencyTarget {
		return "", fmt.Errorf("currency: %s is not a block this scheme has, the only one is %s",
			provider.Show(target), currencyTarget)
	}
	if currencyNeverGiven(value) {
		return "", fmt.Errorf("currency: %s already begins with a pair of letters no currency is ever "+
			"given, so moving it there would change nothing", value)
	}
	return currencyMovedInto + value[2:], nil
}

// --- the rules, kept in one place --------------------------------------------

// currencyShaped reports whether a value is three capital letters of the basic
// Latin alphabet.
func currencyShaped(value string) bool {
	if len(value) != currencyLength {
		return false
	}
	for at := 0; at < len(value); at++ {
		if value[at] < 'A' || value[at] > 'Z' {
			return false
		}
	}
	return true
}

// currencyNeverGiven reports whether a code of three capital letters begins
// with AA, QM to QZ or ZZ.
//
// Written from the rule rather than from the words of the standard, which the
// independent validator reads instead (internal/oracle/currency.go). The X
// series ISO 3166-1 also leaves to its users is not here, because ISO 4217
// takes it for its own codes.
func currencyNeverGiven(code string) bool {
	first, second := code[0], code[1]
	switch first {
	case 'A':
		return second == 'A'
	case 'Q':
		return second >= 'M'
	case 'Z':
		return second == 'Z'
	}
	return false
}
