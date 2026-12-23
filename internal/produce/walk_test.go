package produce

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/catalogyaml"
	"github.com/donislawdev/qadatagenerator/internal/adapter/manifestjson"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
)

// 🔴 On the catalog this build carries, three damaged rows in a row land in
// three layers, from every place the walk can start (DEC-291).
//
// The selector's own test holds this for layers of sizes written into it. This
// one reads what a real run wrote with every layer named over a table of
// ordinary columns, so a layer that grows until it crowds the walk fails here
// instead of going unnoticed. One run longer than the whole walk reads every
// window of three consecutive rows.
//
// It holds for a table many layers have something for. A table of one column of
// names carries damage of two layers, and three rows of it cannot touch three.
func TestOnTheRealCatalogThreeRowsTouchThreeLayers(t *testing.T) {
	described, err := catalogyaml.Load()
	if err != nil {
		t.Fatalf("the embedded catalog did not load: %v", err)
	}
	rec := decoded(t, `
version: "0.1"
entities:
  person:
    count: 100
    fields:
      first_name: { generator: first_name, required: true, max_length: 40 }
      last_name:  { generator: last_name, required: true }
      gender:     { generator: gender }
      birth_date: { generator: birth_date }
      pesel:      { generator: pesel }
      card:       { generator: card }
      visits:     { type: integer }
    consistency:
      - pesel matches: [birth_date, gender]
policy:
  layers: [L0]
  rows: 100%
`)
	rec.Policy.Layers = nil
	for _, entry := range described.Entries() {
		if held := rec.Policy.Layers; len(held) == 0 || held[len(held)-1] != string(entry.Layer) {
			rec.Policy.Layers = append(held, string(entry.Layer))
		}
	}
	dir := t.TempDir()
	if _, err := writeInto(rec, Settings{Into: dir}); err != nil {
		t.Fatalf("the run did not finish: %v", err)
	}
	record, err := manifestjson.Load(filepath.Join(dir, manifestjson.Name))
	if err != nil {
		t.Fatalf("the manifest could not be read back: %v", err)
	}

	var walked []catalog.Layer
	kinds := map[catalog.ID]bool{}
	for _, defect := range record.Defects() {
		entry, known := described.Lookup(defect.Mutator)
		if !known {
			t.Fatalf("the manifest names %s, which is not in the catalog", defect.Mutator)
		}
		walked = append(walked, entry.Layer)
		kinds[defect.Mutator] = true
	}
	if len(walked) < len(kinds)+2 || len(kinds) < 10 {
		t.Fatalf("%d defects of %d kinds are too few to read the whole walk", len(walked), len(kinds))
	}
	if problem := fewerLayersThanRows(walked, 3); problem != "" {
		t.Error(problem)
	}
	// The canary is the shape of the defect: the walk in identifier order.
	if fewerLayersThanRows([]catalog.Layer{"L0", "L0", "L0", "L1"}, 3) == "" {
		t.Fatal("the check does not notice rows that all land in one layer")
	}
}

// fewerLayersThanRows names the first run of consecutive rows that touched
// fewer layers than there are rows in it, and nothing when there is none.
func fewerLayersThanRows(walked []catalog.Layer, width int) string {
	for start := 0; start+width <= len(walked); start++ {
		distinct := map[catalog.Layer]bool{}
		for _, layer := range walked[start : start+width] {
			distinct[layer] = true
		}
		if len(distinct) < width {
			return fmt.Sprintf("rows %d to %d touched %d layers: %v",
				start+1, start+width, len(distinct), walked[start:start+width])
		}
	}
	return ""
}
