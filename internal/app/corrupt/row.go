package corrupt

import (
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
)

// Row is the record being damaged, as the engine needs it.
type Row struct {
	// Cell answers for a column by name, and says false when the row has no
	// such column.
	Cell func(field string) (Cell, bool)
	// Keys are the names the object of the record already has, for damage that
	// adds one.
	Keys map[string]bool
	// Damaged says an earlier order already did something to the record, and
	// Broken that it did it to the object as a whole.
	Damaged bool
	Broken  bool
}

// refuses returns why the damage cannot join what the record already carries,
// or nothing when it can.
//
// # Why damage to the whole object stands alone
//
// 🔴 A body that is empty or does not parse is refused before any field of it is
// read, so an entry beside it would promise a reaction nothing could ever
// cause. An application right to refuse the body would then be reported for
// not having accepted a value it never saw.
func (r Row) refuses(outcome mutator.Outcome) string {
	switch {
	case r.Broken:
		return "another damage of this record already reached the object as a whole, so nothing " +
			"inside it would be looked at"
	case r.Damaged && outcome.Body() != dataset.BodyWhole:
		return "this record already carries another damage, and with this one the object would be " +
			"refused before that one is looked at"
	}
	return ""
}

// Change is what damage did, to be written back to the row.
type Change struct {
	// Field is the column it landed in, empty when no column stands behind it.
	Field string
	// Value takes the place of the value of that column, when OfValue says so.
	Value string
	// Cell is how the cell stands in the object from now on. The value of the
	// record stays as it was then, for the forms that have no objects.
	Cell *dataset.Cell
	// Member is what was added to the object.
	Member *dataset.Member
	// Body is what became of the object as a whole.
	Body dataset.Body
}

// OfObject reports whether the damage reached the object rather than one cell
// of it.
func (c Change) OfObject() bool { return c.Member != nil || c.Body != dataset.BodyWhole }

// OfValue reports whether the damage changed the value the record holds.
func (c Change) OfValue() bool { return c.Cell == nil && !c.OfObject() }

func changeOf(field string, outcome mutator.Outcome) *Change {
	return &Change{Field: field, Value: outcome.Value(), Cell: outcome.Cell(),
		Member: outcome.Member(), Body: outcome.Body()}
}

// writtenBy is the exact JSON text the damage left in the object, empty when it
// left a value the usual way, took the key away or reached the whole object.
func writtenBy(outcome mutator.Outcome) string {
	if added := outcome.Member(); added != nil {
		return added.JSON
	}
	if cell := outcome.Cell(); cell != nil {
		return cell.JSON
	}
	return ""
}
