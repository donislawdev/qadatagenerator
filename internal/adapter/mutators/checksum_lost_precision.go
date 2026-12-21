package mutators

import (
	"fmt"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
)

// checksumLostPrecisionID is the catalog entry this implements.
const checksumLostPrecisionID catalog.ID = "L3.checksum.lost_precision"

// keptDigitsParameter is the knob the entry declares: how many digits survive.
// Its default lives in the catalog.
const keptDigitsParameter = "kept_digits"

// checksumLostPrecision turns every digit after the fifteenth into a zero, the
// way a spreadsheet does to a card number it read as a number.
//
// # What the fifteen is
//
// Microsoft says Excel stores fifteen significant digits, so any digit past the
// fifteenth in a longer number becomes a zero, and gives a card number as the
// example (support.microsoft.com, read on 2026-12-21).
//
// # Why it leaves some values alone, and why that is said in the manifest
//
// A number of fifteen digits loses nothing, and neither does a longer one that
// already ends in zeros. Either comes out of a spreadsheet as it went in, and
// that is worth knowing: a file spoiled this way is spoiled only in part of its
// rows. Text in groups is left alone as well, because a spreadsheet does not
// read it as a number.
//
// The entry names the schemes it covers rather than asking for a check digit
// alone. Every other identifier of this build is shorter than sixteen digits or
// carries letters, so the damage would be ordered there and always decline.
type checksumLostPrecision struct{}

// ID is the catalog identifier.
func (checksumLostPrecision) ID() catalog.ID { return checksumLostPrecisionID }

// Damage writes the number a spreadsheet would hand back.
func (checksumLostPrecision) Damage(target mutator.Target) mutator.Outcome {
	kept, given := target.Params.Whole(keptDigitsParameter)
	if !given || kept < 1 {
		return mutator.Skipped(fmt.Sprintf(
			"no %s of one or more was given, so nothing says how many digits survive", keptDigitsParameter))
	}
	if strings.ContainsFunc(target.Value, func(one rune) bool { return one < '0' || one > '9' }) {
		return mutator.Unfit("the value is not written in digits alone, so a spreadsheet keeps it as " +
			"text and loses nothing of it")
	}
	if len(target.Value) <= kept {
		return mutator.Unfit(fmt.Sprintf("the value has %d digits and a spreadsheet keeps %d, so it "+
			"comes out as it went in", len(target.Value), kept))
	}
	lost := target.Value[:kept] + strings.Repeat("0", len(target.Value)-kept)
	if lost == target.Value {
		return mutator.Unfit(fmt.Sprintf("every digit after the first %d is a zero already, so a "+
			"spreadsheet changes nothing here", kept))
	}
	scheme, refusal := soundScheme(target, "a lost digit")
	if scheme == nil {
		return refusal
	}
	if !refusedEverywhere(scheme, lost) {
		return mutator.Skipped(fmt.Sprintf("with those digits lost the value is one %s still accepts, "+
			"so a test given this row would find nothing to reject", scheme.ID()))
	}
	return mutator.Done(lost)
}
