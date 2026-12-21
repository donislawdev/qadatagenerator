package mutators

import (
	"fmt"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
)

// identifierTooShortID is the catalog entry this implements.
const identifierTooShortID catalog.ID = "L2.identifier.too_short"

// identifierTooShort leaves out one character of an identifier, which is what a
// slip of the finger or a column one character too narrow does to it.
//
// # Which character goes
//
// The last one, because a value cut at the end is the common case. Where the
// scheme could still take what is left, the one before it, and so on towards
// the start.
//
// 🔴 That case is real and it is why the scheme is asked. A card number can have
// from ten digits to nineteen, so one digit short of sixteen is not too short
// for every card, and only the check digit tells it is wrong. Measured on
// 2026-12-21: of the eight numbers this build writes, one still satisfies the
// check digit without its last digit. Such a value would be promised as
// rejected and be a number somebody could hold.
//
// The swap of two digits deliberately does not look for a place that works,
// because which swaps a check digit misses is what that entry is there to show.
// Here the length is the damage and the character is not, so choosing another
// one hides nothing.
type identifierTooShort struct{}

// ID is the catalog identifier.
func (identifierTooShort) ID() catalog.ID { return identifierTooShortID }

// Damage leaves out the last letter or digit whose absence the scheme refuses.
//
// Separators stay where they are. A social security number without one of its
// hyphens still has every digit it had, and that is another defect.
func (identifierTooShort) Damage(target mutator.Target) mutator.Outcome {
	scheme, refusal := soundScheme(target, "a missing character")
	if scheme == nil {
		return refusal
	}
	for at := len(target.Value) - 1; at >= 0; at-- {
		if !isLetterOrDigit(target.Value[at]) {
			continue
		}
		short := target.Value[:at] + target.Value[at+1:]
		if refusedEverywhere(scheme, short) {
			return mutator.Done(short)
		}
	}
	return mutator.Skipped(fmt.Sprintf(
		"whichever character is left out, %s cannot be shown to refuse the rest, so a test given "+
			"this row could find nothing to reject", scheme.ID()))
}

// isLetterOrDigit reports whether a byte is a letter or a digit of ASCII, which
// is every character an identifier here is made of besides its separators.
func isLetterOrDigit(of byte) bool {
	return isDigit(of) || (of >= 'A' && of <= 'Z') || (of >= 'a' && of <= 'z')
}
