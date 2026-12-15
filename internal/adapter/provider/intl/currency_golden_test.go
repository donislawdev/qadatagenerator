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

func currencyGoldenPath() string { return filepath.Join("testdata", "currency.json") }

// currencySample is one generated currency code with the address it came from,
// and the code the damage for codes nobody is given turns it into. A currency
// code has no check digit, so the twin frozen beside it is the moved code
// rather than a broken one.
type currencySample struct {
	Seed    string `json:"seed"`
	Entity  string `json:"entity"`
	Row     int64  `json:"row"`
	Field   string `json:"field"`
	Purpose string `json:"purpose"`
	Value   string `json:"value"`
	Moved   string `json:"moved"`
}

// The values this provider produces are a promise to everybody holding a
// dataset made with a given seed, and the moved code is a promise to everybody
// holding its manifest. This freezes both against the past, which is a
// different guarantee from the tests that check them against the standard:
// those would stay green if every code moved at once.
//
// The codes were drawn the same way before currency became a scheme (DEC-375),
// so a dataset made with an older build still matches.
func TestTheGeneratedCurrencyCodesHaveNotMoved(t *testing.T) {
	cases := []struct {
		seed string
		row  int64
	}{
		{"release-2026-12", 0},
		{"release-2026-12", 1},
		{"release-2026-12", 2},
		{"release-2026-12", 7},
		{"release-2026-12", 42},
		{"release-2026-12", 999},
		{"release-2026-12", 1000000},
		{"another-seed", 0},
		{"another-seed", 1},
		{"another-seed", 5},
	}

	scheme := intl.Currency{}
	target := scheme.UnassignedTargets()[0]
	produced := make([]currencySample, 0, len(cases))
	for _, test := range cases {
		at := seed.Coordinate{Entity: "payment", Row: test.row, Field: "currency", Purpose: "value"}
		value, err := scheme.Generate(provider.Request{Source: seed.New(test.seed), At: at})
		if err != nil {
			t.Fatalf("seed %q row %d: %v", test.seed, test.row, err)
		}
		moved, err := scheme.WithUnassigned(value, target)
		if err != nil {
			t.Fatalf("seed %q row %d: %s could not be moved: %v", test.seed, test.row, value, err)
		}
		produced = append(produced, currencySample{
			Seed: test.seed, Entity: at.Entity, Row: at.Row, Field: at.Field,
			Purpose: at.Purpose, Value: value, Moved: moved,
		})
	}

	encoded, err := json.MarshalIndent(produced, "", "  ")
	if err != nil {
		t.Fatalf("cannot encode: %v", err)
	}
	if *update {
		if err := os.WriteFile(currencyGoldenPath(), append(encoded, '\n'), 0o644); err != nil {
			t.Fatalf("cannot write the golden file: %v", err)
		}
		t.Log("golden file rewritten. Run tools/wyrocznia_waluty.py before trusting it.")
		return
	}
	stored, err := os.ReadFile(currencyGoldenPath())
	if err != nil {
		t.Fatalf("cannot read the golden file, run with -update once: %v", err)
	}
	if string(stored) != string(append(encoded, '\n')) {
		t.Fatalf("the generated currency codes moved. If that is deliberate, it breaks every "+
			"dataset and manifest made with these seeds: say so in the changelog, run with "+
			"-update and check the file with tools/wyrocznia_waluty.py.\n got: %s", encoded)
	}
}
