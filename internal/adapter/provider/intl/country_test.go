package intl_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"golang.org/x/text/language"

	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/intl"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/oracle"
)

// everyCountryShape is every value with one of the three forms of a country
// code, 676 pairs of letters, 17,576 threes and 1,000 numbers. Small enough to
// walk whole (DEC-94), so nothing here samples.
func everyCountryShape() []string {
	var values []string
	for a := 'A'; a <= 'Z'; a++ {
		for b := 'A'; b <= 'Z'; b++ {
			values = append(values, string([]rune{a, b}))
		}
	}
	values = append(values, everyThreeCapitals()...)
	for number := 0; number < 1000; number++ {
		values = append(values, fmt.Sprintf("%03d", number))
	}
	return values
}

// knownElsewhere are the countries the locale data of Unicode knows, as the
// language package of golang.org/x/text carries it, written the way the provider
// lists them. It is made by other people from other sources, which is what makes
// it worth comparing with.
func knownElsewhere() []string {
	var rows []string
	for a := 'A'; a <= 'Z'; a++ {
		for b := 'A'; b <= 'Z'; b++ {
			code := string([]rune{a, b})
			region, err := language.ParseRegion(code)
			if err != nil || !region.IsCountry() || region.String() != code {
				continue
			}
			rows = append(rows, fmt.Sprintf("%s %s %03d", code, region.ISO3(), region.M49()))
		}
	}
	return rows
}

// notInTheStandard are the codes that locale data counts as countries and ISO
// 3166-1 gives to none: withdrawn ones such as AN and SU, reserved ones such as
// AC and TA, and XK, which is a code left to the users of the standard.
var notInTheStandard = strings.Fields("AC AN BU CP CQ CS CT DD DG DY EA EZ FQ FX HV IC JT MI NH NQ NT PC PU PZ " +
	"RH SU TA TP UK UN VD WK XK YD YU ZR")

// Every country is written with the three codes another list gives it, and no
// country of that list is missing here. A digit typed wrongly in one of 747
// codes looks like any other digit, and nothing else in this repository would
// see it.
func TestEveryCountryHasTheThreeCodesAnotherListGivesIt(t *testing.T) {
	scheme := intl.Country{}
	two, three, numbers := scheme.Codes(intl.CountryAlpha2), scheme.Codes(intl.CountryAlpha3), scheme.Codes(intl.CountryNumeric)
	if len(two) != 249 {
		t.Errorf("the list holds %d countries, where ISO 3166-1 had 249 on the day it was read", len(two))
	}
	known := knownElsewhere()
	if len(known) < len(two) {
		t.Fatalf("the other list knows %d countries, too few to compare %d with", len(known), len(two))
	}
	for at := range two {
		if row := two[at] + " " + three[at] + " " + numbers[at]; !slices.Contains(known, row) {
			t.Errorf("the other list has no country written %s", row)
		}
	}
	for _, row := range known {
		code := row[:2]
		if slices.Contains(two, code) == slices.Contains(notInTheStandard, code) {
			t.Errorf("%s is a country in the other list, and here it is on the list %v and left out by name %v",
				row, slices.Contains(two, code), slices.Contains(notInTheStandard, code))
		}
	}
	if !slices.IsSorted(two) {
		t.Error("the countries are not in the order of their two letters")
	}
	for _, codes := range [][]string{two, three, numbers} {
		if distinct := slices.Compact(slices.Sorted(slices.Values(codes))); len(distinct) != len(codes) {
			t.Errorf("a code stands on the list twice, %d of %d are distinct", len(distinct), len(codes))
		}
	}
}

// countryDisagreements walks every value with the form of a country code and
// returns the ones a validator refuses and the oracle does not, or the reverse.
func countryDisagreements(validate func(string) provider.Verdict) []string {
	var parted []string
	for _, code := range everyCountryShape() {
		verdict := validate(code)
		if (!verdict.Valid && !verdict.Unsupported) != (len(oracle.CheckCountry(code)) > 0) {
			parted = append(parted, code)
		}
	}
	return parted
}

// The provider looks at two characters, and the oracle reads the series in the
// words of the glossary of ISO 3166 and compares a code with the ends of each
// range. Asked about every code there is, the two have to agree.
//
// The canary is a provider that ends the numbers one early, the slip this test
// exists for, and the walk has to find that one code and no other.
func TestValidateAgreesWithTheCodesISOLeavesToItsUsers(t *testing.T) {
	if _, readable := oracle.CountryUserAssignedRanges(); !readable {
		t.Fatal("the series held in the oracle cannot be read")
	}
	if parted := countryDisagreements(intl.Country{}.Validate); len(parted) > 0 {
		t.Errorf("the provider and the oracle part company on %d codes: %v", len(parted), parted)
	}
	endsAt998 := func(value string) provider.Verdict {
		if value == "999" {
			return provider.Unsupported("a canary that forgot 999")
		}
		return intl.Country{}.Validate(value)
	}
	if parted := countryDisagreements(endsAt998); !slices.Equal(parted, []string{"999"}) {
		t.Errorf("a provider that forgot 999 parts from the oracle on %v", parted)
	}
}

