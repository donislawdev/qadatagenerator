package mutators_test

import (
	"math/big"
	"strconv"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/catalogyaml"
	"github.com/donislawdev/qadatagenerator/internal/adapter/mutators"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/jsontext"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// inObject runs a damage with the settings the catalog gives it, on a cell that
// JSON writes the given way.
func inObject(t *testing.T, id catalog.ID, value string, kind jsontext.Kind, row int64, taken ...string) mutator.Outcome {
	t.Helper()
	described, err := catalogyaml.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	entry, known := described.Lookup(id)
	if !known {
		t.Fatalf("the catalog does not describe %s", id)
	}
	damage, implemented := mutators.Lookup(id)
	if !implemented {
		t.Fatalf("%s is not implemented", id)
	}
	keys := map[string]bool{}
	for _, name := range taken {
		keys[name] = true
	}
	return damage.Damage(mutator.Target{
		Value: value, Field: recipe.FieldInfo{Name: "cell", InJSON: kind}, Params: defaultsOf(entry),
		At: seed.Coordinate{Entity: "table", Row: row, Field: "cell"}, Keys: keys,
	})
}

// 🔴 Each damage to a cell of an object leaves exactly the JSON its entry
// promises, and says as its value only what a text can say.
func TestDamageToACellOfAnObjectWritesWhatItSays(t *testing.T) {
	const number, text, truth = jsontext.Number, jsontext.Text, jsontext.Boolean
	for _, given := range []struct {
		id    catalog.ID
		value string
		kind  jsontext.Kind
		want  dataset.Cell
		// after is the value left, and none says that no text could be it.
		after string
		none  bool
	}{
		{"L2.json.missing_key", "Nowak", text, dataset.Cell{Gone: true}, "", true},
		{"L2.json.null_value", "Nowak", text, dataset.Cell{JSON: "null"}, "", true},
		{"L2.json.number_as_text", "42", number, dataset.Cell{JSON: `"42"`}, "42", false},
		{"L2.json.number_as_text", "10.50", number, dataset.Cell{JSON: `"10.50"`}, "10.50", false},
		{"L2.json.boolean_as_text", "false", truth, dataset.Cell{JSON: `"false"`}, "false", false},
		{"L2.json.list_for_value", "Nowak", text, dataset.Cell{JSON: `["Nowak"]`}, "", true},
		{"L2.json.list_for_value", "42", number, dataset.Cell{JSON: "[42]"}, "", true},
		{"L1.json.duplicate_key", "Nowak", text, dataset.Cell{JSON: "null", Twice: true}, "", true},
		{"L2.json.number_beyond_precision", "42", number, dataset.Cell{JSON: "9007199254740993"},
			"9007199254740993", false},
	} {
		got := inObject(t, given.id, given.value, given.kind, 0)
		if got.Cell() == nil || *got.Cell() != given.want {
			t.Errorf("%s on %s left %+v in the object, want %+v", given.id, given.value, got.Cell(), given.want)
		}
		if got.HasValue() == given.none || got.Value() != given.after {
			t.Errorf("%s on %s says its value is %q (has one: %v), want %q", given.id, given.value,
				got.Value(), got.HasValue(), given.after)
		}
	}
}

// A value the damage cannot change is left to another column of the row, so
// each of these is unfit and not merely refused.
func TestDamageToACellLeavesAValueItCannotChange(t *testing.T) {
	for _, given := range []struct {
		id    catalog.ID
		value string
		kind  jsontext.Kind
	}{
		{"L2.json.null_value", "", jsontext.Text},
		{"L2.json.number_as_text", "abc", jsontext.Number},
		{"L2.json.number_as_text", "007", jsontext.Number},
		{"L2.json.boolean_as_text", "yes", jsontext.Boolean},
		{"L2.json.list_for_value", "", jsontext.Text},
		{"L1.json.duplicate_key", "", jsontext.Text},
		{"L2.json.number_beyond_precision", "9007199254740993", jsontext.Number},
	} {
		if got := inObject(t, given.id, given.value, given.kind, 0); got.Applied() || !got.ValueUnfit() {
			t.Errorf("%s on %q came back as %+v, and there was nothing to change", given.id, given.value, got)
		}
	}
}

// 🔴 The added key is one the object does not have yet, whatever its fields are
// called. A second member of one name would be another damage.
func TestTheAddedKeyIsNeverOneTheObjectHas(t *testing.T) {
	for _, given := range []struct {
		taken []string
		want  string
	}{
		{nil, "unexpected_key"},
		{[]string{"id", "name"}, "unexpected_key"},
		{[]string{"unexpected_key"}, "unexpected_key_2"},
		{[]string{"unexpected_key", "unexpected_key_2", "unexpected_key_3"}, "unexpected_key_4"},
	} {
		got := inObject(t, "L2.json.unknown_key", "", jsontext.Text, 0, given.taken...).Member()
		if got == nil || got.Key != given.want || got.JSON != `"unexpected"` {
			t.Errorf("beside %v the damage added %+v, want the key %s", given.taken, got, given.want)
		}
	}
}

// 🔴 Every number written is one a double changes, and no two records get the
// same one. The first is what makes the damage a damage, and the second keeps
// a column of identifiers from being refused for a repeat.
func TestNoDoubleHoldsTheNumberWrittenAndNoneIsWrittenTwice(t *testing.T) {
	seen := map[string]bool{}
	for _, row := range []int64{0, 1, 2, 3, 999, 1_000_000, 50_000_000} {
		written := inObject(t, "L2.json.number_beyond_precision", "42", jsontext.Number, row).Value()
		if seen[written] {
			t.Errorf("row %d got %s, which another row has", row, written)
		}
		seen[written] = true
		read, err := strconv.ParseFloat(written, 64)
		if err != nil {
			t.Fatalf("row %d got %q, which is not a number", row, written)
		}
		if kept, _ := big.NewFloat(read).Int(nil); kept.String() == written {
			t.Errorf("row %d got %s, and a double holds it exactly", row, written)
		}
	}
	// The check has to see a number a double does hold.
	if kept, _ := big.NewFloat(9007199254740992).Int(nil); kept.String() != "9007199254740992" {
		t.Fatal("the check calls a number a double holds changed, so it proves nothing")
	}
}

// Damage to the whole object says which of the three it is, and touches no
// value.
func TestDamageToTheWholeObjectNamesWhatIsLeftOfIt(t *testing.T) {
	for id, want := range map[catalog.ID]dataset.Body{
		"L1.json.unclosed_brace":     dataset.BodyUnclosed,
		"L1.json.empty_body":         dataset.BodyEmpty,
		"L0.http.wrong_content_type": dataset.BodyMislabelled,
	} {
		got := inObject(t, id, "", jsontext.Text, 0)
		if !got.Applied() || got.Body() != want || got.OfValue() {
			t.Errorf("%s came back as %+v, want the body %d and no value", id, got, want)
		}
	}
}
