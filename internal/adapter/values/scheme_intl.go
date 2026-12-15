package values

import "github.com/donislawdev/qadatagenerator/internal/adapter/provider/intl"

// The kinds behind a scheme of no one country.
const (
	IBAN = "iban"
	BIC  = "bic"
	VIN  = "vin"
	EAN  = "ean"
	IMEI = "imei"
	ISBN = "isbn"
	Card = "card"
	UUID = "uuid"
)

// internationalSchemes are the kinds whose provider is in the package intl.
var internationalSchemes = map[string]generator{
	IBAN: {produce: fromProvider(intl.IBAN{}), behind: intl.IBAN{}, fieldType: TypeIdentifier},
	// The bank is placed in the country of the locale (Source.bic), so the
	// scheme behind it carries no country and answers for every one.
	BIC:  {produce: Source.bic, behind: intl.BIC{}, byLocale: true, fieldType: TypeIdentifier},
	VIN:  {produce: fromProvider(intl.VIN{}), behind: intl.VIN{}, fieldType: TypeIdentifier},
	EAN:  {produce: fromProvider(intl.EAN{}), behind: intl.EAN{}, fieldType: TypeIdentifier},
	IMEI: {produce: fromProvider(intl.IMEI{}), behind: intl.IMEI{}, fieldType: TypeIdentifier},
	ISBN: {produce: fromProvider(intl.ISBN{}), behind: intl.ISBN{}, fieldType: TypeIdentifier},
	// The one scheme drawn from a list rather than computed, so it names its
	// entries as a word list does and a unique column can count them.
	Card: {entries: cardNumbers, behind: intl.Card{}, fieldType: TypeIdentifier},
	UUID: {produce: fromProvider(intl.UUID{}), behind: intl.UUID{}, fieldType: TypeIdentifier},
}
