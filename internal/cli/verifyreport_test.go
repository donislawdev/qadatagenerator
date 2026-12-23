package cli

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
)

const (
	tookIt    = "row,status\n1,201\n"
	refusedIt = "row,status\n1,422\n"
)

// --json puts one document on the data channel and nothing on the log, and the
// run ends with the code it ends with anyway.
func TestVerifyAnswersAProgramWithOneDocument(t *testing.T) {
	for response, want := range map[string]struct {
		code   int
		passed bool
		kinds  string
	}{
		tookIt:    {4, false, "wrongly_accepted"},
		refusedIt: {0, true, ""},
	} {
		into := t.TempDir()
		got := run(commandVerify, "--json", manifestFor(t, into, catalog.Rejection, catalog.Hard),
			responseFor(t, into, response))
		var read struct {
			Passed   *bool `json:"passed"`
			Findings []struct {
				Kind string `json:"kind"`
			} `json:"findings"`
		}
		if err := json.Unmarshal([]byte(got.data), &read); err != nil || read.Passed == nil {
			t.Fatalf("the data channel holds no report: %v\n%s", err, got.data)
		}
		var kinds []string
		for _, found := range read.Findings {
			kinds = append(kinds, found.Kind)
		}
		if got.code != want.code || *read.Passed != want.passed || strings.Join(kinds, ",") != want.kinds || got.log != "" {
			t.Errorf("%q ended with %d, passed %v, kinds %v and the log %q", response, got.code, *read.Passed, kinds, got.log)
		}
	}
}

// The report for a CI server is there when the run fails, which is when
// somebody opens it, and the words on the log are the ones they always were.
func TestTheReportForACIServerIsWrittenWhateverTheRunFound(t *testing.T) {
	for response, want := range map[string]struct{ code, failures int }{tookIt: {4, 1}, refusedIt: {0, 0}} {
		into := t.TempDir()
		path := filepath.Join(into, "reports", "verify.xml")
		got := run(commandVerify, "--junit", path, manifestFor(t, into, catalog.Rejection, catalog.Hard),
			responseFor(t, into, response))
		written, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("a run that ended with %d wrote no report: %v\n%s", got.code, err, got.log)
		}
		var read struct {
			Tests    int `xml:"tests,attr"`
			Failures int `xml:"failures,attr"`
		}
		if err := xml.Unmarshal(written, &read); err != nil {
			t.Fatal(err)
		}
		if got.code != want.code || read.Failures != want.failures || read.Tests != 4 || got.data != "" {
			t.Errorf("%q ended with %d and a report of %+v, with %q on the data channel", response, got.code, read, got.data)
		}
		for _, words := range []string{"compared 1 entry", noteVerifyJUnit + path} {
			if !strings.Contains(got.log, words) {
				t.Errorf("the log does not say %q: %q", words, got.log)
			}
		}
	}
}

// 🔴 Nothing somebody already has is written over without being asked for, and
// the two files being compared not even then: a person who typed the paths in
// the wrong order would lose the evidence the report was to be made from.
func TestTheReportNeverReplacesAFileNobodyOffered(t *testing.T) {
	into := t.TempDir()
	manifest := manifestFor(t, into, catalog.Rejection, catalog.Hard)
	response := responseFor(t, into, tookIt)
	earlier := filepath.Join(into, "verify.xml")
	if err := os.WriteFile(earlier, []byte("earlier"), 0o600); err != nil {
		t.Fatal(err)
	}
	linked := filepath.Join(into, "linked.csv")
	if err := os.Link(response, linked); err != nil {
		linked = response
	}
	holds := func(path string) string {
		held, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(held)
	}

	for _, given := range []struct {
		what, path string
		flags      []string
		code       int
		says       string
	}{
		{"a report from an earlier run", earlier, nil, 6, "try: " + doAboutTakenReport},
		{"the manifest", manifest, []string{"--overwrite"}, 2, problemVerifyJUnitOver},
		{"the response record", response, []string{"--overwrite"}, 2, problemVerifyJUnitOver},
		{"the response record under another name", linked, []string{"--overwrite"}, 2, problemVerifyJUnitOver},
		{"a folder", into, []string{"--overwrite"}, 6, "is a folder"},
	} {
		before := holds(manifest) + holds(response) + holds(earlier)
		got := run(append(append([]string{commandVerify, "--junit", given.path}, given.flags...), manifest, response)...)
		if got.code != given.code || !strings.Contains(got.log, given.says) {
			t.Errorf("%s: ended with %d and said %q, want %d and %q", given.what, got.code, got.log, given.code, given.says)
		}
		if holds(manifest)+holds(response)+holds(earlier) != before {
			t.Fatalf("%s was written over", given.what)
		}
	}

	got := run(commandVerify, "--junit", earlier, "--overwrite", manifest, response)
	if got.code != 4 || !strings.Contains(holds(earlier), "<testsuites") {
		t.Errorf("--overwrite ended with %d and left %q", got.code, holds(earlier))
	}
}

// Every way of asking for the report that names no place for it is refused
// before anything is read.
func TestAReportWithNoPlaceToGoIsRefused(t *testing.T) {
	for _, given := range [][]string{
		{"--junit", ""}, {"--junit="}, {"--overwrite"}, {"--overwrite", "--json"},
	} {
		got := run(append(append([]string{commandVerify}, given...), "absent.json", "absent.csv")...)
		if got.code != 2 || !strings.Contains(got.log, "--junit") || !strings.Contains(got.log, "try: "+problemVerifyJUnitDo) {
			t.Errorf("%q ended with %d and said %q", given, got.code, got.log)
		}
	}
}

// A verb with nothing for a program refuses --json, on either side of its name,
// rather than printing text where a document was asked for (B-499).
func TestAVerbWithoutADocumentRefusesTheFlagAskingForOne(t *testing.T) {
	refusing := 0
	for _, doc := range commandDocs {
		if doc.json {
			if !strings.Contains(jsonAnswers(), doc.name) {
				t.Errorf("%s answers --json and the help does not say so: %s", doc.name, jsonAnswers())
			}
			continue
		}
		refusing++
		for _, given := range [][]string{{doc.name, "--json", "pesel"}, {"--json", doc.name, "pesel"}} {
			got := run(given...)
			if got.code != 2 || got.data != "" || !strings.Contains(got.log, doc.name+" has no machine readable form") {
				t.Errorf("%q ended with %d, printed %q and said %q", given, got.code, got.data, got.log)
			}
		}
	}
	if refusing == 0 {
		t.Error("every verb answers --json, so nothing here was asked")
	}
}
