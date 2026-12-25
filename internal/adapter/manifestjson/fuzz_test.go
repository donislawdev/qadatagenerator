package manifestjson

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// document writes a manifest the way a run does.
func document(read manifest.Manifest) ([]byte, error) {
	var written bytes.Buffer
	writer := New(&written, read.SpecVersion())
	for _, defect := range read.Defects() {
		if err := writer.Add(defect); err != nil {
			return nil, err
		}
	}
	if err := writer.Finish(read.Run(), read.Requested(), read.Applied()); err != nil {
		return nil, err
	}
	return written.Bytes(), nil
}

// lost are the parts of a manifest that did not come back from being written
// and read.
func lost(before, after manifest.Manifest) []string {
	var parts []string
	for part, same := range map[string]bool{
		"spec_version": before.SpecVersion() == after.SpecVersion(),
		"run":          reflect.DeepEqual(before.Run(), after.Run()),
		"defects":      reflect.DeepEqual(before.Defects(), after.Defects()),
	} {
		if !same {
			parts = append(parts, part)
		}
	}
	return parts
}

// aManifest holds one entry of every shape a place can have, and a schema
// nobody declared.
func aManifest(change func(*manifest.Run, []manifest.Defect)) (manifest.Manifest, []string) {
	entry := func(id string, mutator catalog.ID, layer catalog.Layer, at manifest.Location) manifest.Defect {
		return manifest.Defect{ID: id, Mutator: mutator, Layer: layer, Location: at,
			Applied: true, Expectation: catalog.Rejection, Confidence: catalog.Hard, Rationale: "a reason"}
	}
	value := entry("value", "L2.string.empty", catalog.FieldShape,
		manifest.Location{Entity: "customer", Row: 1, Field: "name"})
	value.ValueBefore, value.HasValueBefore, value.HasValueAfter = "Anna", true, true
	value.JSONAfter, value.OnlyIn = "[]", manifest.InRequests
	refused := entry("refused", "L2.string.empty", catalog.FieldShape,
		manifest.Location{Entity: "customer", Row: 2, Field: "name"})
	refused.Applied, refused.FailureKind, refused.FailureReason = false, manifest.DeclinedByMutator, "it is empty"
	defects := []manifest.Defect{value, refused,
		entry("bytes", "L0.encoding.invalid_byte", catalog.Bytes, manifest.Location{ByteOffset: 0, HasByteOffset: true}),
		entry("container", "L1.json.trailing_comma", catalog.Container, manifest.Location{Path: "customer[0].name"}),
		entry("set", "L5.uniqueness.duplicate_record", catalog.SetLevel, manifest.Location{Entity: "customer", Row: 1,
			Related: []manifest.Location{{Entity: "customer", Row: 2}}}),
	}
	run := manifest.Run{GeneratedAt: "2026-12-22T00:00:00Z", Seed: "s", Locale: "pl-PL", CatalogVersion: "0.1",
		Source: "customer.csv", RowsTotal: 3, RowsMutated: 1,
		Entities: []manifest.Entity{{Name: "customer", Rows: 3}},
		Inference: &manifest.Inference{Method: "values-validated", ColumnsTotal: 2,
			Columns:     []manifest.InferredColumn{{Field: "pesel", Type: "identifier", Scheme: "PL.pesel", Basis: "every value"}},
			Relations:   []manifest.InferredRelation{{Field: "pesel", With: "sex", Kind: "gender", Basis: "every record"}},
			NotInferred: []string{"maximum length"}},
		Skipped: []manifest.Skipped{{Mutator: "L4.order.dates_reversed", Layer: catalog.Business,
			FailureKind: manifest.Unimplemented, FailureReason: "this build does not carry it out"}}}
	change(&run, defects)
	return manifest.New("0.3", run, defects)
}

