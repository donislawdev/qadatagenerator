package mutators_test

import (
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/intl"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/oracle"
)

// The three kinds of damage written for the number of a payment card. Two of
// them reach other schemes as well, and those are asked here too.
const (
	tooShort      catalog.ID = "L2.identifier.too_short"
	lostPrecision catalog.ID = "L3.checksum.lost_precision"
	grouped       catalog.ID = "REV.identifier.grouped"
)

// damageCard damages one card number with the knobs the catalog declares.
func damageCard(t *testing.T, id catalog.ID, number string) mutator.Outcome {
	t.Helper()
	return damage(t, id, mutator.Target{
		Value: number, Field: identifierField("card"), Provider: intl.Card{}, Params: defaultsOf(entryOf(t, id)),
	})
}

// 🔴 The hard rejection the entry promises, held against every scheme this
// build carries: a value one character short is refused by the scheme it was
// correct in, and a value the scheme only passed over does not count.
func TestAnIdentifierOneCharacterShortIsRefusedByItsScheme(t *testing.T) {
	entry := entryOf(t, tooShort)
	checked := 0
	for _, id := range schemeNames() {
		if !covers(entry, id) {
			continue
		}
		checked++
		scheme := schemesThisBuildHas[id]
		t.Run(id, func(t *testing.T) {
			for row := int64(0); row < 25; row++ {
				correct := produce(t, scheme, row)
				outcome := damage(t, tooShort, mutator.Target{
					Value: correct, Field: identifierField(id), Provider: scheme,
				})
				if !outcome.Applied() {
					t.Fatalf("%s was left alone: %s", correct, outcome.Reason())
				}
				if !oneCharacterOut(correct, outcome.Value()) {
					t.Errorf("%s became %s, which is not it with one character left out", correct, outcome.Value())
				}
				if why := couldStillBeTaken(scheme, outcome.Value()); why != "" {
					t.Errorf("%s became %s, and %s", correct, outcome.Value(), why)
				}
			}
		})
	}
	if checked < len(schemesThisBuildHas) {
		t.Errorf("this damage covers any scheme, and %d of %d were asked", checked, len(schemesThisBuildHas))
	}
	// The canary: a value a scheme accepts and a value it passes over are both
	// ones an application could take.
	for _, taken := range []string{"4242424242424242", "424242424242424"} {
		if couldStillBeTaken(intl.Card{}, taken) == "" {
			t.Errorf("the check does not notice that %s could be taken for a card number", taken)
		}
	}
}

// couldStillBeTaken says why an application reading a value by its scheme might
// take it, or nothing when it would not. The check digit of a card number is
// asked of the oracle, because its scheme passes most lengths over.
func couldStillBeTaken(scheme provider.Provider, value string) string {
	verdict := scheme.Validate(value)
	switch {
	case verdict.Valid:
		return scheme.ID() + " accepts it"
	case !verdict.Unsupported:
		return ""
	case scheme.ID() == "card" && oracle.CardWeightedTotal(value)%10 != 0:
		return ""
	}
	return scheme.ID() + " passes it over rather than refusing it: " + verdict.Reason
}

// oneCharacterOut reports whether the second text is the first with one
// character left out.
func oneCharacterOut(whole, short string) bool {
	for at := range whole {
		if whole[:at]+whole[at+1:] == short {
			return true
		}
	}
	return false
}

// A card number usually loses its last digit. The number that would still
// satisfy the check digit without it loses another one, which is what keeps the
// promise and what keeps the value from being somebody's card.
func TestACardNumberLosesItsLastDigitUnlessTheRestWouldStillBeCorrect(t *testing.T) {
	other := 0
	for _, number := range (intl.Card{}).Published() {
		outcome := damageCard(t, tooShort, number)
		if !outcome.Applied() {
			t.Errorf("%s was left alone: %s", number, outcome.Reason())
			continue
		}
		cut := number[:len(number)-1]
		stillCorrect := oracle.CardWeightedTotal(cut)%10 == 0
		if stillCorrect {
			other++
		}
		if (outcome.Value() == cut) == stillCorrect {
			t.Errorf("%s became %s, and without its last digit it satisfies the check digit: %v",
				number, outcome.Value(), stillCorrect)
		}
	}
	if other == 0 {
		t.Error("no published number satisfies the check digit without its last digit any more, " +
			"so the case this damage looks for another digit in was not asked")
	}
}

