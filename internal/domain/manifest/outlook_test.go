package manifest_test

import (
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
)

// TestAnOutlookIsWorkedOutFromAllTheDamage holds the rule for every pair of
// entries, counted into one record or into two records sent together.
func TestAnOutlookIsWorkedOutFromAllTheDamage(t *testing.T) {
	expectations := []catalog.Expectation{catalog.Rejection, catalog.Acceptance, catalog.Warning}
	sure := []catalog.Confidence{catalog.Hard, catalog.Soft}
	pairs := 0
	for _, one := range expectations {
		for _, oneSure := range sure {
			for _, two := range expectations {
				for _, twoSure := range sure {
					pairs++
					first := manifest.Defect{Applied: true, Expectation: one, Confidence: oneSure}
					second := manifest.Defect{Applied: true, Expectation: two, Confidence: twoSure}
					rejects := one == catalog.Rejection || two == catalog.Rejection
					certain := oneSure == catalog.Hard && (one == catalog.Rejection || !rejects) ||
						twoSure == catalog.Hard && (two == catalog.Rejection || !rejects)
					var none manifest.Outlook
					inOne := none.With(first).With(second)
					apart := none.With(second).And(none.With(first))
					if inOne != apart {
						t.Errorf("%s %s with %s %s differs between one record and two", oneSure, one, twoSure, two)
					}
					if !inOne.Damaged() || inOne.Rejects() != rejects || inOne.Certain() != certain {
						t.Errorf("%s %s with %s %s: rejects %v, certain %v, want %v and %v", oneSure, one, twoSure, two,
							inOne.Rejects(), inOne.Certain(), rejects, certain)
					}
				}
			}
		}
	}
	if pairs != 36 {
		t.Fatalf("%d pairs were tried", pairs)
	}
	var clean manifest.Outlook
	if left := clean.With(manifest.Defect{Expectation: catalog.Rejection, Confidence: catalog.Hard}); left != clean ||
		clean.Damaged() || clean.Rejects() || !clean.Certain() {
		t.Errorf("damage that never happened gave %+v, and a good record is %+v", left, clean)
	}
}
