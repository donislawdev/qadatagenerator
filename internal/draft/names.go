package draft

import (
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/infer"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
)

// The names of properties this package proposes a value by, written the way
// infer.Folded writes them: small letters and nothing between the words.
//
// # Why these words and no others
//
// A name is only a proposal here, and a wrong one costs a value that reads
// oddly, because every value is tried against the description first. So the
// list can be wider than the one the columns of a file are read by, where a
// wrong guess changes what a manifest promises. It still leaves out the words
// that mean two things in bodies of different services: name, title, code,
// number and type. Those get plain text.
//
// English and Polish, because those are the languages of the data this build
// makes. The parts of a person's name and of a card come from infer, which
// already has them.
var named = proposals(map[string]string{
	values.Gender:      "gender sex plec p\U00000142e\U00000107",
	values.BirthDate:   "birthdate dateofbirth dob birthday dataurodzenia",
	values.Email:       "email emailaddress mail useremail contactemail customeremail adresemail",
	values.Password:    "password passwd pwd newpassword currentpassword haslo has\U00000142o",
	values.City:        "city town cityname miasto miejscowosc miejscowo\U0000015b\U00000107",
	values.Region:      "region state province stateprovince wojewodztwo wojew\U000000F3dztwo",
	values.PostalCode:  "postalcode postcode zip zipcode postalorzipcode kodpocztowy",
	values.CountryCode: "country countrycode countryiso kraj kodkraju",
	values.Currency:    "currency currencycode waluta kodwaluty",
	values.Pesel:       "pesel peselnumber nrpesel",
	values.Nip:         "nip nipnumber vatnumber vatid nrnip",
	values.Regon:       "regon regonnumber",
	values.Krs:         "krs krsnumber",
	values.PLIDCard:    "idcardnumber idcard numerdowodu nrdowodu",
	values.SSN:         "ssn socialsecuritynumber",
	values.IBAN:        "iban ibannumber",
	values.BIC:         "bic swift swiftcode biccode",
	values.ABA:         "aba routingnumber abaroutingnumber",
	values.Card:        "card cardnumber creditcard creditcardnumber debitcardnumber pan numerkarty nrkarty",
	values.ISBN:        "isbn isbn13",
	values.EAN:         "ean ean13 gtin gtin13 barcode kodkreskowy",
	values.IMEI:        "imei imeinumber",
	values.VIN:         "vin vinnumber",
	values.SKU:         "sku productcode itemcode articlenumber",
	values.UUID:        "uuid guid",
	values.Date:        "date startdate enddate duedate orderdate deliverydate issuedate",
	values.DateTime:    "datetime timestamp createdat updatedat occurredat startsat endsat",
	values.Time:        "time starttime endtime openingtime closingtime godzina",
})

func proposals(words map[string]string) map[string]string {
	all := map[string]string{}
	for generator, names := range words {
		for name := range strings.FieldsSeq(names) {
			all[name] = generator
		}
	}
	return all
}

// spelled are the patterns proposed by a name or a format no generator covers.
//
// Every address here is one set aside for examples, so nothing written by it
// can reach a real host: example.com for names (RFC 2606), 192.0.2.0/24 and
// 2001:db8::/32 for numbers (RFC 5737 and RFC 3849). The telephone numbers are
// the hundred set aside for fiction in the United States.
var spelled = proposals(map[string]string{
	telephone:                      "phone phonenumber telephone telephonenumber mobile mobilephone mobilenumber cellphone tel fax telefon numertelefonu nrtelefonu komorka",
	"https://example.com/????????": "url uri iri website websiteurl homepage link imageurl photourl avatarurl callbackurl redirecturl urireference",
	"????????.example.com":         "hostname host domain domainname idnhostname",
	"192.0.2.#":                    "ip ipaddress ipv4 clientip",
	"2001:db8::####":               "ipv6 ipv6address",
	"user_######":                  "username login loginname userlogin nickname nick",
	"####%Sample%Street":           "street streetaddress streetname address address1 addressline1 line1 ulica adres", //nolint:misspell // adres is the Polish word
	"Sample%Company%####":          "company companyname organization organisation employer firma nazwafirmy",
})

