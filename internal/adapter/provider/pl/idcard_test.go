package pl_test

import (
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/pl"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
	"github.com/donislawdev/qadatagenerator/internal/oracle"
)

func generateIDCard(t *testing.T, row int64) string {
	t.Helper()
	value, err := pl.IDCard{}.Generate(provider.Request{
		Source: seed.New("release-2026-12"),
		At:     seed.Coordinate{Entity: "customer", Row: row, Field: "id_card", Purpose: "value"},
	})
	if err != nil {
		t.Fatalf("row %d: %v", row, err)
	}
	return value
}

func TestTheIDCardProviderMeetsItsContract(t *testing.T) {
	if findings := provider.Check(pl.IDCard{}); len(findings) != 0 {
		t.Fatalf("the contract is not met: %v", findings)
	}
	if id := (pl.IDCard{}).ID(); id != "PL.id_card" {
		t.Errorf("the identifier is %q", id)
	}
}

// # The specimen the state published
//
// No official text states the arithmetic, so the anchor is a number the state
// printed itself: the specimen card on the gov.pl pages about the e-dowód, read
// on 2026-12-08. A specimen is a pattern of the document rather than anybody's
// card, which is why it can stand here when a valid number of a person could
// not.
//
// The card answers twice. Its number has to close under the weights this
// provider uses, and its machine readable zone carries a second check digit
// over the same nine characters, computed the way ICAO Doc 9303 describes for
// every travel document. That second digit comes from a different rule, so a
// misread character in the number would show up there even if the weights
// were also wrong.
func TestTheOfficialSpecimenIsReproduced(t *testing.T) {
	const (
		printed = "ZZC 108201" // as the card prints it, with a space
		zone    = "ZZC1082012" // the document number and its check digit in the machine readable zone
	)
	bare := strings.ReplaceAll(printed, " ", "")

	for _, form := range []string{printed, bare} {
		if verdict := (pl.IDCard{}).Validate(form); !verdict.Valid {
			t.Fatalf("the specimen %q is refused by our validator: %s", form, verdict.Reason)
		}
		if findings := oracle.CheckIDCard(form); len(findings) != 0 {
			t.Fatalf("the specimen %q is refused by the independent validator: %v", form, findings)
		}
	}

	// 7*35 + 3*35 + 1*12 + 7*0 + 3*8 + 1*2 + 7*0 + 3*1 = 391, so the check
	// digit is 1, and the fourth character of the specimen is 1.
	if bare[3] != '1' {
		t.Fatalf("the specimen reads %q, so its check digit is not the one worked out above", bare)
	}

	if zone[:9] != bare {
		t.Fatalf("the machine readable zone carries %q and the card prints %q", zone[:9], bare)
	}
	if got, want := machineReadableCheckDigit(bare), int(zone[9]-'0'); got != want {
		t.Errorf("ICAO Doc 9303 gives %d over %s and the specimen prints %d", got, bare, want)
	}
}

// machineReadableCheckDigit is the check digit of ICAO Doc 9303, part 3: the
// weights 7 3 1 repeat over the field, a letter counts as ten for A up to
// thirty five for Z, and the digit is the total modulo ten. It is a different
// rule from the card's own, written here only to read the specimen twice.
func machineReadableCheckDigit(field string) int {
	weights := []int{7, 3, 1}
	total := 0
	for at := 0; at < len(field); at++ {
		value := int(field[at] - '0')
		if field[at] >= 'A' && field[at] <= 'Z' {
			value = int(field[at]-'A') + 10
		}
		total += value * weights[at%len(weights)]
	}
	return total % 10
}

