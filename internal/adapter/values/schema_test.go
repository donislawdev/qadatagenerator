package values_test

import (
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/jsontext"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
)

// shaped builds a recipe of one entity with the given fields.
func shaped(fields ...recipe.Field) recipe.Recipe {
	return recipe.Recipe{
		Seed:     "schema",
		Locale:   "pl-PL",
		Entities: []recipe.Entity{{Name: "customer", Count: 3, HasCount: true, Fields: fields}},
	}
}

func typeOfField(t *testing.T, view recipe.SchemaView, entity, field string) string {
	t.Helper()
	for _, info := range view.FieldsOf(entity) {
		if info.Name == field {
			return info.Type
		}
	}
	t.Fatalf("no field called %s", field)
	return ""
}

// A field described by a generator gets the type that generator produces.
//
// Without this the corruption engine sees a column of no type, and an entry
// only covers such a column when it uses the reserved word any. Few entries do,
// so an ordinary recipe would leave nearly all of them inapplicable for a
// reason nobody chose.
func TestAFieldWithAGeneratorGetsTheTypeThatGeneratorProduces(t *testing.T) {
	source := values.New("pl-PL", "schema")
	view := values.SchemaOf(shaped(
		recipe.Field{Name: "first_name", Generator: "first_name"},
		recipe.Field{Name: "pesel", Generator: "pesel"},
		recipe.Field{Name: "born", Generator: "birth_date"},
		recipe.Field{Name: "zip", Generator: "postal_code"},
	), source)

	for field, want := range map[string]string{
		"first_name": values.TypeString,
		"pesel":      values.TypeIdentifier,
		"born":       values.TypeDate,
		"zip":        values.TypePostalCode,
	} {
		if got := typeOfField(t, view, "customer", field); got != want {
			t.Errorf("%s came out as %q, want %q", field, got, want)
		}
	}
}

// 🔴 A field drawn from a numbering scheme says which one, and a field drawn
// from a word list says none.
//
// The type cannot answer this. Every national identifier is of type identifier
// and they disagree about what they carry, so damage aimed at a check digit
// would otherwise land on a scheme that has none and promise a rejection nothing
// performs. A column of names claiming a scheme would be the same mistake from
// the other side.
func TestAFieldDrawnFromASchemeSaysWhichOne(t *testing.T) {
	source := values.New("pl-PL", "schema")
	view := values.SchemaOf(shaped(
		recipe.Field{Name: "pesel", Generator: "pesel"},
		recipe.Field{Name: "tax", Generator: "nip"},
		recipe.Field{Name: "account", Generator: "iban"},
		recipe.Field{Name: "first_name", Generator: "first_name"},
		recipe.Field{Name: "amount", Type: values.TypeInteger},
	), source)

	for field, want := range map[string]string{
		"pesel":      "PL.pesel",
		"tax":        "PL.nip",
		"account":    "iban",
		"first_name": "",
		"amount":     "",
	} {
		if got := schemeOfField(t, view, "customer", field); got != want {
			t.Errorf("%s follows %q, want %q", field, got, want)
		}
	}
}

func schemeOfField(t *testing.T, view recipe.SchemaView, entity, field string) string {
	t.Helper()
	for _, info := range view.FieldsOf(entity) {
		if info.Name == field {
			return info.Scheme
		}
	}
	t.Fatalf("no field called %s", field)
	return ""
}

// A type the recipe stated itself outranks anything worked out from a
// generator. A person who wrote the type meant it.
func TestATypeTheRecipeStatedWins(t *testing.T) {
	source := values.New("pl-PL", "schema")
	view := values.SchemaOf(shaped(
		recipe.Field{Name: "amount", Type: values.TypeInteger},
	), source)
	if got := typeOfField(t, view, "customer", "amount"); got != values.TypeInteger {
		t.Errorf("the declared type became %q", got)
	}
}

