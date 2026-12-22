package intl

import (
	"fmt"
	"slices"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
)

// Country is the code of a country or a territory, as ISO 3166-1 gives it, in
// any of the three forms the standard has: two letters, three letters or three
// digits.
//
// # Which codes this build writes
//
// The 249 codes in use on 2026-12-22, each with its three forms. That day the
// three forms were the same in two lists kept apart from each other, the
// package iso-codes of Debian and the locale data of Unicode, and the list of
// the United Nations (M49) agreed on every one of them and leaves out Taiwan.
// Codes ISO 3166-1 only reserves, such as UK and EU, and codes it withdrew,
// such as AN, are not written, because no country has them.
//
// # What is copied, and under what right
//
// The codes and nothing else. ISO allows free use of its country codes, and no
// name of a country is here.
//
// # Where a code is never given out
//
// The glossary ISO publishes for the standard leaves some codes to whoever
// needs one of their own: AA, QM to QZ, XA to XZ and ZZ, the three letter codes
// beginning with those pairs, and the numbers 900 to 999. No country is given
// any of them. A system may still use one for itself, as the locale data of
// Unicode does with XK for Kosovo, which is why the damage aimed there expects a
// rejection softly.
//
// # When this goes stale
//
// When a country is added, renamed or dissolved. A code changed after the date
// above is passed over by Validate rather than called wrong. The rows hold five
// countries each, in the order of the two letters, so that the list can be
// compared with a fresh one by eye as well as by a script.
type Country struct{}

// Contract checks. There is deliberately no RangeAware and no TestForm: every
// code is really in use, and none of them is about anybody (provider.Public).
var (
	_ provider.Provider           = Country{}
	_ provider.Shaped             = Country{}
	_ provider.UnassignedWritable = Country{}
	_ provider.Public             = Country{}
)

// The three forms of a code, named the way the standard names them.
const (
	CountryAlpha2  = "alpha-2"
	CountryAlpha3  = "alpha-3"
	CountryNumeric = "numeric"
)

// countryCode is one country in its three forms.
type countryCode struct{ alpha2, alpha3, numeric string }

// in is the code in the form asked for, and nothing for a form there is none
// of.
func (c countryCode) in(form string) string {
	switch form {
	case CountryAlpha2:
		return c.alpha2
	case CountryAlpha3:
		return c.alpha3
	case CountryNumeric:
		return c.numeric
	}
	return ""
}

