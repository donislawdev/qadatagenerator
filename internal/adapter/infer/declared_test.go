package infer_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/infer"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/jsontext"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// A header can hold a comma and an equals sign, and a list has to say which
// column is meant all the same.
func TestTheTypesOfColumnsAreReadAsTheyAreWritten(t *testing.T) {
	for written, want := range map[string][]infer.Declared{
		"":                                  nil,
		"  ":                                nil,
		"quantity=integer":                  {{Field: "quantity", Type: "integer"}},
		" quantity = integer , ok=boolean ": {{Field: "quantity", Type: "integer"}, {Field: "ok", Type: "boolean"}},
		"city, code=string,a=b=decimal":     {{Field: "city, code", Type: "string"}, {Field: "a=b", Type: "decimal"}},
		"a=b,c=integer, d=e, f = string":    {{Field: "a=b,c", Type: "integer"}, {Field: "d=e, f", Type: "string"}},
		"quantity=integer,":                 {{Field: "quantity", Type: "integer"}},
		"=integer":                          {{Field: "", Type: "integer"}},
	} {
		said, err := infer.DeclaredIn(written)
		if err != nil || !slices.Equal(said, want) {
			t.Errorf("%q was read as %v, %v, want %v", written, said, err, want)
		}
	}
	for written, named := range map[string]string{
		"quantity": `"quantity"`, "quantity=integr": `"integr"`, "quantity=": `""`, "quantity=Integer": `"Integer"`,
		"a=integer,b": `"b"`, "a=identifier": `"identifier"`, "a=number,b": `"number"`, "a=integer,b=text,c=": `"text"`,
	} {
		_, err := infer.DeclaredIn(written)
		if fault.KindOf(err) != fault.Usage || !strings.Contains(err.Error(), named) || fault.InsteadOf(err) == "" {
			t.Errorf("%q was answered with %v, want a refusal naming %s", written, err, named)
		}
	}
}

// FuzzTheTypesOfColumnsAreReadOrRefused holds that whatever is typed is either
// read, and then into types that exist, or refused with something to do.
func FuzzTheTypesOfColumnsAreReadOrRefused(f *testing.F) {
	for _, written := range []string{"", "a=integer", "a,b=string", "a=b=decimal,", ",,=", "=boolean", "a=integer,b", "a=b,c=integer"} {
		f.Add(written)
	}
	f.Fuzz(func(t *testing.T, written string) {
		said, err := infer.DeclaredIn(written)
		if err != nil {
			if fault.KindOf(err) != fault.Usage || fault.InsteadOf(err) == "" {
				t.Fatalf("%q was refused as %v", written, err)
			}
			return
		}
		for _, one := range said {
			if !slices.Contains(infer.Declarable(), one.Type) {
				t.Fatalf("%q declares the type %q", written, one.Type)
			}
			again, err := infer.DeclaredIn(one.Field + "=" + one.Type)
			if err != nil || len(again) != 1 || again[0] != one {
				t.Fatalf("%q gives %+v, which on its own is read as %v, %v", written, one, again, err)
			}
		}
	})
}

func fieldOf(t *testing.T, shape infer.Schema, name string) recipe.FieldInfo {
	t.Helper()
	fields := shape.FieldsOf("records")
	at := slices.IndexFunc(fields, func(one recipe.FieldInfo) bool { return one.Name == name })
	if at < 0 {
		t.Fatalf("the shape has no column %s", name)
	}
	return fields[at]
}

// 🔴 What somebody says about a column decides what it is, and nothing else does:
// the same digits are text until then. The shape it was said about is left as it
// was, because a window asks again with every character typed.
func TestADeclaredTypeIsWhatTheColumnHolds(t *testing.T) {
	numbers := []string{"1", "20", "3"}
	shape := shapeOf(t, tableOf("quantity", "price", "active", "note", "surname"), []dataset.Sample{
		sampleOf("quantity", numbers), sampleOf("price", []string{"1.50", "2"}), sampleOf("active", []string{"true", "false"}),
		sampleOf("note", numbers), sampleOf("surname", []string{"Nowak", "Lis"}),
	}, schemes())
	declared, err := shape.Declaring([]infer.Declared{{Field: "quantity", Type: "integer"}, {Field: "price", Type: "decimal"},
		{Field: "active", Type: "boolean"}, {Field: "surname", Type: "string"}})
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]struct {
		kind string
		json jsontext.Kind
	}{
		"quantity": {"integer", jsontext.Number}, "price": {"decimal", jsontext.Number},
		"active": {"boolean", jsontext.Boolean}, "note": {"string", jsontext.Text}, "surname": {"string", jsontext.Text},
	} {
		if got := fieldOf(t, declared, name); got.Type != want.kind || got.InJSON != want.json {
			t.Errorf("%s is %s and %v in JSON, want %s and %v", name, got.Type, got.InJSON, want.kind, want.json)
		}
		if before := fieldOf(t, shape, name); before.Type != "string" || before.InJSON != jsontext.Text {
			t.Errorf("declaring %s changed the shape it was said about to %s", name, before.Type)
		}
		if unlike := findingFor(t, declared, name).Unlike; unlike != "" {
			t.Errorf("%s holds only what was declared, and %q was called something else", name, unlike)
		}
	}
	if fieldOf(t, declared, "surname").NamePart == "" {
		t.Error("declaring a column of surnames as text made it forget they are surnames")
	}
	if said := findingFor(t, declared, "quantity"); said.Declared != "integer" || !strings.Contains(said.Basis, "declared") {
		t.Errorf("the finding does not say it was declared: %+v", said)
	}
	if again, err := shape.Declaring(nil); err != nil || fieldOf(t, again, "quantity").Type != "string" {
		t.Errorf("declaring nothing changed something: %v", err)
	}
}

