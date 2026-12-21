package mutators_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/mutators"
	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/intl"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
	"github.com/donislawdev/qadatagenerator/internal/oracle"
)

// The shortest and the longest card number there is, as the registration
// authority of ISO/IEC 7812 gives them: eight digits of the issuer, one to ten
// of the customer and the check digit.
const (
	cardFewestDigits = 10
	cardMostDigits   = 19
)

// 🔴 Damage aimed at a card number never makes a number somebody could hold.
//
// The card numbers of this build are test numbers payment providers publish,
// and never a number made up to satisfy the check digit, because such a number
// can be a card in somebody's pocket. Damage starts from a published number, so
// what it leaves has to be either a published number still, written some other
// way, or a number the check digit refuses.
//
// It asks the catalog which damage reaches a card column, so a new entry is
// held to this on the day it is implemented, with nothing to add here.
func TestDamageNeverMakesACardNumberSomebodyCouldHold(t *testing.T) {
	reached := 0
	for _, id := range mutators.IDs() {
		entry := entryOf(t, id)
		if !entry.CoversFieldType("identifier") || !covers(entry, "card") {
			continue
		}
		found, ok := mutators.Lookup(id)
		if !ok {
			t.Fatalf("%s is listed and cannot be looked up", id)
		}
		held, applied := cardsSomebodyCouldHold(found, defaultsOf(entry))
		for _, one := range held {
			t.Errorf("%s made %s, which satisfies the check digit of a card and is not a published test number", id, one)
		}
		if applied > 0 {
			reached++
		}
	}
	// Both kinds of damage to a check digit, which is what reached a card when
	// this was written. Fewer means this looked at values nothing had damaged.
	if reached < 2 {
		t.Errorf("%d kinds of damage changed a card number here, so this checked less than it says", reached)
	}
}

// The canary: damage that puts the check digit right after itself is the very
// thing the test above is for, and it has to be seen in every way a card number
// is written.
func TestDamageThatMendsTheCheckDigitOfACardIsSeen(t *testing.T) {
	held, applied := cardsSomebodyCouldHold(mendedCard{}, nil)
	if applied == 0 || len(held) != applied {
		t.Errorf("%d of %d numbers with a check digit put right were seen", len(held), applied)
	}
}

// mendedCard changes a digit in the middle of a card number and computes the
// check digit again, whatever stands between the digits.
type mendedCard struct{ mutator.Mutator }

func (mendedCard) Damage(target mutator.Target) mutator.Outcome {
	digits := []byte(digitsOf(target.Value))
	digits[7] = '0' + (digits[7]-'0'+1)%10
	mended, err := (intl.Card{}).WithCheckDigits(string(digits))
	if err != nil {
		return mutator.Unfit(err.Error())
	}
	// Written the way it was, so that a number in groups stays in groups.
	written, next := []byte(target.Value), 0
	for at := range written {
		if written[at] >= '0' && written[at] <= '9' {
			written[at] = mended[next]
			next++
		}
	}
	return mutator.Done(string(written))
}

// cardsSomebodyCouldHold damages every published number in every way it is
// written, and returns what came out as a card number nobody published, with
// how many values the damage changed at all.
func cardsSomebodyCouldHold(damage mutator.Mutator, params mutator.Parameters) (held []string, applied int) {
	card := intl.Card{}
	for _, published := range card.Published() {
		for _, separator := range []string{"", " ", "-"} {
			written := published
			if separator != "" {
				written = card.Grouped(published, separator)
			}
			// A column that declares everything a column can, so that damage
			// needing a limit or a required column runs here as well.
			field := recipe.FieldInfo{
				Name: "card", Type: "identifier", Scheme: "card", Required: true,
				MaxLength: len(written), HasMaxLength: true, LengthUnit: recipe.Characters,
			}
			for row := int64(0); row < 25; row++ {
				outcome := damage.Damage(mutator.Target{
					Value: written, Field: field, Provider: card, Params: params,
					Source: seed.New("cards nobody holds"),
					At:     seed.Coordinate{Entity: "payment", Row: row, Field: "card", Purpose: "damage"},
				})
				if !outcome.Applied() {
					continue
				}
				applied++
				if couldBeSomebodys(outcome.Value()) {
					held = append(held, fmt.Sprintf("%q out of %q", outcome.Value(), written))
				}
			}
		}
	}
	return held, applied
}

// couldBeSomebodys reports whether the digits of a value are a card number that
// satisfies the check digit and that no provider publishes for tests.
//
// The digits alone are asked, because an application drops whatever stands
// between them before it reads the number, and so would somebody copying it.
// The check digit is asked of the oracle, which computes it another way than
// the scheme whose numbers are damaged here.
func couldBeSomebodys(value string) bool {
	digits := digitsOf(value)
	return len(digits) >= cardFewestDigits && len(digits) <= cardMostDigits &&
		oracle.CardWeightedTotal(digits)%10 == 0 &&
		!slices.Contains((intl.Card{}).Published(), digits)
}

// digitsOf is a value with everything but its ASCII digits taken out.
func digitsOf(value string) string {
	return strings.Map(func(one rune) rune {
		if one < '0' || one > '9' {
			return -1
		}
		return one
	}, value)
}
