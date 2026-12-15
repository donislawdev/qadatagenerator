package i18n

import "strings"

// Keys built from a name the program holds rather than declared as constants.
//
// # Why these three are built
//
// Each one names something a register outside this package owns: a kind of
// value (the registry of values), a country a scheme belongs to, and a shelf
// the list of kinds is sorted under. A constant per name was a second copy of
// those registers, kept in step by hand, and at the size the registry is
// heading for, hundreds of kinds, the copy would be the longest list in this
// package (docs/ANALIZA-SKALA.md, P4, DEC-372).
//
// # What closes them instead
//
// The test of this package accepts an entry under a family without a constant.
// The test beside the quick screen, which can see both the registers and the
// catalogue, walks every kind, every country and every shelf and holds both
// directions: each has its words here, and each entry under a family names
// something the build has. A kind added without words, or words left behind
// by a removed kind, fails there.
const (
	KindFamily    Key = "kind."
	CountryFamily Key = "country."
	ShelfFamily   Key = "quick.group."
)

// families are the prefixes of the built keys.
var families = []Key{KindFamily, CountryFamily, ShelfFamily}

// KindKey names a kind the way a person says it, standing beside the code a
// recipe uses in the panel a kind is picked from and found by the search there
// (DEC-262).
func KindKey(generator string) Key { return KindFamily + Key(generator) }

// CountryKey names a country by its ISO 3166-1 alpha-2 code. A country is
// worded rather than left as its code because a person reads a list of
// headings, and PL beside United States is a code beside a name.
func CountryKey(code string) Key { return CountryFamily + Key(code) }

// ShelfKey names a heading of the list of kinds: international, or a shelf of
// the register (quick.Topics).
func ShelfKey(shelf string) Key { return ShelfFamily + Key(shelf) }

// GroupKey names a heading of the list of kinds by the group's name (the
// country code, international, or a shelf) and whether the group is a country.
// One place for the choice, so the window and the website's facts word a
// group alike (DEC-373).
func GroupKey(name string, country bool) Key {
	if country {
		return CountryKey(name)
	}
	return ShelfKey(name)
}

// Built answers which family a key was built in and from what name, and
// whether it was built at all.
func Built(key Key) (family Key, name string, built bool) {
	for _, prefix := range families {
		if rest, found := strings.CutPrefix(string(key), string(prefix)); found && rest != "" {
			return prefix, rest, true
		}
	}
	return "", "", false
}
