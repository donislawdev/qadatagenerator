package format_test

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/format"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// sentBody is a body as it was handed on, with what it was before its damage.
type sentBody struct {
	records  string
	bytes    string
	object   dataset.Body
	original string
}

// keepBodies returns a writer of bodies and where they land.
func keepBodies(t *testing.T, rec recipe.Recipe, sent ...string) (*format.Bodies, *[]sentBody) {
	t.Helper()
	var kept []sentBody
	writer, err := format.NewBodies(rec, values.New(rec.Locale, rec.Seed), sent, generate.NeverStops{},
		func(body format.Body) error {
			var records []string
			for _, rows := range body.Records {
				records = append(records, rows.String())
			}
			kept = append(kept, sentBody{records: strings.Join(records, ", "), bytes: string(body.Bytes),
				object: body.Object, original: string(body.Original())})
			return nil
		})
	if err != nil {
		t.Fatalf("the bodies were refused: %v", err)
	}
	return writer, &kept
}

// bodiesBy hands tables to the writer of bodies directly.
func bodiesBy(t *testing.T, rec recipe.Recipe, sent []string, tables ...table) []sentBody {
	t.Helper()
	writer, kept := keepBodies(t, rec, sent...)
	for _, one := range tables {
		if err := writer.Begin(one.planned); err != nil {
			t.Fatal(err)
		}
		for _, record := range one.records {
			if err := writer.Write(record); err != nil {
				t.Fatal(err)
			}
		}
		if err := writer.End(one.planned); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Finish(); err != nil {
		t.Fatal(err)
	}
	return *kept
}

// generatedBodies runs a recipe into the writer of bodies.
func generatedBodies(t *testing.T, rec recipe.Recipe, sent ...string) []sentBody {
	t.Helper()
	source := values.New(rec.Locale, rec.Seed)
	plan, err := generate.Prepare(rec, source, generate.NeverStops{})
	if err != nil {
		t.Fatal(err)
	}
	writer, kept := keepBodies(t, rec, sent...)
	if err := generate.Run(plan, rec, source, writer, generate.NeverStops{}); err != nil {
		t.Fatal(err)
	}
	return *kept
}

// named is the key by which a record inside another one names it in a file.
var named = regexp.MustCompile(`,"(customer|order)":[0-9]+`)

// 🔴 A body is the line the jsonl form writes, byte for byte, with the records
// that belong to it inside. Two spellings of one record would have somebody who
// imports the file and sends the requests testing with two datasets. Only the key
// by which a record names the one around it is left out, as nobody asked for it
// and an application taking exactly what it knows would refuse every record.
func TestABodyIsTheLineOfTheRecord(t *testing.T) {
	rec := threeLevels(false)
	rec.Output.Format = format.NameJSONL
	lines := strings.SplitAfter(run(t, rec, asJSON).written["customer.jsonl"].String(), "\n")
	bodies := generatedBodies(t, rec, "customer")
	if len(bodies) != 2 || len(lines) != 3 {
		t.Fatalf("there are %d bodies and %d lines, want 2 and 3", len(bodies), len(lines))
	}
	for at, body := range bodies {
		if line := named.ReplaceAllString(lines[at], ""); body.bytes+"\n" != line || line == lines[at] {
			t.Errorf("body %d is\n%s\nand its line\n%s", at+1, body.bytes, lines[at])
		}
		if body.original != body.bytes {
			t.Errorf("body %d has no damage and was before it\n%s", at+1, body.original)
		}
	}
	want := []string{"customer row 1, order rows 1-2, item rows 1-4", "customer row 2, order rows 3-4, item rows 5-8"}
	for at, body := range bodies {
		if body.records != want[at] {
			t.Errorf("body %d carries %q rather than %q", at+1, body.records, want[at])
		}
	}
}

// A table with an address of its own is sent on its own and is gone from the
// record it belongs to, and each record goes after the one it names. A table
// nobody sends reaches a request only inside one that is sent.
func TestATableWithItsOwnAddressLeavesTheRecordItBelongsTo(t *testing.T) {
	for _, given := range []struct {
		sent []string
		want []string
	}{
		{[]string{"customer", "order", "item"}, []string{"customer row 1", "customer row 2", "order row 1", "order row 2",
			"order row 3", "order row 4", "item row 1", "item row 2", "item row 3", "item row 4", "item row 5",
			"item row 6", "item row 7", "item row 8"}},
		{[]string{"customer", "order"}, []string{"customer row 1", "customer row 2", "order row 1, item rows 1-2",
			"order row 2, item rows 3-4", "order row 3, item rows 5-6", "order row 4, item rows 7-8"}},
		{[]string{"customer", "item"}, []string{"customer row 1, order rows 1-2", "customer row 2, order rows 3-4",
			"item row 1", "item row 2", "item row 3", "item row 4", "item row 5", "item row 6", "item row 7", "item row 8"}},
		{[]string{"order"}, []string{"order row 1, item rows 1-2", "order row 2, item rows 3-4",
			"order row 3, item rows 5-6", "order row 4, item rows 7-8"}},
	} {
		var got []string
		for _, body := range generatedBodies(t, threeLevels(false), given.sent...) {
			got = append(got, body.records)
			for _, apart := range given.sent {
				if strings.Contains(body.bytes, `"`+apart+`":[`) {
					t.Errorf("%v: %s holds the records of %s, which are sent on their own", given.sent, body.records, apart)
				}
			}
		}
		if !slices.Equal(got, given.want) {
			t.Errorf("%v: the bodies carry\n%q\nrather than\n%q", given.sent, got, given.want)
		}
	}
}

// Travels answers for a table what the bodies then do with it.
func TestATableTravelsWhenItOrOneAboveItIsSent(t *testing.T) {
	rec := threeLevels(false)
	rec.Entities = append(rec.Entities, recipe.Entity{Name: "alone"})
	for _, given := range []struct {
		sent   []string
		travel []string
	}{
		{[]string{"customer"}, []string{"customer", "order", "item"}},
		{[]string{"order"}, []string{"order", "item"}},
		{[]string{"item", "alone"}, []string{"item", "alone"}},
		{nil, nil},
	} {
		var got []string
		for _, entity := range rec.Entities {
			if format.Travels(rec, given.sent, entity.Name) {
				got = append(got, entity.Name)
			}
		}
		if !slices.Equal(got, given.travel) {
			t.Errorf("sending %v, the tables that travel are %v rather than %v", given.sent, got, given.travel)
		}
	}
	if format.Travels(rec, []string{"customer"}, "nobody") {
		t.Error("a table the recipe does not have travels")
	}
}

// before is a record of the given values, held as what a damaged one was.
func before(values ...string) *dataset.Record {
	return &dataset.Record{Values: values, Parent: dataset.NoParent}
}

// 🔴 The record sent once more is the one from before the damage: its values, its
// object and its closing brace, and the key its children knew it by. An original
// that kept any of the damage would be refused for it, and the damaged one would
// look as if nothing had been proved.
func TestTheOriginalOfABodyHasNoneOfTheDamage(t *testing.T) {
	entity := recipe.Entity{Name: "t", Fields: append(fieldsOf("integer", "a"), fieldsOf("", "b")...)}
	for _, given := range []struct {
		what   string
		object dataset.Object
		cells  []any
		body   string
	}{
		{"a value", dataset.Object{Before: before("1", "x")}, []any{"9", "x"}, `{"a":9,"b":"x"}`},
		{"a key gone", dataset.Object{Cells: map[int]dataset.Cell{0: {Gone: true}}, Before: before("1", "x")},
			[]any{"1", "x"}, `{"b":"x"}`},
		{"a brace", dataset.Object{Body: dataset.BodyUnclosed, Before: before("1", "x")}, []any{"1", "x"}, `{"a":1,"b":"x"`},
		{"nothing sent", dataset.Object{Body: dataset.BodyEmpty, Before: before("1", "x")}, []any{"1", "x"}, ``},
		{"another name for the type", dataset.Object{Body: dataset.BodyMislabelled, Before: before("1", "x")},
			[]any{"1", "x"}, `{"a":1,"b":"x"}`},
	} {
		bodies := bodiesBy(t, objectRecipe(format.NameCSV, entity), []string{"t"}, damagedRow(entity, given.object, given.cells...))
		if len(bodies) != 1 {
			t.Fatalf("%s: there are %d bodies", given.what, len(bodies))
		}
		if got := bodies[0]; got.bytes != given.body || got.object != given.object.Body {
			t.Errorf("%s: the body is %q (%v) rather than %q", given.what, got.bytes, got.object, given.body)
		}
		if got, want := bodies[0].original, `{"a":1,"b":"x"}`; got != want {
			t.Errorf("%s: the original is %q rather than %q", given.what, got, want)
		}
	}
}

// 🔴 A child sent on its own names its parent by the key the parent was sent with,
// and one inside its parent names none, with the damage and without it.
func TestARecordNamesItsParentOnlyWhereItStandsAlone(t *testing.T) {
	rec := twoTables(recipe.Output{Format: format.NameCSV}, "id", "n")
	rec.Entities[0].PrimaryKey = []string{"id"}
	parent := damagedRow(rec.Entities[0], dataset.Object{Before: before("1")}, "7")
	parent.records = append([]dataset.Record{{Values: []string{"5"}, Parent: dataset.NoParent}}, parent.records...)
	child := oneRow(rec.Entities[1], "4")
	child.records = append(child.records, dataset.Record{Values: []string{"6"}, Parent: 0})
	child.records[0].Parent, child.planned.Parent = 1, "parent"

	bodies := append(bodiesBy(t, rec, []string{"parent"}, parent, child),
		bodiesBy(t, rec, []string{"child"}, parent, child)...)
	if len(bodies) != 4 {
		t.Fatalf("there are %d bodies rather than 4", len(bodies))
	}
	for at, want := range []sentBody{
		{bytes: `{"id":5,"child":[{"n":6}]}`, original: `{"id":5,"child":[{"n":6}]}`},
		{bytes: `{"id":7,"child":[{"n":4}]}`, original: `{"id":1,"child":[{"n":4}]}`},
		{bytes: `{"n":4,"parent":7}`, original: `{"n":4,"parent":1}`},
		{bytes: `{"n":6,"parent":5}`, original: `{"n":6,"parent":5}`},
	} {
		if bodies[at].bytes != want.bytes || bodies[at].original != want.original {
			t.Errorf("body %d is\n%s\nand its original\n%s\nrather than\n%s\nand\n%s",
				at+1, bodies[at].bytes, bodies[at].original, want.bytes, want.original)
		}
	}
}

// A field named after a table that would stand inside the record is refused, and
// sending that table to an address of its own is the way out the refusal names.
func TestABodyRefusesTwoThingsUnderOneKey(t *testing.T) {
	rec := twoTables(recipe.Output{Format: format.NameCSV}, "child", "n")
	refused := format.BodiesFit(rec, []string{"parent"})
	if fault.KindOf(refused) != fault.Config || !strings.Contains(fault.InsteadOf(refused), "address of its own") {
		t.Errorf("a field and a table under one key were answered with %v", refused)
	}
	if err := format.BodiesFit(rec, []string{"parent", "child"}); err != nil {
		t.Errorf("the table sent on its own is still refused: %v", err)
	}
}

// A refusal of whoever takes the bodies ends the run, whichever way they come.
func TestABodyNobodyTakesEndsTheRun(t *testing.T) {
	full := errors.New("no room")
	for _, sent := range [][]string{{"item"}, {"customer"}} {
		rec, taken := threeLevels(false), 0
		source := values.New(rec.Locale, rec.Seed)
		plan, err := generate.Prepare(rec, source, generate.NeverStops{})
		if err != nil {
			t.Fatal(err)
		}
		writer, err := format.NewBodies(rec, source, sent, generate.NeverStops{}, func(format.Body) error {
			taken++
			return full
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := generate.Run(plan, rec, source, writer, generate.NeverStops{}); !errors.Is(err, full) || taken != 1 {
			t.Errorf("sending %v: the run ended with %v after %d bodies", sent, err, taken)
		}
	}
}
