package format_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/donislawdev/qadatagenerator/internal/adapter/format"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// objectForms are the forms that write objects.
var objectForms = []string{format.NameJSON, format.NameJSONL}

// objectRecipe is a recipe for one of the object forms, a file for each table.
func objectRecipe(form string, entities ...recipe.Entity) recipe.Recipe {
	return recipe.Recipe{
		Version: "0.1", Seed: "objects", Locale: "en-US",
		Output:   recipe.Output{Format: form, FilePerEntity: true},
		Entities: entities,
	}
}

// oneRow is a table of one row holding the given values, one for each field of
// an entity. A value that is nil is a cell that holds none.
func oneRow(entity recipe.Entity, cells ...any) table {
	record := dataset.Record{Parent: dataset.NoParent}
	for _, cell := range cells {
		text, given := cell.(string)
		record.Values = append(record.Values, text)
		record.Absent = append(record.Absent, !given)
	}
	return table{records: []dataset.Record{record},
		planned: dataset.Table{Entity: entity.Name, Columns: entity.FieldNames(), Rows: 1}}
}

// fieldsOf are fields of one type with the given names.
func fieldsOf(kind string, names ...string) []recipe.Field {
	fields := make([]recipe.Field, 0, len(names))
	for _, name := range names {
		fields = append(fields, recipe.Field{Name: name, Type: kind})
	}
	return fields
}

// A column of numbers holds numbers and a column of booleans true and false,
// written exactly as they were made, and a value in it that is not one stays
// the text it is. A column of anything else holds text whatever its values look
// like.
func TestAColumnOfNumbersOrBooleansIsWrittenWithoutQuotes(t *testing.T) {
	for _, each := range []struct{ kind, value, want string }{
		{"integer", "42", `42`},
		{"integer", "-7", `-7`},
		{"integer", "0", `0`},
		{"decimal", "10.50", `10.50`},
		{"decimal", "1e5", `1e5`},
		{"integer", "99999999999999999999999", `99999999999999999999999`},
		// What damage leaves in such a column, and what JSON has no number for.
		{"integer", "abc", `"abc"`},
		{"integer", "007", `"007"`},
		{"decimal", "1,5", `"1,5"`},
		{"decimal", "1 234.50", `"1 234.50"`},
		{"decimal", "+1", `"+1"`},
		{"decimal", ".5", `".5"`},
		{"decimal", "5.", `"5."`},
		{"integer", "", `""`},
		{"integer", " 42", `" 42"`},
		{"integer", "42\n", `"42\n"`},
		{"integer", "true", `"true"`},
		{"integer", "null", `"null"`},
		{"decimal", "NaN", `"NaN"`},
		{"integer", "[1]", `"[1]"`},
		{"boolean", "true", `true`},
		{"boolean", "false", `false`},
		{"boolean", "TRUE", `"TRUE"`},
		{"boolean", " true", `" true"`},
		{"boolean", "1", `"1"`},
		{"boolean", "null", `"null"`},
		{"boolean", "", `""`},
		// A column of text, and one of identifiers made of digits.
		{"", "42", `"42"`},
		{"", "true", `"true"`},
		{"date", "2024", `"2024"`},
	} {
		entity := recipe.Entity{Name: "t", Fields: fieldsOf(each.kind, "v")}
		for form, want := range map[string]string{
			format.NameJSON:  "[\n  {\n    \"v\": " + each.want + "\n  }\n]\n",
			format.NameJSONL: "{\"v\":" + each.want + "}\n",
		} {
			files := writtenBy(t, objectRecipe(form, entity), oneRow(entity, each.value))
			if got := files.written["t."+form].String(); got != want {
				t.Errorf("%q in a column of type %q is written in %s as\n%s\nrather than\n%s",
					each.value, each.kind, form, got, want)
			}
		}
	}
	digits := recipe.Entity{Name: "t", Fields: []recipe.Field{{Name: "v", Generator: "PL.pesel"}}}
	files := writtenBy(t, objectRecipe(format.NameJSONL, digits), oneRow(digits, "44051401359"))
	if got := files.written["t.jsonl"].String(); got != "{\"v\":\"44051401359\"}\n" {
		t.Errorf("an identifier made of digits is written as %s", got)
	}
}

// A cell with no value is null, and one holding the empty text is that text.
func TestACellWithNoValueIsNull(t *testing.T) {
	entity := recipe.Entity{Name: "t", Fields: fieldsOf("integer", "a", "b", "c")}
	files := writtenBy(t, objectRecipe(format.NameJSONL, entity), oneRow(entity, nil, "", "3"))
	if got, want := files.written["t.jsonl"].String(), "{\"a\":null,\"b\":\"\",\"c\":3}\n"; got != want {
		t.Errorf("the row is written as %s rather than %s", got, want)
	}
}

