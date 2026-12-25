package requests_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/request"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// awkward are texts each of the tools could take for something of its own: a
// variable, a function, an escape, the end of a line, of a comment or of a file.
var awkward = []string{
	"{{url_order}}", "{{process.env.PATH}}", "{{$guid}}", "{{{three}}}", "{{", "}}", "${__groovy(1+1)}", "${label}",
	"${__V(x)}", "`${1+1}`", "%{http_code}", "%output{x}", "@file", "a\tb", "one\ntwo", "one\r\ntwo", "\r", `"quoted"`,
	`back\slash \n \\`, `\u007b\u007b`, "'single'", "''", "]]>", "-->", "*/ // </script>", "# not", "--- a: b",
	"<b>&amp;</b>", "a,b;c|d", // punctuation: test data
	"null", "true", "", " ", "  spaces  ", "next", "$HOME %PATH%", "\U00002028sep\U00002029", "\U0000feffmark",
	"\U00000085line", "\U0000202eright", "\U00000001\U0000001f\U0000007f", "za\U0000017c\U000000f3\U00000142\U00000107",
	"\U0001f600", "e\U00000301",
}

const awkwardEntity = `or der, {{x}} "${y}" %{z}`

func oneTable(entity string) recipe.Recipe {
	return recipe.Recipe{Name: "a \"name\" {{x}} --> </x>", Locale: "en-US", Seed: "s", Entities: []recipe.Entity{{Name: entity,
		Fields: []recipe.Field{{Name: "id", Type: "integer"}, {Name: "te\nxt", Type: "string"}}}}}
}

func settled(t *testing.T, rec recipe.Recipe, wanted requests.Wanted) requests.Settings {
	t.Helper()
	settings, err := wanted.For(rec)
	if err != nil {
		t.Fatalf("the settings were refused: %v", err)
	}
	return settings
}

// harmed is a record with what the manifest says about it.
type harmed struct {
	record  dataset.Record
	defects []manifest.Defect
}

func defect(entity string, row int, field string, expectation catalog.Expectation,
	confidence catalog.Confidence) manifest.Defect {
	return manifest.Defect{Location: manifest.Location{Entity: entity, Row: row, Field: field}, Applied: true,
		Mutator: "L2.type.string_in_numeric", Expectation: expectation, Confidence: confidence, Rationale: "It is \"wrong\"."}
}

// writeOut runs records of the first entity into the files of a tool.
func writeOut(t *testing.T, rec recipe.Recipe, settings requests.Settings, records []harmed) string {
	t.Helper()
	dir := t.TempDir()
	set := store.New(dir, false)
	writer, err := requests.New(requests.Job{Recipe: rec, Values: values.New(rec.Locale, rec.Seed), Settings: settings,
		Title: rec.Name, Files: set, Stop: generate.NeverStops{}})
	if err != nil {
		set.Discard()
		t.Fatalf("the writer was refused: %v", err)
	}
	if err := feed(writer, rec.Entities[0], records); err != nil {
		set.Discard()
		t.Fatal(err)
	}
	if err := set.Commit(); err != nil {
		t.Fatal(err)
	}
	return dir
}

func feed(writer *requests.Writer, entity recipe.Entity, records []harmed) error {
	table := dataset.Table{Entity: entity.Name, Rows: len(records)}
	for _, field := range entity.Fields {
		table.Columns = append(table.Columns, field.Name)
	}
	if err := writer.Begin(table); err != nil {
		return err
	}
	for _, one := range records {
		for _, each := range one.defects {
			if err := writer.Add(each); err != nil {
				return err
			}
		}
		if err := writer.Write(one.record); err != nil {
			return err
		}
	}
	if err := writer.End(table); err != nil {
		return err
	}
	return writer.Finish()
}

// awkwardRecords is a record for every awkward text, and after them one for
// every way a body as a whole can be damaged.
func awkwardRecords() []harmed {
	var all []harmed
	for at, text := range awkward {
		all = append(all, harmed{record: dataset.Record{Values: []string{strconv.Itoa(at + 1), text}, Parent: dataset.NoParent}})
	}
	for _, body := range []dataset.Body{dataset.BodyUnclosed, dataset.BodyEmpty, dataset.BodyMislabelled} {
		row := len(all) + 1
		before := dataset.Record{Values: []string{strconv.Itoa(row), "{{url_order}}"}, Parent: dataset.NoParent}
		damaged := before
		damaged.Object = &dataset.Object{Body: body, Before: &before}
		all = append(all, harmed{record: damaged,
			defects: []manifest.Defect{defect(awkwardEntity, row, "", catalog.Rejection, catalog.Hard)}})
	}
	return all
}

