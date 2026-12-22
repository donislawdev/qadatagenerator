package intl_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/intl"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

func countryGoldenPath() string { return filepath.Join("testdata", "country_code.json") }

// The codes drawn for a seed are a promise to everybody holding a dataset made
// with it, and the codes they are moved to a promise to everybody holding its
// manifest, for the reason written beside the currency codes. The sample is the
// one of the currency, because the two schemes make the same two promises.
func TestTheGeneratedCountryCodesHaveNotMoved(t *testing.T) {
	scheme := intl.Country{}
	target := scheme.UnassignedTargets()[0]
	var produced []currencySample
	for _, from := range []string{"release-2026-12", "another-seed"} {
		for _, row := range []int64{0, 1, 2, 42, 999, 1000000} {
			at := seed.Coordinate{Entity: "address", Row: row, Field: "country", Purpose: "value"}
			value, err := scheme.Generate(provider.Request{Source: seed.New(from), At: at})
			if err != nil {
				t.Fatalf("seed %q row %d: %v", from, row, err)
			}
			moved, err := scheme.WithUnassigned(value, target)
			if err != nil {
				t.Fatalf("seed %q row %d: %s could not be moved: %v", from, row, value, err)
			}
			produced = append(produced, currencySample{
				Seed: from, Entity: at.Entity, Row: at.Row, Field: at.Field,
				Purpose: at.Purpose, Value: value, Moved: moved,
			})
		}
	}

	encoded, err := json.MarshalIndent(produced, "", "  ")
	if err != nil {
		t.Fatalf("cannot encode: %v", err)
	}
	encoded = append(encoded, '\n')
	if *update {
		if err := os.WriteFile(countryGoldenPath(), encoded, 0o644); err != nil {
			t.Fatalf("cannot write the golden file: %v", err)
		}
		t.Log("golden file rewritten. Run tools/wyrocznia_kraju.py before trusting it.")
		return
	}
	stored, err := os.ReadFile(countryGoldenPath())
	if err != nil {
		t.Fatalf("cannot read the golden file, run with -update once: %v", err)
	}
	if string(stored) != string(encoded) {
		t.Fatalf("the generated country codes moved. If that is deliberate, it breaks every "+
			"dataset and manifest made with these seeds: say so in the changelog, run with "+
			"-update and check the file with tools/wyrocznia_kraju.py.\n got: %s", encoded)
	}
}
