package format_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/format"
	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
)

// damagedRow is a table of one row whose object damage reached.
func damagedRow(entity recipe.Entity, object dataset.Object, cells ...any) table {
	made := oneRow(entity, cells...)
	made.records[0].Object = &object
	return made
}

// 🔴 The object holds what the damage left in it and nothing else about it
// changes: no comma too many where a key went, and the other fields as they
// were. The values of the record are not touched, which the comma separated form shows.
func TestTheObjectHoldsWhatDamageLeftInIt(t *testing.T) {
	entity := recipe.Entity{Name: "t", Fields: append(fieldsOf("integer", "a", "b"), fieldsOf("", "c.d", "c.e")...)}
	cells := func(at int, cell dataset.Cell) dataset.Object {
		return dataset.Object{Cells: map[int]dataset.Cell{at: cell}}
	}
	for _, given := range []struct {
		what   string
		object dataset.Object
		want   string
	}{
		{"nothing", dataset.Object{}, `{"a":1,"b":2,"c":{"d":"x","e":"y"}}`},
		{"the first key gone", cells(0, dataset.Cell{Gone: true}), `{"b":2,"c":{"d":"x","e":"y"}}`},
		{"a middle key gone", cells(1, dataset.Cell{Gone: true}), `{"a":1,"c":{"d":"x","e":"y"}}`},
		{"a key inside an object gone", cells(2, dataset.Cell{Gone: true}), `{"a":1,"b":2,"c":{"e":"y"}}`},
		{"every key of an object gone", dataset.Object{Cells: map[int]dataset.Cell{2: {Gone: true}, 3: {Gone: true}}},
			`{"a":1,"b":2,"c":{}}`},
		{"every key gone", dataset.Object{Cells: map[int]dataset.Cell{
			0: {Gone: true}, 1: {Gone: true}, 2: {Gone: true}, 3: {Gone: true}}}, `{"c":{}}`},
		{"a null", cells(1, dataset.Cell{JSON: "null"}), `{"a":1,"b":null,"c":{"d":"x","e":"y"}}`},
		{"a number in quotes", cells(0, dataset.Cell{JSON: `"1"`}), `{"a":"1","b":2,"c":{"d":"x","e":"y"}}`},
		{"a key twice", cells(1, dataset.Cell{JSON: "null", Twice: true}),
			`{"a":1,"b":2,"b":null,"c":{"d":"x","e":"y"}}`},
		{"a key nobody asked for", dataset.Object{Extra: []dataset.Member{{Key: "k", JSON: `"v"`}}},
			`{"a":1,"b":2,"c":{"d":"x","e":"y"},"k":"v"}`},
		{"no closing brace", dataset.Object{Body: dataset.BodyUnclosed}, `{"a":1,"b":2,"c":{"d":"x","e":"y"}`},
		// These two are about a request, and a line of a file is not one.
		{"an empty body", dataset.Object{Body: dataset.BodyEmpty}, `{"a":1,"b":2,"c":{"d":"x","e":"y"}}`},
		{"another content type", dataset.Object{Body: dataset.BodyMislabelled}, `{"a":1,"b":2,"c":{"d":"x","e":"y"}}`},
	} {
		row := damagedRow(entity, given.object, "1", "2", "x", "y")
		if got := writtenBy(t, objectRecipe(format.NameJSONL, entity), row).written["t.jsonl"].String(); got != given.want+"\n" {
			t.Errorf("%s: the line is\n%s\nrather than\n%s", given.what, got, given.want)
		}
		plain := writtenBy(t, objectRecipe(format.NameCSV, entity), row).written["t.csv"].String()
		if !strings.Contains(plain, "1,2,x,y") {
			t.Errorf("%s: the comma separated form holds %q rather than the record whole", given.what, plain)
		}
	}
}

// 🔴 In an array the closing brace of a record stays, whatever damage was
// ordered. Without it the reader would lose every record of the file, and the
// manifest speaks of one.
func TestABraceIsNeverLeftOutOfAnArray(t *testing.T) {
	entity := recipe.Entity{Name: "t", Fields: fieldsOf("integer", "a")}
	row := damagedRow(entity, dataset.Object{Body: dataset.BodyUnclosed}, "1")
	files := writtenBy(t, objectRecipe(format.NameJSON, entity), row)
	if got := files.written["t.json"].String(); !json.Valid([]byte(got)) {
		t.Errorf("one record took the whole file with it: %s", got)
	}
}

// 🔴 A child names its parent by the number the parent is written with. Damage
// that put another number in the object of the parent leaves nobody holding the
// old one, and the child would be refused for something never done to it.
func TestAChildFollowsTheNumberDamageWroteInItsParent(t *testing.T) {
	const beyond = "9007199254740993"
	rec := twoTables(recipe.Output{Format: format.NameJSONL, FilePerEntity: true}, "id", "n")
	rec.Entities[0].PrimaryKey = []string{"id"}
	for _, given := range []struct {
		what string
		cell dataset.Cell
		want string
	}{
		{"another number", dataset.Cell{JSON: beyond}, beyond},
		{"the number in quotes", dataset.Cell{JSON: `"1"`}, "1"},
		{"a null", dataset.Cell{JSON: "null"}, "1"},
		{"no key", dataset.Cell{Gone: true}, "1"},
		{"a second key", dataset.Cell{JSON: "7", Twice: true}, "1"},
	} {
		parent := damagedRow(rec.Entities[0], dataset.Object{Cells: map[int]dataset.Cell{0: given.cell}}, "1")
		child := oneRow(rec.Entities[1], "5")
		child.records[0].Parent, child.planned.Parent = 0, "parent"
		files := writtenBy(t, rec, parent, child)
		if got, want := files.written["child.jsonl"].String(), `{"n":5,"parent":`+given.want+"}\n"; got != want {
			t.Errorf("%s: the child is %s rather than %s", given.what, got, want)
		}
		if parent.records[0].Values[0] != "1" {
			t.Errorf("%s: the value of the parent became %s", given.what, parent.records[0].Values[0])
		}
	}
}

// A record inside another one is no document of its own, so its table cannot
// lose a brace and the table around it can.
func TestOnlyATableWithLinesOfItsOwnHoldsDocuments(t *testing.T) {
	root, inside := dataset.Table{Entity: "parent"}, dataset.Table{Entity: "child", Parent: "parent"}
	for _, given := range []struct {
		what   string
		output recipe.Output
		table  dataset.Table
		want   bool
	}{
		{"a line", recipe.Output{Format: format.NameJSONL}, root, true},
		{"a record inside a line", recipe.Output{Format: format.NameJSONL}, inside, false},
		{"a line of a child in its own file", recipe.Output{Format: format.NameJSONL, FilePerEntity: true}, inside, true},
		{"a record of an array", recipe.Output{Format: format.NameJSON}, root, false},
		{"a row of values", recipe.Output{Format: format.NameCSV}, root, false},
	} {
		can := capability.NewSet(format.CapabilitiesIn(given.output, given.table)...)
		if got := can.Has(capability.FormatJSONRecord); got != given.want {
			t.Errorf("%s is a document of its own: %v, want %v", given.what, got, given.want)
		}
	}
}