// 🔴 Every tool sends every record, in the same order and with the same body,
// whatever is in it. A text taken for a variable or an escape would send
// something the manifest does not know about, and the answer to it would be
// compared with the entry of another value.
func TestEveryToolCarriesTheSameRecordsWhateverIsInThem(t *testing.T) {
	const address = "https://[::1]:8443/api/orders?dry=1&a=b%20c'$"
	rec := oneTable(awkwardEntity)
	records := awkwardRecords()
	for _, tool := range requests.Names() {
		t.Run(tool, func(t *testing.T) {
			settings := settled(t, rec, requests.Wanted{Tool: tool, Addresses: []string{address}, Method: "PUT",
				Auth: requests.Bearer, Originals: true})
			got := readers[tool](t, writeOut(t, rec, settings, records))
			if want := len(awkward) + 2*3; len(got) != want {
				t.Fatalf("there are %d requests, want %d", len(got), want)
			}
			for at, one := range got {
				if one.address != address || one.method != "PUT" || one.token != "Bearer the token" {
					t.Errorf("request %d goes to %q with %q and %q", at+1, one.address, one.method, one.token)
				}
				holdsRecord(t, at, one)
			}
		})
	}
}

// holdsRecord holds one request to the record it was made from.
func holdsRecord(t *testing.T, at int, got sent) {
	t.Helper()
	record, text := at+1, "{{url_order}}"
	damage, original := 0, false
	if at < len(awkward) {
		text = awkward[at]
	} else {
		damage, original = 1+(at-len(awkward))/2, (at-len(awkward))%2 == 1
		record = len(awkward) + damage
	}
	whole, err := json.Marshal(map[string]any{"id": record, "te\nxt": text})
	if err != nil {
		t.Fatal(err)
	}
	want, kind := meaning(string(whole)), "application/json"
	switch {
	case original:
	case damage == 1:
		want = "not JSON: " + `{"id":` + strconv.Itoa(record) + `,"te\nxt":"{{url_order}}"`
	case damage == 2:
		want = "not JSON: "
	case damage == 3:
		kind = "text/plain"
	}
	if meaning(got.body) != want || got.contentType != kind {
		t.Errorf("request %d is %s\n%q\nand should be %s\n%q", at+1, got.contentType, got.body, kind, want)
	}
	if got.name == "" {
		// k6 has no place for the name of a request.
		return
	}
	rows, once, ok := request.Read(got.name)
	if !ok || once != original || !slices.Equal(rows, []request.Rows{{Entity: awkwardEntity, From: record, To: record}}) {
		t.Errorf("request %d is called %q, read as %v, original %v", at+1, got.name, rows, once)
	}
}

// The canary of the readers: a pair of braces left as it is reads as a variable,
// known or not, so a writer that forgot the escape is caught.
func TestTheReadersPutTheValueOfAVariableInABody(t *testing.T) {
	if got := filled(`{"a":"{{url_order}} {{x}}"}`, map[string]string{"url_order": "http://h"}); got != `{"a":"http://h "}` {
		t.Errorf("the body was read as %s", got)
	}
}

// 🔴 The same run gives the same files, byte for byte.
func TestTheRequestsOfOneRunAreTheSameEveryTime(t *testing.T) {
	rec := oneTable("order")
	records := awkwardRecords()[:5]
	for _, tool := range requests.Names() {
		settings := settled(t, rec, requests.Wanted{Tool: tool, Addresses: []string{"http://h/a"}})
		first, second := writeOut(t, rec, settings, records), writeOut(t, rec, settings, records)
		if one, other := everything(t, first), everything(t, second); one != other || one == "" {
			t.Errorf("two runs of %s differ", tool)
		}
	}
}

// everything is every file under a folder with its name.
func everything(t *testing.T, dir string) string {
	t.Helper()
	var held strings.Builder
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		name, err := filepath.Rel(dir, path)
		held.WriteString(name + "\n" + fileOf(t, path))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return held.String()
}

