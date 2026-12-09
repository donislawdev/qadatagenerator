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

func bicGoldenPath() string { return filepath.Join("testdata", "bic.json") }

// bicSample is one generated BIC with the address and the country it came
// from. A BIC has no check digit, so there is no broken twin to freeze beside
// it, unlike the samples of the other schemes.
type bicSample struct {
	Seed    string `json:"seed"`
	Country string `json:"country"`
	Entity  string `json:"entity"`
	Row     int64  `json:"row"`
	Field   string `json:"field"`
	Purpose string `json:"purpose"`
	Value   string `json:"value"`
}

// The values this provider produces are a promise to everybody holding a
// dataset made with a given seed. This freezes them against the past, which is
// a different guarantee from the tests that check them against the pattern:
// those would stay green if every letter moved at once.
func TestTheGeneratedBICsHaveNotMoved(t *testing.T) {
	cases := []struct {
		seed    string
		country string
		row     int64
	}{
		{"release-2026-12", "PL", 0},
		{"release-2026-12", "PL", 1},
		{"release-2026-12", "PL", 2},
		{"release-2026-12", "PL", 7},
		{"release-2026-12", "PL", 42},
		{"release-2026-12", "PL", 999},
		{"release-2026-12", "PL", 1000000},
		{"release-2026-12", "US", 0},
		{"release-2026-12", "US", 1},
		{"another-seed", "US", 5},
	}

	produced := make([]bicSample, 0, len(cases))
	for _, test := range cases {
		at := seed.Coordinate{Entity: "bank", Row: test.row, Field: "bic", Purpose: "value"}
		value, err := (intl.BIC{Country: test.country}).Generate(
			provider.Request{Source: seed.New(test.seed), At: at})
		if err != nil {
			t.Fatalf("seed %q row %d: %v", test.seed, test.row, err)
		}
		produced = append(produced, bicSample{
			Seed: test.seed, Country: test.country, Entity: at.Entity, Row: at.Row,
			Field: at.Field, Purpose: at.Purpose, Value: value,
		})
	}

	encoded, err := json.MarshalIndent(produced, "", "  ")
	if err != nil {
		t.Fatalf("cannot encode: %v", err)
	}
	if *update {
		if err := os.WriteFile(bicGoldenPath(), append(encoded, '\n'), 0o644); err != nil {
			t.Fatalf("cannot write the golden file: %v", err)
		}
		return
	}
	want, err := os.ReadFile(bicGoldenPath())
	if err != nil {
		t.Fatalf("cannot read the golden file, run with -update once: %v", err)
	}
	if string(want) != string(append(encoded, '\n')) {
		t.Fatalf("the generated BICs moved. If that is deliberate, it breaks every dataset "+
			"made with these seeds: say so in the changelog and run with -update.\n got: %s", encoded)
	}
}
