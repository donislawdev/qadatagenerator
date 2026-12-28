package infer

import (
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
)

// cardHeaders maps a header, as Folded writes it, onto what the column
// under it holds about a payment card.
//
// # Why these are read, and only beside a column of card numbers
//
// Three digits prove nothing and neither does 03/31, so the values cannot
// answer, and the header is read for the reason written at namedHeaders. These
// words are weaker than the ones for names, though: a product has an expiry
// date, and a share has a security code. A column of card numbers in the same
// file settles which is meant, and that column is known by its check digits
// rather than by its header. Without one, or with two, these headers are text
// (cardPartsBeside).
//
// English and Polish, as there, and the Polish words with and without their
// diacritics.
var cardHeaders = map[string]recipe.CardPart{
	"cvc":                                 recipe.CardSecurityCode,
	"cvv":                                 recipe.CardSecurityCode,
	"cvc2":                                recipe.CardSecurityCode,
	"cvv2":                                recipe.CardSecurityCode,
	"cvccode":                             recipe.CardSecurityCode,
	"cvvcode":                             recipe.CardSecurityCode,
	"cardcvc":                             recipe.CardSecurityCode,
	"cardcvv":                             recipe.CardSecurityCode,
	"securitycode":                        recipe.CardSecurityCode,
	"cardsecuritycode":                    recipe.CardSecurityCode,
	"kodcvc":                              recipe.CardSecurityCode,
	"kodcvv":                              recipe.CardSecurityCode,
	"kodzabezpieczajacy":                  recipe.CardSecurityCode,
	"kodzabezpieczaj\U00000105cy":         recipe.CardSecurityCode,
	"expiry":                              recipe.CardExpiryDate,
	"expirydate":                          recipe.CardExpiryDate,
	"expiration":                          recipe.CardExpiryDate,
	"expirationdate":                      recipe.CardExpiryDate,
	"expdate":                             recipe.CardExpiryDate,
	"cardexpiry":                          recipe.CardExpiryDate,
	"cardexpirydate":                      recipe.CardExpiryDate,
	"cardexpiration":                      recipe.CardExpiryDate,
	"cardexpirationdate":                  recipe.CardExpiryDate,
	"validthru":                           recipe.CardExpiryDate,
	"goodthru":                            recipe.CardExpiryDate,
	"datawaznosci":                        recipe.CardExpiryDate,
	"datawa\U0000017cno\U0000015bci":      recipe.CardExpiryDate,
	"datawaznoscikarty":                   recipe.CardExpiryDate,
	"datawa\U0000017cno\U0000015bcikarty": recipe.CardExpiryDate,
}

// CardPartOf returns what a header says its column holds about a payment card,
// and false when the header is not one this build reads. The words are weak on
// their own, so a caller asks this only beside a card number.
func CardPartOf(header string) (recipe.CardPart, bool) {
	part, named := cardHeaders[Folded(header)]
	return part, named
}

// cardPartsBeside marks the columns that hold the security code or the expiry
// date of a card, in a file with exactly one column of card numbers.
//
// The column of card numbers is told by what its scheme can answer
// (provider.SecurityCoded) rather than by its name, so nothing here names a
// scheme. With two such columns nothing says whose code it is.
func (s *Schema) cardPartsBeside(carriers map[string]provider.Provider) {
	number := ""
	for _, field := range s.fields {
		if _, coded := carriers[field.Scheme].(provider.SecurityCoded); !coded {
			continue
		}
		if number != "" {
			return
		}
		number = field.Name
	}
	if number == "" {
		return
	}
	for at := range s.fields {
		part, named := CardPartOf(s.fields[at].Name)
		if !named || s.fields[at].Scheme != "" {
			continue
		}
		s.fields[at].CardPart, s.fields[at].CardIn = part, number
		s.findings[at].Basis += cardBasis(part, number)
	}
}

// cardBasis is what a column's basis adds when its header names a part of the
// card in the same row.
func cardBasis(part recipe.CardPart, number string) string {
	held := "security codes"
	if part == recipe.CardExpiryDate {
		held = "expiry dates"
	}
	return ", and its header is one this build reads as naming the " + held + " of the cards in the column " + number
}
