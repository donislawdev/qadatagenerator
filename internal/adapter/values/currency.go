package values

import (
	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/intl"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
)

// currencyEntries are the ISO 4217 codes of the currencies in circulation,
// read once from the provider, which says where they come from and under what
// right they are here.
var currencyEntries = intl.Currency{}.Codes()

// currencies names the codes a currency is drawn from.
//
// The same in every locale and drawn evenly (DEC-363), so a dataset in pl-PL
// gets PLN no more often than JPY. Drawing them as a word list is drawn is
// what lets a unique column count them and a limit on length refuse a field
// too short for three letters before a row is written.
func currencies(Source, generate.Request) (listing, error) {
	return listing{entries: currencyEntries, list: "the ISO 4217 currency codes", key: Currency,
		everywhere: true}, nil
}
