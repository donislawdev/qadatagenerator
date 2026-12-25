package produce

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/manifestjson"
	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/request"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// sending is a run of a recipe with its orders written as requests too.
func sending(t *testing.T, rec recipe.Recipe, wanted requests.Wanted) (Prepared, error) {
	t.Helper()
	wanted.Addresses = []string{"order=http://localhost/orders"}
	settings, err := wanted.For(rec)
	if err != nil {
		t.Fatalf("the requests were refused: %v", err)
	}
	prepared, err := Prepare(rec, values.New(rec.Locale, rec.Seed), generate.NeverStops{})
	if err != nil {
		t.Fatalf("the plan failed: %v", err)
	}
	return prepared.Sending(settings)
}

// someDamaged is the recipe of orders with a part of the records damaged, in every
// layer a request can show. Damage in every record would leave no order with one
// damage in it, and only those are sent once more as they were.
func someDamaged(form string) string {
	return strings.NewReplacer("[L1, L2]", "[L0, L1, L2]", "100%", "40%").
		Replace(fmt.Sprintf(orders, form, "exactly_one"))
}

// line is one request as the list for JMeter holds it, which is the plainest of
// the five to read.
type line struct {
	records  []request.Rows
	original bool
	kind     string
	passes   string
	body     string
}

// sentBy runs a recipe and reads back its requests.
func sentBy(t *testing.T, rec recipe.Recipe) (string, Written, []line) {
	t.Helper()
	prepared, err := sending(t, rec, requests.Wanted{Tool: requests.JMeter, Originals: true})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	written, err := prepared.Write(Settings{Into: dir}, generate.NeverStops{}, ranAt)
	if err != nil {
		t.Fatalf("the run failed: %v", err)
	}
	held, err := os.ReadFile(filepath.Join(dir, "requests.jmeter.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	var all []line
	for _, row := range strings.Split(strings.TrimSuffix(string(held), "\n"), "\n") {
		cells := strings.Split(row, "\t")
		records, original, ok := request.Read(cells[0])
		if !ok || len(cells) != 6 {
			t.Fatalf("this is not a request: %q", row)
		}
		all = append(all, line{records: records, original: original, kind: cells[2], passes: cells[3], body: cells[4]})
	}
	if len(all) != written.Requests {
		t.Errorf("the run says it wrote %d requests, and there are %d", written.Requests, len(all))
	}
	return dir, written, all
}

// insideOf is the text of the record a defect is in: the body, or the object of a
// line of the order in it.
func insideOf(t *testing.T, sent line, at manifest.Location) string {
	t.Helper()
	if at.Entity == "order" {
		return sent.body
	}
	var order struct{ Line []json.RawMessage }
	if err := json.Unmarshal([]byte(sent.body), &order); err != nil {
		// Damage to the whole body beside this one leaves nothing to look in.
		return ""
	}
	return string(order.Line[at.Row-sent.records[1].From])
}

// falseOf says what an entry claims about its request and the request does not
// show, or nothing when the two agree.
func falseOf(t *testing.T, defect manifest.Defect, sent line) string {
	t.Helper()
	switch defect.Mutator {
	case "L0.http.wrong_content_type":
		if sent.kind != request.TypeText || !json.Valid([]byte(sent.body)) {
			return "it is " + sent.kind
		}
		return ""
	case "L1.json.empty_body":
		if sent.body != "" {
			return "the body is there"
		}
		return ""
	}
	record := insideOf(t, sent, defect.Location)
	if record == "" {
		return ""
	}
	return untrue(defect, record)
}

// 🔴 What the manifest says of every damaged record is what stands in its
// request, and the answer the request passes with is the one the manifest
// expects. A record without damage, and one sent once more as it was, are the
// records of the same run without a policy.
//
// The two runs are compared because the damage and the requests are written by
// different code from one pass over the records.
func TestEveryRequestHoldsWhatTheManifestSaysOfIt(t *testing.T) {
	rec := decoded(t, someDamaged("csv"))
	clean := rec
	clean.Policy = recipe.Policy{}
	_, _, sound := sentBy(t, clean)
	dir, written, sent := sentBy(t, rec)
	read, err := manifestjson.Load(filepath.Join(dir, manifestjson.Name))
	if err != nil {
		t.Fatal(err)
	}

	harmed := harmedRecords(read)
	seen, originals, order := map[string]int{}, 0, 0
	for _, one := range sent {
		if one.original {
			originals++
			if one.body != sound[order-1].body || one.kind != request.TypeJSON {
				t.Errorf("%v sent as it was is\n%s\nand it was\n%s", one.records, one.body, sound[order-1].body)
			}
			continue
		}
		order++
		inside := damageInside(one, harmed)
		if len(inside) == 0 && one.body != sound[order-1].body {
			t.Errorf("%v has no damage and is\n%s\nrather than\n%s", one.records, one.body, sound[order-1].body)
		}
		for _, defect := range inside {
			seen[string(defect.Mutator)]++
		}
		holdsItsDamage(t, one, inside)
	}
	if order != len(sound) || originals == 0 || originals != written.Originals {
		t.Errorf("%d orders and %d originals were sent, of %d orders, and the run says %d originals", order, originals,
			len(sound), written.Originals)
	}
	for _, id := range []string{"L0.http.wrong_content_type", "L1.json.empty_body", "L1.json.unclosed_brace",
		"L2.json.missing_key", "L2.json.number_as_text", "L2.type.string_in_numeric"} {
		if seen[id] == 0 {
			t.Errorf("%s happened in no request, so nothing here was asked about it: %v", id, seen)
		}
	}
}

// harmedRecords is the damage of a manifest that happened, by the record it is in.
func harmedRecords(read manifest.Manifest) map[string][]manifest.Defect {
	harmed := map[string][]manifest.Defect{}
	for _, defect := range read.Defects() {
		if defect.Applied {
			at := request.Rows{Entity: defect.Location.Entity, From: defect.Location.Row, To: defect.Location.Row}.String()
			harmed[at] = append(harmed[at], defect)
		}
	}
	return harmed
}

// holdsItsDamage holds a request to every entry about it: the damage is there, the
// entry says whether the data shows it too, and the answer it passes with is the
// one all of them together call for.
func holdsItsDamage(t *testing.T, one line, inside []manifest.Defect) {
	t.Helper()
	outlook := manifest.Outlook{}
	for _, defect := range inside {
		outlook = outlook.With(defect)
		if found := falseOf(t, defect, one); found != "" {
			t.Errorf("%s of %+v, but %s:\n%s", defect.Mutator, defect.Location, found, one.body)
		}
		inFile := !strings.Contains(string(defect.Mutator), ".json.") && !strings.Contains(string(defect.Mutator), ".http.")
		if inFile != (defect.OnlyIn == "") {
			t.Errorf("%s says %q of where it is, and the data is comma separated", defect.Mutator, defect.OnlyIn)
		}
	}
	holdsWhatPasses(t, one, request.Request{Outlook: outlook}.Want())
}

// damageInside is the damage of every record a request carries.
func damageInside(one line, harmed map[string][]manifest.Defect) []manifest.Defect {
	var inside []manifest.Defect
	for _, rows := range one.records {
		for row := rows.From; row <= rows.To; row++ {
			inside = append(inside, harmed[request.Rows{Entity: rows.Entity, From: row, To: row}.String()]...)
		}
	}
	return inside
}

func holdsWhatPasses(t *testing.T, one line, want request.Want) {
	t.Helper()
	takes, refuses := strings.Contains(one.passes, `2\d\d`), strings.Contains(one.passes, "422")
	if takes != (want != request.Refused) || refuses != (want != request.Taken) {
		t.Errorf("%v should pass with %s, and passes with %s", one.records, want, one.passes)
	}
}

// The reader above has to notice an entry its request does not bear out.
func TestTheReaderOfARequestSeesWhatTheManifestGotWrong(t *testing.T) {
	whole := line{records: []request.Rows{{Entity: "order", From: 1, To: 1}, {Entity: "line", From: 3, To: 4}},
		kind: request.TypeJSON, body: `{"id":1,"line":[{"amount":1},{"amount":"2"}]}`}
	for _, defect := range []manifest.Defect{
		{Mutator: "L0.http.wrong_content_type", Location: manifest.Location{Entity: "order", Row: 1}},
		{Mutator: "L1.json.empty_body", Location: manifest.Location{Entity: "order", Row: 1}},
		{Mutator: "L2.json.number_as_text", JSONAfter: `"1"`, Location: manifest.Location{Entity: "line", Row: 3, Field: "amount"}},
	} {
		if falseOf(t, defect, whole) == "" {
			t.Errorf("%s was not noticed to be missing", defect.Mutator)
		}
	}
	there := manifest.Defect{Mutator: "L2.json.number_as_text", JSONAfter: `"2"`,
		Location: manifest.Location{Entity: "line", Row: 4, Field: "amount"}}
	if found := falseOf(t, there, whole); found != "" {
		t.Errorf("damage that is there is called missing: %s", found)
	}
}

// The files named before a run with requests are the ones it leaves, for every
// tool, and the data is what it is without them.
func TestRequestsStandBesideTheDataAndChangeNothingInIt(t *testing.T) {
	rec := decoded(t, fmt.Sprintf(orders, "csv", "any"))
	rec.Policy = recipe.Policy{}
	alone := t.TempDir()
	if _, err := writeInto(rec, Settings{Into: alone}); err != nil {
		t.Fatal(err)
	}
	for _, tool := range requests.Names() {
		t.Run(tool, func(t *testing.T) {
			prepared, err := sending(t, rec, requests.Wanted{Tool: tool})
			if err != nil {
				t.Fatal(err)
			}
			settings := Settings{Into: t.TempDir()}
			named, err := prepared.Files(settings)
			if err != nil {
				t.Fatal(err)
			}
			written, err := prepared.Write(settings, generate.NeverStops{}, ranAt)
			if err != nil {
				t.Fatal(err)
			}
			if there := onDisk(t, settings.Into); !slices.Equal(slices.Sorted(slices.Values(named)), there) ||
				!slices.Equal(slices.Sorted(slices.Values(written.Files)), there) {
				t.Errorf("named %v before, %v after, and left %v", named, written.Files, there)
			}
			if written.Requests != 120 || written.Originals != 0 {
				t.Errorf("%d requests and %d originals for 120 orders without damage", written.Requests, written.Originals)
			}
			for _, file := range []string{"order.csv", "line.csv"} {
				if !same(t, filepath.Join(alone, file), filepath.Join(settings.Into, file)) {
					t.Errorf("%s is another file once requests are written beside it", file)
				}
			}
		})
	}
}

// onDisk names what a run left, a folder with a slash after it.
func onDisk(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			name += "/"
		}
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// 🔴 A run that cannot write all of its requests leaves neither them nor the
// data. Data that is there reads as a run that went well.
func TestARunWhoseRequestsFailLeavesNoDataEither(t *testing.T) {
	rec := decoded(t, someDamaged("jsonl"))
	prepared, err := sending(t, rec, requests.Wanted{Tool: requests.Bruno, Originals: true})
	if err != nil {
		t.Fatal(err)
	}
	// Room for the orders and not for the ones sent again, which is known only
	// once the damage is done.
	prepared.sends.Tool.Most = 121
	dir := t.TempDir()
	if _, err := prepared.Write(Settings{Into: dir}, generate.NeverStops{}, ranAt); fault.KindOf(err) != fault.Config {
		t.Errorf("a run with more requests than the tool takes ended with %v", err)
	}
	if left := onDisk(t, dir); len(left) > 0 {
		t.Errorf("the run left %v", left)
	}
}

// What the plan already shows cannot be sent is refused before the run, so that a
// dry run says it as well.
func TestRequestsThatCannotBeSentAreRefusedBeforeTheRun(t *testing.T) {
	none := decoded(t, strings.Replace(fmt.Sprintf(orders, "csv", "any"), "count: 120", "count: 0", 1))
	if _, err := sending(t, none, requests.Wanted{Tool: requests.Curl}); fault.KindOf(err) != fault.Config {
		t.Errorf("a run with nothing to send was answered with %v", err)
	}
	many := decoded(t, strings.Replace(fmt.Sprintf(orders, "csv", "any"), "count: 120", "count: 10001", 1))
	if _, err := sending(t, many, requests.Wanted{Tool: requests.Postman}); fault.KindOf(err) != fault.Config {
		t.Errorf("a run with too many requests was answered with %v", err)
	}
	if _, err := sending(t, many, requests.Wanted{Tool: requests.Curl}); err != nil {
		t.Errorf("a tool that reads them one by one was refused %v", err)
	}
	if prepared, err := (Prepared{}).Sending(requests.Settings{}); err != nil || prepared.Sent().Asked() {
		t.Errorf("nobody asked for requests, and the run has %+v, %v", prepared.Sent(), err)
	}
}