// A generator this build does not know leaves the type empty rather than
// guessing one. Guessing would aim damage at a column on the strength of a
// name, and the manifest would then promise a rejection nobody rejects.
func TestAnUnknownGeneratorLeavesTheTypeEmpty(t *testing.T) {
	source := values.New("pl-PL", "schema")
	view := values.SchemaOf(shaped(
		recipe.Field{Name: "mystery", Generator: "no_such_generator"},
	), source)
	if got := typeOfField(t, view, "customer", "mystery"); got != "" {
		t.Errorf("an unknown generator produced the type %q", got)
	}
}

// 🔴 A field drawn from a list of people's names says which part of a name it
// holds, and a field drawn from a list of towns says none.
//
// Both are text, so the type cannot tell them apart. Damage that supplies a
// real surname expects it accepted, and in a column of towns, or in a column a
// recipe calls surname without a generator behind it, that expectation would
// rest on nothing.
func TestAFieldDrawnFromNamesSaysWhichPartOfAName(t *testing.T) {
	source := values.New("pl-PL", "schema")
	view := values.SchemaOf(shaped(
		recipe.Field{Name: "given", Generator: "first_name"},
		recipe.Field{Name: "family", Generator: "last_name"},
		recipe.Field{Name: "town", Generator: "city"},
		recipe.Field{Name: "province", Generator: "region"},
		recipe.Field{Name: "sex", Generator: "gender"},
		recipe.Field{Name: "surname", Type: values.TypeString},
	), source)

	want := map[string]recipe.NamePart{
		"given": recipe.GivenName, "family": recipe.Surname,
		"town": "", "province": "", "sex": "", "surname": "",
	}
	for _, info := range view.FieldsOf("customer") {
		if info.NamePart != want[info.Name] {
			t.Errorf("%s came out holding %q, want %q", info.Name, info.NamePart, want[info.Name])
		}
	}
}

// A gender and a region are chosen from a list, and the names and the towns
// beside them are typed.
func TestAFieldDrawnFromAShortListSaysItIsAChoice(t *testing.T) {
	view := values.SchemaOf(shaped(
		recipe.Field{Name: "sex", Generator: "gender"},
		recipe.Field{Name: "province", Generator: "region"},
		recipe.Field{Name: "town", Generator: "city"},
		recipe.Field{Name: "given", Generator: "first_name"},
		recipe.Field{Name: "gender", Type: values.TypeString},
	), values.New("pl-PL", "schema"))
	want := map[string]bool{"sex": true, "province": true}
	for _, info := range view.FieldsOf("customer") {
		if info.Choice != want[info.Name] {
			t.Errorf("%s came out as a choice: %v, want %v", info.Name, info.Choice, want[info.Name])
		}
	}
}

// 🔴 A field of security codes or of expiry dates says so, and a code names the
// column of the card it was drawn for.
//
// With two cards in the table and no rule choosing one, a code follows neither,
// so it names neither and damage that needs its card is refused. An expiry date
// follows no card at all.
func TestAFieldDrawnForACardSaysWhatItHoldsAndWhoseItIs(t *testing.T) {
	source := values.New("pl-PL", "schema")
	one := values.SchemaOf(shaped(
		recipe.Field{Name: "pan", Generator: values.Card},
		recipe.Field{Name: "code", Generator: values.CardCVC},
		recipe.Field{Name: "until", Generator: values.CardExpiry},
		recipe.Field{Name: "town", Generator: "city"},
	), source)
	want := map[string][2]string{
		"pan": {}, "town": {},
		"code":  {string(recipe.CardSecurityCode), "pan"},
		"until": {string(recipe.CardExpiryDate), ""},
	}
	for _, info := range one.FieldsOf("customer") {
		if got := [2]string{string(info.CardPart), info.CardIn}; got != want[info.Name] {
			t.Errorf("%s came out holding %q of the cards in %q, want %q", info.Name, got[0], got[1], want[info.Name])
		}
	}

	two := values.SchemaOf(shaped(
		recipe.Field{Name: "first", Generator: values.Card},
		recipe.Field{Name: "second", Generator: values.Card},
		recipe.Field{Name: "code", Generator: values.CardCVC},
	), source)
	for _, info := range two.FieldsOf("customer") {
		if info.CardIn != "" {
			t.Errorf("%s names %q as its card in a table with two and no rule", info.Name, info.CardIn)
		}
	}
}

