package values

import (
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// currencyAt is the address of one row of a currency column.
func currencyAt(row int64) seed.Coordinate {
	return seed.Coordinate{Entity: "invoice", Row: row, Field: "currency", Purpose: "value"}
}

// The shape of the list itself: three capital letters each, in the order of
// the alphabet with no code twice, which is what lets a reader compare it with
// a fresh reading of List One row by row.
func TestEveryCurrencyCodeIsThreeCapitalLettersNamedOnce(t *testing.T) {
	for at, code := range currencyEntries {
		if len(code) != 3 || code[0] < 'A' || code[0] > 'Z' || code[1] < 'A' || code[1] > 'Z' || code[2] < 'A' || code[2] > 'Z' {
			t.Errorf("%q at %d is not three capital letters", code, at)
		}
		if at > 0 && currencyEntries[at-1] >= code {
			t.Errorf("%s follows %s, so the list is out of order or names a code twice", code, currencyEntries[at-1])
		}
	}
	for _, named := range []string{"PLN", "USD", "EUR"} {
		if !slices.Contains(currencyEntries, named) {
			t.Errorf("%s is a currency in circulation and is missing", named)
		}
	}
}

// 🔴 The codes List One carries that are not money a person pays with: the ten
// funds and the thirteen codes with no minor unit, read off the list published
// on 2026-09-17. XTS is among them, which the standard keeps for testing, and
// XXX, which means no currency, so a column of currencies never holds either.
func TestNoFundMetalOrUnitIsDrawnAsACurrency(t *testing.T) {
	notMoney := []string{
		"BOV", "CHE", "CHW", "CLF", "COU", "MXV", "USN", "UYI", "UYW", "XAD",
		"XAG", "XAU", "XBA", "XBB", "XBC", "XBD", "XDR", "XPD", "XPT", "XSU", "XTS", "XUA", "XXX",
	}
	for _, code := range notMoney {
		if slices.Contains(currencyEntries, code) {
			t.Errorf("%s is a fund or a code with no minor unit in List One, and the list draws it as a currency", code)
		}
	}
}

// Every code is reached and nothing else is, in each locale. Forty rows a code
// leave a code that is never drawn about one chance in a hundred quadrillion,
// so a miss here is a list the draw does not read, not bad luck.
func TestACurrencyIsDrawnFromEveryCodeAndNoOther(t *testing.T) {
	rows := int64(40 * len(currencyEntries))
	for _, locale := range theLocalesValuesComeIn {
		source := New(locale, "currency-sweep-2026-12")
		drawn := map[string]int{}
		for row := int64(0); row < rows; row++ {
			value, err := source.Produce(generate.Request{Generator: Currency, At: currencyAt(row)})
			if err != nil {
				t.Fatalf("%s row %d: %v", locale, row, err)
			}
			if !slices.Contains(currencyEntries, value) {
				t.Fatalf("%s row %d drew %q, which is not on the list", locale, row, value)
			}
			drawn[value]++
		}
		for _, code := range currencyEntries {
			if drawn[code] == 0 {
				t.Errorf("%s: %d rows never drew %s", locale, rows, code)
			}
		}
	}
}

// A unique column of currencies holds as many rows as there are codes, and the
// plan says so before a row exists.
func TestACurrencyColumnKnowsHowManyCodesItHas(t *testing.T) {
	domain, known := New("pl-PL", "x").DomainOf(generate.Request{Generator: Currency})
	if !known {
		t.Fatal("the currency codes are a list this build holds, and their domain is unknown")
	}
	if want := int64(len(currencyEntries)); domain.Size != want {
		t.Errorf("the domain holds %d codes where the list holds %d", domain.Size, want)
	}
}

// A field of three characters takes a code, and a field of two is refused with
// a reason rather than given a code cut short.
func TestAFieldTooShortForACurrencyCodeIsRefused(t *testing.T) {
	source := New("en-US", "currency-limit")
	limited := func(most int) generate.Request {
		return generate.Request{
			Generator: Currency, MaxLength: most, HasMaxLength: true,
			Unit: string(recipe.Characters), At: currencyAt(0),
		}
	}
	if _, err := source.Produce(limited(3)); err != nil {
		t.Errorf("a field of three characters refused a currency code: %v", err)
	}
	value, err := source.Produce(limited(2))
	if err == nil {
		t.Fatalf("a field of two characters was given %q, and every code has three", value)
	}
	// The codes are the same in every locale, so the refusal names none. Saying
	// "for en-US" would send somebody to try another locale for nothing (B-461).
	if strings.Contains(err.Error(), "en-US") {
		t.Errorf("the refusal names a locale for a list every locale shares: %v", err)
	}
	// The canary is a list that does depend on the locale: its refusal has to
	// name it, or the check above would pass by never naming any.
	if !strings.Contains(listing{}.where("pl-PL"), "pl-PL") {
		t.Error("a list of one locale no longer names it, so the check above proves nothing")
	}
}
