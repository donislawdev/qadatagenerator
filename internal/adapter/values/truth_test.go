package values_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// A field described as boolean holds the two words JSON has, both of them in
// a column of any length, the same ones from the same seed.
func TestAFieldDeclaredAsBooleanHoldsTrueAndFalse(t *testing.T) {
	source := values.New("en-US", "truth")
	if !source.ProducesType(values.TypeBoolean) || !slices.Contains(source.FilledTypes(), values.TypeBoolean) {
		t.Fatalf("type boolean is not among the types this build fills: %v", source.FilledTypes())
	}
	counted := map[string]int{}
	for row := range int64(200) {
		req := generate.Request{Type: values.TypeBoolean, At: at("active", row)}
		value, err := source.Produce(req)
		if err != nil {
			t.Fatal(err)
		}
		again, _ := values.New("pl-PL", "truth").Produce(req)
		if again != value {
			t.Fatalf("row %d is %q and then %q from the same seed", row, value, again)
		}
		counted[value]++
	}
	// Two hundred fair draws leave fewer than fifty of one side less than once
	// in ten to the twelfth, so a lean this strong is a fault of the draw.
	if len(counted) != 2 || counted["true"] < 50 || counted["false"] < 50 {
		t.Errorf("two hundred rows hold %v", counted)
	}
}

// A boolean has two values, so a limit that leaves room for one of them, a
// range, and a unique column of three rows are refused before a row is written.
func TestABooleanThatCannotBeWhatItSaysIsRefused(t *testing.T) {
	for _, given := range []struct {
		name  string
		field recipe.Field
		rows  int
		says  string
	}{
		{"room for true alone", recipe.Field{MaxLength: 4, HasMaxLength: true, LengthUnit: "characters"}, 1,
			"takes values of up to 5 characters, and the field accepts 4"},
		{"a range", recipe.Field{MinValue: "0", MaxValue: "1"}, 1, "declared as boolean"},
		{"a third unique row", recipe.Field{Unique: true}, 3, "2"},
		{"a word JSON does not have", recipe.Field{Values: []string{"true", "yes"}}, 1, `"yes" is neither true nor false`},
	} {
		t.Run(given.name, func(t *testing.T) {
			given.field.Name, given.field.Type = "active", values.TypeBoolean
			rec := person(given.rows, []recipe.Field{given.field})
			_, err := generate.Prepare(rec, values.New(rec.Locale, rec.Seed), generate.NeverStops{})
			if err == nil {
				t.Fatal("the plan accepted it")
			}
			if fault.KindOf(err) == fault.Runtime || !strings.Contains(err.Error(), given.says) ||
				!strings.Contains(err.Error(), "active") {
				t.Errorf("refused as %v with %q, and it should name the field and say %q", fault.KindOf(err), err, given.says)
			}
			if fault.InsteadOf(err) == "" {
				t.Errorf("%q says nothing about what to do instead", err)
			}
		})
	}
	// What the refusals above are held against: the same field with room.
	fits := recipe.Field{Name: "active", Type: values.TypeBoolean, Unique: true,
		MaxLength: 5, HasMaxLength: true, LengthUnit: "characters"}
	rec := person(2, []recipe.Field{fits})
	if _, err := generate.Prepare(rec, values.New(rec.Locale, rec.Seed), generate.NeverStops{}); err != nil {
		t.Errorf("two unique booleans of five characters were refused: %v", err)
	}
}
