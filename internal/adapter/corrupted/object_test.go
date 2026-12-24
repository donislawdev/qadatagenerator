package corrupted_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/corrupted"
	"github.com/donislawdev/qadatagenerator/internal/app/corrupt"
	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// addresses is a table with dotted columns beside another table of the dataset.
type addresses struct{}

func (addresses) EntityNames() []string { return []string{"person", "order"} }
func (addresses) FieldsOf(entity string) []recipe.FieldInfo {
	if entity != "person" {
		return nil
	}
	return []recipe.FieldInfo{{Name: "amount", Type: "integer"}, {Name: "home.city", Type: "string"}}
}
func (addresses) ParentsOf(string) []recipe.ParentInfo { return nil }
func (addresses) RulesOf(string) []recipe.Rule         { return nil }
func (addresses) PrimaryKeyOf(string) []string         { return nil }

// watching keeps the names it was told the object already has, and answers as
// a test says.
type watching struct {
	stated
	keys *map[string]bool
}

func (w watching) Damage(target mutator.Target) mutator.Outcome {
	*w.keys = target.Keys
	return w.outcome
}

// written passes one record through damage that does what a test says, and
// returns it as the writer of the file receives it.
func written(t *testing.T, aimed string, outcome mutator.Outcome) (dataset.Record, map[string]bool) {
	t.Helper()
	described := entry(damageApplied, "Changes the object.")
	described.AppliesTo.FieldTypes = []string{aimed}
	loaded, problems := catalog.New("0.1", "draft", []catalog.Entry{described})
	if len(problems) > 0 {
		t.Fatalf("the fixture catalog was refused: %v", problems)
	}
	var keys map[string]bool
	engine := corrupt.New(loaded, registry{damageApplied: watching{stated{damageApplied, outcome}, &keys}},
		noSchemes{}, capability.NewSet(capability.SchemaFieldType), seed.New("objects"))
	table := dataset.Table{Entity: "person", Columns: []string{"amount", "home.city"}, Rows: 1}
	selector, err := corrupt.NewSelector(recipe.Policy{Layers: []string{"L2"}, Rows: "100%"},
		addresses{}, engine, []dataset.Table{table})
	if err != nil {
		t.Fatal(err)
	}
	next := &silent{}
	writer := corrupted.New(next, engine, selector, &recorder{log: &[]string{}}, addresses{})
	if err := writer.Begin(table); err != nil {
		t.Fatal(err)
	}
	if err := writer.Write(dataset.Record{Values: []string{"1250", "Rome"}, Parent: dataset.NoParent}); err != nil {
		t.Fatal(err)
	}
	return next.kept[0], keys
}

// 🔴 Damage to an object reaches the writer as damage to the object, on the cell
// it was done to, and leaves the values of the record alone. A form with no
// objects would otherwise write a value nobody asked for.
func TestDamageToAnObjectLeavesTheValuesOfTheRecord(t *testing.T) {
	member := dataset.Member{Key: "extra", JSON: "1"}
	for _, given := range []struct {
		what    string
		aimed   string
		outcome mutator.Outcome
		want    dataset.Object
	}{
		{"a cell", "integer", mutator.Respelled("1250", `"1250"`),
			dataset.Object{Cells: map[int]dataset.Cell{0: {JSON: `"1250"`}}}},
		{"another cell", "string", mutator.Reshaped(dataset.Cell{Gone: true}),
			dataset.Object{Cells: map[int]dataset.Cell{1: {Gone: true}}}},
		{"an added key", catalog.None, mutator.Added(member), dataset.Object{Extra: []dataset.Member{member}}},
		{"the body", catalog.None, mutator.Rebodied(dataset.BodyEmpty), dataset.Object{Body: dataset.BodyEmpty}},
	} {
		record, _ := written(t, given.aimed, given.outcome)
		if record.Object == nil || !reflect.DeepEqual(*record.Object, given.want) {
			t.Errorf("%s: the object came through as %+v, want %+v", given.what, record.Object, given.want)
		}
		if !slices.Equal(record.Values, []string{"1250", "Rome"}) {
			t.Errorf("%s: the values of the record became %v", given.what, record.Values)
		}
	}

	// Damage to the value itself is the other half: it is in the record, and the
	// object has nothing to say about it.
	record, _ := written(t, "integer", mutator.Done("n/a"))
	if record.Object != nil || record.Values[0] != "n/a" {
		t.Errorf("damage to a value came through as %v and %+v", record.Values, record.Object)
	}
}

// Damage adding a key is told every name the object can already have: a column,
// the object a dotted column opens, and the tables around this one.
func TestTheNamesTakenAreEveryNameTheObjectCanHave(t *testing.T) {
	_, taken := written(t, catalog.None, mutator.Added(dataset.Member{Key: "extra", JSON: "1"}))
	for _, name := range []string{"amount", "home.city", "home", "person", "order"} {
		if !taken[name] {
			t.Errorf("%s is not among the names taken: %v", name, taken)
		}
	}
	if taken["city"] || taken["extra"] {
		t.Errorf("a name the object does not have at its top is called taken: %v", taken)
	}
}
