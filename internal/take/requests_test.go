package take

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/donislawdev/qadatagenerator/internal/adapter/infer"
	"github.com/donislawdev/qadatagenerator/internal/adapter/manifestjson"
	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/app/corrupt"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/request"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

const customers = `id,"city, code",quantity,active,address.city
1,"Rome, 00",18,true,Rome
2,,,,
3,7,n/k,TRUE,"a ""b"""
4,007,2.50,false,{{x}}
`

// known is what whoever sends that file says about it.
func known() []infer.Declared {
	return []infer.Declared{{Field: "id", Type: "integer"}, {Field: "quantity", Type: "decimal"},
		{Field: "active", Type: "boolean"}}
}

// asRequests damages a file and reads back the requests it left, from the list
// for JMeter, which holds each on a line of its own.
func asRequests(t *testing.T, content string, settings Settings) (string, Result, [][]string) {
	t.Helper()
	dir := t.TempDir()
	source := filepath.Join(dir, "customers.csv")
	if err := os.WriteFile(source, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	settings.Out = filepath.Join(dir, "out")
	settings.Requests.Tool, settings.Requests.Addresses = requests.JMeter, []string{"http://localhost/customers"}
	if err := CheckRequests(source, settings); err != nil {
		t.Fatalf("the requests were refused: %v", err)
	}
	opened, err := Open(source, settings, corrupt.NeverStops{})
	if err != nil {
		t.Fatal(err)
	}
	planned, err := opened.Plan(settings, loaded(t))
	if err != nil {
		t.Fatal(err)
	}
	result, err := opened.Corrupt(settings, loaded(t), corrupt.NeverStops{}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(planned.Writes, result.Written) || !planned.Sends.Asked() {
		t.Errorf("the plan said %v and the run wrote %v", planned.Writes, result.Written)
	}
	for _, name := range result.Written {
		if _, err := os.Stat(filepath.Join(settings.Out, name)); err != nil {
			t.Errorf("the run says it wrote %s: %v", name, err)
		}
	}
	held, err := os.ReadFile(filepath.Join(settings.Out, "requests.jmeter.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	var sent [][]string
	for _, row := range strings.Split(strings.TrimSuffix(string(held), "\n"), "\n") {
		sent = append(sent, strings.Split(row, "\t"))
	}
	if result.Sent != len(sent) {
		t.Errorf("the run says it wrote %d requests, and there are %d", result.Sent, len(sent))
	}
	return settings.Out, result, sent
}

// 🔴 A record of somebody's file is sent with every value as it stands there. A
// column is a number, or true and false, only where somebody said so, a value
// that is not what was said stays text, and an empty cell among them is nothing
// rather than an empty text.
func TestTheRecordsOfAFileAreSentTheWayTheyWereDescribed(t *testing.T) {
	settings := usable()
	settings.Rows = "0%"
	_, _, undescribed := asRequests(t, customers, settings)
	settings.Types = known()
	out, _, described := asRequests(t, customers, settings)
	for at, want := range []struct{ text, typed string }{
		{`{"id":"1","city, code":"Rome, 00","quantity":"18","active":"true","address":{"city":"Rome"}}`,
			`{"id":1,"city, code":"Rome, 00","quantity":18,"active":true,"address":{"city":"Rome"}}`},
		{`{"id":"2","city, code":"","quantity":"","active":"","address":{"city":""}}`,
			`{"id":2,"city, code":"","quantity":null,"active":null,"address":{"city":""}}`},
		{`{"id":"3","city, code":"7","quantity":"n/k","active":"TRUE","address":{"city":"a \"b\""}}`,
			`{"id":3,"city, code":"7","quantity":"n/k","active":"TRUE","address":{"city":"a \"b\""}}`},
		{`{"id":"4","city, code":"007","quantity":"2.50","active":"false","address":{"city":"{{x}}"}}`,
			`{"id":4,"city, code":"007","quantity":2.50,"active":false,"address":{"city":"{{x}}"}}`},
	} {
		if got := undescribed[at][4]; got != want.text {
			t.Errorf("record %d is sent as\n%s\nwant\n%s", at+1, got, want.text)
		}
		if got := described[at][4]; got != want.typed {
			t.Errorf("record %d, described, is sent as\n%s\nwant\n%s", at+1, got, want.typed)
		}
	}
	// The file beside the requests is the one that came in, whatever was said
	// about its columns.
	written, err := os.ReadFile(filepath.Join(out, "customers"+Suffix))
	if err != nil || !strings.Contains(string(written), "\n2,,,,\n") {
		t.Errorf("the file was written back as\n%s\n%v", written, err)
	}
}

// 🔴 A damaged record of the file and the same one without its damage stand one
// after the other, and the second is what the file holds.
func TestADamagedRecordOfAFileIsSentAgainAsItWas(t *testing.T) {
	settings := usable()
	settings.Layers, settings.Rows, settings.Types = []string{"L1", "L2"}, "100%", known()
	settings.Requests.Originals = true
	var content strings.Builder
	content.WriteString("id,quantity,active\n")
	for row := 0; row < 40; row++ {
		content.WriteString("7,18,true\n")
	}
	out, result, sent := asRequests(t, content.String(), settings)
	again := 0
	for at, one := range sent {
		_, original, ok := request.Read(one[0])
		if !ok {
			t.Fatalf("%q names no record", one[0])
		}
		if !original {
			continue
		}
		again++
		if one[4] != `{"id":7,"quantity":18,"active":true}` {
			t.Errorf("a record sent as it was is %s", one[4])
		}
		if sent[at-1][4] == one[4] || strings.TrimSuffix(one[0], " (original)") != strings.Split(sent[at-1][0], ":")[0] {
			t.Errorf("it follows %q with %s", sent[at-1][0], sent[at-1][4])
		}
	}
	if again == 0 || again != result.SentAsItWas {
		t.Errorf("%d records were sent again, and the run says %d", again, result.SentAsItWas)
	}
	read, err := manifestjson.Load(filepath.Join(out, manifestjson.Name))
	if err != nil {
		t.Fatal(err)
	}
	if numbersSentAsText(t, read, sent) == 0 {
		t.Error("no number was sent as text, so declaring one opened nothing")
	}
}

// numbersSentAsText counts the numbers the manifest says went out in quotes, and
// holds each of them to its request.
func numbersSentAsText(t *testing.T, read manifest.Manifest, sent [][]string) int {
	t.Helper()
	found := 0
	for _, defect := range read.Defects() {
		if !defect.Applied || defect.Mutator != "L2.json.number_as_text" {
			continue
		}
		found++
		var body map[string]any
		named := "customers row " + strconv.Itoa(defect.Location.Row) + ":"
		row := slices.IndexFunc(sent, func(one []string) bool { return strings.HasPrefix(one[0], named) })
		if err := json.Unmarshal([]byte(sent[row][4]), &body); err != nil {
			t.Fatal(err)
		}
		if _, text := body[defect.Location.Field].(string); !text {
			t.Errorf("row %d should have %s as text and is %s", defect.Location.Row, defect.Location.Field, sent[row][4])
		}
	}
	return found
}

// Without anybody saying what the columns hold, damage that needs a number is not
// ordered, because a column of digits may name something (DEC-161).
func TestDamageToANumberWaitsForSomebodyToSayItIsOne(t *testing.T) {
	settings := usable()
	settings.Rows = "100%"
	numbers := func(types []infer.Declared) int {
		settings.Types = types
		out, _, _ := asRequests(t, "a\n1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n", settings)
		read, err := manifestjson.Load(filepath.Join(out, manifestjson.Name))
		if err != nil {
			t.Fatal(err)
		}
		found := 0
		for _, defect := range read.Defects() {
			if defect.Applied && (defect.Mutator == "L2.type.string_in_numeric" || defect.Mutator == "L2.json.number_as_text") {
				found++
			}
		}
		return found
	}
	if found := numbers(nil); found != 0 {
		t.Errorf("%d numbers were damaged in a column nobody called one", found)
	}
	if numbers([]infer.Declared{{Field: "a", Type: "integer"}}) == 0 {
		t.Error("no number was damaged in a column somebody called one")
	}
}

// What cannot be sent is refused, as much of it as possible before the file is
// opened, and nothing is written.
func TestRequestsOfAFileThatCannotBeSentAreRefused(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		at := filepath.Join(dir, name)
		if err := os.WriteFile(at, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return at
	}
	asking := func(address string) Settings {
		settings := usable()
		settings.Out = filepath.Join(dir, "out")
		settings.Requests = requests.Wanted{Tool: requests.Curl, Addresses: []string{address}}
		return settings
	}
	absent := filepath.Join(dir, "absent.csv")
	if err := CheckRequests(absent, asking("localhost")); fault.KindOf(err) != fault.Usage {
		t.Errorf("an address with no server was answered with %v before the file was opened", err)
	}
	if err := CheckRequests(absent, usable()); err != nil {
		t.Errorf("nobody asked for requests, and the answer was %v", err)
	}
	for _, c := range []struct {
		what, content string
		change        func(*Settings)
		kind          fault.Kind
	}{
		{"two columns wanting one place", "a,a.b\n1,2\n", func(*Settings) {}, fault.Config},
		{"a type for no column", "a,b\n1,2\n", func(s *Settings) { s.Types = known() }, fault.Usage},
	} {
		settings := asking("http://localhost")
		c.change(&settings)
		opened, err := Open(write("file.csv", c.content), settings, corrupt.NeverStops{})
		if err != nil {
			t.Fatalf("%s: the file itself was refused: %v", c.what, err)
		}
		if err := opened.Accepts(settings); fault.KindOf(err) != c.kind {
			t.Errorf("%s: asked before a run, the file answered %v", c.what, err)
		}
		if _, err := opened.Plan(settings, loaded(t)); fault.KindOf(err) != c.kind {
			t.Errorf("%s: a dry run was answered with %v", c.what, err)
		}
		if _, err := opened.Corrupt(settings, loaded(t), corrupt.NeverStops{}, time.Now()); fault.KindOf(err) != c.kind {
			t.Errorf("%s: the run was answered with %v", c.what, err)
		}
		if left, err := os.ReadDir(settings.Out); err == nil && len(left) > 0 {
			t.Errorf("%s: the run left %v", c.what, left)
		}
	}
}

// 🔴 A file named like one of the requests is never written over by them.
func TestASourceNamedAfterTheRequestsIsNotWrittenOver(t *testing.T) {
	for _, tool := range requests.Names() {
		named, _ := requests.Named(tool)
		for _, name := range named.Files {
			if strings.HasSuffix(name, "/") {
				continue
			}
			settings := usable()
			settings.Out, settings.Overwrite = t.TempDir(), true
			settings.Requests.Tool = tool
			source := filepath.Join(settings.Out, name)
			if err := os.WriteFile(source, []byte("a\n1\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if refusal := CheckOutput(source, settings); refusal.Kind != WouldOverwriteSource {
				t.Errorf("damaging %s with requests for %s was not refused", name, tool)
			}
		}
	}
}
