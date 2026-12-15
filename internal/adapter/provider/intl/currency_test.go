package intl_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/intl"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/oracle"
)

// everyThreeCapitals is every code of three capital letters, 17,576 of them.
// The domain is small enough to walk whole (DEC-94), so nothing here samples.
func everyThreeCapitals() []string {
	codes := make([]string, 0, 26*26*26)
	for a := byte('A'); a <= 'Z'; a++ {
		for b := byte('A'); b <= 'Z'; b++ {
			for c := byte('A'); c <= 'Z'; c++ {
				codes = append(codes, string([]byte{a, b, c}))
			}
		}
	}
	return codes
}

// The list is found by halving it, so a code out of order would be a code
// Validate never finds and calls a newer currency instead.
func TestTheCurrencyCodesAreSortedAndDistinct(t *testing.T) {
	codes := (intl.Currency{}).Codes()
	if len(codes) == 0 {
		t.Fatal("the provider holds no codes, so this check read nothing")
	}
	if !sort.StringsAreSorted(codes) {
		t.Error("the codes are not in the order of the alphabet")
	}
	for at := 1; at < len(codes); at++ {
		if codes[at] == codes[at-1] {
			t.Errorf("%s is on the list twice", codes[at])
		}
	}
}

// disagreements walks every code of three capital letters and returns the
// ones where a validator and the oracle part company: the validator refuses a
// code the rules read in the oracle do not, or lets through one they refuse.
func disagreements(validate func(string) provider.Verdict) []string {
	var parted []string
	for _, code := range everyThreeCapitals() {
		refused := !validate(code).Valid && !validate(code).Unsupported
		if oracleRefuses := len(oracle.CheckCurrency(code)) > 0; refused != oracleRefuses {
			parted = append(parted, fmt.Sprintf("%s refused=%v by the provider and %v by the oracle",
				code, refused, oracleRefuses))
		}
	}
	return parted
}

// The provider decides with three comparisons of letters, and the oracle reads
// the series in the words of ISO 3166-1, expands every range and takes the X
// pairs out. Asked about every code there is, the two have to agree.
//
// The canary is a provider that ends a range one letter early, the slip this
// test exists for, and the walk has to find it.
func TestValidateAgreesWithTheSeriesISOPrints(t *testing.T) {
	pairs, readable := oracle.CurrencyNeverGivenPairs()
	if !readable {
		t.Fatal("the series held in the oracle cannot be read")
	}
	if len(pairs) != 16 {
		t.Errorf("the series gives %d pairs outside the X series, where AA, fourteen from QM to QZ and ZZ make 16: %v",
			len(pairs), pairs)
	}
	for _, parted := range disagreements(intl.Currency{}.Validate) {
		t.Error(parted)
	}

	endsAtQY := func(value string) provider.Verdict {
		if strings.HasPrefix(value, "QZ") {
			return provider.Unsupported("a canary that forgot QZ")
		}
		return intl.Currency{}.Validate(value)
	}
	if len(disagreements(endsAtQY)) == 0 {
		t.Error("a provider that forgot QZ agreed with the oracle, so the walk cannot see a range ended early")
	}
}

// Every code this build writes is valid, and nothing in the rules the oracle
// reads refuses it. A code of the list in the never given block would make the
// damage aimed at the block a lie about the very data it starts from.
func TestEveryCodeOnTheListIsValidAndOutsideTheBlock(t *testing.T) {
	for _, code := range (intl.Currency{}).Codes() {
		if verdict := (intl.Currency{}).Validate(code); !verdict.Valid {
			t.Errorf("%s is on the list and Validate says %q", code, verdict.Reason)
		}
		if findings := oracle.CheckCurrency(code); len(findings) > 0 {
			t.Errorf("%s is on the list and the oracle refuses it: %v", code, findings)
		}
	}
}

// Every code moved out of the list lands where the oracle says no currency is
// ever given, keeps its third letter, and is refused by Validate with a reason.
// Moving it again is refused, because it is already there.
func TestEveryCodeMovedOutOfTheListLandsWhereISONeverAssigns(t *testing.T) {
	scheme := intl.Currency{}
	targets := scheme.UnassignedTargets()
	if len(targets) != 1 {
		t.Fatalf("the scheme names %d blocks, where it has one: %v", len(targets), targets)
	}
	for _, code := range scheme.Codes() {
		moved, err := scheme.WithUnassigned(code, targets[0])
		if err != nil {
			t.Fatalf("%s could not be moved: %v", code, err)
		}
		if findings := oracle.CheckCurrency(moved); len(findings) != 1 || findings[0] != oracle.CurrencyNeverGiven {
			t.Errorf("%s moved to %s, which the oracle answers with %v", code, moved, findings)
		}
		if moved[2] != code[2] {
			t.Errorf("%s moved to %s and lost its third letter", code, moved)
		}
		if verdict := scheme.Validate(moved); verdict.Valid || verdict.Unsupported || verdict.Reason == "" {
			t.Errorf("%s moved to %s, and Validate answers %+v", code, moved, verdict)
		}
		if again, err := scheme.WithUnassigned(moved, targets[0]); err == nil {
			t.Errorf("%s was moved into the block twice, ending as %s", moved, again)
		}
	}
}

// What cannot be moved is refused with a sentence, not moved into something
// that is no code at all.
func TestACurrencyThatCannotBeMovedIsRefusedWithAReason(t *testing.T) {
	scheme := intl.Currency{}
	for _, each := range []struct{ value, target string }{
		{"pln", "structurally_never_issued"},
		{"EURO", "structurally_never_issued"},
		{"", "structurally_never_issued"},
		{"PLN", "spare_low"},
		{"ZZN", "structurally_never_issued"},
	} {
		if moved, err := scheme.WithUnassigned(each.value, each.target); err == nil {
			t.Errorf("%q into %q became %q, where it should have been refused", each.value, each.target, moved)
		} else if err.Error() == "" {
			t.Errorf("%q into %q was refused without a reason", each.value, each.target)
		}
	}
}

// Validate has three answers, and the middle one is the honest one for a code
// that may be real and is not on the list.
func TestValidateCallsACodeOffTheListUnsupportedRatherThanWrong(t *testing.T) {
	for _, each := range []struct {
		value              string
		valid, unsupported bool
	}{
		{"PLN", true, false},
		{"XAF", true, false},
		{"CLF", false, true},
		{"XTS", false, true},
		{"HRK", false, true},
		{"ABC", false, true},
		{"AAN", false, false},
		{"QMA", false, false},
		{"ZZZ", false, false},
		{"pln", false, false},
		{"PL", false, false},
		{"", false, false},
	} {
		verdict := (intl.Currency{}).Validate(each.value)
		if verdict.Valid != each.valid || verdict.Unsupported != each.unsupported {
			t.Errorf("%q is %+v, where valid=%v and unsupported=%v", each.value, verdict, each.valid, each.unsupported)
		}
		if !verdict.Valid && verdict.Reason == "" {
			t.Errorf("%q was not approved and no reason was given", each.value)
		}
	}
}