// telephone is a number between 202-555-0100 and 202-555-0199.
const telephone = "202-555-01##"

// telephonesAbroad are numbers of the same hundred, the way most interfaces
// store one. They are written out because a pattern may not begin with a plus:
// a spreadsheet would read the value as a formula.
var telephonesAbroad = []string{"+12025550101", "+12025550112", "+12025550123", "+12025550134", "+12025550145",
	"+12025550156", "+12025550167", "+12025550178", "+12025550189", "+12025550190"}

// isTelephone reports a name this package proposes a telephone number for.
func isTelephone(name string) bool {
	return spelled[infer.Folded(lastOf(name))] == telephone
}

// lastOf is the last word of the name of a field, city of address.city.
func lastOf(name string) string { return name[strings.LastIndex(name, ".")+1:] }

// spaced puts the spaces back that the lists above are cut at.
func spaced(pattern string) string { return strings.ReplaceAll(pattern, "%", " ") }

// byName is what the name of a property proposes, best first. The object it
// stands in is part of the name when the two together are one that is known:
// number in card is a card number, and number alone says nothing.
func (m *maker) byName(name string, asked rules) []recipe.Field {
	parts := strings.Split(name, ".")
	last := parts[len(parts)-1]
	var found []recipe.Field
	if len(parts) > 1 {
		found = append(found, m.proposed(parts[len(parts)-2]+last)...)
	}
	found = append(found, m.proposed(last)...)
	if isTelephone(name) {
		found = append(found, chosen(telephonesAbroad, asked)...)
	}
	return found
}

func (m *maker) proposed(name string) []recipe.Field {
	folded := infer.Folded(name)
	if part, person := infer.NamePartOf(name); person {
		if part == recipe.Surname {
			return []recipe.Field{{Generator: values.LastName}}
		}
		return []recipe.Field{{Generator: values.FirstName}}
	}
	// The word for the expiry date of a card is also one for a product, so only
	// a name that says card is read.
	if part, card := infer.CardPartOf(name); card && (part == recipe.CardSecurityCode || strings.Contains(folded, "card")) {
		if part == recipe.CardSecurityCode {
			return []recipe.Field{{Generator: values.CardCVC}}
		}
		return []recipe.Field{{Generator: values.CardExpiry}}
	}
	if generator, known := named[folded]; known {
		return m.withForms(generator)
	}
	if pattern, known := spelled[folded]; known {
		return []recipe.Field{patterned(spaced(pattern))}
	}
	return nil
}

// withForms is a generator, written the way an API expects it where that is not
// the way it writes a value on its own.
func (m *maker) withForms(generator string) []recipe.Field {
	alone := recipe.Field{Generator: generator}
	switch generator {
	case values.DateTime:
		return []recipe.Field{momentField}
	case values.PostalCode:
		// The lists of towns do not have the codes of every country, and the
		// shape alone is enough for a form.
		if strings.HasPrefix(m.locale, "pl") {
			return []recipe.Field{alone, patterned("##-###")}
		}
		return []recipe.Field{alone, patterned("#####")}
	case values.Time:
		return []recipe.Field{alone, withSetting(values.Time, values.SettingTimeFormat, "HH:mm:ss'Z'")}
	}
	return []recipe.Field{alone}
}

// momentField is a moment as every API writes one: 2026-12-25T10:00:00Z.
var momentField = withSetting(values.DateTime, values.SettingDateTimeFormat, "YYYY-MM-DDTHH:mm:ssZ")

func withSetting(generator, name, value string) recipe.Field {
	return recipe.Field{Generator: generator, Parameters: []recipe.Parameter{{Name: name, Value: value, Text: true}}}
}

// patterned is text written by a pattern.
func patterned(pattern string) recipe.Field {
	return withSetting(values.SKU, values.SettingPattern, pattern)
}
