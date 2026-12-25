package format

import (
	"bufio"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/jsontext"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// JSON writes the dataset as objects, flat or nested.
//
// # Two shapes, chosen by the setting that already exists
//
// A file per entity gives an array of objects per table, with a child naming
// its parent in a field. One file gives the tree the recipe describes, children
// inside the parent they belong to. The recipe already carries that choice for
// the other formats, so this writer reads it rather than adding a second way of
// saying the same thing.
//
// # The same objects one to a line
//
// The jsonl form is these objects with no array around them, each on a line of
// its own, which is what bulk imports and tools reading a stream take
// (DEC-397). Lines of two tables in one file would not say which table each is
// of, so there every table that belongs to no other gets a file, with the
// records that belong to each of its own inside it.
//
// # Why the bytes are written here rather than marshalled
//
// The order of keys has to be the order of the recipe, and the standard library
// orders by field name or by map iteration, neither of which is that. Escaping
// has to be ours as well: the standard encoder turns three characters into
// escapes for the benefit of browsers, which is a decision about somebody
// else's problem being made inside our data. Writing it here also removes the
// open question of whether the encoder is stable between releases of Go, since
// the bytes now depend on this file and a golden test stands in front of it.
type JSON struct {
	files Files
	rec   recipe.Recipe
	// values says which columns hold numbers.
	values generate.Values
	keys   keys
	// lines says every record is a line of its own, the jsonl form.
	lines bool
	// tables are the tables held for the tree, which cannot be written before
	// the last child has arrived. A file per entity holds none of them.
	tables []*jsonTable
	// current is the table Begin last announced.
	current *jsonTable
	// stop is what this writer asks whether the run may carry on while it
	// writes the tree.
	//
	// 🔴 It is held here rather than passed to Finish, which would read better,
	// because the two pillars declare the same writer port under two names and
	// Go matches them by shape. A parameter of a named Halt type would make the
	// two shapes different, and the one writer that satisfies both without a
	// line of adapting code would stop satisfying either.
	stop generate.Halt
	// ended is the failure that stopped the run, kept because the walk that
	// meets it writes nothing back.
	ended error
	// apart are the tables whose records never stand inside the record they
	// belong to, and undone says records are written as they were before their
	// damage. Only the bodies of requests set either (bodies.go).
	apart  map[string]bool
	undone bool
}

// Contract check.
var _ generate.Writer = (*JSON)(nil)

// jsonTable is one table, either held for the tree or being written to its own
// file.
type jsonTable struct {
	entity  recipe.Entity
	planned dataset.Table
	// members are the fields as they stand in the object of a record.
	members []*member
	// column names the parent of a record, and is empty for a table that belongs
	// to no other. parentKind is what that name is in JSON.
	column     string
	parentKind jsontext.Kind
	// rows are the records of a table held for the tree.
	rows []dataset.Record
	// children are the tables that belong to this one, and family says which
	// of this table's rows belong to which row of its parent. Both are worked
	// out once, when the tree is written.
	children []*jsonTable
	family   family
	// into is the file of a table written on its own, and written is how many
	// records it holds so far.
	into    document
	written int
}

// NewJSON returns a writer for the object forms, json and jsonl.
//
// values is where the run takes its values from, asked which columns hold
// numbers or booleans. stop is what may end the run while the tree is written.
func NewJSON(files Files, rec recipe.Recipe, values generate.Values, stop generate.Halt) (*JSON, error) {
	if err := usableEncoding(rec.Output.Encoding); err != nil {
		return nil, err
	}
	if values == nil {
		return nil, fault.New(fault.Runtime, "the "+rec.Output.Format+" form was given nothing to tell "+
			"numbers from text by")
	}
	if err := JSONFits(rec); err != nil {
		return nil, err
	}
	return &JSON{files: files, rec: rec, values: values, keys: newKeys(rec), stop: stop,
		lines: rec.Output.Format == NameJSONL}, nil
}

// alone reports whether a table is written to a file of its own as its rows
// arrive. In lines that is also a table with nothing above or below it, since
// nothing has to be waited for.
func (w *JSON) alone(table *jsonTable) bool {
	return w.rec.Output.FilePerEntity ||
		w.lines && table.planned.Parent == "" && !w.keys.parents[table.planned.Entity]
}

// open creates a file of this form.
func (w *JSON) open(name string) (document, error) {
	extension := ".json"
	if w.lines {
		extension = ".jsonl"
	}
	file, err := w.files.Create(name + extension)
	if err != nil {
		return document{}, err
	}
	return newDocument(file, w.lines), nil
}

// tableOf is a table of the run, ready to have its records written.
func (w *JSON) tableOf(planned dataset.Table) (*jsonTable, error) {
	entity, known := w.rec.Entity(planned.Entity)
	if !known {
		return nil, fault.New(fault.Runtime, "no entity called "+planned.Entity)
	}
	column, err := parentColumn(entity, planned)
	if err != nil {
		return nil, err
	}
	table := &jsonTable{entity: entity, planned: planned, column: column}
	// The recipe was asked about two fields in one place before a writer was
	// made (JSONFits), and the columns of a table are the fields of its entity.
	table.members, _ = membersOf(planned.Columns)
	typed(table.members, kindsIn(entity, w.values))
	if parent, belongs := w.rec.Entity(planned.Parent); belongs {
		table.parentKind = parentKind(parent, w.values)
	}
	return table, nil
}

// Begin starts a table, and opens its file when it goes to one of its own.
func (w *JSON) Begin(planned dataset.Table) error {
	table, err := w.tableOf(planned)
	if err != nil {
		return err
	}
	w.current = table
	if !w.alone(table) {
		w.tables = append(w.tables, table)
		return nil
	}
	table.into, err = w.open(planned.Entity)
	if err != nil {
		return err
	}
	if !w.lines {
		table.into.write("[")
	}
	return nil
}

// Write puts a record in its file, or keeps it for the tree.
//
// # Why one shape streams and the other holds
//
// 🔴 Until 2026-10-27 every record was held here whatever the shape, on the
// grounds that two code paths for one format is how the two drift apart, and a
// file per entity of two million rows took 797 MiB where the comma separated
// form took 199 (outside review, 2026-10-22, DEC-266). The argument did not
// hold: what the two shapes share is the writing of one record, and that is one
// function either way, so they differ in when it is called and not in what it
// writes. The tree still holds its records, because it cannot be written before
// the last child has arrived.
func (w *JSON) Write(record dataset.Record) error {
	table := w.current
	w.keys.record(table.entity, table.planned, writtenValues(record))
	if !w.alone(table) {
		table.rows = append(table.rows, record)
		return nil
	}
	if w.lines {
		w.writeLine(table.into, table, record, nil)
		return nil
	}
	if table.written > 0 {
		table.into.write(",")
	}
	table.into.line(1)
	w.writeRecord(table.into, table, record, 1, nil)
	table.written++
	return nil
}

// End finishes the file of a table written on its own and closes it.
//
// The halt is not asked here, because in this shape the record is written at
// the moment it is produced, and the run asks before every one of them.
func (w *JSON) End(dataset.Table) error {
	table := w.current
	if !w.alone(table) {
		return nil
	}
	if !w.lines {
		table.into.line(0)
		table.into.write("]\n")
	}
	return table.into.close()
}

// Finish writes the tables that were held: the tree in its one file, or a file
// of lines for each table that belongs to no other.
func (w *JSON) Finish() error {
	if w.rec.Output.FilePerEntity {
		return nil
	}
	w.relate()
	if w.lines {
		return w.finishLines()
	}
	into, err := w.open("dataset")
	if err != nil {
		return err
	}
	into.write("{")
	roots := 0
	for _, table := range w.tables {
		if table.planned.Parent != "" {
			continue
		}
		if w.halted() {
			break
		}
		if roots > 0 {
			into.write(",")
		}
		into.line(1)
		into.key(jsontext.Quote(table.planned.Entity))
		w.writeNested(into, table, wholeOf(table), 1)
		roots++
	}
	into.line(0)
	into.write("}\n")
	// The stop that interrupted the walk comes first, and the bytes are only
	// asked for when nothing interrupted it.
	if w.ended != nil {
		return w.ended
	}
	return into.close()
}

// finishLines writes the held tables that belong to no other, each to a file
// of its own.
func (w *JSON) finishLines() error {
	for _, table := range w.tables {
		if table.planned.Parent != "" {
			continue
		}
		into, err := w.open(table.planned.Entity)
		if err != nil {
			return err
		}
		for at, record := range table.rows {
			if w.halted() {
				break
			}
			w.writeLine(into, table, record, gather(table.children, at))
		}
		// Asked after the walk and not only inside it, because a stop among the
		// children of the last record leaves its line short and no record after
		// it to notice. The file stays open for the store to close and remove.
		if w.ended != nil {
			return w.ended
		}
		if err := into.close(); err != nil {
			return err
		}
	}
	return nil
}

// relate works out, once for the whole tree, which tables belong to which and
// which rows of each belong to which row of its parent.
//
// # Why once
//
// 🔴 Both used to be worked out again for every record the tree held: the
// tables by walking all of them, and the children of a row by walking every row
// of every child table, so a relation of one child to each of P parents cost P
// times P comparisons to write 2P records. Found by an outside review on
// 2026-10-22.
func (w *JSON) relate() {
	byName := make(map[string]*jsonTable, len(w.tables))
	for _, table := range w.tables {
		byName[table.planned.Entity] = table
	}
	for _, table := range w.tables {
		parent, held := byName[table.planned.Parent]
		if table.planned.Parent == "" || !held || w.apart[table.planned.Entity] {
			continue
		}
		parent.children = append(parent.children, table)
		table.family = familyOf(table.rows, len(parent.rows))
	}
}

// family says which rows of a table belong to which row of its parent.
type family struct {
	// The rows of parent p are at[starts[p]:starts[p+1]], as positions in the
	// table.
	starts []int
	at     []int
}

// familyOf sorts the rows of a table by the parent they belong to, keeping the
// order of the table among the rows of one parent, which is the order the tree
// has always written them in.
//
// It counts rather than assuming that the children of one parent stand
// together, although a plan always puts them so, because what a writer is
// handed is records and not a promise about them. A row naming no parent the
// table above holds is left out, as it always was: the tree is walked from its
// roots, and such a row hangs under none of them.
func familyOf(rows []dataset.Record, parents int) family {
	starts := make([]int, parents+1)
	for _, record := range rows {
		if record.Parent >= 0 && record.Parent < parents {
			starts[record.Parent+1]++
		}
	}
	for parent := range parents {
		starts[parent+1] += starts[parent]
	}
	at := make([]int, starts[parents])
	next := append([]int(nil), starts[:parents]...)
	for position, record := range rows {
		if record.Parent >= 0 && record.Parent < parents {
			at[next[record.Parent]] = position
			next[record.Parent]++
		}
	}
	return family{starts: starts, at: at}
}

// halted asks whether something outside the run wants it to stop, and remembers
// the answer.
//
// # Why once per record rather than once per table
//
// The tree is written after every record has been produced, so the questions
// the run asked on the way are all behind it. Once per table would be one
// question for a recipe with one entity, asked before a single byte is written,
// which is a writer that cannot be stopped at all while looking like one that
// can. The question costs a call through an interface, which is what the run
// pays per row already.
//
// A walk that stops leaves the document unfinished, and that is the arrangement
// working rather than failing: the bytes are still under a temporary name and
// the caller throws them away.
func (w *JSON) halted() bool {
	if w.ended != nil {
		return true
	}
	w.ended = w.stop.Stopped()
	return w.ended != nil
}

// placed is a record together with the position it holds in its own table.
//
// 🔴 The position travels with the record because a child names its parent by
// the row number in the whole table, and the tree walks subsets of that table.
// Writing the grandchildren of a subset by the position inside the subset put
// them under the wrong parent and left the real ones out of the file
// altogether, with the record count still adding up.
type placed struct {
	record dataset.Record
	at     int
}

// wholeOf numbers every row of a table, which is what the roots of the tree are
// written from.
func wholeOf(table *jsonTable) []placed {
	rows := make([]placed, 0, len(table.rows))
	for at, record := range table.rows {
		rows = append(rows, placed{record: record, at: at})
	}
	return rows
}

// writeNested writes the given rows of one table with their children inside
// each record.
//
// The rows are passed in rather than read from the table, because a table
// appears once as a whole and once per parent as a subset of itself, and the
// writer has no business changing what the table holds in order to say which.
func (w *JSON) writeNested(into document, table *jsonTable, rows []placed, depth int) {
	into.write("[")
	for index, row := range rows {
		if w.halted() {
			return
		}
		if index > 0 {
			into.write(",")
		}
		into.line(depth + 1)
		w.writeRecord(into, table, row.record, depth+1, gather(table.children, row.at))
	}
	into.line(depth)
	into.write("]")
}

// nested is the children of one record, grouped by the entity they belong to.
type nested struct {
	entity string
	table  *jsonTable
	rows   []placed
}

// gather collects the children of one parent row, keeping the position each of
// them holds in its own table so that its own children can be found.
func gather(children []*jsonTable, parent int) []nested {
	gathered := make([]nested, 0, len(children))
	for _, child := range children {
		positions := child.family.at[child.family.starts[parent]:child.family.starts[parent+1]]
		rows := make([]placed, 0, len(positions))
		for _, at := range positions {
			rows = append(rows, placed{record: child.rows[at], at: at})
		}
		gathered = append(gathered, nested{entity: child.planned.Entity, table: child, rows: rows})
	}
	return gathered
}

// writeLine writes one record as a line of its own.
//
// Only here can a record be left without its closing brace. A line is a document
// by itself, so a reader loses that one record, and in an array it would lose
// every record of the file.
func (w *JSON) writeLine(into document, table *jsonTable, record dataset.Record, children []nested) {
	w.writeAlone(into, table, record, children)
	into.write("\n")
}

// writeAlone writes one record as a document by itself.
func (w *JSON) writeAlone(into document, table *jsonTable, record dataset.Record, children []nested) {
	w.openRecord(into, table, record, 0, children)
	if w.undone || record.Body() != dataset.BodyUnclosed {
		into.write("}")
	}
}

// writeRecord writes one object among others.
func (w *JSON) writeRecord(into document, table *jsonTable, record dataset.Record,
	depth int, children []nested) {
	w.openRecord(into, table, record, depth, children)
	into.line(depth)
	into.write("}")
}

// openRecord writes one object up to its closing brace: its fields, the keys
// damage added, what names its parent, and the records that belong to it.
func (w *JSON) openRecord(into document, table *jsonTable, record dataset.Record,
	depth int, children []nested) {
	if w.undone {
		record = record.BeforeDamage()
	}
	into.write("{")
	followed := into.members(table.members, record, depth+1)
	next := func(name string) {
		if followed {
			into.write(",")
		}
		followed = true
		into.line(depth + 1)
		into.key(jsontext.Quote(name))
	}
	for _, added := range record.Extra() {
		next(added.Key)
		into.write(added.JSON)
	}
	if table.column != "" && !w.saidByPlace(depth) {
		next(table.column)
		into.write(w.parentOf(table, record))
	}
	for _, child := range children {
		next(child.entity)
		w.writeNested(into, child.table, child.rows, depth+1)
	}
}

// saidByPlace reports whether a record this deep names no parent, because it
// stands inside it and nobody reads it anywhere else.
//
// That is so in the body of a request. An application that takes an order with its
// lines gives the order its number itself, and one that refuses keys it does not
// know would refuse every order for a key the person never asked for. The files
// keep the key, since somebody may read the records out of them one by one.
func (w *JSON) saidByPlace(depth int) bool {
	return w.apart != nil && depth > 0
}

// parentOf writes what names the parent of a record, or null for a record that
// belongs to none of the rows the parent table holds.
func (w *JSON) parentOf(table *jsonTable, record dataset.Record) string {
	if !w.keys.holds(table.planned.Parent, record.Parent) {
		return jsontext.Null
	}
	named := w.keys.of(table.planned.Parent, record.Parent)
	if was, changed := w.keys.before[table.planned.Parent][record.Parent]; changed && w.undone {
		named = was
	}
	return table.parentKind.Write(named)
}

// document is where the bytes of one file go on their way to a disk.
//
// # Why a buffer rather than the string this used to build
//
// The whole document was assembled in memory and handed over in one call, which
// held the dataset three times at the moment of writing: the records, the text
// of them, and the copy that call made of the text.
//
// Measured by tools/kanal_i_pamiec.py on 200 000 rows of two fields, as the peak
// working set of the process: 106 MB before, in one run on 2026-09-03, and 65 MB
// after, in four runs on the same day that gave 65 MB every time. The reading
// from 2026-09-02, one run of a binary two commits older, was 95 MB. The spread
// of the before readings is 11 MB and the difference is 30, so the difference is
// the wider of the two. The file is 11 543 991 bytes and identical to the byte,
// which the golden tests say rather than this paragraph. The comma separated
// form, which streams, takes 34 MB for the same rows.
//
// What is left in memory for the tree is the records, and that one is not an
// oversight: the nested shape cannot be written before the last child has
// arrived, which is said at Write above. A file per entity holds none.
//
// # Why the failure of a write is not checked at each write
//
// A buffered writer keeps the first failure and turns every later write into
// nothing, so asking once at the end asks exactly as well as asking twenty
// times. What matters is that it is asked at all: a file that could not be
// written must never be reported as written, and the guard beside this holds
// that rather than the reading of this paragraph.
type document struct {
	to   *bufio.Writer
	file WriteCloser
	// packed leaves out every line break and space that only makes the file
	// easier to read, so a record is one line.
	packed bool
}

// newDocument wraps a file in the same buffer the other writer of this package
// uses, of the same size, because two buffer sizes would be two answers to a
// question neither form is asking.
func newDocument(file WriteCloser, packed bool) document {
	return document{to: bufio.NewWriter(file), file: file, packed: packed}
}

func (d document) write(text string) { _, _ = d.to.WriteString(text) }

// line starts a new line, indented by how deep in the document it stands.
func (d document) line(depth int) {
	if d.packed {
		return
	}
	d.write("\n")
	for range depth {
		d.write("  ")
	}
}

// key writes the name of a member, already quoted, and what parts it from its
// value.
func (d document) key(quoted string) {
	d.write(quoted)
	if d.packed {
		d.write(":")
		return
	}
	d.write(": ")
}

// members writes the members of an object, objects among them included, and
// reports whether it wrote any. A key damage took away leaves nothing behind,
// not even its comma.
func (d document) members(members []*member, record dataset.Record, depth int) bool {
	followed := false
	next := func(quoted string) {
		if followed {
			d.write(",")
		}
		followed = true
		d.line(depth)
		d.key(quoted)
	}
	for _, one := range members {
		if len(one.inside) > 0 {
			next(one.quoted)
			d.write("{")
			d.members(one.inside, record, depth+1)
			d.line(depth)
			d.write("}")
			continue
		}
		cell, damaged := record.CellAt(one.column)
		if !damaged || cell.Twice {
			next(one.quoted)
			d.write(one.valueOf(record))
		}
		if damaged && !cell.Gone {
			next(one.quoted)
			d.write(cell.JSON)
		}
	}
	return followed
}

func (d document) close() error { return finish(d.to, d.file) }
