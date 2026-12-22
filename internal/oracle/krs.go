package oracle

import "regexp"

// krsPatternAsPublished is the pattern the Ministry of Finance of Poland gives
// the type TNrKRS in the schema its tax forms are built on
// (ElementarneTypyDanych_v10-0E.xsd at crd.gov.pl, read on 2026-12-22), copied
// character by character. The regulation on keeping the register says the same
// in annex 2, point 21, where the number has ten characters.
const krsPatternAsPublished = `\d{10}`

// krsPattern is that pattern held to the whole value, the way a schema applies
// it.
var krsPattern = regexp.MustCompile("^" + krsPatternAsPublished + "$")

// KRSFinding is one reason a value is not a number of the Polish National Court
// Register. An empty list means the published shape lets it through.
type KRSFinding string

// CheckKRS reports whether a value has the published shape.
//
// It does not answer whether the register has given the number out, nor whether
// it is one the register could have reached by now. The provider says something
// about the second, from a measurement and not from a rule.
func CheckKRS(value string) []KRSFinding {
	if !krsPattern.MatchString(value) {
		return []KRSFinding{"the value is not the ten digits the published pattern asks for"}
	}
	return nil
}
