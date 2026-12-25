package request_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/request"
)

func row(entity string, number int) request.Rows {
	return request.Rows{Entity: entity, From: number, To: number}
}

func damageAt(entity string, number int, at string, id catalog.ID) request.Damage {
	return request.Damage{Entity: entity, Row: number, At: at, Mutator: id}
}

// TestANameSaysTheRecordsAndTheDamage holds the line a report of a run shows,
// and that the records can be read back out of it.
func TestANameSaysTheRecordsAndTheDamage(t *testing.T) {
	const digit, text = catalog.ID("L3.checksum.off_by_one"), catalog.ID("L2.type.string_in_numeric")
	for _, c := range []struct {
		name string
		made request.Request
		want string
	}{
		{"a clean record", request.Request{Records: []request.Rows{row("customer", 1)}}, "customer row 1"},
		{"one damage", request.Request{Records: []request.Rows{row("customer", 43)},
			Damage: []request.Damage{damageAt("customer", 43, "pesel", digit)}},
			"customer row 43: pesel L3.checksum.off_by_one"},
		{"damage to a whole record", request.Request{Records: []request.Rows{row("customer", 43)},
			Damage: []request.Damage{damageAt("customer", 43, "", "L1.json.empty_body")}},
			"customer row 43: L1.json.empty_body"},
		{"damage in a record inside", request.Request{
			Records: []request.Rows{row("order", 3), {Entity: "line", From: 7, To: 9}},
			Damage:  []request.Damage{damageAt("line", 8, "quantity", text)}},
			"order row 3, line rows 7-9: line row 8 quantity L2.type.string_in_numeric"},
		{"a column nobody can see whole", request.Request{Records: []request.Rows{row("customer", 43)},
			Damage: []request.Damage{damageAt("customer", 43, "tax\nnumber\t", digit)}},
			`customer row 43: "tax\nnumber\t" L3.checksum.off_by_one`},
		{"more damage than a line holds", request.Request{Records: []request.Rows{row("customer", 2)},
			Damage: []request.Damage{damageAt("customer", 2, "a", text), damageAt("customer", 2, "b", text),
				damageAt("customer", 2, "c", text), damageAt("customer", 2, "d", text),
				damageAt("customer", 2, "e", text)}},
			"customer row 2: a L2.type.string_in_numeric, b L2.type.string_in_numeric, " +
				"c L2.type.string_in_numeric and 2 more"},
		{"the record as it was", request.Request{Records: []request.Rows{row("customer", 43)}, Original: true,
			Damage: []request.Damage{damageAt("customer", 43, "pesel", digit)}},
			"customer row 43 (original)"},
		{"an entity that reads like a name", request.Request{
			Records: []request.Rows{row("my row 7, file: x (original)", 5)}},
			`"my row 7, file: x (original)" row 5`},
		{"an entity in quotation marks", request.Request{Records: []request.Rows{row(`a"b`, 5)}}, `"a\"b" row 5`},
		{"an entity outside ASCII", request.Request{Records: []request.Rows{row("zam\u00f3wienie", 5)}},
			"zam\u00f3wienie row 5"},
	} {
		t.Run(c.name, func(t *testing.T) {
			said := c.made.Name()
			if said != c.want {
				t.Errorf("the name is\n%s\nand should be\n%s", said, c.want)
			}
			records, original, ok := request.Read(said)
			if !ok || original != c.made.Original || !slices.Equal(records, c.made.Records) {
				t.Errorf("read back it is %v, original %v, read %v", records, original, ok)
			}
		})
	}
}

// TestANameNobodyWroteHereIsNotRead holds the refusals of a name, because a
// table of results can hold the names of somebody's own requests.
func TestANameNobodyWroteHereIsNotRead(t *testing.T) {
	for _, name := range []string{"", "HTTP Request", "GET /customers", "customer", "customer row", "customer row x",
		"customer row 0", "customer rows 3", "customer rows 3-3", "customer rows 9-3", "customer row 1 and more",
		"customer row 12345678901", "customer row 1,order row 2", " row 5", "'customer' row 5",
		"`customer` row 5", `"customer row 5`, "customer row 1, ", "customer row -1", "customer row +1"} {
		if records, _, ok := request.Read(name); ok {
			t.Errorf("%q was read as %v", name, records)
		}
	}
}

// TestWhatARequestPassesWith holds the rule for every pair of expectations.
func TestWhatARequestPassesWith(t *testing.T) {
	hard, soft := catalog.Hard, catalog.Soft
	type entry struct {
		expects catalog.Expectation
		sure    catalog.Confidence
	}
	for _, c := range []struct {
		name    string
		entries []entry
		want    request.Want
		proved  bool
	}{
		{"nothing damaged", nil, request.Taken, false},
		{"to be refused", []entry{{catalog.Rejection, hard}}, request.Refused, true},
		{"perhaps to be refused", []entry{{catalog.Rejection, soft}}, request.Either, true},
		{"to be taken", []entry{{catalog.Acceptance, hard}}, request.Taken, false},
		{"perhaps to be taken", []entry{{catalog.Acceptance, soft}}, request.Either, false},
		{"to be marked", []entry{{catalog.Warning, hard}}, request.Taken, false},
		{"refused beside taken", []entry{{catalog.Acceptance, hard}, {catalog.Rejection, hard}}, request.Refused, false},
		{"perhaps refused beside surely taken", []entry{{catalog.Acceptance, hard}, {catalog.Rejection, soft}},
			request.Either, false},
		{"one of two surely refused", []entry{{catalog.Rejection, soft}, {catalog.Rejection, hard}},
			request.Refused, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			var made request.Request
			for _, each := range c.entries {
				made.Damage = append(made.Damage, request.Damage{})
				made.Outlook = made.Outlook.With(manifest.Defect{Applied: true,
					Expectation: each.expects, Confidence: each.sure})
			}
			if got := made.Want(); got != c.want {
				t.Errorf("it passes with %s and should with %s", got, c.want)
			}
			if got := made.CanBeProved(); got != c.proved {
				t.Errorf("sending the original would show something: %v, and should be %v", got, c.proved)
			}
			made.Original = true
			if made.Want() != request.Taken || made.CanBeProved() {
				t.Errorf("the original passes with %s and can be proved again: %v", made.Want(), made.CanBeProved())
			}
		})
	}
}

// FuzzReadingAName holds that any text is read or refused, and that what is read
// is what a name with those records says.
func FuzzReadingAName(f *testing.F) {
	for _, name := range []string{"customer row 43: pesel L3.checksum.off_by_one", "order row 3, line rows 7-9",
		`"a b" row 1 (original)`, "x rows 1-", `"`} {
		f.Add(name)
	}
	f.Fuzz(func(t *testing.T, name string) {
		records, original, ok := request.Read(name)
		if !ok {
			return
		}
		said := request.Request{Records: records, Original: original}.Name()
		again, twice, read := request.Read(said)
		if !read || twice != original || !slices.Equal(again, records) {
			t.Fatalf("%q was read as %v, and that is said as %q and read as %v", name, records, said, again)
		}
		if !strings.Contains(said, "row") {
			t.Fatalf("%q names no row", said)
		}
	})
}
