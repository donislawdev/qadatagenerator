package mutators

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
)

// securityCodeVsCardID is the catalog entry this implements.
const securityCodeVsCardID catalog.ID = "L4.coherence.security_code_vs_card"

// securityCodeVsCard gives the security code of a payment card the length the
// other brands use: a fourth digit where the card has three, and three where it
// has four.
//
// Both values stay fine on their own. Three digits are a code and so are four,
// and the number beside them is not touched, so only a check that looks at the
// two together finds anything.
//
// How long the code should be is asked of the scheme of the column beside it
// (provider.SecurityCoded), so nothing here knows a brand.
type securityCodeVsCard struct{}

// ID is the catalog identifier.
func (securityCodeVsCard) ID() catalog.ID { return securityCodeVsCardID }

// Damage writes a code of the wrong length for the card of its row.
//
// A code that is out of step already is left alone, and that is Skipped rather
// than Unfit, because the row says so and not the value.
func (securityCodeVsCard) Damage(target mutator.Target) mutator.Outcome {
	if !digitsOnly(target.Value) {
		return mutator.Unfit("the value is not written in digits alone, so it is not a security code of any card")
	}
	card, coded := target.Beside.Provider.(provider.SecurityCoded)
	if !coded || !strings.ContainsAny(target.Beside.Value, "0123456789") {
		return mutator.Skipped("this row holds no card number, so nothing says how long its security code should be")
	}
	wanted := card.SecurityCodeDigits(target.Beside.Value)
	if len(target.Value) != wanted {
		return mutator.Skipped(fmt.Sprintf("the code has %d digits and the card in this row takes %d, so the "+
			"two disagreed before this ran", len(target.Value), wanted))
	}
	if wanted > shortSecurityCode {
		return mutator.Done(target.Value[:shortSecurityCode])
	}
	at := target.At
	at.Purpose += ":extra-digit"
	return mutator.Done(target.Value + strconv.FormatInt(target.Source.IntN(at, 10), 10))
}

// shortSecurityCode is how many digits the shorter of the two kinds of security
// code has, and so what a longer one is cut to.
const shortSecurityCode = 3
