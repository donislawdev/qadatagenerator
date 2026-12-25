package corrupt_test

import (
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

// objectDamage is one kind of damage to an object and what it leaves of it. The
// first is aimed at a column, and the others at the record.
var objectDamage = map[catalog.ID]mutator.Outcome{
	"L2.json.null_value":     mutator.Reshaped(dataset.Cell{JSON: "null"}),
	"L2.json.number_as_text": mutator.Respelled("Anna", `"Anna"`),
	"L2.json.missing_key":    mutator.Reshaped(dataset.Cell{Gone: true}),
	"L2.json.unknown_key":    mutator.Added(dataset.Member{Key: "extra", JSON: `"x"`}),
	"L1.json.empty_body":     mutator.Rebodied(dataset.BodyEmpty),
}

// ofTheRecord are the ones that name no column.
var ofTheRecord = []catalog.ID{"L2.json.unknown_key", "L1.json.empty_body"}

func objectEngine(t *testing.T) corrupt.Engine {
	t.Helper()
	var entries []catalog.Entry
	held := registry{}
	for id, outcome := range objectDamage {
		aimed := "string"
		if slices.Contains(ofTheRecord, id) {
			aimed = catalog.None
		}
		entry := damageOf(id, aimed)
		entry.Reversible = true
		entry.Requires = []capability.Name{capability.FormatJSON}
		entries = append(entries, entry)
		held[id] = stated{id, outcome}
	}
	return corrupt.New(described(t, entries...), held, noSchemes{},
		capability.NewSet(capability.FormatJSON), seed.New("objects"))
}

func objectOrder(id catalog.ID) corrupt.Order {
	order := corrupt.Order{ID: "d1", Mutator: id, Entity: "person", Row: 1, Field: "name"}
	if slices.Contains(ofTheRecord, id) {
		order.Field = ""
	}
	return order
}

func annas() *aRow { return &aRow{values: map[string]string{"name": "Anna"}} }

// 🔴 The entry says what is in the object now and nothing it could not know:
// no value after a key that is gone, the exact JSON where a text cannot say it,
// the added key as the place, and a value before only where there was one.
func TestTheEntryOfDamageToAnObjectSaysWhatIsLeft(t *testing.T) {
	for id, want := range map[catalog.ID]manifest.Defect{
		"L2.json.null_value": {Location: manifest.Location{Field: "name"},
			HasValueBefore: true, ValueBefore: "Anna", JSONAfter: "null"},
		"L2.json.number_as_text": {Location: manifest.Location{Field: "name"},
			HasValueBefore: true, ValueBefore: "Anna", HasValueAfter: true, ValueAfter: "Anna", JSONAfter: `"Anna"`},
		"L2.json.missing_key": {Location: manifest.Location{Field: "name"},
			HasValueBefore: true, ValueBefore: "Anna"},
		"L2.json.unknown_key": {Location: manifest.Location{Path: "extra"}, JSONAfter: `"x"`},
		"L1.json.empty_body":  {},
	} {
		entry, change, wrote := objectEngine(t).ApplyInRow(objectOrder(id), annas().row())
		if !entry.Applied || !wrote {
			t.Errorf("%s did not happen: %s", id, entry.FailureReason)
			continue
		}
		got := manifest.Defect{Location: manifest.Location{Field: entry.Location.Field, Path: entry.Location.Path},
			HasValueBefore: entry.HasValueBefore, ValueBefore: entry.ValueBefore,
			HasValueAfter: entry.HasValueAfter, ValueAfter: entry.ValueAfter, JSONAfter: entry.JSONAfter}
		if !sameEntry(got, want) {
			t.Errorf("%s is recorded as %+v, want %+v", id, got, want)
		}
		if change.OfValue() {
			t.Errorf("%s would write %q over the value of the record", id, change.Value)
		}
		if _, problems := manifest.New("0.3", manifest.Run{GeneratedAt: "2026-12-24T00:00:00Z", Seed: "s",
			Locale: "en-US", CatalogVersion: "0.1", RowsTotal: 1, RowsMutated: 1},
			[]manifest.Defect{entry}); len(problems) != 0 {
			t.Errorf("%s left an entry the manifest refuses: %v", id, problems)
		}
	}
}

func sameEntry(got, want manifest.Defect) bool {
	return got.Location.Field == want.Location.Field && got.Location.Path == want.Location.Path &&
		got.HasValueBefore == want.HasValueBefore && got.ValueBefore == want.ValueBefore &&
		got.HasValueAfter == want.HasValueAfter && got.ValueAfter == want.ValueAfter &&
		got.JSONAfter == want.JSONAfter
}

// 🔴 Damage to the whole object stands alone in its record, whichever of the two
// was ordered first. A body that does not parse is refused before any field of
// it is read, so an entry beside it promises a reaction nothing could cause.
func TestDamageToTheWholeObjectStandsAlone(t *testing.T) {
	for _, given := range []struct {
		what    string
		id      catalog.ID
		row     corrupt.Row
		happens bool
	}{
		{"the whole object of an untouched record", "L1.json.empty_body", corrupt.Row{}, true},
		{"the whole object after a value", "L1.json.empty_body", corrupt.Row{Damaged: true}, false},
		{"a value after the whole object", "L2.json.null_value", corrupt.Row{Damaged: true, Broken: true}, false},
		{"a key after the whole object", "L2.json.unknown_key", corrupt.Row{Damaged: true, Broken: true}, false},
		{"a value after another value", "L2.json.null_value", corrupt.Row{Damaged: true}, true},
	} {
		row := given.row
		row.Cell = annas().cell
		entry, _, wrote := objectEngine(t).ApplyInRow(objectOrder(given.id), row)
		if entry.Applied != given.happens || wrote != given.happens {
			t.Errorf("%s: happened %v, wrote %v, want %v", given.what, entry.Applied, wrote, given.happens)
		}
		if !given.happens && (entry.FailureKind != manifest.DeclinedByMutator ||
			!strings.Contains(entry.FailureReason, "this record")) {
			t.Errorf("%s: the entry says %s, %q", given.what, entry.FailureKind, entry.FailureReason)
		}
	}
}

// Damage to a record handed a column by name is refused rather than written
// into a cell it has nothing to do with.
func TestDamageToARecordIsNotPutInAColumn(t *testing.T) {
	order := objectOrder("L1.json.empty_body")
	order.Field = "name"
	if entry, _, wrote := objectEngine(t).ApplyInRow(order, annas().row()); entry.Applied || wrote {
		t.Errorf("damage to a whole object landed on a column: %+v", entry)
	}
}

// 🔴 Damage is ordered only in a table some output shows it in, and an entry
// says when the data file is not that output.
func TestDamageGoesWhereAnOutputShowsIt(t *testing.T) {
	json := capability.NewSet(capability.FormatJSON)
	for _, given := range []struct {
		what    string
		reach   corrupt.Reach
		ordered bool
		onlyIn  manifest.Output
	}{
		{"a file of objects", corrupt.Reach{File: json}, true, ""},
		{"a file of rows and requests", corrupt.Reach{Requests: json}, true, manifest.InRequests},
		{"both", corrupt.Reach{File: json, Requests: json}, true, ""},
		{"a file of rows alone", corrupt.Reach{}, false, ""},
	} {
		engine := objectEngine(t).Within(map[string]corrupt.Reach{"person": given.reach})
		names := tables{"person": {{Name: "name", Type: "string"}}}
		selector, err := corrupt.NewSelector(recipe.Policy{Layers: []string{"L2"}, Rows: "100%"}, names, engine,
			[]dataset.Table{{Entity: "person", Columns: []string{"name"}, Rows: 10}})
		if err != nil {
			t.Fatal(err)
		}
		orders := selector.Orders("person", 0)
		if (len(orders) > 0) != given.ordered {
			t.Errorf("%s: %d orders in a row, want any: %v", given.what, len(orders), given.ordered)
		}
		for _, one := range selector.Skipped() {
			if given.ordered || one.FailureKind != manifest.RunLacksCapability ||
				!strings.Contains(one.FailureReason, "no table it could be put in is written that way") {
				t.Errorf("%s: skipped %s because %q", given.what, one.Mutator, one.FailureReason)
			}
		}
		entry, _, _ := engine.ApplyInRow(objectOrder("L2.json.null_value"), annas().row())
		if entry.Applied != given.ordered || entry.OnlyIn != given.onlyIn {
			t.Errorf("%s: happened %v and is only in %q, want %v and %q", given.what,
				entry.Applied, entry.OnlyIn, given.ordered, given.onlyIn)
		}
	}
}