// A dot in a name puts the field inside an object, which stands where the first
// of its fields does. A name with nothing on one side of a dot stays one key.
func TestADotInANameOpensAnObject(t *testing.T) {
	entity := recipe.Entity{Name: "t", Fields: fieldsOf("",
		"id", "address.city", "name", "address.geo.lat", "address.geo.lon", "end.", ".start", "a..b", ".")}
	row := oneRow(entity, "1", "Kraków", "Ann", "50", "19", "e", "s", "d", "o")

	files := writtenBy(t, objectRecipe(format.NameJSONL, entity), row)
	want := `{"id":"1","address":{"city":"Kraków","geo":{"lat":"50","lon":"19"}},"name":"Ann",` +
		`"end.":"e",".start":"s","a..b":"d",".":"o"}` + "\n"
	if got := files.written["t.jsonl"].String(); got != want {
		t.Errorf("the row is written as\n%s\nrather than\n%s", got, want)
	}

	short := recipe.Entity{Name: "t", Fields: fieldsOf("", "address.city", "name")}
	files = writtenBy(t, objectRecipe(format.NameJSON, short), oneRow(short, "Rome", "Ann"))
	want = `[
  {
    "address": {
      "city": "Rome"
    },
    "name": "Ann"
  }
]
`
	if got := files.written["t.json"].String(); got != want {
		t.Errorf("the file is\n%s\nrather than\n%s", got, want)
	}
}

// twoTables is a recipe of a parent and a child, with one field each.
func twoTables(output recipe.Output, inParent, inChild string) recipe.Recipe {
	return recipe.Recipe{Version: "0.1", Seed: "s", Locale: "en-US", Output: output,
		Entities: []recipe.Entity{
			{Name: "parent", Count: 2, HasCount: true, Fields: fieldsOf("integer", inParent)},
			{Name: "child", Parents: []recipe.Parent{{Entity: "parent", Min: 1, Max: 1}},
				Fields: fieldsOf("integer", inChild)},
		}}
}

// A parent with a field named after one of its children is refused by the
// writer that puts one inside the other, and by nobody else.
//
// Reproduced by an outside review on 2026-10-22: the object of a parent held
// "child": "469479" and then "child": [...], and the run ended with success.
func TestATreeRefusesAParentFieldNamedAfterAChild(t *testing.T) {
	for _, each := range []struct {
		output            recipe.Output
		inParent, inChild string
		refused           string
	}{
		{recipe.Output{Format: format.NameJSON}, "child", "n", "entities.parent.fields.child"},
		{recipe.Output{Format: format.NameJSON}, "child.size", "n", "entities.parent.fields.child.size"},
		{recipe.Output{Format: format.NameJSONL}, "child", "n", "entities.parent.fields.child"},
		{recipe.Output{Format: format.NameJSON, FilePerEntity: true}, "child", "n", ""},
		{recipe.Output{Format: format.NameJSONL, FilePerEntity: true}, "child", "n", ""},
		{recipe.Output{Format: format.NameCSV}, "child", "n", ""},
		{recipe.Output{Format: format.NameJSON}, "n", "parent.id", "entities.child.fields.parent.id"},
		{recipe.Output{Format: format.NameJSON, FilePerEntity: true}, "n", "parent.id", "entities.child.fields.parent.id"},
		{recipe.Output{Format: format.NameCSV}, "n", "parent.id", ""},
	} {
		rec := twoTables(each.output, each.inParent, each.inChild)
		source := values.New(rec.Locale, rec.Seed)
		_, written := format.For(newHeld(), rec, source, generate.NeverStops{})
		for asked, err := range map[string]error{"the writer": written, "validate": format.Fits(rec, source)} {
			refusal := err != nil && fault.KindOf(err) == fault.Config && strings.Contains(err.Error(), each.refused+":")
			if refusal != (each.refused != "") || err != nil && !refusal {
				t.Errorf("%s answers %v for %+v with the fields %s and %s",
					asked, err, each.output, each.inParent, each.inChild)
			}
		}
	}
}

