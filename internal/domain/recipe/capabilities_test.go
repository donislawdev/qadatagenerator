package recipe_test

import (
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/jsontext"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
)

// 🔴 A column of surnames answers for names and for surnames, and so does a
// column of whole names, a column of given names for names only, and a column
// holding no names for neither.
//
// The engine asks the column rather than the run for both, so this is the
// whole of what keeps O'Brien off a column of first names and off a column of
// towns. Both directions are asked, because a column answering too much lands
// the damage where its expectation does not hold, and one answering too little
// leaves it refused where it does.
func TestAColumnSaysWhichPartOfANameItHolds(t *testing.T) {
	for _, given := range []struct {
		part        recipe.NamePart
		personName  bool
		surnameOnly bool
	}{
		{recipe.Surname, true, true},
		{recipe.FullName, true, true},
		{recipe.GivenName, true, false},
		{"", false, false},
	} {
		supplied := capability.NewSet(recipe.CapabilitiesOfField(
			recipe.FieldInfo{Name: "who", Type: "string", NamePart: given.part})...)
		if got := len(supplied.Missing([]capability.Name{capability.SchemaPersonName})) == 0; got != given.personName {
			t.Errorf("a column holding %q answers %v for a person's name, want %v",
				given.part, got, given.personName)
		}
		if got := len(supplied.Missing([]capability.Name{capability.SchemaSurname})) == 0; got != given.surnameOnly {
			t.Errorf("a column holding %q answers %v for surnames, want %v",
				given.part, got, given.surnameOnly)
		}
	}
}

// 🔴 What a column holds about a card decides which damage reaches it, and a
// security code counts only beside the number of its card.
//
// Alone, any three digits are a fine code, so damage putting it out of step with
// a card would promise a rejection over a value nothing contradicts.
func TestAColumnSaysWhatItHoldsAboutACard(t *testing.T) {
	asked := []capability.Name{capability.SchemaCardSecurityCode, capability.SchemaCardExpiry,
		capability.SchemaCalendarDate}
	for _, given := range []struct {
		what  string
		field recipe.FieldInfo
		want  [3]bool
	}{
		{"a code beside its card", recipe.FieldInfo{Type: "string", CardPart: recipe.CardSecurityCode, CardIn: "pan"},
			[3]bool{true, false, false}},
		{"a code beside no card", recipe.FieldInfo{Type: "string", CardPart: recipe.CardSecurityCode},
			[3]bool{false, false, false}},
		{"an expiry date", recipe.FieldInfo{Type: "string", CardPart: recipe.CardExpiryDate},
			[3]bool{false, true, true}},
		{"a date", recipe.FieldInfo{Type: "date"}, [3]bool{false, false, true}},
		{"a date with a time", recipe.FieldInfo{Type: "datetime"}, [3]bool{false, false, true}},
		{"other text", recipe.FieldInfo{Type: "string"}, [3]bool{false, false, false}},
	} {
		supplied := capability.NewSet(recipe.CapabilitiesOfField(given.field)...)
		for at, name := range asked {
			if got := len(supplied.Missing([]capability.Name{name})) == 0; got != given.want[at] {
				t.Errorf("%s answers %v for %s, want %v", given.what, got, name, given.want[at])
			}
		}
	}
}

// 🔴 An identifier answers for the birth date and for the gender it encodes one
// by one, and only beside the column holding it.
//
// Damage putting the two out of step promises a rejection, and beside no such
// column its record has nothing wrong in it.
func TestAnIdentifierSaysWhichColumnsBesideItItEncodes(t *testing.T) {
	asked := []capability.Name{capability.SchemaEncodedBirthDate, capability.SchemaEncodedGender}
	for _, given := range []struct {
		what  string
		field recipe.FieldInfo
		want  [2]bool
	}{
		{"beside a birth date", recipe.FieldInfo{Scheme: "PL.pesel", BirthDateIn: "born"}, [2]bool{true, false}},
		{"beside a gender", recipe.FieldInfo{Scheme: "PL.pesel", GenderIn: "sex"}, [2]bool{false, true}},
		{"beside both", recipe.FieldInfo{Scheme: "PL.pesel", BirthDateIn: "born", GenderIn: "sex"}, [2]bool{true, true}},
		{"beside neither", recipe.FieldInfo{Scheme: "PL.pesel"}, [2]bool{false, false}},
	} {
		supplied := capability.NewSet(recipe.CapabilitiesOfField(given.field)...)
		for at, name := range asked {
			if got := len(supplied.Missing([]capability.Name{name})) == 0; got != given.want[at] {
				t.Errorf("an identifier %s answers %v for %s, want %v", given.what, got, name, given.want[at])
			}
		}
	}
}

// 🔴 A column answers for what its values are in JSON, and a column of numbers
// leaves its largest open only when nothing closes it. A number beyond what a
// double holds would otherwise go where the schema says it cannot stand, with a
// promise that it is taken.
func TestAColumnSaysWhatItsValuesAreInJSON(t *testing.T) {
	asked := []capability.Name{capability.SchemaJSONNumber, capability.SchemaJSONBoolean,
		capability.SchemaNoLargestValue}
	for _, given := range []struct {
		what  string
		field recipe.FieldInfo
		want  [3]bool
	}{
		{"numbers", recipe.FieldInfo{Type: "integer", InJSON: jsontext.Number}, [3]bool{true, false, true}},
		{"numbers up to a limit", recipe.FieldInfo{Type: "integer", InJSON: jsontext.Number, MaxValue: "9"},
			[3]bool{true, false, false}},
		{"numbers of a list", recipe.FieldInfo{Type: "integer", InJSON: jsontext.Number, Values: []string{"1"}},
			[3]bool{true, false, false}},
		{"booleans", recipe.FieldInfo{Type: "boolean", InJSON: jsontext.Boolean}, [3]bool{false, true, false}},
		{"numbers written as text", recipe.FieldInfo{Type: "integer"}, [3]bool{false, false, false}},
	} {
		supplied := capability.NewSet(recipe.CapabilitiesOfField(given.field)...)
		for at, name := range asked {
			if got := supplied.Has(name); got != given.want[at] {
				t.Errorf("a column of %s answers %v for %s, want %v", given.what, got, name, given.want[at])
			}
		}
	}
}

// Each is a property of the column, so a run carrying it because one column
// does can never let the damage land on another.
func TestWhatAColumnHoldsIsAskedOfTheColumn(t *testing.T) {
	for _, name := range []capability.Name{capability.SchemaPersonName, capability.SchemaSurname,
		capability.SchemaCalendarDate, capability.SchemaCardExpiry, capability.SchemaCardSecurityCode,
		capability.SchemaEncodedBirthDate, capability.SchemaEncodedGender,
		capability.SchemaJSONNumber, capability.SchemaJSONBoolean, capability.SchemaNoLargestValue} {
		if scope, known := capability.ScopeOf(name); !known || scope != capability.Field {
			t.Errorf("%s is of scope %q, known %v, and has to be a property of the column",
				name, scope, known)
		}
	}
}