// movedOutOfUse holds one code to what the test below says of all of them.
func movedOutOfUse(t *testing.T, scheme intl.Country, code, target string) {
	t.Helper()
	if verdict := scheme.Validate(code); !verdict.Valid {
		t.Errorf("%s is on the list and Validate says %q", code, verdict.Reason)
	}
	moved, err := scheme.WithUnassigned(code, target)
	if err != nil {
		t.Fatalf("%s could not be moved: %v", code, err)
	}
	if findings := oracle.CheckCountry(moved); !slices.Equal(findings, []oracle.CountryFinding{oracle.CountryLeftToUsers}) {
		t.Errorf("%s moved to %s, which the oracle answers with %v", code, moved, findings)
	}
	if len(moved) != len(code) {
		t.Errorf("%s moved to %s, a code of another form", code, moved)
	}
	if verdict := scheme.Validate(moved); verdict.Valid || verdict.Unsupported || verdict.Reason == "" {
		t.Errorf("%s moved to %s, and Validate answers %+v", code, moved, verdict)
	}
	if again, err := scheme.WithUnassigned(moved, target); err == nil {
		t.Errorf("%s was moved out of use twice, ending as %s", moved, again)
	}
}

// Every code on the list is right in each form, and moved out of use it keeps
// its form, lands where the oracle says no country is ever given a code, and is
// refused with a reason. Moving it again is refused, because it is already
// there.
func TestEveryCountryCodeMovedOutOfUseLandsWhereISONeverAssigns(t *testing.T) {
	scheme := intl.Country{}
	target := scheme.UnassignedTargets()[0]
	for _, form := range scheme.Forms() {
		for _, code := range scheme.Codes(form) {
			movedOutOfUse(t, scheme, code, target)
		}
	}
	for code, want := range map[string]string{"PL": "AA", "POL": "AAL", "616": "916"} {
		if moved, err := scheme.WithUnassigned(code, target); err != nil || moved != want {
			t.Errorf("%s moved to %q with %v, where the documents say %s", code, moved, err, want)
		}
	}
}

// What cannot be moved is refused with a sentence, not turned into something
// that is no code at all.
func TestACountryCodeThatCannotBeMovedIsRefusedWithAReason(t *testing.T) {
	scheme := intl.Country{}
	for _, each := range []struct{ value, target string }{
		{"pl", "structurally_never_issued"},
		{"P", "structurally_never_issued"},
		{"61", "structurally_never_issued"},
		{"P1", "structurally_never_issued"},
		{"", "structurally_never_issued"},
		{"PL", "spare_low"},
		{"XK", "structurally_never_issued"},
	} {
		if moved, err := scheme.WithUnassigned(each.value, each.target); err == nil {
			t.Errorf("%q into %q became %q, where it should have been refused", each.value, each.target, moved)
		} else if err.Error() == "" {
			t.Errorf("%q into %q was refused without a reason", each.value, each.target)
		}
	}
}

// Validate has three answers, and the middle one is the honest one for a code
// the standard reserves or has withdrawn.
func TestACountryCodeOffTheListIsPassedOverRatherThanCalledWrong(t *testing.T) {
	for _, each := range []struct {
		value              string
		valid, unsupported bool
	}{
		{"PL", true, false},
		{"POL", true, false},
		{"616", true, false},
		{"004", true, false},
		{"GB", true, false},
		{"TW", true, false},
		{"UK", false, true},
		{"EU", false, true},
		{"SU", false, true},
		{"ROM", false, true},
		{"001", false, true},
		{"XK", false, false},
		{"AA", false, false},
		{"ZZZ", false, false},
		{"900", false, false},
		{"pl", false, false},
		{"4", false, false},
		{"P1", false, false},
		{"POLA", false, false},
		{"", false, false},
	} {
		verdict := (intl.Country{}).Validate(each.value)
		if verdict.Valid != each.valid || verdict.Unsupported != each.unsupported {
			t.Errorf("%q is %+v, where valid=%v and unsupported=%v", each.value, verdict, each.valid, each.unsupported)
		}
		if !verdict.Valid && verdict.Reason == "" {
			t.Errorf("%q was not approved and no reason was given", each.value)
		}
	}
}