// Two fields that want one place in an object are refused, whichever of them
// comes first, and so is a name leading through more objects than readers take.
func TestAnObjectRefusesTwoFieldsInOnePlace(t *testing.T) {
	deep := strings.Repeat("a.", 31) + "a"
	for _, each := range []struct {
		names   []string
		refused string
	}{
		{[]string{"address", "address.city"}, "address.city"},
		{[]string{"address.city", "address"}, "address"},
		{[]string{"a.b", "a.b.c"}, "a.b.c"},
		{[]string{"a.b.c", "x", "a.b"}, "a.b"},
		{[]string{"a.b", "a.c", "a..b", "ab"}, ""},
		{[]string{deep}, ""},
		{[]string{deep + ".a"}, deep + ".a"},
	} {
		for _, form := range append([]string{format.NameCSV}, objectForms...) {
			rec := objectRecipe(form, recipe.Entity{Name: "t", Fields: fieldsOf("", each.names...)})
			err := format.Fits(rec, values.New(rec.Locale, rec.Seed))
			wanted := each.refused != "" && form != format.NameCSV
			if (err != nil) != wanted {
				t.Errorf("%s answers %v for the fields %v", form, err, each.names)
				continue
			}
			if wanted && (fault.KindOf(err) != fault.Config ||
				!strings.Contains(err.Error(), "entities.t.fields."+each.refused+":")) {
				t.Errorf("%s refuses %v with %v", form, each.names, err)
			}
		}
	}
}

// The column naming a parent holds a number or a boolean when the key of the
// parent is one, the text of the key otherwise, and null for a row that belongs
// to no row.
func TestAChildNamesItsParentTheWayTheParentIsWritten(t *testing.T) {
	for _, each := range []struct {
		name string
		key  []string
		want string
	}{
		{"no key, so its row number", nil, `{"n":1,"parent":1}`},
		{"a key of numbers", []string{"id"}, `{"n":1,"parent":20}`},
		{"a key of text", []string{"code"}, `{"n":1,"parent":"30"}`},
		{"a key of booleans", []string{"main"}, `{"n":1,"parent":true}`},
		{"a key of two fields", []string{"id", "code"}, `{"n":1,"parent":"20-30"}`},
	} {
		rec := twoTables(recipe.Output{Format: format.NameJSONL, FilePerEntity: true}, "id", "n")
		parent := &rec.Entities[0]
		parent.Fields = append(parent.Fields, recipe.Field{Name: "code"}, recipe.Field{Name: "main", Type: "boolean"})
		parent.PrimaryKey = each.key
		rows := func(entity recipe.Entity, records ...dataset.Record) table {
			return table{records: records, planned: dataset.Table{Entity: entity.Name,
				Columns: entity.FieldNames(), Rows: len(records)}}
		}
		children := rows(rec.Entities[1], dataset.Record{Values: []string{"1"}, Parent: 1},
			dataset.Record{Values: []string{"2"}, Parent: 9})
		children.planned.Parent = "parent"
		files := writtenBy(t, rec, rows(*parent,
			dataset.Record{Values: []string{"10", "x", "false"}, Parent: dataset.NoParent},
			dataset.Record{Values: []string{"20", "30", "true"}, Parent: dataset.NoParent}), children)
		if got, want := files.written["child.jsonl"].String(), each.want+"\n"+`{"n":2,"parent":null}`+"\n"; got != want {
			t.Errorf("%s: the children are\n%s\nrather than\n%s", each.name, got, want)
		}
	}
}

// The lines of a table that belongs to no other carry what the tree does: the
// same records, with the ones that belong to each of them inside it. Each is a
// line of its own, and the last one ends like the others.
func TestTheLinesCarryWhatTheTreeDoes(t *testing.T) {
	rec := threeLevels(false)
	rec.Entities = append(rec.Entities, recipe.Entity{Name: "alone", Count: 3, HasCount: true,
		Fields: fieldsOf("integer", "n")})
	var tree map[string][]any
	if err := json.Unmarshal([]byte(run(t, rec, asJSON).written["dataset.json"].String()), &tree); err != nil {
		t.Fatal(err)
	}

	rec.Output.Format = format.NameJSONL
	files := run(t, rec, asJSON)
	if got, want := names(files), []string{"alone.jsonl", "customer.jsonl"}; !sameNames(got, want) {
		t.Fatalf("the files are %v rather than %v", got, want)
	}
	for _, entity := range []string{"customer", "alone"} {
		if got := linesOf(t, files.written[entity+".jsonl"].String()); !reflect.DeepEqual(got, tree[entity]) {
			t.Errorf("the lines of %s hold %v, and the tree %v", entity, got, tree[entity])
		}
	}
	if len(tree["customer"]) != 2 || !strings.Contains(fmt.Sprint(tree["customer"][0]), "item:[map[") {
		t.Fatalf("the tree has no grandchildren to compare: %v", tree["customer"])
	}
}

