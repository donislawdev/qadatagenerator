package values

// The kinds a shop or an invoice holds that are not a person, a place or an
// account. A currency is one too, and it stands with the schemes of no
// country instead, because a standard stands behind it (scheme_intl.go).
const SKU = "sku"

// commerce are the kinds on the shelf TopicCommerce.
var commerce = map[string]generator{
	// Drawn from a pattern the recipe or the command line may give, and from
	// the default one when neither does (sku.go). A string rather than an
	// identifier, because no scheme stands behind it and there is no check
	// digit for damage to break.
	SKU: {produce: Source.sku, fieldType: TypeString, settings: []setting{skuPattern}},
}