// What a tool says it leaves behind is what a dry run promises, so it has to be
// what is there.
func TestAToolNamesTheFilesItLeaves(t *testing.T) {
	rec := oneTable("order")
	for _, tool := range requests.Names() {
		settings := settled(t, rec, requests.Wanted{Tool: tool, Addresses: []string{"http://h/a"}})
		entries, err := os.ReadDir(writeOut(t, rec, settings, awkwardRecords()[:1]))
		if err != nil {
			t.Fatal(err)
		}
		var there []string
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() {
				name += "/"
			}
			there = append(there, name)
		}
		said := slices.Sorted(slices.Values(settings.Tool.Files))
		if !slices.Equal(there, said) {
			t.Errorf("%s says it leaves %v and left %v", tool, said, there)
		}
	}
}

// No token stands in a file, only the name of the variable it is read from, and
// nothing about one when the application needs none.
func TestNoTokenIsWrittenAndNoneIsAskedForUnasked(t *testing.T) {
	t.Setenv(requests.TokenVariable, "do-not-write-me")
	rec := oneTable("order")
	for _, tool := range requests.Names() {
		for _, auth := range []string{"", requests.Bearer} {
			settings := settled(t, rec, requests.Wanted{Tool: tool, Addresses: []string{"http://h/a"}, Auth: auth})
			all := everything(t, writeOut(t, rec, settings, awkwardRecords()[:1]))
			if strings.Contains(all, "do-not-write-me") {
				t.Errorf("%s wrote the token", tool)
			}
			if named := strings.Contains(all, requests.TokenVariable); named != (auth != "") {
				t.Errorf("%s with auth %q names the variable: %v", tool, auth, named)
			}
		}
	}
}

// A record is sent once more only when that shows something, and only when asked.
func TestARecordIsSentAgainOnlyWhereItShowsSomething(t *testing.T) {
	rec := oneTable("order")
	hard, soft := catalog.Hard, catalog.Soft
	record := func(row int, defects ...manifest.Defect) harmed {
		before := dataset.Record{Values: []string{strconv.Itoa(row), "a"}, Parent: dataset.NoParent}
		damaged := dataset.Record{Values: []string{strconv.Itoa(row), "b"}, Parent: dataset.NoParent,
			Object: &dataset.Object{Before: &before}}
		return harmed{record: damaged, defects: defects}
	}
	never := defect("order", 5, "id", catalog.Rejection, hard)
	never.Applied = false
	records := []harmed{
		record(1, defect("order", 1, "id", catalog.Rejection, hard)),
		record(2, defect("order", 2, "id", catalog.Acceptance, hard)),
		record(3, defect("order", 3, "id", catalog.Rejection, soft)),
		record(4, defect("order", 4, "id", catalog.Rejection, hard), defect("order", 4, "te\nxt", catalog.Rejection, hard)),
		record(5, never),
	}
	for _, c := range []struct {
		asked bool
		want  []string
	}{
		{false, []string{"b", "b", "b", "b", "b"}},
		{true, []string{"b", "a", "b", "b", "a", "b", "b"}},
	} {
		settings := settled(t, rec, requests.Wanted{Tool: requests.Curl, Addresses: []string{"http://h/a"}, Originals: c.asked})
		var got []string
		for _, one := range readCurl(t, writeOut(t, rec, settings, records)) {
			var body map[string]any
			decoded(t, "a body", one.body, &body)
			got = append(got, body["te\nxt"].(string))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("asked %v, sent %v, want %v", c.asked, got, c.want)
		}
	}
}

// JMeter carries out a function wherever it stands in a plan, and a recipe is a
// file somebody else may have written.
func TestTheNameOfARecipeIsNoFunctionOfJMeter(t *testing.T) {
	rec := onlyOrders()
	rec.Name = `orders ${__groovy(1+1)} $${__V(x)} ${`
	settings := settled(t, rec, requests.Wanted{Tool: requests.JMeter, Addresses: []string{"http://h/o"}})
	plan := fileOf(t, writeOut(t, rec, settings, nil), "requests.jmx")
	if !strings.Contains(plan, `testname="orders $ {__groovy(1+1)} $$ {__V(x)} $ {"`) {
		t.Errorf("the plan does not hold the name with its functions taken apart:\n%s", plan)
	}
}

