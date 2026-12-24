package cli

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/manifestjson"
)

const ordersToSend = `
version: "0.1"
seed: requests
locale: en-US
entities:
  order:
    count: 40
    fields:
      id:       { type: integer, unique: true, required: true }
      quantity: { type: integer, required: true }
  line:
    belongs_to: { order: 1-2 }
    fields:
      amount: { type: decimal, required: true }
policy: { layers: [L0, L1, L2], rows: 30%, per_row: exactly_one }
`

const customersToSend = "id,quantity\n1,18\n2,n/k\n3,\n4,20\n"

// madeRequests runs one of the two verbs that write requests over a file of its
// own, with the requests for JMeter unless told otherwise.
func madeRequests(t *testing.T, verb, content string, flags ...string) (string, outcome) {
	t.Helper()
	dir := t.TempDir()
	name := map[string]string{commandGenerate: "recipe.yaml", commandCorrupt: "customers.csv"}[verb]
	given := append([]string{verb, documentIn(t, dir, name, []byte(content)), "--out", filepath.Join(dir, "out"),
		"--requests", "jmeter"}, flags...)
	return filepath.Join(dir, "out"), run(given...)
}

// A person who has just asked for requests is told what to do with them, and what
// they would regret not knowing before anything is sent.
func TestARunSaysHowToSendWhatItWrote(t *testing.T) {
	const address = "http://localhost:8080/o"
	for _, c := range []struct {
		name, verb, content string
		flags               []string
		says, leavesOut     []string
	}{
		{"a dataset with damage", commandGenerate, ordersToSend,
			[]string{"--url", "order=" + address, "--send-original", "--auth", "bearer"},
			[]string{"sending a damaged record once more without the damage, to be sent with", "requests.jmx",
				"the token is read from QADG_API_TOKEN", "qadg verify " + manifestjson.Name + " results.jtl"},
			[]string{"records of your file", "is not sent", "warning"}},
		{"a file of somebody", commandCorrupt, customersToSend,
			[]string{"--layers", "L2", "--rows", "50%", "--url", address, "--types", "quantity=integer"},
			[]string{"4 requests for jmeter", "the requests carry the records of your file", "1 declared with --types",
				`quantity was declared integer, and it holds "n/k"`},
			[]string{"QADG_API_TOKEN", "without the damage"}},
		{"a key in the address", commandGenerate, ordersToSend, []string{"--url", "order=" + address + "?api_key=1"},
			[]string{"the address for order holds api_key"}, nil},
		{"originals of nothing", commandGenerate, strings.Split(ordersToSend, "policy:")[0],
			[]string{"--url", "order=" + address, "--send-original"},
			[]string{"--send-original changes nothing here"}, []string{"qadg verify"}},
		{"a table nobody gave an address for", commandGenerate,
			strings.Replace(ordersToSend, "policy:", "  shop: { count: 1, fields: { id: { type: integer } } }\npolicy:", 1),
			[]string{"--url", "order=" + address}, []string{"shop is not sent"}, []string{"line is not sent"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, got := madeRequests(t, c.verb, c.content, c.flags...)
			if got.code != int(codeOK) || got.data != "" {
				t.Fatalf("it ended with %d, gave %q as data and said\n%s", got.code, got.data, got.log)
			}
			for _, want := range c.says {
				if !strings.Contains(got.log, want) {
					t.Errorf("it does not say %q:\n%s", want, got.log)
				}
			}
			for _, unwanted := range c.leavesOut {
				if strings.Contains(got.log, unwanted) {
					t.Errorf("it says %q, which is not so here:\n%s", unwanted, got.log)
				}
			}
		})
	}
}

