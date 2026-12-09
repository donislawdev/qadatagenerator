package intl_test

import (
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/intl"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
	"github.com/donislawdev/qadatagenerator/internal/oracle"
)

// bicRows is how many values each country is drawn for. A thousand meets both
// forms about five hundred times each, so a form that stopped being drawn
// cannot hide.
const bicRows = 1000

// drawBICs returns values of one country, built by the generator itself.
func drawBICs(t *testing.T, country string) []string {
	t.Helper()
	drawn := make([]string, 0, bicRows)
	for row := int64(0); row < bicRows; row++ {
		value, err := (intl.BIC{Country: country}).Generate(provider.Request{
			Source: seed.New("bic"),
			At:     seed.Coordinate{Entity: "bank", Row: row, Field: "bic", Purpose: "value"},
		})
		if err != nil {
			t.Fatalf("%s row %d: %v", country, row, err)
		}
		drawn = append(drawn, value)
	}
	return drawn
}

// Every value is a BIC by the pattern, a test address by the paper, and placed
// in the country it was asked for, in both of its lengths.
//
// The place and the mark are read out of the sentence the oracle holds rather
// than written here, so a provider that moved its mark would be held to what
// SWIFT wrote and not to a copy of its own constant.
func TestEveryBICIsATestAddressInTheCountryAskedFor(t *testing.T) {
	place, mark, ok := oracle.BICTestAndTraining()
	if !ok {
		t.Fatal("the sentence about test and training addresses could not be read, " +
			"so nothing below would be held to it")
	}
	for _, country := range []string{"PL", "US"} {
		lengths := map[int]int{}
		for _, value := range drawBICs(t, country) {
			if verdict := (intl.BIC{}).Validate(value); !verdict.Valid {
				t.Fatalf("%q was generated and refused: %s", value, verdict.Reason)
			}
			if findings := oracle.CheckBIC(value); len(findings) != 0 {
				t.Fatalf("%q was generated and the independent validator says %v", value, findings)
			}
			if value[place-1] != mark {
				t.Fatalf("%q has %q in place %d, where the paper puts %q on every test address",
					value, value[place-1], place, mark)
			}
			if !(intl.BIC{}).InTestForm(value) {
				t.Fatalf("%q was generated and is not a test address", value)
			}
			if got := value[4:6]; got != country {
				t.Fatalf("%q was asked for in %s and placed in %s", value, country, got)
			}
			if len(value) == 11 && !strings.HasSuffix(value, "XXX") {
				t.Fatalf("%q carries a branch other than the head office", value)
			}
			lengths[len(value)]++
		}
		if lengths[8] == 0 || lengths[11] == 0 {
			t.Errorf("%s produced lengths %v, where both 8 and 11 have to come out", country, lengths)
		}
	}
}

// The claim of a test address is about the eighth place, and it has to be
// able to say no. A canary: the same values with any other character there are
// still BICs and are not test addresses.
func TestAValueWithAnotherEighthCharacterIsNotATestAddress(t *testing.T) {
	place, _, _ := oracle.BICTestAndTraining()
	for _, value := range drawBICs(t, "PL")[:50] {
		for _, other := range "1AZ9" {
			live := value[:place-1] + string(other) + value[place:]
			if !(intl.BIC{}).Validate(live).Valid {
				t.Fatalf("%q is a BIC by the pattern and was refused", live)
			}
			if (intl.BIC{}).InTestForm(live) {
				t.Fatalf("%q has %q in the eighth place and was called a test address", live, other)
			}
		}
	}
	if (intl.BIC{}).InTestForm("not a bic") {
		t.Fatal("a string that is no BIC at all was called a test address")
	}
}

