package manifestview

import (
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
)

// Damage a run skipped is counted beside the file and named with its reason in
// the card about the run, because none of it stands in the table (B-498).
//
// The second half is the canary: a run that skipped nothing says nothing about
// skipping, in either place.
func TestDamageARunSkippedIsCountedAndNamedWithItsReason(t *testing.T) {
	skipped := []manifest.Skipped{
		{Mutator: "L2.date.impossible", Layer: catalog.FieldShape,
			FailureKind: manifest.RunLacksCapability, FailureReason: "no column holds a date"},
		{Mutator: "L3.sentinel.placeholder_value", Layer: catalog.Domain,
			FailureKind: manifest.Unimplemented, FailureReason: "this build only describes it"},
	}
	view, window := threeEntries(t)
	defer window.Close()
	envelope := run()
	envelope.Entities = []manifest.Entity{{Name: "customer", Rows: envelope.RowsTotal}}
	counted := i18n.English.T(i18n.ManifestFactsSkippedKinds)
	for _, given := range []struct {
		what    string
		skipped []manifest.Skipped
	}{{"two kinds", skipped}, {"none", nil}} {
		t.Run(given.what, func(t *testing.T) {
			envelope.Skipped = given.skipped
			promised, problems := manifest.New("0.3", envelope, []manifest.Defect{
				applied("d1", 1, catalog.Rejection, catalog.Hard), applied("d2", 2, catalog.Rejection, catalog.Hard)})
			if len(problems) > 0 {
				t.Fatalf("the manifest this test is built on is not valid: %v", problems)
			}
			view.Open(promised, "")
			view.ShowRun()
			said := len(given.skipped) > 0
			if saying(view.manifestFacts, "2 "+counted) != said {
				t.Errorf("the band says %q", texts(view.manifestFacts))
			}
			for _, words := range []string{i18n.English.T(i18n.ManifestSkippedTitle),
				"L2.date.impossible: no column holds a date",
				"L3.sentinel.placeholder_value: this build only describes it"} {
				if saying(view.detailBox, words) != said {
					t.Errorf("the card about the run carries %q: %v, in %q", words, !said, texts(view.detailBox))
				}
			}
		})
	}
}
