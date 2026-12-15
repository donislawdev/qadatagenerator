package values

import "github.com/donislawdev/qadatagenerator/internal/app/generate"

// currencyCodes are the alphabetic codes of ISO 4217 for the currencies in
// circulation, as List One, published by SIX as the maintenance agency of the
// standard, gives them on 2026-09-17 (read on 2026-12-08).
//
// # Which codes, and why
//
// List One carries 178 distinct codes and these are the 155 of currencies.
// Left out are the ten List One marks as funds, such as CLF, and the thirteen
// it gives no minor unit: precious metals, bond market units, the special
// drawing right, XTS, which the standard keeps for testing, and XXX, which
// means no currency. None of them is money a person pays a bill with.
//
// # What is copied, and under what right
//
// The codes and nothing else. ISO allows free use of its currency codes, and
// the terms of the SIX website forbid reproducing its texts, so no name of a
// currency or a country, no numeric code and nothing of the layout of the
// file is here (DEC-363 step 3).
//
// # When this goes stale
//
// The standard is amended when a country changes its currency, and List One
// carries the date of its latest amendment. A code added or withdrawn after
// the date above is not reflected here until the list is read again. The rows
// are sixteen codes each, in the order of the alphabet, so that the list can
// be compared with a fresh reading by eye as well as by a script.
var currencyCodes = []string{
	"AED", "AFN", "ALL", "AMD", "AOA", "ARS", "AUD", "AWG", "AZN", "BAM", "BBD", "BDT", "BHD", "BIF", "BMD", "BND",
	"BOB", "BRL", "BSD", "BTN", "BWP", "BYN", "BZD", "CAD", "CDF", "CHF", "CLP", "CNY", "COP", "CRC", "CUP", "CVE",
	"CZK", "DJF", "DKK", "DOP", "DZD", "EGP", "ERN", "ETB", "EUR", "FJD", "FKP", "GBP", "GEL", "GHS", "GIP", "GMD",
	"GNF", "GTQ", "GYD", "HKD", "HNL", "HTG", "HUF", "IDR", "ILS", "INR", "IQD", "IRR", "ISK", "JMD", "JOD", "JPY",
	"KES", "KGS", "KHR", "KMF", "KPW", "KRW", "KWD", "KYD", "KZT", "LAK", "LBP", "LKR", "LRD", "LSL", "LYD", "MAD",
	"MDL", "MGA", "MKD", "MMK", "MNT", "MOP", "MRU", "MUR", "MVR", "MWK", "MXN", "MYR", "MZN", "NAD", "NGN", "NIO",
	"NOK", "NPR", "NZD", "OMR", "PAB", "PEN", "PGK", "PHP", "PKR", "PLN", "PYG", "QAR", "RON", "RSD", "RUB", "RWF",
	"SAR", "SBD", "SCR", "SDG", "SEK", "SGD", "SHP", "SLE", "SOS", "SRD", "SSP", "STN", "SVC", "SYP", "SZL", "THB",
	"TJS", "TMT", "TND", "TOP", "TRY", "TTD", "TWD", "TZS", "UAH", "UGX", "USD", "UYU", "UZS", "VED", "VES", "VND",
	"VUV", "WST", "XAF", "XCD", "XCG", "XOF", "XPF", "YER", "ZAR", "ZMW", "ZWG",
}

// currencies names the codes a currency is drawn from.
//
// The same in every locale and drawn evenly (DEC-363), so a dataset in pl-PL
// gets PLN no more often than JPY. Drawing them as a word list is drawn is
// what lets a unique column count them and a limit on length refuse a field
// too short for three letters before a row is written.
func currencies(Source, generate.Request) (listing, error) {
	return listing{entries: currencyCodes, list: "the ISO 4217 currency codes", key: Currency,
		everywhere: true}, nil
}