// countryCodes are the codes this build writes, in the order of the two
// letters.
var countryCodes = []countryCode{
	{"AD", "AND", "020"}, {"AE", "ARE", "784"}, {"AF", "AFG", "004"}, {"AG", "ATG", "028"}, {"AI", "AIA", "660"},
	{"AL", "ALB", "008"}, {"AM", "ARM", "051"}, {"AO", "AGO", "024"}, {"AQ", "ATA", "010"}, {"AR", "ARG", "032"},
	{"AS", "ASM", "016"}, {"AT", "AUT", "040"}, {"AU", "AUS", "036"}, {"AW", "ABW", "533"}, {"AX", "ALA", "248"},
	{"AZ", "AZE", "031"}, {"BA", "BIH", "070"}, {"BB", "BRB", "052"}, {"BD", "BGD", "050"}, {"BE", "BEL", "056"},
	{"BF", "BFA", "854"}, {"BG", "BGR", "100"}, {"BH", "BHR", "048"}, {"BI", "BDI", "108"}, {"BJ", "BEN", "204"},
	{"BL", "BLM", "652"}, {"BM", "BMU", "060"}, {"BN", "BRN", "096"}, {"BO", "BOL", "068"}, {"BQ", "BES", "535"},
	{"BR", "BRA", "076"}, {"BS", "BHS", "044"}, {"BT", "BTN", "064"}, {"BV", "BVT", "074"}, {"BW", "BWA", "072"},
	{"BY", "BLR", "112"}, {"BZ", "BLZ", "084"}, {"CA", "CAN", "124"}, {"CC", "CCK", "166"}, {"CD", "COD", "180"},
	{"CF", "CAF", "140"}, {"CG", "COG", "178"}, {"CH", "CHE", "756"}, {"CI", "CIV", "384"}, {"CK", "COK", "184"},
	{"CL", "CHL", "152"}, {"CM", "CMR", "120"}, {"CN", "CHN", "156"}, {"CO", "COL", "170"}, {"CR", "CRI", "188"},
	{"CU", "CUB", "192"}, {"CV", "CPV", "132"}, {"CW", "CUW", "531"}, {"CX", "CXR", "162"}, {"CY", "CYP", "196"},
	{"CZ", "CZE", "203"}, {"DE", "DEU", "276"}, {"DJ", "DJI", "262"}, {"DK", "DNK", "208"}, {"DM", "DMA", "212"},
	{"DO", "DOM", "214"}, {"DZ", "DZA", "012"}, {"EC", "ECU", "218"}, {"EE", "EST", "233"}, {"EG", "EGY", "818"},
	{"EH", "ESH", "732"}, {"ER", "ERI", "232"}, {"ES", "ESP", "724"}, {"ET", "ETH", "231"}, {"FI", "FIN", "246"},
	{"FJ", "FJI", "242"}, {"FK", "FLK", "238"}, {"FM", "FSM", "583"}, {"FO", "FRO", "234"}, {"FR", "FRA", "250"},
	{"GA", "GAB", "266"}, {"GB", "GBR", "826"}, {"GD", "GRD", "308"}, {"GE", "GEO", "268"}, {"GF", "GUF", "254"},
	{"GG", "GGY", "831"}, {"GH", "GHA", "288"}, {"GI", "GIB", "292"}, {"GL", "GRL", "304"}, {"GM", "GMB", "270"},
	{"GN", "GIN", "324"}, {"GP", "GLP", "312"}, {"GQ", "GNQ", "226"}, {"GR", "GRC", "300"}, {"GS", "SGS", "239"},
	{"GT", "GTM", "320"}, {"GU", "GUM", "316"}, {"GW", "GNB", "624"}, {"GY", "GUY", "328"}, {"HK", "HKG", "344"},
	{"HM", "HMD", "334"}, {"HN", "HND", "340"}, {"HR", "HRV", "191"}, {"HT", "HTI", "332"}, {"HU", "HUN", "348"},
	{"ID", "IDN", "360"}, {"IE", "IRL", "372"}, {"IL", "ISR", "376"}, {"IM", "IMN", "833"}, {"IN", "IND", "356"},
	{"IO", "IOT", "086"}, {"IQ", "IRQ", "368"}, {"IR", "IRN", "364"}, {"IS", "ISL", "352"}, {"IT", "ITA", "380"},
	{"JE", "JEY", "832"}, {"JM", "JAM", "388"}, {"JO", "JOR", "400"}, {"JP", "JPN", "392"}, {"KE", "KEN", "404"},
	{"KG", "KGZ", "417"}, {"KH", "KHM", "116"}, {"KI", "KIR", "296"}, {"KM", "COM", "174"}, {"KN", "KNA", "659"},
	{"KP", "PRK", "408"}, {"KR", "KOR", "410"}, {"KW", "KWT", "414"}, {"KY", "CYM", "136"}, {"KZ", "KAZ", "398"},
	{"LA", "LAO", "418"}, {"LB", "LBN", "422"}, {"LC", "LCA", "662"}, {"LI", "LIE", "438"}, {"LK", "LKA", "144"},
	{"LR", "LBR", "430"}, {"LS", "LSO", "426"}, {"LT", "LTU", "440"}, {"LU", "LUX", "442"}, {"LV", "LVA", "428"},
	{"LY", "LBY", "434"}, {"MA", "MAR", "504"}, {"MC", "MCO", "492"}, {"MD", "MDA", "498"}, {"ME", "MNE", "499"},
	{"MF", "MAF", "663"}, {"MG", "MDG", "450"}, {"MH", "MHL", "584"}, {"MK", "MKD", "807"}, {"ML", "MLI", "466"},
	{"MM", "MMR", "104"}, {"MN", "MNG", "496"}, {"MO", "MAC", "446"}, {"MP", "MNP", "580"}, {"MQ", "MTQ", "474"},
	{"MR", "MRT", "478"}, {"MS", "MSR", "500"}, {"MT", "MLT", "470"}, {"MU", "MUS", "480"}, {"MV", "MDV", "462"},
	{"MW", "MWI", "454"}, {"MX", "MEX", "484"}, {"MY", "MYS", "458"}, {"MZ", "MOZ", "508"}, {"NA", "NAM", "516"},
	{"NC", "NCL", "540"}, {"NE", "NER", "562"}, {"NF", "NFK", "574"}, {"NG", "NGA", "566"}, {"NI", "NIC", "558"},
	{"NL", "NLD", "528"}, {"NO", "NOR", "578"}, {"NP", "NPL", "524"}, {"NR", "NRU", "520"}, {"NU", "NIU", "570"},
	{"NZ", "NZL", "554"}, {"OM", "OMN", "512"}, {"PA", "PAN", "591"}, {"PE", "PER", "604"}, {"PF", "PYF", "258"},
	{"PG", "PNG", "598"}, {"PH", "PHL", "608"}, {"PK", "PAK", "586"}, {"PL", "POL", "616"}, {"PM", "SPM", "666"},
	{"PN", "PCN", "612"}, {"PR", "PRI", "630"}, {"PS", "PSE", "275"}, {"PT", "PRT", "620"}, {"PW", "PLW", "585"},
	{"PY", "PRY", "600"}, {"QA", "QAT", "634"}, {"RE", "REU", "638"}, {"RO", "ROU", "642"}, {"RS", "SRB", "688"},
	{"RU", "RUS", "643"}, {"RW", "RWA", "646"}, {"SA", "SAU", "682"}, {"SB", "SLB", "090"}, {"SC", "SYC", "690"},
	{"SD", "SDN", "729"}, {"SE", "SWE", "752"}, {"SG", "SGP", "702"}, {"SH", "SHN", "654"}, {"SI", "SVN", "705"},
	{"SJ", "SJM", "744"}, {"SK", "SVK", "703"}, {"SL", "SLE", "694"}, {"SM", "SMR", "674"}, {"SN", "SEN", "686"},
	{"SO", "SOM", "706"}, {"SR", "SUR", "740"}, {"SS", "SSD", "728"}, {"ST", "STP", "678"}, {"SV", "SLV", "222"},
	{"SX", "SXM", "534"}, {"SY", "SYR", "760"}, {"SZ", "SWZ", "748"}, {"TC", "TCA", "796"}, {"TD", "TCD", "148"},
	{"TF", "ATF", "260"}, {"TG", "TGO", "768"}, {"TH", "THA", "764"}, {"TJ", "TJK", "762"}, {"TK", "TKL", "772"},
	{"TL", "TLS", "626"}, {"TM", "TKM", "795"}, {"TN", "TUN", "788"}, {"TO", "TON", "776"}, {"TR", "TUR", "792"},
	{"TT", "TTO", "780"}, {"TV", "TUV", "798"}, {"TW", "TWN", "158"}, {"TZ", "TZA", "834"}, {"UA", "UKR", "804"},
	{"UG", "UGA", "800"}, {"UM", "UMI", "581"}, {"US", "USA", "840"}, {"UY", "URY", "858"}, {"UZ", "UZB", "860"},
	{"VA", "VAT", "336"}, {"VC", "VCT", "670"}, {"VE", "VEN", "862"}, {"VG", "VGB", "092"}, {"VI", "VIR", "850"},
	{"VN", "VNM", "704"}, {"VU", "VUT", "548"}, {"WF", "WLF", "876"}, {"WS", "WSM", "882"}, {"YE", "YEM", "887"},
	{"YT", "MYT", "175"}, {"ZA", "ZAF", "710"}, {"ZM", "ZMB", "894"}, {"ZW", "ZWE", "716"},
}

