package infer_test

import (
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/infer"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
)

// fieldNamed is what the engine is told about one column of a read file.
func fieldNamed(t *testing.T, shape infer.Schema, name string) recipe.FieldInfo {
	t.Helper()
	for _, field := range shape.FieldsOf("records") {
		if field.Name == name {
			return field
		}
	}
	t.Fatalf("the file came out with no column %q", name)
	return recipe.FieldInfo{}
}

// besideCards is a file with one column under a header and as many columns of
// card numbers as it is given names for.
func besideCards(t *testing.T, header string, cards ...string) infer.Schema {
	t.Helper()
	samples := []dataset.Sample{sampleOf(header, []string{"123", "456", "789"})}
	for _, card := range cards {
		samples = append(samples, sampleOf(card, produced(t, values.Card, 20)))
	}
	return shapeOf(t, tableOf(append([]string{header}, cards...)...), samples, schemes())
}

// 🔴 A common header for the security code or the expiry date marks its column,
// names the column of the cards it belongs to, and no other header does.
//
// The ones that must not match are the point as much as the ones that must. A
// product expires and a security code opens a door, so a word that is common
// for something else is left as text.
func TestAHeaderNamingAPartOfACardMarksItsColumnBesideTheCards(t *testing.T) {
	for header, want := range map[string]recipe.CardPart{
		"cvc":                                   recipe.CardSecurityCode,
		"CVV":                                   recipe.CardSecurityCode,
		"CVV2":                                  recipe.CardSecurityCode,
		"card_cvc":                              recipe.CardSecurityCode,
		"Security Code":                         recipe.CardSecurityCode,
		"kod CVC":                               recipe.CardSecurityCode,
		"Kod zabezpieczaj\U00000105cy":          recipe.CardSecurityCode,
		"expiry":                                recipe.CardExpiryDate,
		"expiry_date":                           recipe.CardExpiryDate,
		"Expiration Date":                       recipe.CardExpiryDate,
		"card_expiry":                           recipe.CardExpiryDate,
		"VALID THRU":                            recipe.CardExpiryDate,
		"data_waznosci":                         recipe.CardExpiryDate,
		"Data wa\U0000017cno\U0000015bci":       recipe.CardExpiryDate,
		"DATA WA\U0000017bNO\U0000015aCI KARTY": recipe.CardExpiryDate,
		"code":                                  "",
		"date":                                  "",
		"cid":                                   "",
		"cvc_result":                            "",
		"expiry_date_2":                         "",
	} {
		field := fieldNamed(t, besideCards(t, header, "pan"), header)
		beside := ""
		if want != "" {
			beside = "pan"
		}
		if field.CardPart != want || field.CardIn != beside {
			t.Errorf("the header %+q was read as holding %q of the cards in %q, want %q and %q",
				header, field.CardPart, field.CardIn, want, beside)
		}
	}
}

// Without a column of card numbers the same words are about something else, and
// with two of them nothing says whose code it is.
func TestAPartOfACardIsReadOnlyBesideOneColumnOfCards(t *testing.T) {
	for _, cards := range [][]string{nil, {"first_card", "second_card"}} {
		for _, header := range []string{"cvc", "expiry_date"} {
			shape := besideCards(t, header, cards...)
			if field := fieldNamed(t, shape, header); field.CardPart != "" || field.CardIn != "" {
				t.Errorf("%s beside %d columns of cards was read as holding %q", header, len(cards), field.CardPart)
			}
			if basis := findingFor(t, shape, header).Basis; strings.Contains(basis, headerReading) {
				t.Errorf("the basis of %s speaks of its header: %s", header, basis)
			}
		}
	}
}

// The reading reaches the reader of the manifest, who has to see that it rests
// on the header and which column it was tied to.
func TestTheBasisSaysThePartOfACardWasReadOffTheHeader(t *testing.T) {
	for header, held := range map[string]string{"cvc": "security codes", "expiry": "expiry dates"} {
		basis := findingFor(t, besideCards(t, header, "pan"), header).Basis
		if !strings.Contains(basis, headerReading) ||
			!strings.HasSuffix(basis, "naming the "+held+" of the cards in the column pan") {
			t.Errorf("the basis of %s does not say what was read and off what: %s", header, basis)
		}
	}
}

// A check digit is a proof and a header is a statement, so a column of card
// numbers stays one even when somebody heads it with the name of its code.
func TestAColumnOfCardNumbersIsNotTakenForItsCode(t *testing.T) {
	shape := shapeOf(t, tableOf("cvc"), []dataset.Sample{sampleOf("cvc", produced(t, values.Card, 20))}, schemes())
	if field := fieldNamed(t, shape, "cvc"); field.Scheme != "card" || field.CardPart != "" {
		t.Errorf("a column of card numbers headed cvc came out as scheme %q holding %q", field.Scheme, field.CardPart)
	}
}