// 🔴 An identifier names the birth date and the gender it was made to agree
// with, and no column nothing binds it to.
//
// Damage putting the two out of step reads this, and a rule about other columns
// of the table is not enough: until 2026-12-23 it was, so a number beside no
// gender was made to encode the other one and its record promised a rejection
// with nothing wrong in it.
func TestAnIdentifierNamesTheColumnsItAgreesWith(t *testing.T) {
	source := values.New("pl-PL", "schema")
	number := recipe.Field{Name: "number", Generator: "pesel"}
	born := recipe.Field{Name: "born", Generator: values.BirthDate}
	sex := recipe.Field{Name: "sex", Generator: "gender"}
	names := []recipe.Field{{Name: "given", Generator: "first_name"}, {Name: "family", Generator: "last_name"}}
	for _, given := range []struct {
		what   string
		fields []recipe.Field
		want   [2]string
	}{
		{"beside both", []recipe.Field{number, born, sex}, [2]string{"born", "sex"}},
		{"beside a birth date", []recipe.Field{number, born}, [2]string{"born", ""}},
		{"beside a gender", []recipe.Field{number, sex}, [2]string{"", "sex"}},
		{"beside names", append([]recipe.Field{number}, names...), [2]string{"", ""}},
	} {
		view := values.SchemaOf(shaped(given.fields...), source)
		for _, info := range view.FieldsOf("customer") {
			want := [2]string{}
			if info.Name == number.Name {
				want = given.want
			}
			if got := [2]string{info.BirthDateIn, info.GenderIn}; got != want {
				t.Errorf("%s: %s names %q, want %q", given.what, info.Name, got, want)
			}
		}
	}
}

// A birth date is a date by its type, and an expiry date by what it holds, so
// damage to dates reaches both and leaves other text alone.
func TestAFieldOfDatesIsKnownToHoldDates(t *testing.T) {
	view := values.SchemaOf(shaped(
		recipe.Field{Name: "born", Generator: values.BirthDate},
		recipe.Field{Name: "until", Generator: values.CardExpiry},
		recipe.Field{Name: "town", Generator: "city"},
	), values.New("pl-PL", "schema"))
	want := map[string]bool{"born": true, "until": true, "town": false}
	for _, info := range view.FieldsOf("customer") {
		supplied := capability.NewSet(recipe.CapabilitiesOfField(info)...)
		if got := len(supplied.Missing([]capability.Name{capability.SchemaCalendarDate})) == 0; got != want[info.Name] {
			t.Errorf("%s answers %v for holding dates, want %v", info.Name, got, want[info.Name])
		}
	}
}

// A column of dates says how it writes them, because 03/04/2026 is a day in
// March or one in April and damage has to know which. The settings of the field
// decide it, seconds counted from 1970 are whole numbers, and where nothing says
// the format the answer is empty rather than the usual one.
func TestAFieldOfDatesSaysHowItWritesThem(t *testing.T) {
	written := func(name, value string) []recipe.Parameter {
		return []recipe.Parameter{{Name: name, Value: value}}
	}
	wants := map[string]struct {
		field        recipe.Field
		kind, format string
	}{
		"born":   {recipe.Field{Generator: values.BirthDate}, values.TypeDate, "YYYY-MM-DD"},
		"until":  {recipe.Field{Generator: values.CardExpiry}, values.TypeString, "MM/YY"},
		"longer": {recipe.Field{Generator: values.CardExpiry, Parameters: written(values.SettingYearDigits, "4")}, values.TypeString, "MM/YYYY"},
		"placed": {recipe.Field{Type: values.TypeDate}, values.TypeDate, "YYYY-MM-DD"},
		"paid":   {recipe.Field{Type: values.TypeDate, Parameters: written(values.SettingDateFormat, "DD.MM.YYYY")}, values.TypeDate, "DD.MM.YYYY"},
		"opens":  {recipe.Field{Generator: values.Time, Parameters: written(values.SettingTimeFormat, "hh:mm A")}, values.TypeTime, "hh:mm A"},
		"seen":   {recipe.Field{Generator: values.DateTime}, values.TypeDateTime, "YYYY-MM-DD HH:mm:ss"},
		"epoch":  {recipe.Field{Generator: values.DateTime, Parameters: written(values.SettingDateTimeFormat, "unix")}, values.TypeInteger, ""},
		"listed": {recipe.Field{Type: values.TypeTime, Values: []string{"8 rano"}}, values.TypeTime, ""},
		"town":   {recipe.Field{Generator: "city"}, values.TypeString, ""},
	}
	fields := make([]recipe.Field, 0, len(wants))
	for name, want := range wants {
		want.field.Name = name
		fields = append(fields, want.field)
	}
	for _, info := range values.SchemaOf(shaped(fields...), values.New("pl-PL", "schema")).FieldsOf("customer") {
		if want := wants[info.Name]; info.DateFormat != want.format || info.Type != want.kind {
			t.Errorf("%s is %q written as %q, want %q written as %q", info.Name, info.Type, info.DateFormat, want.kind, want.format)
		}
	}
}