// countryListRead is the day the list was compared with its sources.
const countryListRead = "2026-12-22"

const (
	// countryTarget is the one block a code can be moved into. The name is the
	// default the catalog gives every scheme, so a recipe that names no block
	// gets this one.
	countryTarget = "structurally_never_issued"
	// countryMovedInto are the letters a code moved out of use begins with.
	//
	// AA rather than another pair, for the reason the currency gives: no system
	// read about uses AA for a purpose of its own, and several use QM, ZZ or a
	// pair of the X series.
	countryMovedInto = "AA"
	// countryMovedNumber is the first digit of a number moved out of use. No
	// country has a number from 900 up.
	countryMovedNumber = "9"
)

// ID names this provider.
//
// No country prefix, because the codes come from an international standard, and
// the word code because the value is not the name of a country.
func (Country) ID() string { return "country_code" }

// Capabilities are what this provider brings.
//
// One: a block a code can be moved into that no country is ever given. There is
// no check digit in any of the three forms.
func (Country) Capabilities() []capability.Name {
	return []capability.Name{capability.IdentifierUnassignedTarget}
}

// Masks are the three forms, two letters, three letters and three digits.
func (Country) Masks() []string {
	letter, digit := string(provider.MaskLetter), string(provider.MaskDigit)
	return []string{strings.Repeat(letter, 2), strings.Repeat(letter, 3), strings.Repeat(digit, 3)}
}

