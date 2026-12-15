package values

// The kinds a shop or an invoice holds that are not a person, a place or an
// account.
const (
	Currency = "currency"
	SKU      = "sku"
)

// commerce are the kinds on the shelf TopicCommerce.
var commerce = map[string]generator{
	// A list held in this build rather than a word list of a locale, drawn
	// evenly in every locale (currency.go). A string and not an enum, for the
	// reason gender is one: the set lives in this build, not on the field of
	// a recipe.
	Currency: {entries: currencies, fieldType: TypeString},
	// Drawn from a pattern the recipe or the command line may give, and from
	// the default one when neither does (sku.go). A string rather than an
	// identifier, because no scheme stands behind it and there is no check
	// digit for damage to break.
	SKU: {produce: Source.sku, fieldType: TypeString, settings: []setting{skuPattern}},
}
