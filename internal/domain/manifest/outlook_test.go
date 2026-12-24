package manifest_test

import (
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
)

// TestAnOutlookIsWorkedOutFromAllTheDamage holds the rule for every pair of
// entries, counted into one record or into two records sent together.
func TestAnOutlookIsWorkedOutFromAllTheDamage(t *testing.T) {
	var entries []manifest.Defect
	for _, expectation := range []catalog.Expectation{catalog.Rejection, catalog.Acceptance, catalog.Warning} {
		for _, confidence := range []catalog.Confidence{catalog.Hard, catalog.Soft} {
			entries = append(entries, manifest.Defect{Applied: true, Expectation: expectation, Confidence: confidence})
		}
	}
	for _, first := range entries {
		for _, second := range entries {
			holdsForAPair(t, first, second)
		}
	}
	var clean manifest.Outlook
	if left := clean.With(manifest.Defect{Expectation: catalog.Rejection, Confidence: catalog.Hard}); left != clean ||
		clean.Damaged() || clean.Rejects() || !clean.Certain() {
		t.Errorf("damage that never happened gave %+v, and a good record is %+v", left, clean)
	}
}

func holdsForAPair(t *testing.T, first, second manifest.Defect) {
	t.Helper()
	rejects := first.Expectation == catalog.Rejection || second.Expectation == catalog.Rejection
	decides := func(one manifest.Defect) bool {
		return one.Confidence == catalog.Hard && (one.Expectation == catalog.Rejection || !rejects)
	}
	certain := decides(first) || decides(second)
	var none manifest.Outlook
	inOne, apart := none.With(first).With(second), none.With(second).And(none.With(first))
	if inOne != apart {
		t.Errorf("%s %s with %s %s differs between one record and two", first.Confidence, first.Expectation,
			second.Confidence, second.Expectation)
	}
	if !inOne.Damaged() || inOne.Rejects() != rejects || inOne.Certain() != certain {
		t.Errorf("%s %s with %s %s: rejects %v, certain %v, want %v and %v", first.Confidence, first.Expectation,
			second.Confidence, second.Expectation, inOne.Rejects(), inOne.Certain(), rejects, certain)
	}
}
