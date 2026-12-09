package oracle

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// The rules this file implements.
//
// SWIFT's BIC Policy, version 9.0 of 31 March 2026, topic BIC Structure, read
// at www2.swift.com on 2026-12-09. It prints the pattern SWIFT implements in
// its own notation and explains each part in a table: a is a capital letter,
// an is a capital letter or a digit. The test and training address comes from
// the information paper "ISO 9362 BIC implementation: changes and impact" of
// December 2018, page 7.
//
// The provider walks the characters one at a time against the four parts it
// names. This reads the notation SWIFT prints, turns it into a regular
// expression and matches the whole value, so a part counted wrong on one side
// is not counted wrong on the other.

// bicPatternAsPublished is the pattern of the policy in the notation SWIFT
// writes formats in: a count, an exclamation mark for exactly that many, a
// letter code for what each place holds, and square brackets around a part
// that may be left out.
const bicPatternAsPublished = "4!a2!a2!an [3!an]"

// bicTestAndTrainingAsPublished is the sentence of the information paper that
// says which addresses belong to the test and training service, with the
// typographic quotation marks of the original.
const bicTestAndTrainingAsPublished = "This convention will not change and only addresses used for the T&T service will end with ‘0’ in position 8."

// bicAlphabets are the letter codes of the notation that the policy's table
// explains, as the character classes of a regular expression.
var bicAlphabets = map[string]string{
	"a":  "A-Z",
	"an": "A-Z0-9",
}

// swiftPart is one part of the notation: a count, the exclamation mark and a
// letter code. The longer code is tried first, so an is not read as a.
var swiftPart = regexp.MustCompile(`^(\d+)!(an|a)`)

// bicTestMarkWords find the character and the place in the sentence.
var bicTestMarkWords = regexp.MustCompile(`with ‘(.)’ in position (\d+)\.$`)

// bicWritten is the pattern read once. An error here is a sentence this file
// cannot read, and CheckBIC says so rather than approving anything.
var bicWritten, bicUnreadable = swiftPattern(bicPatternAsPublished)

// BICFinding is one reason a value is not a BIC by the pattern SWIFT
// implements. An empty list means it is one.
type BICFinding string

// The findings this oracle can return.
const (
	BICNotPattern        BICFinding = "not the pattern of the BIC Policy"
	BICPatternUnreadable BICFinding = "the pattern held here could not be read"
)

// CheckBIC returns every reason value is not a BIC by the pattern the policy
// prints.
//
// It answers the same question as the provider's Validate and deliberately not
// a narrower one. The policy adds that the digits 0 and 1 are not used in the
// eighth place, which is a rule about the live addresses SWIFT issues. The
// zero is the mark of a test address, which is what this build writes, so
// neither side refuses it.
func CheckBIC(value string) []BICFinding {
	if bicUnreadable != nil {
		return []BICFinding{BICPatternUnreadable}
	}
	if !bicWritten.MatchString(value) {
		return []BICFinding{BICNotPattern}
	}
	return nil
}

// BICPatternReadable reports whether the held pattern could be read, and why
// not when it could not, so a test can fail on the reason.
func BICPatternReadable() error { return bicUnreadable }

// BICTestAndTraining reads the place, counted from one, and the character that
// mark an address of the test and training service, out of the sentence SWIFT
// wrote. It is read rather than typed, so the provider's constants are compared
// against the paper instead of against a second copy of themselves.
func BICTestAndTraining() (place int, mark byte, ok bool) {
	found := bicTestMarkWords.FindStringSubmatch(bicTestAndTrainingAsPublished)
	if found == nil || len(found[1]) != 1 {
		return 0, 0, false
	}
	place, err := strconv.Atoi(found[2])
	if err != nil {
		return 0, 0, false
	}
	return place, found[1][0], true
}

// swiftPattern turns a format of SWIFT's notation into a regular expression
// that matches a whole value. Spaces in the notation separate parts for the
// reader and mean nothing.
func swiftPattern(notation string) (*regexp.Regexp, error) {
	var built strings.Builder
	built.WriteString("^")
	optional := false
	rest := strings.ReplaceAll(notation, " ", "")
	for rest != "" {
		switch rest[0] {
		case '[':
			if optional {
				return nil, fmt.Errorf("%q opens an optional part inside another", notation)
			}
			optional = true
			built.WriteString("(?:")
			rest = rest[1:]
		case ']':
			if !optional {
				return nil, fmt.Errorf("%q closes an optional part it never opened", notation)
			}
			optional = false
			built.WriteString(")?")
			rest = rest[1:]
		default:
			part := swiftPart.FindStringSubmatch(rest)
			if part == nil {
				return nil, fmt.Errorf("%q is not a part of the notation", rest)
			}
			fmt.Fprintf(&built, "[%s]{%s}", bicAlphabets[part[2]], part[1])
			rest = rest[len(part[0]):]
		}
	}
	if optional {
		return nil, fmt.Errorf("%q leaves an optional part open", notation)
	}
	built.WriteString("$")
	return regexp.Compile(built.String())
}