// Linux takes a name of 255 bytes, and a letter can be four of them.
func TestTheFileOfARequestFitsItsName(t *testing.T) {
	const heaviest = 255
	entity := strings.Repeat("\U00020000", 60)
	rec := oneTable(entity)
	settings := settled(t, rec, requests.Wanted{Tool: requests.Bruno, Addresses: []string{"http://h/o"}})
	unclosed := dataset.Record{Values: []string{"1", "a"}, Object: &dataset.Object{Body: dataset.BodyUnclosed}}
	dir := writeOut(t, rec, settings, []harmed{{record: unclosed}})
	entries, err := os.ReadDir(filepath.Join(dir, "requests-bruno"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Errorf("the folder holds %d files, want the collection, the request and its body", len(entries))
	}
	for _, entry := range entries {
		if len(entry.Name()) > heaviest {
			t.Errorf("a file name is %d bytes long: %s", len(entry.Name()), entry.Name())
		}
	}
}

// The limit of a tool holds before a run, and during it for the records sent
// again, whose number nobody knows before the damage is done.
func TestARunTooLargeForAToolIsRefused(t *testing.T) {
	rec := oneTable("order")
	for _, tool := range requests.Names() {
		settings := settled(t, rec, requests.Wanted{Tool: tool, Addresses: []string{"http://h/a"}, Originals: true})
		most := settings.Tool.Most
		for rows, refused := range map[int]bool{0: true, 1: false, 10_000: false, 10_001: most == 10_000,
			5_000_000: most > 0} {
			err := settings.Fits(func(string) int { return rows })
			if (err != nil) != refused {
				t.Errorf("%s with %d records: %v", tool, rows, err)
			}
			if err != nil && (fault.KindOf(err) != fault.Config || fault.InsteadOf(err) == "") {
				t.Errorf("%s with %d records is refused as %v", tool, rows, err)
			}
		}
	}

	settings := settled(t, rec, requests.Wanted{Tool: requests.Postman, Addresses: []string{"http://h/a"}, Originals: true})
	settings.Tool.Most = 3
	set := store.New(t.TempDir(), false)
	defer set.Discard()
	writer, err := requests.New(requests.Job{Recipe: rec, Values: values.New("en-US", "s"), Settings: settings, Files: set,
		Stop: generate.NeverStops{}})
	if err != nil {
		t.Fatal(err)
	}
	before := dataset.Record{Values: []string{"1", "a"}, Parent: dataset.NoParent}
	var records []harmed
	for row := 1; row <= 2; row++ {
		records = append(records, harmed{record: dataset.Record{Values: []string{"x", "a"}, Parent: dataset.NoParent,
			Object: &dataset.Object{Before: &before}},
			defects: []manifest.Defect{defect("order", row, "id", catalog.Rejection, catalog.Hard)}})
	}
	if err := feed(writer, rec.Entities[0], records); fault.KindOf(err) != fault.Config {
		t.Errorf("four requests with room for three ended with %v", err)
	}
}

// A run stopped or refused part of the way leaves nothing, the folder of Bruno
// and the lists of the others included.
func TestARunThatEndsEarlyLeavesNoRequests(t *testing.T) {
	rec := oneTable("order")
	for _, tool := range requests.Names() {
		dir := t.TempDir()
		set := store.New(dir, false)
		writer, err := requests.New(requests.Job{Recipe: rec, Values: values.New("en-US", "s"), Files: set,
			Settings: settled(t, rec, requests.Wanted{Tool: tool, Addresses: []string{"http://h/a"}}),
			Stop:     generate.NeverStops{}})
		if err != nil {
			t.Fatal(err)
		}
		table := dataset.Table{Entity: "order", Columns: []string{"id", "te\nxt"}, Rows: 2}
		if err := errors.Join(writer.Begin(table), writer.Write(awkwardRecords()[0].record)); err != nil {
			t.Fatal(err)
		}
		set.Discard()
		if left, err := os.ReadDir(dir); err != nil || len(left) > 0 {
			t.Errorf("%s left %v, %v", tool, left, err)
		}
	}
}
