package values

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// expiryRequest asks for the date of one row with the settings given as name
// and value in turn, and the default for the rest.
func expiryRequest(row int64, settings ...string) generate.Request {
	req := generate.Request{Generator: CardExpiry,
		At: seed.Coordinate{Entity: "payment", Row: row, Field: "expires", Purpose: "value"}}
	for i := 0; i+1 < len(settings); i += 2 {
		req.Settings = append(req.Settings, recipe.Parameter{Name: settings[i], Value: settings[i+1]})
	}
	return req
}

// The promise of the kind: a month from 01 to 12, a year of the range with both
// ends in it, and the year in as many digits as asked for.
func TestAnExpiryDateIsAMonthAndAYearOfTheRange(t *testing.T) {
	source := New("en-US", "for-the-test")
	for _, test := range []struct {
		name     string
		settings []string
		shape    string
		dates    int
	}{
		{"nothing given", nil, `^(0[1-9]|1[0-2])/3[0-9]$`, 120},
		{"four digits", []string{"year_digits", "4"}, `^(0[1-9]|1[0-2])/203[0-9]$`, 120},
		{"two digits said out loud", []string{"year_digits", "2"}, `^(0[1-9]|1[0-2])/3[0-9]$`, 120},
		{"one year", []string{"first_year", "2031", "last_year", "2031"}, `^(0[1-9]|1[0-2])/31$`, 12},
		{"only the first year", []string{"first_year", "2038"}, `^(0[1-9]|1[0-2])/3[89]$`, 24},
		{"only the last year", []string{"last_year", "2031"}, `^(0[1-9]|1[0-2])/3[01]$`, 24},
		{"cards that have expired", []string{"first_year", "2000", "last_year", "2001"}, `^(0[1-9]|1[0-2])/0[01]$`, 24},
		{"the last year there is", []string{"first_year", "2099", "last_year", "2099", "year_digits", "4"},
			`^(0[1-9]|1[0-2])/2099$`, 12},
	} {
		shape, drawn := regexp.MustCompile(test.shape), map[string]bool{}
		for row := range int64(3000) {
			date, err := source.Produce(expiryRequest(row, test.settings...))
			if err != nil {
				t.Fatalf("%s, row %d: %v", test.name, row, err)
			}
			if !shape.MatchString(date) {
				t.Fatalf("%s, row %d: got %q, want %s", test.name, row, date, test.shape)
			}
			drawn[date] = true
		}
		// Every date turns up in three thousand rows, which is what shows that
		// the two ends of the range are in it.
		if len(drawn) != test.dates {
			t.Errorf("%s: three thousand rows hold %d different dates, want %d", test.name, len(drawn), test.dates)
		}
	}
}

// The same seed gives the same dates, and the two ways of writing one are the
// same date. Written out, because a dataset somebody keeps in a repository is
// these values and no others, and because a date counted from today would move
// here without anybody touching the code.
func TestTheExpiryDatesOfASeedStay(t *testing.T) {
	source := New("en-US", "stays")
	var short, long []string
	for row := range int64(4) {
		date, err := source.Produce(expiryRequest(row))
		if err != nil {
			t.Fatal(err)
		}
		short = append(short, date)
		if date, err = source.Produce(expiryRequest(row, SettingYearDigits, "4")); err != nil {
			t.Fatal(err)
		}
		long = append(long, date)
	}
	if want := []string{"04/36", "09/39", "09/31", "03/38"}; !slices.Equal(short, want) {
		t.Errorf("the dates moved: got %q, want %q", short, want)
	}
	for i, date := range short {
		if want := strings.Replace(date, "/", "/20", 1); long[i] != want {
			t.Errorf("row %d is %s in two digits and %s in four", i, date, long[i])
		}
	}
}

