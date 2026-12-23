package corrupt_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/app/corrupt"
	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// tables is a dataset of several tables, each with the columns given.
type tables map[string][]recipe.FieldInfo

func (d tables) EntityNames() []string {
	var names []string
	for name := range d {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}
func (d tables) FieldsOf(entity string) []recipe.FieldInfo { return d[entity] }
func (tables) ParentsOf(string) []recipe.ParentInfo        { return nil }
func (tables) RulesOf(string) []recipe.Rule                { return nil }
func (tables) PrimaryKeyOf(string) []string                { return nil }

// damageOf is one entry of a catalog, aimed at the types given.
func damageOf(id catalog.ID, types ...string) catalog.Entry {
	return catalog.Entry{
		ID: id, Layer: catalog.Layer(strings.SplitN(string(id), ".", 2)[0]), Summary: "damage",
		AppliesTo: catalog.AppliesTo{FieldTypes: types, Formats: []string{catalog.Any},
			Providers: []string{catalog.Any}},
		Expectation: catalog.Rejection, Confidence: catalog.Hard,
		Example: catalog.Example{Before: "before", After: "after"},
	}
}

// 🔴 Damage no table can carry is skipped once with the reason that is true of
// it, and ordered in no row.
//
// Until 2026-12-23 it was ordered in the rows the share chose and refused there,
// so a share of a tenth damaged one or two rows in a hundred (B-498). Every
// reason a manifest can give for the whole of a dataset is here, each beside
// damage of the same layer that can happen, which has to get every chosen row.
func TestDamageNothingCanCarryIsSkippedWithItsReason(t *testing.T) {
	text := recipe.FieldInfo{Name: "name", Type: "string"}
	ssn := recipe.FieldInfo{Name: "ssn", Type: "identifier", Scheme: "US.ssn"}
	limited := recipe.FieldInfo{Name: "code", Type: "integer"}

	digits := damageOf("L3.checksum.off_by_one", "identifier")
	digits.Requires = []capability.Name{capability.IdentifierCheckDigit}
	foreign := damageOf("L3.checksum.off_by_one", "identifier")
	foreign.AppliesTo.Providers = []string{"iban"}
	longer := damageOf("L3.date.future_birthdate", "string")
	longer.Requires = []capability.Name{capability.SchemaMaxLength}

	everything := capability.NewSet(capability.All()...)
	for _, each := range []struct {
		name     string
		damage   catalog.Entry
		missing  bool
		can      capability.Set
		rows     int
		excluded string
		kind     manifest.FailureKind
		says     string
	}{
		{"this build does not carry it out", damageOf("L3.checksum.off_by_one", "string"), true,
			everything, 10, "", manifest.Unimplemented, "no implementation"},
		{"the run cannot do what it needs", longer, false,
			capability.NewSet(), 10, "", manifest.RunLacksCapability, "which this run does not have"},
		{"no table holds two records", damageOf("L5.unique.duplicate_key", "string"), false,
			everything, 1, "", manifest.RunLacksCapability, "holds more than one"},
		{"the policy closes the one column", damageOf("L3.checksum.off_by_one", "integer"), false,
			everything, 10, "code", manifest.ExcludedByPolicy, `leaves alone the only columns that could take this damage: "code"`},
		{"no column follows its scheme", foreign, false,
			everything, 10, "", manifest.SchemeNotCovered, `"ssn", holds US.ssn values, and this damage applies to iban`},
		{"the scheme has not what it needs", digits, false,
			everything, 10, "", manifest.SchemeNotCovered, `"ssn", holds US.ssn values, and this damage needs`},
		{"no column has what it needs", longer, false,
			everything, 10, "", manifest.RunLacksCapability, "this damage needs a column with a declared maximum length"},
		{"no column is of its type", damageOf("L3.checksum.off_by_one", "date"), false,
			everything, 10, "", manifest.FieldTypeNotCovered, "columns of type date"},
	} {
		t.Run(each.name, func(t *testing.T) {
			happens := damageOf("L2.string.empty", "string")
			catalogued := described(t, happens, each.damage)
			carried := registry{happens.ID: stated{happens.ID, mutator.Done("")}}
			if !each.missing {
				carried[each.damage.ID] = stated{each.damage.ID, mutator.Done("damaged")}
			}
			policy := recipe.Policy{Layers: []string{"L2", string(each.damage.Layer)}, Rows: "100%"}
			if each.excluded != "" {
				policy.ExcludeFields = []string{each.excluded}
			}
			selector, err := corrupt.NewSelector(policy, tables{"customer": {text, ssn, limited}},
				corrupt.New(catalogued, carried, declaresOnly{}, each.can, seed.New("skipped")),
				[]dataset.Table{{Entity: "customer", Rows: each.rows}})
			if err != nil {
				t.Fatalf("the selector refused this policy: %v", err)
			}
			skipped := selector.Skipped()
			if len(skipped) != 1 {
				t.Fatalf("%d kinds were skipped, want one: %+v", len(skipped), skipped)
			}
			if skipped[0].Mutator != each.damage.ID || skipped[0].FailureKind != each.kind ||
				!strings.Contains(skipped[0].FailureReason, each.says) {
				t.Errorf("skipped %+v, want %s as %s saying %q", skipped[0], each.damage.ID, each.kind, each.says)
			}
			everyRowIsOrdered(t, selector, each.rows, happens.ID)
		})
	}
}

// everyRowIsOrdered requires every record of the customer table to be ordered
// the damage given and nothing beside it.
func everyRowIsOrdered(t *testing.T, selector *corrupt.Selector, rows int, damage catalog.ID) {
	t.Helper()
	for row := range rows {
		orders := selector.Orders("customer", row)
		if len(orders) != 1 || orders[0].Mutator != damage {
			t.Errorf("row %d was ordered %+v, want the damage that can happen", row, orders)
		}
	}
}

// Every kind of damage of the named layers is either ordered in some row or
// skipped, and never both, so nothing a policy asked for goes without a word.
func TestEveryKindIsEitherOrderedOrSkipped(t *testing.T) {
	entries := []catalog.Entry{
		damageOf("L2.string.empty", "string"), damageOf("L2.number.negative", "integer"),
		damageOf("L2.date.impossible", "date"), damageOf("L3.checksum.off_by_one", "identifier"),
	}
	selector := selectorFor(t, recipe.Policy{Layers: []string{"L2", "L3"}, Rows: "100%"},
		described(t, entries...), tables{
			"customer": {{Name: "name", Type: "string"}},
			"order":    {{Name: "total", Type: "integer"}},
		})
	told := map[catalog.ID]string{}
	for _, entity := range []string{"customer", "order"} {
		for row := range 20 {
			for _, order := range selector.Orders(entity, row) {
				told[order.Mutator] = "ordered"
			}
		}
	}
	for _, skipped := range selector.Skipped() {
		if told[skipped.Mutator] != "" {
			t.Errorf("%s was ordered and is named as skipped", skipped.Mutator)
		}
		told[skipped.Mutator] = "skipped"
	}
	for _, entry := range entries {
		if told[entry.ID] == "" {
			t.Errorf("%s was neither ordered nor named as skipped", entry.ID)
		}
	}
}

// Damage goes to the tables that can carry it, and to no other.
//
// Found by a measurement on 2026-12-23: damage to an identifier that disagrees
// with the gender beside it was ordered in a table with no gender column, where
// there was nothing to disagree with.
func TestDamageIsOrderedOnlyInTablesThatCanCarryIt(t *testing.T) {
	disagrees := damageOf("L4.coherence.national_id_vs_gender", "identifier")
	disagrees.Requires = []capability.Name{capability.SchemaEncodedGender}
	pesel := recipe.FieldInfo{Name: "pesel", Type: "identifier", Scheme: "PL.pesel"}
	beside := pesel
	beside.GenderIn = "gender"
	selector := selectorFor(t, recipe.Policy{Layers: []string{"L4"}, Rows: "100%"},
		described(t, disagrees), tables{
			"badge":  {pesel},
			"person": {{Name: "gender", Type: "string"}, beside},
		})
	if skipped := selector.Skipped(); len(skipped) != 0 {
		t.Fatalf("damage one of the tables can carry was skipped: %+v", skipped)
	}
	if orders := selector.Orders("badge", 0); len(orders) != 0 {
		t.Errorf("a table with no gender was ordered %+v", orders)
	}
	if orders := selector.Orders("person", 0); len(orders) != 1 || orders[0].Field != "pesel" {
		t.Errorf("a table with a gender was ordered %+v, want damage to pesel", orders)
	}
	// The rows of the table that can carry nothing are rows, and none is chosen.
	said := selector.Expected()
	if said.Rows != 2*manyRows || said.Chosen != manyRows || said.Defects != manyRows {
		t.Errorf("the count says %+v of two tables of %d rows, one of which can carry nothing", said, manyRows)
	}
}

// A reason names the table of a column when the data has several, and counts the
// columns past the third.
func TestAReasonSaysWhichTableAColumnIsIn(t *testing.T) {
	var numbers []recipe.FieldInfo
	names := []string{"a", "b", "c", "d", "e"}
	for _, name := range names {
		numbers = append(numbers, recipe.FieldInfo{Name: name, Type: "integer"})
	}
	selector := selectorFor(t, recipe.Policy{Layers: []string{"L2"}, Rows: "100%", ExcludeFields: names},
		described(t, damageOf("L2.number.negative", "integer")), tables{
			"customer": {{Name: "name", Type: "string"}},
			"order":    append(numbers, recipe.FieldInfo{Name: "note", Type: "string"}),
		})
	skipped := selector.Skipped()
	if len(skipped) != 1 {
		t.Fatalf("%d kinds were skipped, want one: %+v", len(skipped), skipped)
	}
	if want := `"order.a", "order.b", "order.c" and 2 more`; !strings.HasSuffix(skipped[0].FailureReason, want) {
		t.Errorf("the reason ends %q, want it to end %q", skipped[0].FailureReason, want)
	}
}

// A layer named twice asks for nothing more than a layer named once.
//
// It used to put every entry of the layer in the walk twice, so the layer got
// twice the rows of the one beside it.
func TestALayerNamedTwiceCountsOnce(t *testing.T) {
	described := aCatalog(t, "L2.a.one", "L3.b.two")
	ordered := func(layers ...string) map[catalog.ID]int {
		selector := selectorFor(t, recipe.Policy{Layers: layers, Rows: "100%"}, described, aView("name"))
		counts := map[catalog.ID]int{}
		for row := range 12 {
			for _, order := range selector.Orders("customer", row) {
				counts[order.Mutator]++
			}
		}
		return counts
	}
	if got := ordered("L2", "L3", "L2"); got["L2.a.one"] != 6 || got["L3.b.two"] != 6 {
		t.Errorf("twelve rows were shared %v, want six each", got)
	}
}

// 🔴 A table that grows moves none of the damage of the tables after it.
//
// The walk over the kinds of damage was one for the whole dataset, so ten more
// customers moved the damage of every order after them, under the same seed.
func TestATableThatGrowsMovesNoDamageOfAnother(t *testing.T) {
	described := aCatalog(t, "L2.a.one", "L2.b.two", "L2.c.three")
	inOrders := func(customers int) string {
		view := tables{"customer": {{Name: "name", Type: "string"}}, "order": {{Name: "note", Type: "string"}}}
		done := registry{}
		for _, entry := range described.Entries() {
			done[entry.ID] = stated{entry.ID, mutator.Done("damaged")}
		}
		selector, err := corrupt.NewSelector(recipe.Policy{Layers: []string{"L2"}, Rows: "50%"}, view,
			corrupt.New(described, done, noSchemes{}, capability.NewSet(), seed.New("grows")),
			[]dataset.Table{{Entity: "customer", Rows: customers}, {Entity: "order", Rows: 20}})
		if err != nil {
			t.Fatalf("the selector refused this policy: %v", err)
		}
		for row := range customers {
			selector.Orders("customer", row)
		}
		var damage []string
		for row := range 20 {
			for _, order := range selector.Orders("order", row) {
				damage = append(damage, fmt.Sprintf("%d %s", row, order.Mutator))
			}
		}
		return strings.Join(damage, "\n")
	}
	if few, more := inOrders(10), inOrders(31); few != more || few == "" {
		t.Errorf("with 10 customers the orders were damaged\n%s\nand with 31\n%s", few, more)
	}
}
