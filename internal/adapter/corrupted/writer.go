// Package corrupted joins the two pillars without letting either import the
// other.
//
// # Why a decorator over the writer
//
// The corruption engine takes a value and gives back a value and an entry. The
// generator hands records to a writer. Putting the engine between them means
// the generator does not know damage exists and the writer does not know a
// value was changed, which is what keeps the second pillar from reaching into
// the first.
//
// It lives in an adapter rather than in either use case because a use case may
// not import another one's port. The rule that the corruption package never
// imports the generating package is the architectural form of each pillar being
// useful on its own.
//
// # Why the damage happens here rather than after the file is written
//
// A second pass over the finished file would have to parse what this tool just
// produced, which the architecture refuses, and would have lost the value that
// was there before. Doing it in flight also means the same arrangement works
// when the records come from somebody else's file instead of from a recipe.
package corrupted

import (
	"fmt"
	"maps"
	"slices"

	"github.com/donislawdev/qadatagenerator/internal/app/corrupt"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// Entries is where the record of every ordered damage goes.
//
// It is a port rather than the JSON writer itself, and the reason is the
// exports. A run may write the same entries in more than one form, and the
// forms are peers: each is fed as the entries happen, so none of them is
// another's input. A writer holding one concrete sink could only be given a
// second by growing a second field, and the third form would grow a third.
//
// Only Add is here. Closing a document belongs to whoever opened it, which is
// the surface that created the files, and a port that could also finish would
// invite this writer to finish something it did not begin.
//
// # Why Add answers with a failure
//
// A manifest that cannot be written makes the whole run worthless, because the
// run fails at the end and leaves nothing behind. Until 2026-10-28 the failure
// was held by the document and said only when it closed, so a run went on to
// produce every remaining record of a dataset nobody would get (found by an
// outside review on 2026-10-22). Answering here ends the run at the first entry
// that could not be recorded.
type Entries interface {
	Add(defect manifest.Defect) error
}

// Tee sends every entry to each sink in turn, in the order given.
//
// The order is kept rather than left to a map, because two documents describing
// one run have to be comparable line by line, and that is the same rule the
// rest of this project follows about iteration order.
type Tee []Entries

// Add hands the entry to every sink and stops at the first one that refuses it.
//
// The sinks after it are not handed the entry, because the run ends here and
// none of the documents it was writing will be kept.
func (t Tee) Add(defect manifest.Defect) error {
	for _, sink := range t {
		if failed := sink.Add(defect); failed != nil {
			return failed
		}
	}
	return nil
}

// Writer damages records on their way to the real writer and records every
// order in the manifest.
type Writer struct {
	next     generate.Writer
	engine   corrupt.Engine
	selector *corrupt.Selector
	entries  Entries
	view     recipe.SchemaView

	table   dataset.Table
	row     int
	columns map[string]int
	fields  map[string]recipe.FieldInfo
	// changed names the columns of the current row that carry a damage, so that
	// a second one of the same row goes somewhere else.
	changed map[string]bool
	// damaged says the current record already carries a damage, and broken that
	// it reached the object as a whole.
	damaged bool
	broken  bool
	// keys are the names the object of a record of this table already has.
	keys map[string]bool
	// keeps says a damaged record carries what it was before its damage.
	keeps bool

	requested   int
	applied     int
	rowsMutated int
	// refusals counts why ordered damage did not happen, by kind. It is
	// counted here for the same reason the totals are: the entries are on a
	// disk by the time anybody could read them back, and reading them back to
	// count would be this tool parsing its own output.
	refusals map[manifest.FailureKind]int
}

// Contract check.
var _ generate.Writer = (*Writer)(nil)

// New wraps a writer so that what passes through it is damaged as the policy
// asks.
func New(next generate.Writer, engine corrupt.Engine, selector *corrupt.Selector,
	entries Entries, view recipe.SchemaView) *Writer {
	return &Writer{next: next, engine: engine, selector: selector, entries: entries, view: view}
}

// KeepingOriginals has every damaged record carry what it was before its damage.
//
// It is asked for rather than always done, because the copy costs every damaged
// record as much memory again and a run that writes only files never reads it.
func (w *Writer) KeepingOriginals() *Writer {
	w.keeps = true
	return w
}

// Begin announces a table and works out where its columns are.
func (w *Writer) Begin(table dataset.Table) error {
	w.table, w.row = table, 0
	w.changed = map[string]bool{}
	w.columns = make(map[string]int, len(table.Columns))
	for at, name := range table.Columns {
		w.columns[name] = at
	}
	w.fields = make(map[string]recipe.FieldInfo, len(table.Columns))
	for _, field := range w.view.FieldsOf(table.Entity) {
		w.fields[field.Name] = field
	}
	w.keys = keysOf(table, w.view.EntityNames())
	return w.next.Begin(table)
}

// Write damages the record if this row was chosen, then passes it on.
//
// An entry that cannot be recorded ends the run before the record goes on, so
// that no record reaches the data without the entry saying what was done to it.
func (w *Writer) Write(record dataset.Record) error {
	row := w.row
	w.row++
	clear(w.changed)
	w.damaged, w.broken = false, false
	orders := w.selector.Orders(w.table.Entity, row)
	before := record
	if w.keeps && len(orders) > 0 {
		before.Values, before.Absent = slices.Clone(record.Values), slices.Clone(record.Absent)
	}
	for _, order := range orders {
		entry := w.apply(order, &record, row)
		if refused := w.entries.Add(entry); refused != nil {
			return refused
		}
		w.requested++
		if entry.Applied {
			w.applied++
			w.damaged = true
		} else {
			if w.refusals == nil {
				w.refusals = map[manifest.FailureKind]int{}
			}
			w.refusals[entry.FailureKind]++
		}
	}
	if w.damaged {
		w.rowsMutated++
		if w.keeps {
			record.Object = carrying(record.Object, before)
		}
	}
	return w.next.Write(record)
}

// carrying is what damage did to an object, with the record it was before.
func carrying(object *dataset.Object, before dataset.Record) *dataset.Object {
	if object == nil {
		object = &dataset.Object{}
	}
	object.Before = &before
	return object
}

// apply carries out one order against the record and returns the entry.
//
// The record's values are changed in place, and that record is what the writer
// then receives. The engine names the column it damaged, which need not be the
// one the order was drawn for, and nothing when it damaged none.
func (w *Writer) apply(order corrupt.Order, record *dataset.Record, row int) manifest.Defect {
	cells := func(field string) (corrupt.Cell, bool) {
		cell := corrupt.Cell{
			Field: w.fields[field],
			At:    seed.Coordinate{Entity: order.Entity, Row: int64(row), Field: field, Purpose: "corrupt"},
		}
		// A column this table does not have is damage aimed at no field:
		// either the entry damages the bytes or the container, or no column
		// suited it. The engine still answers with an entry and a reason.
		column, addressed := w.columns[field]
		if addressed {
			cell.Value, cell.Damaged = record.Values[column], w.changed[field]
		}
		return cell, addressed
	}
	entry, change, wrote := w.engine.ApplyInRow(order, corrupt.Row{
		Cell: cells, Keys: w.keys, Damaged: w.damaged, Broken: w.broken,
	})
	if wrote {
		w.put(change, record)
	}
	return entry
}

// put writes what the damage did back to the record.
func (w *Writer) put(change corrupt.Change, record *dataset.Record) {
	column, addressed := w.columns[change.Field]
	if addressed {
		w.changed[change.Field] = true
	}
	if !change.OfValue() {
		record.Object = objectWith(record.Object, change, column)
		w.broken = w.broken || change.Body != dataset.BodyWhole
		return
	}
	record.Values[column] = change.Value
	// Damage puts a value in the cell, the empty text included, so a cell
	// that held none holds one now. Left marked, a database would be handed
	// NULL where the manifest says the value is the empty text.
	if record.AbsentAt(column) {
		record.Absent[column] = false
	}
}

// End closes a table.
func (w *Writer) End(table dataset.Table) error { return w.next.End(table) }

// Finish closes the underlying writer.
func (w *Writer) Finish() error { return w.next.Finish() }

// ByKind says how much of the ordered damage did not happen, one line per kind,
// in a fixed order.
func (w *Writer) ByKind() []string { return Because(w.refusals) }

// Because says why damage did not happen, one line per kind with how many it
// holds for, in a fixed order.
//
// It serves both the defects a run ordered and could not apply and the kinds of
// damage it skipped, so each sentence reads after "4 because" whichever of the
// two are counted, and it names nothing only one mode has, such as a recipe.
//
// Sorted rather than left to map iteration, because these lines reach a person
// and two runs of one seed have to read the same way. The sentences are written
// here rather than taken from the manifest, because the manifest says what
// happened to one defect and this says what happened to a run.
func Because(counts map[manifest.FailureKind]int) []string {
	said := map[manifest.FailureKind]string{
		manifest.Unimplemented:       "this build describes them and does not carry them out yet",
		manifest.RunLacksCapability:  "this data, or the format it is written in, lacks something they need",
		manifest.FieldTypeNotCovered: "no column of this data is of a type they apply to",
		manifest.SchemeNotCovered:    "no column of this data follows a numbering scheme they apply to",
		manifest.ExcludedByPolicy:    "the only columns they could go in are ones to be left alone",
		manifest.DeclinedByMutator:   "the values in those rows did not suit them",
		manifest.Undescribed:         "nothing in the catalog describes them, which is a fault in this tool",
	}
	kinds := slices.Sorted(maps.Keys(counts))

	lines := make([]string, 0, len(kinds))
	for _, kind := range kinds {
		explained, known := said[kind]
		if !known {
			// A kind nobody wrote a sentence for is still counted rather than
			// dropped. Saying less than the truth here would be the silence
			// this whole package exists to prevent, one level up.
			explained = string(kind)
		}
		lines = append(lines, fmt.Sprintf("  %d because %s", counts[kind], explained))
	}
	return lines
}

// Requested, Applied and RowsMutated are what the envelope needs.
//
// They are counted here rather than gathered from the manifest afterwards,
// because the entries are already on disk by then and reading them back to
// count would be this tool parsing its own output.
func (w *Writer) Requested() int   { return w.requested }
func (w *Writer) Applied() int     { return w.applied }
func (w *Writer) RowsMutated() int { return w.rowsMutated }