// 🔴 What is wrong with the flags ends with the code for a wrong invocation and
// writes nothing, and a dry run ends the same way as the run.
func TestFlagsAboutRequestsThatCannotBeCarriedOutAreRefused(t *testing.T) {
	for _, verb := range []string{commandGenerate, commandCorrupt} {
		content, more := ordersToSend, []string(nil)
		if verb == commandCorrupt {
			content, more = customersToSend, []string{"--layers", "L2"}
		}
		for _, c := range []struct {
			flags []string
			says  string
		}{
			{nil, "no address was given"},
			{[]string{"--url", "localhost/o"}, "does not begin with http://"},
			{[]string{"--requests", "soap", "--url", "http://h"}, "postman, bruno, curl, k6 and jmeter"},
			{[]string{"--url", "http://h", "--method", "GET"}, "POST, PUT and PATCH"},
			{[]string{"--url", "http://h", "--auth", "basic"}, "bearer"},
			{[]string{"--url", "http://h", "--accept", "2xx,422"}, "--accept and --reject both hold 422"},
			{[]string{"--url", "http://h", "--reject", "bad"}, `"bad", which is not an HTTP status`},
			{[]string{"--requests", "", "--url", "http://h"}, "--url is about requests, and this run writes none"},
		} {
			for _, dry := range [][]string{nil, {"--dry-run"}} {
				flags := append(append(append([]string{}, more...), c.flags...), dry...)
				out, got := madeRequests(t, verb, content, flags...)
				if got.code != int(codeUsage) || !strings.Contains(got.log, c.says) {
					t.Errorf("%s %q ended with %d and said\n%s\nwant %q", verb, flags, got.code, got.log, c.says)
				}
				if left, err := os.ReadDir(out); err == nil && len(left) > 0 {
					t.Errorf("%s %q left %v", verb, flags, left)
				}
			}
		}
	}
}

// A dry run names the files of the requests and writes none of them.
func TestADryRunNamesTheRequests(t *testing.T) {
	for verb, flags := range map[string][]string{commandGenerate: {"--url", "order=http://h/o"},
		commandCorrupt: {"--url", "http://h/o", "--layers", "L2"}} {
		content := map[string]string{commandGenerate: ordersToSend, commandCorrupt: customersToSend}[verb]
		out, got := madeRequests(t, verb, content, append(flags, "--dry-run")...)
		if got.code != int(codeOK) || !strings.Contains(got.log, "requests.jmx") || !strings.Contains(got.log, "requests.jmeter.tsv") {
			t.Errorf("%s ended with %d and said\n%s", verb, got.code, got.log)
		}
		if _, err := os.Stat(out); err == nil {
			t.Errorf("a dry run of %s made the folder", verb)
		}
	}
}

// 🔴 The whole way: a dataset with damage, its requests, the answers of an
// application, and the comparison. One that answers every request the way its own
// check wants passes, and one that takes a single damaged record does not.
func TestTheAnswersToTheRequestsAreComparedWithTheManifest(t *testing.T) {
	out, got := madeRequests(t, commandGenerate, ordersToSend, "--url", "order=http://h/o", "--send-original")
	if got.code != int(codeOK) {
		t.Fatalf("the run ended with %d and said\n%s", got.code, got.log)
	}
	held, err := os.ReadFile(filepath.Join(out, "requests.jmeter.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	var names, passes []string
	refused := -1
	for _, line := range strings.Split(strings.TrimSuffix(string(held), "\n"), "\n") {
		cells := strings.Split(line, "\t")
		names, passes = append(names, cells[0]), append(passes, cells[3])
		if !strings.Contains(cells[3], `2\d\d`) {
			refused = len(names) - 1
		}
	}
	if refused < 0 {
		t.Fatal("no request has to be refused, so taking one would prove nothing")
	}
	answeredWith := func(name string, holes ...int) string {
		at := filepath.Join(out, name)
		file, err := os.Create(at)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = file.Close() }()
		table := csv.NewWriter(file)
		_ = table.Write([]string{"timeStamp", "label", "responseCode"})
		for which, name := range names {
			status := "422"
			if strings.Contains(passes[which], `2\d\d`) || len(holes) > 0 && holes[0] == which {
				status = "201"
			}
			_ = table.Write([]string{"1", name, status})
		}
		table.Flush()
		if err := table.Error(); err != nil {
			t.Fatal(err)
		}
		return at
	}
	manifest := filepath.Join(out, manifestjson.Name)
	if good := run(commandVerify, manifest, answeredWith("good.csv")); good.code != int(codeOK) {
		t.Errorf("answers every request passes with ended with %d:\n%s", good.code, good.log)
	}
	hole := run(commandVerify, manifest, answeredWith("hole.csv", refused))
	if hole.code != int(codeExpectation) || !strings.Contains(hole.log, "accepted although it should have been rejected") {
		t.Errorf("%q taken ended with %d:\n%s", names[refused], hole.code, hole.log)
	}
	theirs := run(commandVerify, manifest, answeredWith("good.csv"), "--accept", "422", "--reject", "201")
	if theirs.code != int(codeExpectation) {
		t.Errorf("the statuses the other way round ended with %d:\n%s", theirs.code, theirs.log)
	}
}