// 🔴 A manifest this build reads is one it can write, and nothing in it is lost
// on the way. Anything else is refused as a document that is not valid, in a
// sentence rather than a crash.
//
// The reader lost the inferred schema and three kinds of place until somebody
// noticed each of them, because it copies the members one by one.
func FuzzAManifestReadIsAManifestWritten(f *testing.F) {
	whole, problems := aManifest(func(*manifest.Run, []manifest.Defect) {})
	if len(problems) > 0 {
		f.Fatalf("the manifest to start from is not one: %v", problems)
	}
	written, err := document(whole)
	if err != nil {
		f.Fatal(err)
	}
	for _, seed := range [][]byte{written, bytes.Replace(written, []byte(`"0.3"`), []byte(`"0.9"`), 1),
		bytes.Replace(written, []byte(`"0.3"`), []byte(`"0.2"`), 1),
		[]byte("{}"), []byte("[]"), []byte("null"), {}, []byte("\xef\xbb\xbf{}"), []byte("\xff\xfe{"), []byte(`{"spec_version":"0.1"}`),
		[]byte(`{"rows":[{"verdict":"accepted"}]}`), []byte(`{"spec_version":"0.2","defects":[{}],"run":{}}`)} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		first, err := decode(raw, "manifest.json")
		if err != nil {
			if fault.KindOf(err) != fault.Config || err.Error() == "" {
				t.Errorf("refused as %v with %q", fault.KindOf(err), err)
			}
			return
		}
		if len(first.Run().Entities) == 0 {
			t.Skip("a manifest of the version before entities were listed is read and never written")
		}
		again, err := document(first)
		if err != nil {
			t.Fatalf("this was read as a manifest and cannot be written: %v\n%s", err, raw)
		}
		second, err := decode(again, "manifest.json")
		if err != nil {
			t.Fatalf("this was written and cannot be read: %v\n%s", err, again)
		}
		if parts := lost(first, second); len(parts) > 0 {
			t.Errorf("%v did not come back\nfrom %s\nto   %s", parts, raw, again)
		}
	})
}

// The comparison has to see each of the losses that happened, or the target
// proves nothing.
func TestTheComparisonOfTwoManifestsSeesWhatWasLost(t *testing.T) {
	same := func(*manifest.Run, []manifest.Defect) {}
	whole, _ := aManifest(same)
	if copied, _ := aManifest(same); len(lost(whole, copied)) != 0 {
		t.Fatalf("two manifests that are the same are told apart by %v", lost(whole, copied))
	}
	for why, change := range map[string]func(*manifest.Run, []manifest.Defect){
		"an inferred schema":  func(r *manifest.Run, _ []manifest.Defect) { r.Inference = nil },
		"an inferred basis":   func(r *manifest.Run, _ []manifest.Defect) { r.Inference.Relations[0].Basis = "x" },
		"an offset of nought": func(_ *manifest.Run, d []manifest.Defect) { d[2].Location.HasByteOffset = false },
		"an empty value":      func(_ *manifest.Run, d []manifest.Defect) { d[0].HasValueAfter = false },
		"the exact JSON":      func(_ *manifest.Run, d []manifest.Defect) { d[0].JSONAfter = "" },
		"where it is":         func(_ *manifest.Run, d []manifest.Defect) { d[0].OnlyIn = "" },
		"a reason":            func(_ *manifest.Run, d []manifest.Defect) { d[1].FailureReason = "another" },
		"skipped damage":      func(r *manifest.Run, _ []manifest.Defect) { r.Skipped = nil },
		"why it was skipped":  func(r *manifest.Run, _ []manifest.Defect) { r.Skipped[0].FailureReason = "x" },
		"a second record":     func(_ *manifest.Run, d []manifest.Defect) { d[4].Location.Related[0].Row = 3 },
	} {
		if changed, _ := aManifest(change); len(lost(whole, changed)) == 0 {
			t.Errorf("%s was lost and nothing noticed", why)
		}
	}
}