// Every generated value is checked by a validator written in the other shape of
// the rule. Two implementations by one hand in one hour agree with each other
// when the hand is wrong, and the specimen above is what answers that.
func TestEveryGeneratedIDCardNumberSatisfiesTheIndependentValidator(t *testing.T) {
	masks := (pl.IDCard{}).Masks()
	for row := int64(0); row < 2000; row++ {
		value := generateIDCard(t, row)
		if findings := oracle.CheckIDCard(value); len(findings) != 0 {
			t.Fatalf("row %d produced %s, which the independent validator refuses: %v", row, value, findings)
		}
		if verdict := (pl.IDCard{}).Validate(value); !verdict.Valid {
			t.Fatalf("row %d produced %s, which our own validator refuses: %s", row, value, verdict.Reason)
		}
		if !provider.FitsMask(masks[0], value) {
			t.Fatalf("row %d produced %q, which the mask %q does not describe", row, value, masks[0])
		}
	}
}

func TestTheSameAddressAlwaysGivesTheSameIDCardNumber(t *testing.T) {
	first := generateIDCard(t, 42)
	for row := int64(0); row < 20; row++ {
		generateIDCard(t, row)
	}
	if second := generateIDCard(t, 42); first != second {
		t.Fatalf("the same place gave %s and then %s", first, second)
	}
}

// The series is drawn from every letter in every place and the check digit
// takes every value. A generator that never wrote a Z, or never a check digit
// of nought, would pass every test above and still hide a defect in whoever
// reads the column.
func TestEveryLetterAndEveryCheckDigitIsProduced(t *testing.T) {
	var letters [3][26]bool
	var checks [10]bool
	for row := int64(0); row < 3000; row++ {
		value := generateIDCard(t, row)
		for place := 0; place < 3; place++ {
			letters[place][value[place]-'A'] = true
		}
		checks[value[3]-'0'] = true
	}
	for place := range letters {
		for letter, seen := range letters[place] {
			if !seen {
				t.Errorf("the letter %c never appeared in place %d of the series", 'A'+letter, place+1)
			}
		}
	}
	for digit, seen := range checks {
		if !seen {
			t.Errorf("the check digit %d never appeared", digit)
		}
	}
}

// # What one wrong character does, walked in full
//
// The weights 7, 3 and 1 share no factor with ten, so changing a digit always
// moves the remainder and is always caught. A letter is different, and the
// difference is a property of the scheme rather than of this code: letters
// count from ten to thirty five, so two letters ten or twenty apart, such as
// A, K and U, change the total by a multiple of ten and leave the check digit
// right. This walks every substitution at every place and requires exactly
// that, so the claim on the page about which typing mistakes the number catches
// is measured rather than argued.
func TestEverySingleCharacterErrorIsCaughtExceptLettersTenApart(t *testing.T) {
	correct := "ZZC108201"
	for at := 0; at < len(correct); at++ {
		alphabet := "0123456789"
		if at < 3 {
			alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
		}
		for _, replacement := range []byte(alphabet) {
			if replacement == correct[at] {
				continue
			}
			changed := correct[:at] + string(replacement) + correct[at+1:]
			caught := !(pl.IDCard{}).Validate(changed).Valid
			apart := int(replacement) - int(correct[at])
			tenApart := at < 3 && apart%10 == 0
			if caught == tenApart {
				t.Errorf("%s became %s: caught=%v, and letters ten apart=%v", correct, changed, caught, tenApart)
			}
		}
	}
}

// # Two neighbouring digits swapped, walked in full
//
// Every pair of neighbouring weights among the digits, the check digit's
// included, differs by an even amount that is not a multiple of ten, so a swap
// is missed exactly when the two digits differ by five. The mutator that swaps
// digits asks the validator per value for this reason, and this is the
// measurement that says the validator's answer is the scheme's.
func TestASwapOfNeighbouringDigitsIsMissedExactlyWhenTheyDifferByFive(t *testing.T) {
	missed, caught := 0, 0
	for row := int64(0); row < 200; row++ {
		value := generateIDCard(t, row)
		for at := 3; at+1 < len(value); at++ {
			if value[at] == value[at+1] {
				continue
			}
			swapped := []byte(value)
			swapped[at], swapped[at+1] = swapped[at+1], swapped[at]
			stillValid := (pl.IDCard{}).Validate(string(swapped)).Valid
			differByFive := (int(value[at])-int(value[at+1]))%5 == 0
			if stillValid != differByFive {
				t.Fatalf("%s with places %d and %d swapped: still valid=%v, digits five apart=%v",
					value, at+1, at+2, stillValid, differByFive)
			}
			if stillValid {
				missed++
			} else {
				caught++
			}
		}
	}
	if missed == 0 || caught == 0 {
		t.Fatalf("the walk saw %d missed and %d caught swaps, so one side of the rule was never exercised", missed, caught)
	}
}