// The provider and the oracle answer the same question by different paths:
// one walks the parts it names, the other reads the notation SWIFT prints.
func TestValidateAgreesWithThePatternSWIFTPrints(t *testing.T) {
	if err := oracle.BICPatternReadable(); err != nil {
		t.Fatalf("the pattern held in the oracle cannot be read: %v", err)
	}
	for _, each := range []struct {
		why   string
		value string
		valid bool
	}{
		{"eight characters", "QWERPLA0", true},
		{"eleven with the head office", "QWERPLA0XXX", true},
		{"eleven with a branch of digits", "QWERPLA0123", true},
		{"a live address", "QWERPLAB", true},
		{"a one in the eighth place, kept on older codes", "QWERUSA1", true},
		{"a digit in the location", "QWERPL20", true},
		{"small letters", "qwerpla0", false},
		{"a digit among the first four", "QW3RPLA0", false},
		{"a digit in the country", "QWERP1A0", false},
		{"seven characters", "QWERPLA", false},
		{"nine characters", "QWERPLA0X", false},
		{"ten characters", "QWERPLA0XX", false},
		{"twelve characters", "QWERPLA0XXXX", false},
		{"a space after the country", "QWERPL A0", false},
		{"punctuation in the branch", "QWERPLA0X-X", false},
		{"nothing", "", false},
		{"a letter of another width", "ＱWERPLA0", false},
	} {
		verdict := (intl.BIC{}).Validate(each.value)
		if verdict.Valid != each.valid {
			t.Errorf("%s: %q is valid=%v, where it should be %v (%s)",
				each.why, each.value, verdict.Valid, each.valid, verdict.Reason)
		}
		if !verdict.Valid && verdict.Reason == "" {
			t.Errorf("%s: %q was refused without a reason", each.why, each.value)
		}
		if oracleSays := len(oracle.CheckBIC(each.value)) == 0; oracleSays != each.valid {
			t.Errorf("%s: the independent validator calls %q valid=%v, where it should be %v",
				each.why, each.value, oracleSays, each.valid)
		}
	}
}

// A country that is not two capital letters has nowhere to put the bank, and
// the generator says so rather than writing a value the validator refuses.
func TestABICIsRefusedWithoutACountryOfTwoCapitals(t *testing.T) {
	for _, country := range []string{"", "P", "pl", "POL", "P1", "PŁ"} {
		_, err := (intl.BIC{Country: country}).Generate(provider.Request{
			Source: seed.New("bic"),
			At:     seed.Coordinate{Entity: "bank", Row: 0, Field: "bic", Purpose: "value"},
		})
		if err == nil {
			t.Errorf("the country %q was accepted", country)
		}
	}
}

// The two validators agree on every string, including the ones nobody thought
// of. The oracle builds a regular expression from SWIFT's notation and the
// provider walks the characters, so a disagreement is a place one of them
// misreads the pattern.
func FuzzBICValidateAgreesWithTheIndependentValidator(f *testing.F) {
	for _, value := range []string{
		"", "QWERPLA0", "QWERPLA0XXX", "qwerpla0", "QWERPLA", "QWERPLA0X", "QWERPL A0",
		"QWERPLA0\n", "ＱWERPLA0", "QWERPLA0XXXX", "1234PLA0", "\x00\x00\x00\x00\x00\x00\x00\x00",
	} {
		f.Add(value)
	}
	f.Fuzz(func(t *testing.T, value string) {
		ours := (intl.BIC{}).Validate(value)
		theirs := oracle.CheckBIC(value)
		if ours.Valid != (len(theirs) == 0) {
			t.Fatalf("the two validators disagree about %q: ours says valid=%v (%s), "+
				"the independent one says %v", value, ours.Valid, ours.Reason, theirs)
		}
		if !ours.Valid && ours.Reason == "" {
			t.Fatalf("%q was refused without a reason", value)
		}
		// Asked of every string, because the claim of a test address must never
		// be made about something that is not a BIC.
		if (intl.BIC{}).InTestForm(value) && !ours.Valid {
			t.Fatalf("%q was called a test address and is not a BIC", value)
		}
	})
}
