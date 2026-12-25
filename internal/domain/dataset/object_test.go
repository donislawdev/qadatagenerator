package dataset_test

import (
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
)

// A record nothing happened to has no object of its own, and every question
// about it is answered as for one that is whole.
func TestARecordNothingHappenedToHasAWholeObject(t *testing.T) {
	whole := dataset.Record{Values: []string{"1"}}
	if _, damaged := whole.CellAt(0); damaged || len(whole.Extra()) != 0 || whole.Body() != dataset.BodyWhole {
		t.Errorf("an untouched record answers %v, %v, %v", damaged, whole.Extra(), whole.Body())
	}

	touched := dataset.Record{Values: []string{"1", "2"}, Object: &dataset.Object{
		Cells: map[int]dataset.Cell{1: {JSON: "null"}}, Extra: []dataset.Member{{Key: "k", JSON: "1"}},
		Body: dataset.BodyEmpty}}
	if _, damaged := touched.CellAt(0); damaged {
		t.Error("damage to the second cell is seen in the first")
	}
	cell, damaged := touched.CellAt(1)
	if !damaged || cell.JSON != "null" || len(touched.Extra()) != 1 || touched.Body() != dataset.BodyEmpty {
		t.Errorf("a damaged record answers %+v (%v), %v, %v", cell, damaged, touched.Extra(), touched.Body())
	}
}
