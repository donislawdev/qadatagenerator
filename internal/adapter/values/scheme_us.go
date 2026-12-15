package values

import "github.com/donislawdev/qadatagenerator/internal/adapter/provider/us"

// The kinds behind an American scheme.
const (
	PostalCode = "postal_code"
	SSN        = "ssn"
	ABA        = "aba"
)

// americanSchemes are the kinds whose provider is in the package us.
var americanSchemes = map[string]generator{
	PostalCode: {produce: Source.postalCode, behind: us.Postal{}, needs: postalRegister,
		reads: wherePostalCodesFollowPlaces, byLocale: true, fieldType: TypePostalCode},
	SSN: {produce: fromProvider(us.SSN{}), behind: us.SSN{}, fieldType: TypeIdentifier},
	ABA: {produce: fromProvider(us.ABA{}), behind: us.ABA{}, fieldType: TypeIdentifier},
}
