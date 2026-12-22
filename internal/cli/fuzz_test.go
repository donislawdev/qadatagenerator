package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
)

// endingFaults are the ways a run ended other than a run given a document may:
// with a code outside the allowed ones, or with a failure and no words.
//
// RUNTIME is never allowed. It is the code of a defect in this tool, and the
// one a crash ends with, so no document can be the reason for it.
func endingFaults(got outcome, allowed ...exitCode) []string {
	var found []string
	if !slices.Contains(allowed, exitCode(got.code)) {
		found = append(found, fmt.Sprintf("it ended with %d and said %q", got.code, got.log))
	}
	if got.code != int(codeOK) && strings.TrimSpace(got.log) == "" {
		found = append(found, fmt.Sprintf("it ended with %d and said nothing", got.code))
	}
	return found
}

// documentIn writes one document into a directory and returns where it is.
//
// A target gives one directory to every input it tries. Making one for each
// took half of the time on Windows, where a new file is also looked at by the
// scanner of the system.
func documentIn(t testing.TB, dir, name string, content []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// 🔴 Whatever stands in a recipe, validate answers it: the recipe can be used,
// it cannot, or the data it asks for cannot be made.
//
// Past the reader of the document there are the plan of the run, the values
// each field would hold and the questions every form of file asks, and a recipe
// reaches all of them here the way it does from a person.
func FuzzValidateAnswersEveryRecipe(f *testing.F) {
	whole, err := os.ReadFile(policyRecipe(f))
	if err != nil {
		f.Fatal(err)
	}
	f.Add(whole)
	const start = "version: \"0.1\"\nentities:\n"
	for _, seed := range []string{
		"", "version: \"0.1\"\n", start + "  a: { count: 2, fields: { x: { generator: city } } }\n",
		start + "  a: { count: 2, primary_key: [x], fields: { x: { type: uuid } } }\n" +
			"  b: { belongs_to: { a: 0-3 }, fields: { y: { generator: iban } } }\noutput: { format: json }\n",
		start + "  a: { count: 9, fields: { x: { type: integer, unique: true, min: 1, max: 9 } } }\n" +
			"output: { format: sql, dialect: oracle, create_tables: true }\n",
		start + "  a: { count: 2, fields: { x: { pattern: \"[A-Z]{3}[0-9]{4}\" }, y: { values: [a, b] } } }\n",
	} {
		f.Add([]byte(seed))
	}
	dir := f.TempDir()
	f.Fuzz(func(t *testing.T, content []byte) {
		got := run(commandValidate, documentIn(t, dir, "recipe.yaml", content))
		for _, found := range endingFaults(got, codeOK, codeConfig, codeData) {
			t.Error(found)
		}
	})
}

// 🔴 Whatever stands in the two documents verify is given, it compares them or
// says which one is not valid and why.
func FuzzVerifyAnswersEveryPairOfDocuments(f *testing.F) {
	const answered = `{"spec_version":"0.2","dataset":{"rows_total":1},` +
		`"rows":[{"entity":"customer","row":1,"verdict":"accepted","stored":{"pesel":"sent"}}]}`
	manifest, err := os.ReadFile(manifestFor(f, f.TempDir(), catalog.Rejection, catalog.Hard))
	if err != nil {
		f.Fatal(err)
	}
	f.Add(manifest, []byte(answered))
	f.Add(manifest, []byte(strings.Replace(answered, "accepted", "rejected", 1)))
	f.Add(manifest, []byte(`{"spec_version":"0.2","rows":[]}`))
	f.Add(manifest, []byte("{}"))
	f.Add([]byte("{}"), []byte(answered))
	f.Add([]byte(answered), manifest)
	f.Add([]byte(""), []byte(""))
	dir := f.TempDir()
	f.Fuzz(func(t *testing.T, manifest, response []byte) {
		got := run(commandVerify, documentIn(t, dir, "manifest.json", manifest), documentIn(t, dir, "response.json", response))
		for _, found := range endingFaults(got, codeOK, codeConfig, codeExpectation) {
			t.Error(found)
		}
	})
}

// The check has to see a crash, a code nobody allowed and a failure without a
// word, or both targets prove nothing.
func TestTheCheckOfAnEndingSeesEveryWrongOne(t *testing.T) {
	if found := endingFaults(outcome{code: int(codeConfig), log: "error: a reason"}, codeOK, codeConfig); len(found) != 0 {
		t.Fatalf("a refusal with a reason is called wrong: %v", found)
	}
	crashed := outcome{code: int(codeRuntime), log: "error: a reason"}
	for why, got := range map[string]outcome{
		"a defect of the tool": crashed,
		"another code":         {code: int(codeIO), log: "error: a reason"},
		"silence":              {code: int(codeConfig), log: " \n"},
	} {
		if len(endingFaults(got, codeOK, codeConfig)) == 0 {
			t.Errorf("%s was not noticed", why)
		}
	}
}
