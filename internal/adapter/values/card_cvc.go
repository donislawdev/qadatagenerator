package values

import (
	"fmt"
	"strconv"

	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/intl"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// The security code printed on a payment card, which a payment form asks for
// beside the number (DEC-380).
//
// # Whose code it is
//
// The card in the same row, when the recipe has a column of the card generator
// beside it: the two bind by themselves, as a bcrypt hash binds to the password
// of its row, so an American Express number stands beside a code of four digits
// and any other number beside one of three. A row whose card is blank and a
// table with no card follow the setting brand instead, and with no brand the
// code has three digits, which is what every brand but one has.
//
// 🔴 The card wins over the setting, because a code of the wrong length for the
// card beside it is damage, and damage is ordered through the corruption policy
// rather than reached by two settings that disagree.
//
// # What a drawn code is not
//
// It is not the code of the test card beside it. Stripe and Checkout.com say
// any code of the right length works with their test cards, and Adyen gives one
// fixed code with its own (read on 2026-12-16), so a form that talks to Adyen
// can refuse these.
//
// Every code is text, and one in ten begins with a nought, which an import that
// reads the column as a number loses.

// cardCVCDigits is how many digits the code has: those of the card in the row,
// or of the brand the request names when the row has no card.
func cardCVCDigits(req generate.Request) (int, error) {
	brand, err := cardBrand.valueIn(req)
	if err != nil {
		return 0, err
	}
	card := intl.Card{}
	number, _ := req.Agrees.Value(provider.RoleCardNumber)
	if number == "" && brand != anyBrand {
		number = card.PublishedOf(brand)[0]
	}
	return card.SecurityCodeDigits(number), nil
}

// cardCVC draws one code.
func (s Source) cardCVC(req generate.Request) (string, error) {
	digits, err := cardCVCDigits(req)
	if err != nil {
		return "", err
	}
	if err := cardCVCFits(req, digits); err != nil {
		return "", err
	}
	return cardCVCWritten(s.seed.IntN(req.At, power(digits)), digits), nil
}

// cardCVCWritten writes a code with the noughts it begins with.
func cardCVCWritten(code int64, digits int) string {
	return fmt.Sprintf("%0*d", digits, code)
}

// cardCVCFits refuses a field shorter than the code. A shorter code is another
// kind of value, the one a payment form is supposed to refuse.
func cardCVCFits(req generate.Request, digits int) error {
	if !req.HasMaxLength || req.MaxLength >= digits {
		return nil
	}
	code, instead := "a card security code", ""
	if digits > (intl.Card{}).SecurityCodeDigits("") {
		code, instead = "the security code of an American Express card", ", or choose another brand of card"
	}
	return fault.New(fault.Config, fmt.Sprintf("%s has %d digits, and %s accepts %d",
		code, digits, req.At.Field, req.MaxLength)).
		DoInstead("raise max_length to " + strconv.Itoa(digits) + " or more" + instead)
}

// cardCVCDomain is every code of the length the row or the setting asks for, so
// a unique column knows how many there are.
func cardCVCDomain(req generate.Request) (generate.Domain, bool) {
	digits, err := cardCVCDigits(req)
	if err != nil {
		return generate.Domain{}, false
	}
	key := CardCVC + " " + strconv.Itoa(digits)
	if cardCVCFits(req, digits) != nil {
		return generate.Domain{Key: key}, true
	}
	return generate.Domain{Key: key, Size: power(digits), At: func(index int64) string {
		return cardCVCWritten(index, digits)
	}}, true
}
