package pl_test

import (
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/pl"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
	"github.com/donislawdev/qadatagenerator/internal/oracle"
)

func generateKRS(t *testing.T, from string, row int64) string {
	t.Helper()
	at := seed.Coordinate{Entity: "company", Row: row, Field: "krs", Purpose: "value"}
	value, err := pl.KRS{}.Generate(provider.Request{Source: seed.New(from), At: at})
	if err != nil {
		t.Fatalf("seed %q row %d: %v", from, row, err)
	}
	return value
}

// Every number written has the published shape, is accepted here, and lies
// above the highest number the register had given out when it was read, which is
// the one thing that keeps it from being the number of a real company.
func TestEveryGeneratedKRSNumberIsWellFormedAndNotYetGiven(t *testing.T) {
	lowest, highest := "9999999999", "0000000000"
	for row := int64(0); row < 20000; row++ {
		value := generateKRS(t, "krs-sweep", row)
		if findings := oracle.CheckKRS(value); len(findings) > 0 {
			t.Fatalf("row %d is %q, which the oracle refuses: %v", row, value, findings)
		}
		if verdict := (pl.KRS{}).Validate(value); !verdict.Valid {
			t.Fatalf("row %d is %q, and Validate says %q", row, value, verdict.Reason)
		}
		lowest, highest = min(lowest, value), max(highest, value)
	}
	if lowest < "0005000000" || highest > "0009999999" {
		t.Errorf("the numbers run from %s to %s, where they are drawn from 0005000000 to 0009999999", lowest, highest)
	}
	// Spread over the whole block, or a draw that fell on one corner of it
	// would pass everything above.
	if lowest > "0005010000" || highest < "0009990000" {
		t.Errorf("20000 numbers run only from %s to %s", lowest, highest)
	}
}

// Three answers, and the middle one keeps a tax number typed into the wrong
// field from being called a correct KRS number.
func TestAKRSNumberIsRightWrongOrPastWhatTheRegisterHasReached(t *testing.T) {
	for _, each := range []struct {
		why, value         string
		valid, unsupported bool
	}{
		{"the highest number of the day the register was read", "0001286592", true, false},
		{"the lowest number there can be", "0000000001", true, false},
		{"the last number with three noughts in front", "0009999999", true, false},
		{"one more than that", "0010000000", false, true},
		{"a tax number", "1234563218", false, true},
		{"ten noughts", "0000000000", false, false},
		{"without the noughts in front", "1286592", false, false},
		{"eleven digits", "00012865921", false, false},
		{"a letter among the digits", "000128659O", false, false},
		{"a space in front", " 001286592", false, false},
		{"digits of another script", "\u0660\u0660\u0660\u0661\u0662", false, false},
		{"nothing", "", false, false},
	} {
		verdict := (pl.KRS{}).Validate(each.value)
		if verdict.Valid != each.valid || verdict.Unsupported != each.unsupported {
			t.Errorf("%s: %q is %+v, where valid=%v and unsupported=%v", each.why, each.value, verdict,
				each.valid, each.unsupported)
		}
		if !verdict.Valid && verdict.Reason == "" {
			t.Errorf("%s: %q was not approved and no reason was given", each.why, each.value)
		}
		if refused := len(oracle.CheckKRS(each.value)) > 0; refused && (verdict.Valid || verdict.Unsupported) {
			t.Errorf("%s: %q does not have the published shape and the provider let it through", each.why, each.value)
		}
	}
	if reason := (pl.KRS{}).Validate("1234563218").Reason; !strings.Contains(reason, "0001286592") ||
		!strings.Contains(reason, "2026-12-18") {
		t.Errorf("the reason names neither the number the register had reached nor the day: %q", reason)
	}
}

// The number carries no check digit and no block of it is set aside, so the
// provider claims neither. A claim would put a green mark beside the values
// that no source supports.
func TestAKRSNumberClaimsNoCheckDigitAndNoReservedRange(t *testing.T) {
	var scheme provider.Provider = pl.KRS{}
	if brought := scheme.Capabilities(); len(brought) != 0 {
		t.Errorf("the scheme claims %v", brought)
	}
	if _, digited := scheme.(provider.CheckDigited); digited {
		t.Error("the scheme answers where its check digit is, and the number has none")
	}
	if _, reserved := scheme.(provider.RangeAware); reserved {
		t.Error("the scheme claims a reserved range, and the register will reach these numbers one day")
	}
}
