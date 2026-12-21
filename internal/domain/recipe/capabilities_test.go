package recipe_test

import (
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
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

// Each is a property of the column, so a run carrying it because one column
// does can never let the damage land on another.
func TestWhatAColumnHoldsIsAskedOfTheColumn(t *testing.T) {
	for _, name := range []capability.Name{capability.SchemaPersonName, capability.SchemaSurname,
		capability.SchemaCalendarDate, capability.SchemaCardExpiry, capability.SchemaCardSecurityCode} {
		if scope, known := capability.ScopeOf(name); !known || scope != capability.Field {
			t.Errorf("%s is of scope %q, known %v, and has to be a property of the column",
				name, scope, known)
		}
	}
}
