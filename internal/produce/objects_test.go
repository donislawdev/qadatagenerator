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
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
)

// orders is a table of every kind of value JSON tells apart, and lines inside
// it that are records of a table of their own.
const orders = `
version: "0.1"
seed: objects
locale: en-US
output: { format: %s }
entities:
  order:
    count: 120
    primary_key: [id]
    fields:
      id:       { type: integer, unique: true, required: true }
      quantity: { type: integer, required: true }
      active:   { type: boolean, required: true }
      note:     { generator: first_name }
  line:
    belongs_to: { order: 1-2 }
    fields:
      amount: { type: decimal, required: true }
policy:
  layers: [L1, L2]
  rows: 100%%
  per_row: %s
`

// ran runs a recipe and reads back what it left: the lines of one file, and the
// manifest through the reader of this tool.
func ran(t *testing.T, text, file string) ([]string, manifest.Manifest) {
	t.Helper()
	dir := t.TempDir()
	if _, err := writeInto(decoded(t, text), Settings{Into: dir}); err != nil {
		t.Fatalf("the run failed: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, file))
	if err != nil {
		t.Fatal(err)
	}
	read, err := manifestjson.Load(filepath.Join(dir, manifestjson.Name))
	if err != nil {
		t.Fatalf("the manifest of this run cannot be read: %v", err)
	}
	return strings.Split(strings.TrimSuffix(string(content), "\n"), "\n"), read
}

// keysIn are the keys of the outermost object of a line, as many times as each
// stands there, and the raw JSON of the last value of each. The decoder of the
// standard library keeps one of two equal keys, so it is asked key by key.
func keysIn(line string) (map[string]int, map[string]string, error) {
	seen, values := map[string]int{}, map[string]string{}
	reader := json.NewDecoder(strings.NewReader(line))
	if _, err := reader.Token(); err != nil {
		return nil, nil, err
	}
	for reader.More() {
		key, err := reader.Token()
		if err != nil {
			return nil, nil, err
		}
		var value json.RawMessage
		if err := reader.Decode(&value); err != nil {
			return nil, nil, err
		}
		seen[key.(string)]++
		values[key.(string)] = string(value)
	}
	_, err := reader.Token()
	return seen, values, err
}

// untrue says what an entry claims about the line of its record and the line
// does not show, or nothing when the two agree.
func untrue(defect manifest.Defect, line string) string {
	keys, values, broken := keysIn(line)
	field := defect.Location.Named()
	switch id := string(defect.Mutator); {
	case id == "L1.json.unclosed_brace":
		if json.Valid([]byte(line)) || !json.Valid([]byte(line+"}")) {
			return "it is not one closing brace short"
		}
	case broken != nil:
		return "it does not parse: " + broken.Error()
	case id == "L2.json.missing_key" && keys[field] != 0:
		return "the key is there"
	case id == "L2.json.missing_key":
	case id == "L1.json.duplicate_key" && keys[field] != 2:
		return fmt.Sprintf("the key stands there %d times", keys[field])
	case id != "L1.json.duplicate_key" && keys[field] != 1:
		return fmt.Sprintf("the key stands there %d times", keys[field])
	case defect.JSONAfter != "" && values[field] != defect.JSONAfter:
		return "the value is " + values[field]
	case defect.JSONAfter == "" && defect.HasValueAfter && !strings.Contains(id, ".json.") &&
		values[field] != defect.ValueAfter && !sameText(values[field], defect.ValueAfter):
		return "the value is " + values[field]
	}
	return ""
}

// sameText reports whether a JSON text holds the value.
func sameText(written, value string) bool {
	var text string
	return json.Unmarshal([]byte(written), &text) == nil && text == value
}

// 🔴 What the manifest says of every damaged record is what an independent
// reader finds in the file, for every damage the lines of objects can carry.
//
// It is asked of a whole run with the catalog of this build, because the entry
// and the line come from two different writers and each is right on its own.
func TestEveryLineHoldsWhatTheManifestSaysOfIt(t *testing.T) {
	seen := map[string]int{}
	for _, perRow := range []string{"exactly_one", "any"} {
		lines, read := ran(t, fmt.Sprintf(orders, "jsonl", perRow), "order.jsonl")
		if len(lines) != 120 {
			t.Fatalf("the file has %d lines of 120 records", len(lines))
		}
		for _, defect := range read.Defects() {
			if !defect.Applied || defect.Location.Entity != "order" {
				continue
			}
			line := lines[defect.Location.Row-1]
			if found := untrue(defect, line); found != "" {
				t.Errorf("%s of row %d in %q, but %s:\n%s", defect.Mutator, defect.Location.Row,
					defect.Location.Named(), found, line)
			}
			if defect.OnlyIn != "" {
				t.Errorf("%s says only %s shows it, and this run writes no requests", defect.Mutator, defect.OnlyIn)
			}
			seen[string(defect.Mutator)]++
		}
	}
	for _, id := range []string{"L1.json.unclosed_brace", "L1.json.duplicate_key", "L2.json.missing_key",
		"L2.json.null_value", "L2.json.number_as_text", "L2.json.boolean_as_text", "L2.json.list_for_value",
		"L2.json.unknown_key", "L2.json.number_beyond_precision"} {
		if seen[id] == 0 {
			t.Errorf("%s happened in no record, so nothing here was asked about it: %v", id, seen)
		}
	}
}

// The check has to see a manifest that does not tell the truth, or the test
// above proves nothing.
func TestTheReaderOfALineSeesWhatTheManifestGotWrong(t *testing.T) {
	said := func(id catalog.ID, json string) manifest.Defect {
		return manifest.Defect{Mutator: id, JSONAfter: json, Location: manifest.Location{Field: "a"}}
	}
	for why, given := range map[string]struct {
		defect manifest.Defect
		line   string
	}{
		"a brace that is there":       {said("L1.json.unclosed_brace", ""), `{"a":1}`},
		"a line broken another way":   {said("L1.json.unclosed_brace", ""), `{"a":`},
		"a line that does not parse":  {said("L2.json.null_value", "null"), `{"a":null`},
		"a key that is there":         {said("L2.json.missing_key", ""), `{"a":1}`},
		"a key standing once":         {said("L1.json.duplicate_key", "null"), `{"a":null}`},
		"a key standing twice":        {said("L2.json.null_value", "null"), `{"a":null,"a":null}`},
		"another value":               {said("L2.json.null_value", "null"), `{"a":1}`},
		"a number that lost its text": {said("L2.json.number_as_text", `"1"`), `{"a":1}`},
	} {
		if untrue(given.defect, given.line) == "" {
			t.Errorf("%s was not noticed", why)
		}
	}
	if found := untrue(said("L2.json.null_value", "null"), `{"a":null}`); found != "" {
		t.Errorf("a line as the manifest says is called wrong: %s", found)
	}
}

// 🔴 Damage that would take other records with it is ordered nowhere: not in an
// array, and not in a record that stands inside another one. The run says so
// instead of leaving the file unreadable.
func TestABraceIsLeftOutOnlyWhereALineIsOneRecord(t *testing.T) {
	const brace = "L1.json.unclosed_brace"
	lines, read := ran(t, fmt.Sprintf(orders, "json", "exactly_one"), "dataset.json")
	if !json.Valid([]byte(strings.Join(lines, "\n"))) {
		t.Error("damage to single records left a file nobody can read")
	}
	if !slices.ContainsFunc(read.Run().Skipped, func(one manifest.Skipped) bool { return one.Mutator == brace }) {
		t.Errorf("the run does not say it left the damage out: %+v", read.Run().Skipped)
	}

	_, read = ran(t, fmt.Sprintf(orders, "jsonl", "exactly_one"), "order.jsonl")
	where := map[string]int{}
	for _, defect := range read.Defects() {
		if defect.Mutator == brace {
			where[defect.Location.Entity]++
		}
	}
	if where["line"] != 0 || where["order"] == 0 {
		t.Errorf("the brace is left out of %v, and only a record with a line of its own has one to lose", where)
	}
}