// Public says that a country code names a country and never anybody.
func (Country) Public() bool { return true }

// Forms are the forms a code is written in, the usual one first.
func (Country) Forms() []string { return []string{CountryAlpha2, CountryAlpha3, CountryNumeric} }

// Codes returns every code this build writes in one form, in a list the caller
// may keep.
//
// The countries come in one order whatever the form, so a row of a dataset
// keeps its country when the form of its column changes.
func (Country) Codes(form string) []string {
	codes := make([]string, len(countryCodes))
	for at, code := range countryCodes {
		codes[at] = code.in(form)
	}
	return codes
}

// Generate picks one of the codes in two letters, the form ISO recommends for
// general use.
//
// The draw is made at the address of the request itself, which is the draw the
// registry of generators makes from Codes, so this and a recipe produce the
// same code for the same row.
func (Country) Generate(req provider.Request) (string, error) {
	return countryCodes[req.Source.IntN(req.At, int64(len(countryCodes)))].alpha2, nil
}

// Validate answers whether a value is the code of a country, in any form.
//
// Three answers, because the list here is of one day. A value in none of the
// three forms is wrong, and so is a code the standard leaves to its users. A
// code on the list is right. Anything else is passed over: it may be reserved,
// withdrawn or newer than the list.
func (Country) Validate(value string) provider.Verdict {
	form, shaped := countryForm(value)
	switch {
	case value == "":
		return provider.Invalid("an empty value is not a country code")
	case !shaped:
		return provider.Invalid(fmt.Sprintf(
			"%s is not two capital letters, three capital letters or three digits, and a country code is one of those",
			provider.Show(value)))
	case countryLeftToUsers(value):
		return provider.Invalid(fmt.Sprintf(
			"%s is a code ISO 3166-1 leaves to its users, so it is given to no country, though a system may use it for one of its own",
			provider.Show(value)))
	case slices.ContainsFunc(countryCodes, func(code countryCode) bool { return code.in(form) == value }):
		return provider.Valid()
	}
	return provider.Unsupported(fmt.Sprintf(
		"%s is not one of the %d country codes in use on %s. It may be reserved, withdrawn or newer, "+
			"so it is passed over rather than called wrong", provider.Show(value), len(countryCodes), countryListRead))
}

// UnassignedTargets names the one block a code can be moved into.
func (Country) UnassignedTargets() []string { return []string{countryTarget} }

// WithUnassigned returns a code in the same form that no country is ever given:
// PL becomes AA, POL becomes AAL and 616 becomes 916.
//
// It refuses a code that is already one of those, which can only happen to a
// value somebody else supplied, because pillar one writes only codes from the
// list.
func (Country) WithUnassigned(value, target string) (string, error) {
	form, shaped := countryForm(value)
	if !shaped {
		return "", fmt.Errorf("country_code: %s is not two capital letters, three capital letters or three digits",
			provider.Show(value))
	}
	if target != countryTarget {
		return "", fmt.Errorf("country_code: %s is not a block this scheme has, the only one is %s",
			provider.Show(target), countryTarget)
	}
	if countryLeftToUsers(value) {
		return "", fmt.Errorf("country_code: %s is already a code no country is ever given, so moving it "+
			"there would change nothing", value)
	}
	if form == CountryNumeric {
		return countryMovedNumber + value[1:], nil
	}
	return countryMovedInto + value[len(countryMovedInto):], nil
}

// --- the rules, kept in one place --------------------------------------------

// countryForm says which form a value is written in, and false for none.
func countryForm(value string) (string, bool) {
	letters := strings.Trim(value, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") == ""
	switch {
	case letters && len(value) == 2:
		return CountryAlpha2, true
	case letters && len(value) == 3:
		return CountryAlpha3, true
	case len(value) == 3 && strings.Trim(value, "0123456789") == "":
		return CountryNumeric, true
	}
	return "", false
}

// countryLeftToUsers reports whether a code in one of the three forms is one
// ISO 3166-1 leaves to its users.
//
// The three letter codes it leaves are exactly those beginning with a two
// letter code it leaves, so both forms are answered by the first two letters.
// Written from the rule rather than from the words of the standard, which the
// independent validator reads instead (internal/oracle/country.go).
func countryLeftToUsers(code string) bool {
	first, second := code[0], code[1]
	switch first {
	case 'A':
		return second == 'A'
	case 'Q':
		return second >= 'M'
	case 'X', '9':
		return true
	case 'Z':
		return second == 'Z'
	}
	return false
}