// What a spreadsheet makes of every number this build writes. Five change, and
// the three that do not are said to be unchanged rather than damaged.
func TestASpreadsheetLosesTheDigitsAfterTheFifteenth(t *testing.T) {
	want := map[string]string{
		"4242424242424242": "4242424242424240",
		"4111111111111111": "4111111111111110",
		"5555555555554444": "5555555555554440",
		"6011111111111117": "6011111111111110",
		"6243030000000001": "6243030000000000",
		"378282246310005":  "",
		"371449635398431":  "",
		"3530111333300000": "",
	}
	published := (intl.Card{}).Published()
	if len(published) != len(want) {
		t.Errorf("%d numbers are published and %d are expected here", len(published), len(want))
	}
	for _, number := range published {
		outcome := damageCard(t, lostPrecision, number)
		if outcome.Value() != want[number] || outcome.Applied() != (want[number] != "") {
			t.Errorf("%s became %q, want %q (%s)", number, outcome.Value(), want[number], outcome.Reason())
		}
	}
}

func TestACardNumberIsWrittenInTheGroupsOfItsBrand(t *testing.T) {
	for number, want := range map[string]string{
		"4242424242424242": "4242 4242 4242 4242",
		"378282246310005":  "3782 822463 10005",
	} {
		if outcome := damageCard(t, grouped, number); outcome.Value() != want {
			t.Errorf("%s became %q, want %q (%s)", number, outcome.Value(), want, outcome.Reason())
		}
	}
}

// Every published pair of the three entries is what this build makes.
func TestTheCardNumberExamplesAreWhatThisBuildProduces(t *testing.T) {
	for _, id := range []catalog.ID{tooShort, lostPrecision, grouped} {
		entry := entryOf(t, id)
		if outcome := damageCard(t, id, entry.Example.Before); outcome.Value() != entry.Example.After {
			t.Errorf("%s promises %s -> %s and this build produces %q (%s)",
				id, entry.Example.Before, entry.Example.After, outcome.Value(), outcome.Reason())
		}
	}
}

func TestCardNumberDamageThatCannotBeDoneIsRefusedWithAReason(t *testing.T) {
	card := func(value string) mutator.Target {
		return mutator.Target{Value: value, Field: identifierField("card"), Provider: intl.Card{},
			Params: mutator.Parameters{"kept_digits": 15, "separator": " "}}
	}
	without := func(target mutator.Target, change func(*mutator.Target)) mutator.Target {
		change(&target)
		return target
	}
	cases := []struct {
		what   string
		id     catalog.ID
		target mutator.Target
		says   string
	}{
		{"short, no scheme", tooShort, without(card("4242424242424242"), func(t *mutator.Target) { t.Provider = nil }),
			"follows no numbering scheme"},
		{"short, already wrong", tooShort, card("4242424242424241"), "did not satisfy card before this ran"},
		{"short, a form nobody checks", tooShort, card("4222222222222"), "does not check it"},
		{"short, empty", tooShort, card(""), "did not satisfy card before this ran"},
		{"spreadsheet, no count", lostPrecision, without(card("4242424242424242"), func(t *mutator.Target) { t.Params = nil }),
			"nothing says how many digits survive"},
		{"spreadsheet, groups", lostPrecision, card("4242 4242 4242 4242"), "not written in digits alone"},
		{"spreadsheet, fifteen digits", lostPrecision, card("378282246310005"), "has 15 digits and a spreadsheet keeps 15"},
		{"spreadsheet, zeros already", lostPrecision, card("3530111333300000"), "is a zero already"},
		{"spreadsheet, already wrong", lostPrecision, card("4242424242424241"), "did not satisfy card before this ran"},
		{"spreadsheet, empty", lostPrecision, card(""), "has 0 digits"},
		{"groups, no scheme", grouped, without(card("4242424242424242"), func(t *mutator.Target) { t.Provider = nil }),
			"printed in groups"},
		{"groups, a scheme printed as one", grouped, without(card("4242424242424242"), func(t *mutator.Target) {
			t.Provider = intl.IMEI{}
		}), "printed in groups"},
		{"groups, no separator", grouped, without(card("4242424242424242"), func(t *mutator.Target) { t.Params = nil }),
			"no separator was given"},
		{"groups, already in groups", grouped, card("4242 4242 4242 4242"), "was not a correct one"},
	}
	for _, one := range cases {
		t.Run(one.what, func(t *testing.T) {
			outcome := damage(t, one.id, one.target)
			if outcome.Applied() || !strings.Contains(outcome.Reason(), one.says) {
				t.Errorf("applied=%v, became %q, and the reason does not say %q: %s",
					outcome.Applied(), outcome.Value(), one.says, outcome.Reason())
			}
		})
	}
}
