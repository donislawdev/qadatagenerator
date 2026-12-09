package values

import (
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// rowsATestFormIsCheckedOn is how many values each such scheme is asked for in
// each locale. The claim is about every value, so a sample this size is a net
// for a draw that escapes the form now and then, not a proof that none can.
const rowsATestFormIsCheckedOn = 500

// TestEveryValueOfATestFormSchemeIsATestValue holds a scheme to its word where
// the word reaches a person: the panel tells them every value is a test value,
// and this draws the values the way a recipe and the quick mode draw them, in
// every locale, rather than from the provider on its own.
//
// # Why here and not beside the provider
//
// The provider's own test asks the provider. A generator in this register that
// wrapped the scheme in something else, or placed it in a country by a path of
// its own as the BIC does, would pass that test and write live values here.
//
// 🔴 It walks the register rather than a list written here, so the next scheme
// to declare a test form is held to it on the day it declares one.
func TestEveryValueOfATestFormSchemeIsATestValue(t *testing.T) {
	checked := 0
	for _, locale := range theLocalesValuesComeIn {
		source := New(locale, "")
		for _, generator := range source.Names() {
			scheme, behind := source.ProviderOf(generator)
			if !behind {
				continue
			}
			numbering, carried := source.ProviderNamed(scheme)
			if !carried {
				continue
			}
			testForm, saysSo := numbering.(provider.TestForm)
			if !saysSo {
				continue
			}
			for row := int64(0); row < rowsATestFormIsCheckedOn; row++ {
				at := seed.Coordinate{Entity: "test-form", Row: row, Field: generator, Purpose: "value"}
				value, err := source.Produce(generate.Request{Generator: generator, At: at})
				if err != nil {
					t.Errorf("%s in %s refused row %d: %v", generator, locale, row, err)
					break
				}
				if !testForm.InTestForm(value) {
					t.Errorf("%s in %s produced %q, which is not a test value, and the window "+
						"tells a person every value of %s is one", generator, locale, value, scheme)
					break
				}
			}
			t.Logf("%s in %s: %d rows drawn and held to the test form of %s", generator, locale, rowsATestFormIsCheckedOn, scheme)
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no scheme in this build declares a test form, so the walk above checked nothing")
	}
}
