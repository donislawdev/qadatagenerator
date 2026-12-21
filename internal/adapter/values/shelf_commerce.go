package values

import "github.com/donislawdev/qadatagenerator/internal/domain/provider"

// The kinds a shop or an invoice holds that are not a person, a place or an
// account. A currency is one too, and it stands with the schemes of no
// country instead, because a standard stands behind it (scheme_intl.go).
const (
	SKU        = "sku"
	CardCVC    = "card_cvc"
	CardExpiry = "card_expiry"
)

// commerce are the kinds on the shelf TopicCommerce.
var commerce = map[string]generator{
	// Drawn from a pattern the recipe or the command line may give, and from
	// the default one when neither does (sku.go). A string rather than an
	// identifier, because no scheme stands behind it and there is no check
	// digit for damage to break.
	SKU: {produce: Source.sku, fieldType: TypeString, settings: []setting{skuPattern}},
	// As many digits as the card of the row asks for, or the brand of the
	// setting when the row has none (card_cvc.go). A string, so that the
	// noughts it may begin with stay, and because nothing in the code itself
	// can be wrong: only its length can, against the card beside it.
	CardCVC: {produce: Source.cardCVC, reads: everywhere(provider.RoleCardNumber), fieldType: TypeString,
		settings: []setting{cardBrand}},
	// A month and a year from a range the recipe can move, never from today
	// (card_expiry.go). A string rather than a date, because it names no day.
	CardExpiry: {produce: Source.cardExpiry, fieldType: TypeString,
		settings: []setting{expiryFirstYear, expiryLastYear, expiryYearDigits}, together: &expiryYearsJoined},
}
