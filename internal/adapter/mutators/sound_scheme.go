package mutators

import (
	"fmt"

	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
)

// What damage to an identifier asks the scheme of its column, before it starts
// and once it is done. Every kind of damage that changes a value and lets the
// scheme judge the result asks both, and asks them here.

// soundScheme answers with the scheme of a column whose value is correct before
// the damage, or with nothing and the refusal to record instead. The damage is
// named the way its refusal reads, such as "a swap".
//
// 🔴 The value has to be correct before the damage runs, or the entry would
// credit the damage with a rejection that was already going to happen. In the
// mode that damages somebody else's file the incoming value is whatever they
// had, so this is a real state and not a defensive one.
//
// Unsupported is refused for the reason the provider contract gives: a form the
// build recognises and does not check is neither approved nor faulted, and
// damaging it would put a claim in the manifest that nobody verified.
func soundScheme(target mutator.Target, damage string) (provider.Provider, mutator.Outcome) {
	scheme := target.Provider
	if scheme == nil {
		return nil, mutator.Skipped(fmt.Sprintf(
			"the column follows no numbering scheme this build can check, and %s nobody can "+
				"check is a rejection nobody can promise", damage))
	}
	before := scheme.Validate(target.Value)
	switch {
	case before.Unsupported:
		return nil, mutator.Skipped(fmt.Sprintf(
			"%s recognises this form of its scheme and does not check it, so %s in it would "+
				"break nothing anybody could verify. %s", scheme.ID(), damage, before.Reason))
	case !before.Valid:
		return nil, mutator.Skipped(fmt.Sprintf(
			"the value did not satisfy %s before this ran, so %s cannot be what makes an "+
				"application reject it. %s", scheme.ID(), damage, before.Reason))
	}
	return scheme, mutator.Outcome{}
}

// refusedEverywhere reports whether a value is wrong for a scheme and for every
// scheme it lies inside, so that an application reading the column as any of
// them has something to refuse. A form a scheme passes over counts only when
// the scheme itself rules the value out of it (provider.PartlyChecked).
func refusedEverywhere(scheme provider.Provider, value string) bool {
	if !ruledOut(scheme, value) {
		return false
	}
	if narrower, ok := scheme.(provider.Narrower); ok {
		for _, wider := range narrower.Within() {
			if !ruledOut(wider, value) {
				return false
			}
		}
	}
	return true
}

// ruledOut reports whether one scheme has no form in which a value is correct.
func ruledOut(scheme provider.Provider, value string) bool {
	if partly, says := scheme.(provider.PartlyChecked); says {
		return partly.RulesOut(value)
	}
	verdict := scheme.Validate(value)
	return !verdict.Valid && !verdict.Unsupported
}
