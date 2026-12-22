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

	Currency    = "currency"
	CountryCode = "country_code"
)

// internationalSchemes are the kinds whose provider is in the package intl.
var internationalSchemes = map[string]generator{
	IBAN: {produce: fromProvider(intl.IBAN{}), behind: intl.IBAN{}, fieldType: TypeIdentifier},
	// The bank is placed in the country of the locale (Source.bic), so the
	// scheme behind it carries no country and answers for every one.
	BIC: {produce: Source.bic, behind: intl.BIC{}, needs: bankCountry, byLocale: true,
		fieldType: TypeIdentifier},
	VIN:  {produce: fromProvider(intl.VIN{}), behind: intl.VIN{}, fieldType: TypeIdentifier},
	EAN:  {produce: fromProvider(intl.EAN{}), behind: intl.EAN{}, fieldType: TypeIdentifier},
	IMEI: {produce: fromProvider(intl.IMEI{}), behind: intl.IMEI{}, fieldType: TypeIdentifier},
	ISBN: {produce: fromProvider(intl.ISBN{}), behind: intl.ISBN{}, fieldType: TypeIdentifier},
	// The one scheme drawn from a list rather than computed, so it names its
	// entries as a word list does and a unique column can count them. The
	// brand and the grouping choose among that list (card.go).
	Card: {entries: cardNumbers, behind: intl.Card{}, fieldType: TypeIdentifier,
		settings: []setting{cardBrand, cardGrouping}},
	UUID: {produce: fromProvider(intl.UUID{}), behind: intl.UUID{}, fieldType: TypeIdentifier},
	// Drawn from a list like the card, and the one scheme whose column is text
	// rather than an identifier (DEC-375). A code of three letters is damaged
	// the way any short text is, left empty, made too long, written with
	// characters it should not hold, and the scheme adds the one damage only it
	// can make: a code no currency is ever given. As an identifier it would
	// lose the first three to gain the fourth.
	Currency: {entries: currencies, behind: intl.Currency{}, fieldType: TypeString},
	// Text for the same reasons, written in the form the setting names
	// (country.go).
	CountryCode: {entries: countries, behind: intl.Country{}, fieldType: TypeString,
		settings: []setting{codeFormat}},
}