// A number whose check digits prove it stays what it was proved to be, so its
// check digit can still be broken, and is written in JSON the way it was said.
func TestADeclaredTypeLeavesAProvenNumberWhatItIs(t *testing.T) {
	shape := shapeOf(t, tableOf("tax"), []dataset.Sample{sampleOf("tax", produced(t, "nip", 40))}, schemes())
	declared, err := shape.Declaring([]infer.Declared{{Field: "tax", Type: "integer"}})
	if err != nil {
		t.Fatal(err)
	}
	found, field := findingFor(t, declared, "tax"), fieldOf(t, declared, "tax")
	if found.Scheme != "PL.nip" || field.Type != "identifier" || field.InJSON != jsontext.Number {
		t.Errorf("the tax number became %+v, %+v", found, field)
	}
}

// The first value that is not what was said is found, because the request will
// carry it as text and somebody should hear of it.
func TestAValueThatIsNotOfItsDeclaredTypeIsNamed(t *testing.T) {
	for _, c := range []struct {
		kind, unlike string
		values       []string
	}{
		{"integer", "1.5", []string{"1", "1.5", "x"}}, {"integer", "1e3", []string{"1e3"}},
		{"integer", "007", []string{"7", "007"}}, {"integer", "1 000", []string{"1 000"}},
		{"decimal", "1,5", []string{"1.5", "2", "1,5"}}, {"boolean", "TRUE", []string{"true", "TRUE"}},
		{"boolean", "1", []string{"1", "0"}}, {"string", "", []string{"1", "x", "true"}},
	} {
		shape := shapeOf(t, tableOf("a"), []dataset.Sample{sampleOf("a", c.values)}, schemes())
		declared, err := shape.Declaring([]infer.Declared{{Field: "a", Type: c.kind}})
		if err != nil {
			t.Fatal(err)
		}
		if got := findingFor(t, declared, "a").Unlike; got != c.unlike {
			t.Errorf("%v declared %s: %q was named, want %q", c.values, c.kind, got, c.unlike)
		}
	}
}

// A column that is not there and one said to be two things are refused, with the
// columns there are, and a header of thousands does not fill the screen. A type
// misspelled in front of another column looks like a part of its name, and what
// is refused is the type.
func TestATypeForNoColumnOrTwiceForOneIsRefused(t *testing.T) {
	shape := shapeOf(t, tableOf("a", "city, code"), nil, schemes())
	for _, c := range []struct {
		said          []infer.Declared
		what, instead string
	}{
		{[]infer.Declared{{Field: "b", Type: "integer"}}, `"b"`, `"a" and "city, code"`},
		{[]infer.Declared{{Field: "a", Type: "integer"}, {Field: "a", Type: "integer"}}, `"a"`, "one of them"},
		{[]infer.Declared{{Field: "a=number,city, code", Type: "string"}}, `"number"`, "integer, decimal, boolean"},
	} {
		_, err := shape.Declaring(c.said)
		if fault.KindOf(err) != fault.Usage || !strings.Contains(err.Error(), c.what) ||
			!strings.Contains(fault.InsteadOf(err), c.instead) {
			t.Errorf("%v was answered with %v, %s", c.said, err, fault.InsteadOf(err))
		}
	}
	wide := shapeOf(t, tableOf(strings.Split(strings.Repeat("column,", 5000), ",")...), nil, schemes())
	_, err := wide.Declaring([]infer.Declared{{Field: "b", Type: "integer"}})
	if said := fault.InsteadOf(err); len(said) > 1000 || !strings.HasSuffix(said, "the rest of the header") {
		t.Errorf("a header of 5000 columns is answered with %d characters: %.200s", len(said), said)
	}
}
