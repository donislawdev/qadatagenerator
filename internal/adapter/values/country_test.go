package values

import (
	"slices"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/intl"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// countryAt is a request for one row of a column of country codes, written in
// a form, or in the default one for an empty form.
func countryAt(row int64, form string) generate.Request {
	req := generate.Request{Generator: CountryCode,
		At: seed.Coordinate{Entity: "address", Row: row, Field: "country", Purpose: "value"}}
	if form != "" {
		req.Settings = []recipe.Parameter{{Name: SettingCodeFormat, Value: form}}
	}
	return req
}

// sameInEveryForm fails when a row written in some form is not the country the
// same row is in two letters.
func sameInEveryForm(t *testing.T, source Source, locale string, row int64, country int) {
	t.Helper()
	scheme := intl.Country{}
	for _, form := range scheme.Forms() {
		value, err := source.Produce(countryAt(row, form))
		if want := scheme.Codes(form)[country]; err != nil || value != want {
			t.Fatalf("%s row %d is %s, and written %s it came out %q with %v, where the code is %s",
				locale, row, scheme.Codes(intl.CountryAlpha2)[country], form, value, err, want)
		}
	}
}

// A row keeps its country whatever form its column is written in, every country
// is reached, and no form given means two letters.
func TestARowKeepsItsCountryInEveryForm(t *testing.T) {
	two := intl.Country{}.Codes(intl.CountryAlpha2)
	rows := int64(40 * len(two))
	for _, locale := range theLocalesValuesComeIn {
		source := New(locale, "country-sweep-2026-12")
		drawn := map[int]bool{}
		for row := int64(0); row < rows; row++ {
			plain, err := source.Produce(countryAt(row, ""))
			if err != nil {
				t.Fatalf("%s row %d: %v", locale, row, err)
			}
			country := slices.Index(two, plain)
			if country < 0 {
				t.Fatalf("%s row %d drew %q, which is on no list of two letter codes", locale, row, plain)
			}
			drawn[country] = true
			sameInEveryForm(t, source, locale, row, country)
		}
		if len(drawn) != len(two) {
			t.Errorf("%s: %d rows reached %d countries of %d", locale, rows, len(drawn), len(two))
		}
	}
}

// A unique column of countries holds as many rows as there are countries, and a
// field too short for the form is refused before a row is written rather than
// given a code cut short.
func TestAColumnOfCountriesKnowsItsSizeAndItsLength(t *testing.T) {
	for form, length := range map[string]int{intl.CountryAlpha2: 2, intl.CountryAlpha3: 3, intl.CountryNumeric: 3} {
		source := New("pl-PL", "country-limit")
		domain, known := source.DomainOf(countryAt(0, form))
		if want := int64(len(intl.Country{}.Codes(form))); !known || domain.Size != want {
			t.Errorf("%s: the domain is %d, known %v, where the list holds %d", form, domain.Size, known, want)
		}
		limited := countryAt(0, form)
		limited.HasMaxLength, limited.Unit = true, string(recipe.Characters)
		limited.MaxLength = length
		if _, err := source.Produce(limited); err != nil {
			t.Errorf("%s: a field of %d characters refused a code: %v", form, length, err)
		}
		limited.MaxLength = length - 1
		if value, err := source.Produce(limited); err == nil {
			t.Errorf("%s: a field of %d characters was given %q", form, length-1, value)
		}
	}
}
