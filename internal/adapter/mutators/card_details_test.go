package mutators_test

import (
	"strings"
	"testing"
	"time"

	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/intl"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// The damage to what stands beside the number of a payment card, and to dates.
const (
	impossibleDate catalog.ID = "L2.date.impossible"
	expiredDate    catalog.ID = "L3.date.expired"
	codeVsCard     catalog.ID = "L4.coherence.security_code_vs_card"
)

// Two published numbers, one of a brand with a code of three digits and one of
// the brand with four.
const (
	threeDigitCard = "4242424242424242"
	fourDigitCard  = "378282246310005"
)

// damageAt damages one value in one row, with the knobs the catalog declares
// and the card number of that row beside it.
func damageAt(t *testing.T, id catalog.ID, row int64, value, card string) mutator.Outcome {
	t.Helper()
	return damage(t, id, mutator.Target{
		Value: value, Field: recipe.FieldInfo{Name: "detail", Type: "string"},
		At:     seed.Coordinate{Entity: "payment", Row: row, Field: "detail"},
		Source: seed.New("card details"), Params: defaultsOf(entryOf(t, id)),
		Beside: mutator.Neighbour{Value: card, Provider: intl.Card{}},
	})
}

// dateExists asks the calendar of the standard library about a date in one of
// the forms this damage writes.
func dateExists(value string) bool {
	for _, layout := range []string{"2006-01-02", "2006-01-02T15:04:05", "01/06", "01-06", "01/2006"} {
		if _, err := time.Parse(layout, value); err == nil {
			return true
		}
	}
	return false
}

// 🔴 The hard rejection the entry promises, for the last days of every month of
// a leap year and of one that is not: the date is written like the one it
// replaces and no calendar has it.
func TestAnImpossibleDateIsWrittenLikeADateAndDoesNotExist(t *testing.T) {
	for day := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC); day.Year() < 2025; day = day.AddDate(0, 0, 1) {
		before := day.Format("2006-01-02")
		outcome := damageAt(t, impossibleDate, 0, before, "")
		after := outcome.Value()
		if !outcome.Applied() || dateExists(after) {
			t.Fatalf("%s became %q, which has to be a date that does not exist (%s)", before, after, outcome.Reason())
		}
		if len(after) != len(before) || after[:8] != before[:8] {
			t.Fatalf("%s became %q, and only its day was to change", before, after)
		}
	}
	for before, want := range map[string]string{
		"2025-02-28":          "2025-02-30",
		"2024-02-29":          "2024-02-30",
		"2025-04-01":          "2025-04-31",
		"2025-12-31":          "2025-12-32",
		"2025-02-28T10:15:00": "2025-02-30T10:15:00",
	} {
		if got := damageAt(t, impossibleDate, 0, before, "").Value(); got != want {
			t.Errorf("%s became %q, want %q", before, got, want)
		}
	}
	// The canary: the check knows a real date when it sees one.
	for _, real := range []string{"2024-02-29", "03/31", "2025-02-28T10:15:00"} {
		if !dateExists(real) {
			t.Errorf("the check takes %s for a date that does not exist", real)
		}
	}
}

// A card expiry has no day, so its month goes out of the year, on both sides of
// it over a file, and the year and the separator stay.
func TestAnExpiryDateGetsAMonthThatDoesNotExist(t *testing.T) {
	for _, before := range []string{"03/31", "12-31", "03/2031"} {
		seen := map[string]bool{}
		for row := int64(0); row < 40; row++ {
			outcome := damageAt(t, impossibleDate, row, before, threeDigitCard)
			after := outcome.Value()
			if !outcome.Applied() || dateExists(after) || after[2:] != before[2:] {
				t.Fatalf("%s became %q (%s)", before, after, outcome.Reason())
			}
			if again := damageAt(t, impossibleDate, row, before, threeDigitCard).Value(); again != after {
				t.Fatalf("row %d of one seed gave %q and then %q", row, after, again)
			}
			seen[after[:2]] = true
		}
		if len(seen) != 2 || !seen["13"] || !seen["00"] {
			t.Errorf("%s was given the months %v over 40 rows, want 13 and 00", before, seen)
		}
	}
}

// The date keeps its month and the way it is written, and has passed whenever
// this runs.
func TestAnExpiredCardKeepsItsMonthAndTheWayItIsWritten(t *testing.T) {
	for before, want := range map[string]string{
		"03/31": "03/20", "12-26": "12-20", "03/2031": "03/2020", "01-2099": "01-2020",
	} {
		if outcome := damageAt(t, expiredDate, 0, before, threeDigitCard); outcome.Value() != want {
			t.Errorf("%s became %q, want %q (%s)", before, outcome.Value(), want, outcome.Reason())
		}
	}
}