// A file per entity writes a table to its own lines, the ones that belong to
// another included, and a table of no rows is a file of no lines.
func TestTheLinesOfEveryTableGoToAFileOfTheirOwnWhenAsked(t *testing.T) {
	rec := threeLevels(true)
	rec.Output.Format = format.NameJSONL
	files := run(t, rec, asJSON)
	for name, rows := range map[string]int{"customer.jsonl": 2, "order.jsonl": 4, "item.jsonl": 8} {
		written, made := files.written[name]
		if !made {
			t.Fatalf("no %s, only %v", name, names(files))
		}
		if got := len(linesOf(t, written.String())); got != rows {
			t.Errorf("%s holds %d records rather than %d", name, got, rows)
		}
	}

	entity := recipe.Entity{Name: "t", Fields: fieldsOf("integer", "v")}
	none := table{planned: dataset.Table{Entity: "t", Columns: []string{"v"}}}
	for form, want := range map[string]string{format.NameJSON: "[\n]\n", format.NameJSONL: ""} {
		if got := writtenBy(t, objectRecipe(form, entity), none).written["t."+form].String(); got != want {
			t.Errorf("a table of no rows is written in %s as %q rather than %q", form, got, want)
		}
	}
}

// linesOf reads a file of lines and requires every one of them to be an object.
func linesOf(t *testing.T, text string) []any {
	t.Helper()
	if !strings.HasSuffix(text, "}\n") {
		t.Fatalf("the last line does not end: %q", text)
	}
	var read []any
	for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		var object map[string]any
		if err := json.Unmarshal([]byte(line), &object); err != nil {
			t.Fatalf("a line is not an object, %v: %q", err, line)
		}
		read = append(read, object)
	}
	return read
}

// sameNames compares two lists whatever their order.
func sameNames(left, right []string) bool {
	left, right = slices.Clone(left), slices.Clone(right)
	slices.Sort(left)
	slices.Sort(right)
	return slices.Equal(left, right)
}

// A byte that is not UTF-8 is written as an escape of the replacement
// character, so that the file stays one of characters a reader can see. The
// escape is what an editor once turned into the character itself, unseen.
func TestAByteThatIsNotTextIsWrittenAsAnEscape(t *testing.T) {
	entity := recipe.Entity{Name: "t", Fields: fieldsOf("", "v")}
	files := writtenBy(t, objectRecipe(format.NameJSONL, entity), oneRow(entity, "a\xffb"))
	want := `{"v":"a` + `\` + `ufffdb"}` + "\n"
	if got := files.written["t.jsonl"].String(); got != want {
		t.Errorf("the byte is written as %q rather than %q", got, want)
	}
}

// Without the source of values no writer can tell a number from a text, so
// there is no writer.
func TestTheObjectFormAsksWhatIsANumber(t *testing.T) {
	_, err := format.NewJSON(newHeld(), objectRecipe(format.NameJSON, entityT), nil, generate.NeverStops{})
	if fault.KindOf(err) != fault.Runtime {
		t.Errorf("a writer given nothing to ask answers %v", err)
	}
}

// Whatever the fields of a table are called and hold, the file is JSON, and
// every value is found by walking its name, unless the recipe was refused.
func FuzzTheObjectOfARowHoldsEveryField(f *testing.F) {
	f.Add("address", "address.city", "1", "2")
	f.Add("a.b", "a.c", "007", "10.50")
	f.Add("a.", ".b", "-0", "1e999")
	f.Add("a\".b", "a\\.c", "\xff", "")
	f.Add("a", "b", "null", "true")
	f.Add("", ".", "{}", "[1]")
	f.Fuzz(func(t *testing.T, first, second, one, two string) {
		if !utf8.ValidString(first) || !utf8.ValidString(second) || first == second {
			return // the reader of recipes takes no such names
		}
		entity := recipe.Entity{Name: "t", Fields: fieldsOf("decimal", first, second)}
		for _, form := range objectForms {
			rec := objectRecipe(form, entity)
			if format.Fits(rec, values.New(rec.Locale, rec.Seed)) != nil {
				continue
			}
			text := writtenBy(t, rec, oneRow(entity, one, two)).written["t."+form].String()
			reader := json.NewDecoder(strings.NewReader(strings.Trim(text, "[]\n")))
			reader.UseNumber()
			var object map[string]any
			if err := reader.Decode(&object); err != nil {
				t.Fatalf("%q and %q make a file no reader takes, %v:\n%s", first, second, err, text)
			}
			for name, want := range map[string]string{first: one, second: two} {
				if got := walked(object, name); got != asText(want) {
					t.Errorf("%q under %q reads as %q from\n%s", want, name, got, text)
				}
			}
		}
	})
}

// walked finds a value in an object by the name of its field, a key of that
// name first and an object for each dot otherwise. A number answers with its
// digits as they stand in the file.
func walked(object map[string]any, name string) string {
	if value, whole := object[name]; whole {
		if _, inside := value.(map[string]any); !inside {
			return fmt.Sprint(value)
		}
	}
	before, after, dotted := strings.Cut(name, ".")
	inside, opened := object[before].(map[string]any)
	if !dotted || !opened {
		return "nothing under " + name
	}
	return walked(inside, after)
}