// The card prints the number with a space after the series, and a file can
// carry either. Both are read, the check digit is found in each, and the shape
// survives the check digit being recomputed.
func TestTheTwoWaysOfWritingOneNumberAreAccepted(t *testing.T) {
	cases := []struct {
		form  string
		check int
	}{
		{"ZZC108201", 3},
		{"ZZC 108201", 4},
	}
	for _, test := range cases {
		if verdict := (pl.IDCard{}).Validate(test.form); !verdict.Valid {
			t.Errorf("%q is refused: %s", test.form, verdict.Reason)
			continue
		}
		positions, ok := (pl.IDCard{}).CheckDigits(test.form)
		if !ok || len(positions) != 1 || positions[0] != test.check {
			t.Errorf("%q has its check digit at %v, expected %d", test.form, positions, test.check)
		}
		broken := test.form[:test.check] + "7" + test.form[test.check+1:]
		rebuilt, err := pl.IDCard{}.WithCheckDigits(broken)
		if err != nil {
			t.Errorf("%q could not have its check digit recomputed: %v", broken, err)
			continue
		}
		if rebuilt != test.form {
			t.Errorf("%q rebuilt as %q, expected %q", broken, rebuilt, test.form)
		}
	}
}

// Every value is refused with a reason, and the shapes listed are the ones a
// file actually brings: lower case, another separator, a character of another
// script, and the right characters in the wrong places.
func TestValidateRefusesWhatTheIDCardSchemeForbids(t *testing.T) {
	cases := []string{
		"",
		"ZZC10820",    // one short
		"ZZC1082011",  // one long
		"zzc108201",   // lower case
		"ZZC-108201",  // another separator
		"ZZC  108201", // two spaces
		" ZZC108201",  // the space in front
		"Z1C108201",   // a digit in the series
		"ZZCA08201",   // a letter among the digits
		"ZZÇ108201",   // a letter outside ASCII
		"ZZC108200",   // the wrong check digit
		"108201ZZC",   // the halves the other way round
	}
	for _, value := range cases {
		verdict := (pl.IDCard{}).Validate(value)
		if verdict.Valid {
			t.Errorf("%q is accepted", value)
			continue
		}
		if verdict.Reason == "" {
			t.Errorf("%q is refused without a reason", value)
		}
		if findings := oracle.CheckIDCard(value); len(findings) == 0 {
			t.Errorf("%q is refused here and accepted by the independent validator", value)
		}
	}
}

// Ten residues fit ten digits, so no well formed body is without a check digit.
// Every series of the first letter and every digit in the first place after the
// check digit is walked, which covers both kinds of place a mutator can move.
func TestRecomputingTheIDCardCheckDigitNeverRefuses(t *testing.T) {
	for letter := byte('A'); letter <= 'Z'; letter++ {
		for digit := byte('0'); digit <= '9'; digit++ {
			body := string([]byte{letter, 'B', 'C', '0', digit, '2', '3', '4', '5'})
			rebuilt, err := pl.IDCard{}.WithCheckDigits(body)
			if err != nil {
				t.Fatalf("%s: %v", body, err)
			}
			if verdict := (pl.IDCard{}).Validate(rebuilt); !verdict.Valid {
				t.Fatalf("%s rebuilt as %s, which is refused: %s", body, rebuilt, verdict.Reason)
			}
		}
	}
}