// Years in the wrong order, a year outside the bounds, a third way of writing
// the year and a field too short are each refused with what to change, and the
// plan hears it from the domain before a row is written.
func TestAnExpiryDateThatCannotBeDrawnIsRefused(t *testing.T) {
	source := New("en-US", "for-the-test")
	for _, test := range []struct {
		name     string
		req      generate.Request
		sentence string
	}{
		{"years out of order", expiryRequest(0, "first_year", "2035", "last_year", "2031"),
			"first_year is 2035 and last_year is 2031, so there is nothing to draw from"},
		{"a first year after the default last", expiryRequest(0, "first_year", "2045"),
			"first_year is 2045 and last_year is 2039 when it is not given"},
		{"a last year before the default first", expiryRequest(0, "last_year", "2020"),
			"first_year is 2030 when it is not given and last_year is 2020"},
		{"a year of the century before", expiryRequest(0, "first_year", "1999"), "a whole number from 2000 to 2099"},
		{"a year of the century after", expiryRequest(0, "last_year", "2100"), "a whole number from 2000 to 2099"},
		{"three digits", expiryRequest(0, "year_digits", "3"), "takes one of 2, 4"},
		{"five characters in four", limited(expiryRequest(0), 4), "is 5 characters long, and expires accepts 4"},
		{"seven characters in six", limited(expiryRequest(0, "year_digits", "4"), 6),
			"is 7 characters long, and expires accepts 6"},
	} {
		if _, err := source.Produce(test.req); err == nil || !strings.Contains(err.Error(), test.sentence) {
			t.Errorf("%s: got %v, want a refusal saying %q", test.name, err, test.sentence)
		}
		if domain, known := source.DomainOf(test.req); !known || domain.Size != 0 {
			t.Errorf("%s: the domain is %d values, %v, so the plan would not refuse it first",
				test.name, domain.Size, known)
		}
	}
	for _, exactly := range []generate.Request{
		limited(expiryRequest(0), 5), limited(expiryRequest(0, "year_digits", "4"), 7),
	} {
		if _, err := source.Produce(exactly); err != nil {
			t.Errorf("a field as long as the date was refused: %v", err)
		}
	}
}

// A unique column can count its dates: twelve for each year, in the order of
// the calendar, each written as the draw writes it, under a name of its own for
// each range and each way of writing.
func TestTheDomainOfAnExpiryDateIsEveryMonthOfTheRange(t *testing.T) {
	source := New("en-US", "for-the-test")
	keys := map[string]bool{}
	for _, test := range []struct {
		settings    []string
		size        int64
		first, last string
	}{
		{nil, 120, "01/30", "12/39"},
		{[]string{"year_digits", "4"}, 120, "01/2030", "12/2039"},
		{[]string{"first_year", "2031", "last_year", "2032"}, 24, "01/31", "12/32"},
	} {
		domain, known := source.DomainOf(expiryRequest(0, test.settings...))
		if !known || domain.Size != test.size {
			t.Fatalf("with %v the domain is %d, %v, want %d", test.settings, domain.Size, known, test.size)
		}
		if first, last := domain.At(0), domain.At(domain.Size-1); first != test.first || last != test.last {
			t.Errorf("with %v the dates run from %q to %q, want %q to %q", test.settings, first, last, test.first, test.last)
		}
		keys[domain.Key] = true
	}
	if len(keys) != 3 {
		t.Errorf("two ranges share a name, so a walk would mix them: %v", keys)
	}
}

// A rule over several settings names settings of its own generator, and what
// the generator falls back to passes it, so a recipe giving none is never
// refused for them.
func TestARuleOverSeveralSettingsHoldsForTheDefaults(t *testing.T) {
	problems := func(generator string, declared []setting, rule *joint) []string {
		var found []string
		for _, name := range rule.names {
			if !slices.ContainsFunc(declared, func(one setting) bool { return one.name == name }) {
				found = append(found, fmt.Sprintf("the rule of %s names %s, which it does not take", generator, name))
			}
		}
		if culprit, err := rule.check("en-US", generate.Request{Generator: generator}); err != nil {
			found = append(found, fmt.Sprintf("the defaults of %s are refused at %s: %v", generator, culprit, err))
		}
		return found
	}
	// The canary: a rule naming a setting nobody declares and refusing
	// everything is found twice.
	planted := joint{names: []string{"nobody"}, check: func(string, generate.Request) (string, error) {
		return "nobody", fmt.Errorf("refused")
	}}
	if found := problems("planted", nil, &planted); len(found) != 2 {
		t.Fatalf("a rule wrong in two ways gave %d findings: %v", len(found), found)
	}
	checked := 0
	for name, known := range producers {
		if known.together == nil {
			continue
		}
		checked++
		for _, problem := range problems(name, known.settings, known.together) {
			t.Error(problem)
		}
	}
	if checked == 0 || !slices.Contains(SettingsJoined(), SettingLastYear) {
		t.Errorf("%d rules were checked and the settings they join are %v", checked, SettingsJoined())
	}
}
