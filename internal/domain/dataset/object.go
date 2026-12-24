package dataset

// Object is what damage did to the object a record is written as in JSON, apart
// from the values the record holds.
//
// # Why it stands beside the values and not in them
//
// A key that is missing, a null and a number in quotes are no texts, so nothing
// put in Values could say them. A comma separated file has no way to write them
// either. The value of the record stays what it was, a form without objects
// writes that value, and only a writer of objects reads what is here.
type Object struct {
	// Cells are the cells written otherwise than their value says, by column.
	Cells map[int]Cell
	// Extra are members no column stands behind. They follow the ones that have
	// a column.
	Extra []Member
	// Body is what became of the object as a whole.
	Body Body
	// Before is the record as it was until its damage, and nil when nobody asked
	// for that to be kept. Unlike the rest it is there for damage to a value too.
	Before *Record
}

// Cell is how one cell stands in the object.
type Cell struct {
	// JSON is the exact text written in place of the value.
	JSON string
	// Gone says the object has no such key at all.
	Gone bool
	// Twice says the key stands there two times, first with the value of the
	// record and then with JSON.
	Twice bool
}

// Member is a key and the exact text of its value.
type Member struct {
	Key  string
	JSON string
}

// Body is what became of the object as a whole, when damage reached more than
// one cell of it.
type Body uint8

const (
	// BodyWhole is an object nothing happened to.
	BodyWhole Body = iota
	// BodyUnclosed is an object without its last closing brace.
	BodyUnclosed
	// BodyEmpty is nothing at all where the object should be.
	BodyEmpty
	// BodyMislabelled is a whole object said to be something other than JSON.
	BodyMislabelled
)

// BeforeDamage returns the record as it was until its damage, or as it is when it
// has none or nobody kept what it was.
func (r Record) BeforeDamage() Record {
	if r.Object == nil || r.Object.Before == nil {
		return r
	}
	return *r.Object.Before
}

// CellAt returns how damage left the cell in the given column of the object, and
// whether it did anything to it.
func (r Record) CellAt(column int) (Cell, bool) {
	if r.Object == nil {
		return Cell{}, false
	}
	cell, damaged := r.Object.Cells[column]
	return cell, damaged
}

// Extra returns the members of the object no column stands behind.
func (r Record) Extra() []Member {
	if r.Object == nil {
		return nil
	}
	return r.Object.Extra
}

// Body returns what became of the object as a whole.
func (r Record) Body() Body {
	if r.Object == nil {
		return BodyWhole
	}
	return r.Object.Body
}