// 🔴 A code of a length the card in its row does not use, and the digits that
// were there stay the ones that were there.
func TestASecurityCodeGetsTheLengthOfAnotherBrand(t *testing.T) {
	drawn := map[string]bool{}
	for row := int64(0); row < 40; row++ {
		outcome := damageAt(t, codeVsCard, row, "123", threeDigitCard)
		if got := outcome.Value(); len(got) != 4 || got[:3] != "123" {
			t.Fatalf("123 beside a card with a code of three digits became %q (%s)", got, outcome.Reason())
		}
		drawn[outcome.Value()] = true
	}
	if len(drawn) < 2 {
		t.Errorf("the added digit is the same in 40 rows: %v", drawn)
	}
	if outcome := damageAt(t, codeVsCard, 0, "1234", fourDigitCard); outcome.Value() != "123" {
		t.Errorf("1234 beside a card with a code of four digits became %q (%s)", outcome.Value(), outcome.Reason())
	}
	// A column of numbers in groups is a column of cards too.
	if outcome := damageAt(t, codeVsCard, 0, "1234", "3782 822463 10005"); outcome.Value() != "123" {
		t.Errorf("beside the same card written in groups 1234 became %q (%s)", outcome.Value(), outcome.Reason())
	}
}

// The published pairs of the three entries are what this build makes. The pair
// of the security code shows the number and the code together, because neither
// is wrong without the other.
func TestTheCardDetailExamplesAreWhatThisBuildProduces(t *testing.T) {
	for _, id := range []catalog.ID{impossibleDate, expiredDate} {
		example := entryOf(t, id).Example
		if got := damageAt(t, id, 0, example.Before, "").Value(); got != example.After {
			t.Errorf("%s promises %s -> %s and this build produces %q", id, example.Before, example.After, got)
		}
	}
	example := entryOf(t, codeVsCard).Example
	card, code, paired := strings.Cut(example.Before, " ")
	if !paired || !(intl.Card{}).InTestForm(card) {
		t.Fatalf("the example %q does not begin with a published card number", example.Before)
	}
	if got := card + " " + damageAt(t, codeVsCard, 0, code, card).Value(); got != example.After {
		t.Errorf("%s promises %s -> %s and this build produces %q", codeVsCard, example.Before, example.After, got)
	}
}

func TestCardDetailDamageThatCannotBeDoneIsRefusedWithAReason(t *testing.T) {
	const notADate, notAnExpiry = "is not a real date", "is not a month and a year"
	cases := []struct {
		what        string
		id          catalog.ID
		value, card string
		says        string
		unfit       bool
	}{
		{"a day that never was", impossibleDate, "2025-02-30", "", notADate, true},
		{"a month that never was", impossibleDate, "13/31", "", notADate, true},
		{"another way to write a date", impossibleDate, "28.02.2025", "", notADate, true},
		{"a date with something after it", impossibleDate, "2025-02-28x", "", notADate, true},
		{"no date at all", impossibleDate, "", "", notADate, true},
		{"four digits that could be either", expiredDate, "0331", "", notAnExpiry, true},
		{"a whole date", expiredDate, "2031-03-01", "", notAnExpiry, true},
		{"no expiry", expiredDate, "", "", notAnExpiry, true},
		{"letters around the separator", expiredDate, "ab/cd", "", notAnExpiry, true},
		{"expired already", expiredDate, "03/24", "", "expired in 2024 already", true},
		{"no code", codeVsCard, "", threeDigitCard, "not written in digits alone", true},
		{"a code hidden by stars", codeVsCard, "***", threeDigitCard, "not written in digits alone", true},
		{"a row without a card", codeVsCard, "123", "", "holds no card number", false},
		{"a card replaced by a word", codeVsCard, "123", "n/a", "holds no card number", false},
		{"out of step already", codeVsCard, "1234", threeDigitCard, "disagreed before this ran", false},
	}
	for _, one := range cases {
		t.Run(one.what, func(t *testing.T) {
			outcome := damageAt(t, one.id, 0, one.value, one.card)
			if outcome.Applied() || !strings.Contains(outcome.Reason(), one.says) {
				t.Errorf("%q: applied=%v, became %q, and the reason does not say %q: %s",
					one.value, outcome.Applied(), outcome.Value(), one.says, outcome.Reason())
			}
			if outcome.ValueUnfit() != one.unfit {
				t.Errorf("%q: another column would be tried %v, want %v", one.value, outcome.ValueUnfit(), one.unfit)
			}
		})
	}
}

// The knobs are the catalog's, and a value of one this build cannot follow is
// refused by name rather than read as the nearest thing.
func TestTheKnobsOfDateDamageAreReadAndNotGuessed(t *testing.T) {
	month := damage(t, impossibleDate, mutator.Target{Value: "2025-02-28", Source: seed.New("knobs"),
		Params: mutator.Parameters{"kind": "month_out_of_range"}})
	if got := month.Value(); got != "2025-13-28" && got != "2025-00-28" {
		t.Errorf("a month out of range came out as %q (%s)", got, month.Reason())
	}
	for _, given := range []struct {
		id     catalog.ID
		value  string
		params mutator.Parameters
		says   string
	}{
		{impossibleDate, "2025-02-28", mutator.Parameters{"kind": "false_leap_day"}, `"false_leap_day" is not a kind`},
		{impossibleDate, "2025-02-28", nil, `"" is not a kind`},
		{expiredDate, "03/31", nil, "no year from 2000 to 2025 was given"},
		{expiredDate, "03/31", mutator.Parameters{"year": 2031}, "no year from 2000 to 2025 was given"},
	} {
		outcome := damage(t, given.id, mutator.Target{Value: given.value, Params: given.params})
		if outcome.Applied() || !strings.Contains(outcome.Reason(), given.says) {
			t.Errorf("%s with %v became %q and says %q, want %q",
				given.id, given.params, outcome.Value(), outcome.Reason(), given.says)
		}
	}
}