// 🔴 A column says what its values are in JSON the way the writer of JSON writes
// them, and says the largest one it takes. The type alone cannot: a national
// identifier is digits written as text, and a moment counted in seconds is a
// number.
func TestAFieldSaysWhatItsValuesAreInJSON(t *testing.T) {
	wants := map[string]struct {
		field recipe.Field
		kind  jsontext.Kind
		most  string
	}{
		"count":  {recipe.Field{Type: values.TypeInteger, MaxValue: "10"}, jsontext.Number, "10"},
		"price":  {recipe.Field{Type: values.TypeDecimal}, jsontext.Number, ""},
		"active": {recipe.Field{Type: values.TypeBoolean}, jsontext.Boolean, ""},
		"pesel":  {recipe.Field{Generator: "pesel"}, jsontext.Text, ""},
		"town":   {recipe.Field{Generator: "city"}, jsontext.Text, ""},
		"epoch": {recipe.Field{Generator: values.DateTime, Parameters: []recipe.Parameter{
			{Name: values.SettingDateTimeFormat, Value: "unix"}}}, jsontext.Number, ""},
	}
	fields := make([]recipe.Field, 0, len(wants))
	for name, want := range wants {
		want.field.Name = name
		fields = append(fields, want.field)
	}
	for _, info := range values.SchemaOf(shaped(fields...), values.New("pl-PL", "schema")).FieldsOf("customer") {
		if want := wants[info.Name]; info.InJSON != want.kind || info.MaxValue != want.most {
			t.Errorf("%s is of kind %d up to %q, want %d up to %q", info.Name, info.InJSON, info.MaxValue, want.kind, want.most)
		}
	}
}

// The rest of the view is the recipe's own answer and has to survive the
// wrapping. A decorator that quietly drops a relation would leave the mutators
// that damage keys with nothing to work on.
func TestWrappingTheRecipeKeepsEverythingElseItSays(t *testing.T) {
	source := values.New("pl-PL", "schema")
	rec := shaped(recipe.Field{Name: "pesel", Generator: "pesel"})
	rec.Entities[0].PrimaryKey = []string{"pesel"}
	view := values.SchemaOf(rec, source)

	if names := view.EntityNames(); len(names) != 1 || names[0] != "customer" {
		t.Errorf("entity names came out as %v", names)
	}
	if key := view.PrimaryKeyOf("customer"); len(key) != 1 || key[0] != "pesel" {
		t.Errorf("the primary key came out as %v", key)
	}
}

// Asking about an entity that is not there answers empty rather than crashing,
// because the take and corrupt mode will ask about names read from somebody
// else's file.
func TestAskingAboutAnEntityThatIsNotThereIsSafe(t *testing.T) {
	source := values.New("pl-PL", "schema")
	view := values.SchemaOf(shaped(recipe.Field{Name: "a", Generator: "city"}), source)
	if fields := view.FieldsOf("nobody"); len(fields) != 0 {
		t.Errorf("an unknown entity answered with %d fields", len(fields))
	}
}
