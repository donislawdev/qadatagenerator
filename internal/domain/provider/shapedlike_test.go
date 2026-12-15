package provider_test

import (
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
)

// ShapedLike answers whether a value has the form of a mask whatever it holds
// in the varying places. The cases a reading that answered yes to everything
// would pass are the ones that matter: the wrong length, and a literal missing
// or moved.
func TestAValueShapedLikeAMaskHasItsLengthAndItsLiterals(t *testing.T) {
	digit := string(provider.MaskDigit)
	letter := string(provider.MaskLetter)
	for _, each := range []struct {
		why, mask, value string
		shaped           bool
	}{
		{"digits where digits belong", digit + digit + digit, "123", true},
		{"a letter where a digit belongs is still the form", digit + digit + digit, "12O", true},
		{"a digit where a letter belongs is still the form", letter + letter, "A1", true},
		{"two slips are another form", digit + digit + digit, "1OO", false},
		{"a word is not the form of digits", digit + digit + digit + digit + digit, "hello", false},
		{"digits are not the form of a series and a number", letter + letter + letter + digit + digit + digit,
			"123456", false},
		{"punctuation in a varying place is another form", letter + letter, "A-", false},
		{"dashes where a form writes none", digit + digit + digit + digit + digit, "12-45", false},
		{"too short", digit + digit + digit, "12", false},
		{"too long", digit + digit + digit, "1234", false},
		{"the literal where the mask writes it", digit + "-" + digit, "1-2", true},
		{"the literal missing", digit + "-" + digit, "102", false},
		{"a fixed country that is another one", "PL" + digit, "DE1", false},
		{"nothing against nothing", "", "", true},
	} {
		if got := provider.ShapedLike(each.mask, each.value); got != each.shaped {
			t.Errorf("%s: mask %q against %q answered %v, where it has to answer %v",
				each.why, each.mask, each.value, got, each.shaped)
		}
	}
}
