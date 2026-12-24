package format

import (
	"bufio"
	"bytes"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/request"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// Bodies turns the records of a run into the bodies of requests, one for each
// record of a table that is sent somewhere.
//
// # Why it is the writer of lines and not one of its own
//
// A body is what a line of the jsonl form is: one record as an object, with the
// records that belong to it inside. Written a second time here, the two would
// part company over a number in quotes or an escaped letter, and somebody who
// imported the file and sent the requests would be testing with two datasets. The
// one difference is a key that says nothing new (JSON.saidByPlace).
//
// # When a body is handed on
//
// At once, when no table that is sent has another one inside it. Otherwise all
// of them wait for the last record, for the reason the tree does, and then go in
// the order of the plan, so that a record is sent before the ones that name it.
type Bodies struct {
	json *JSON
	sent map[string]bool
	// holds says some table that is sent has another one inside it.
	holds bool
	take  func(Body) error
}

// Contract check.
var _ generate.Writer = (*Bodies)(nil)

// Body is one record as the body of a request.
type Body struct {
	// Records are the record it is made from and then the ones inside it.
	Records []request.Rows
	// Bytes are the body, and belong to whoever is handed them.
	Bytes []byte
	// Object is what damage did to the body as a whole.
	Object dataset.Body
	// undone writes the body again as it was before the damage.
	undone func() []byte
}

// Original is the body as it was before the damage in it. It may be asked for
// only while the body is being taken.
func (b Body) Original() []byte { return b.undone() }

// NewBodies returns a writer that hands the body of every record of the tables
// in sent to take, and ends the run when take refuses one.
func NewBodies(rec recipe.Recipe, values generate.Values, sent []string, stop generate.Halt,
	take func(Body) error) (*Bodies, error) {
	if values == nil {
		return nil, fault.New(fault.Runtime, "the requests were given nothing to tell numbers from text by")
	}
	if err := BodiesFit(rec, sent); err != nil {
		return nil, err
	}
	made := &Bodies{sent: set(sent), take: take}
	made.json = &JSON{rec: rec, values: values, keys: newKeys(rec), stop: stop, lines: true, apart: made.sent}
	for _, entity := range rec.Entities {
		if made.sent[entity.Name] {
			continue
		}
		if parent := parentOf(entity); parent != "" && Travels(rec, sent, parent) {
			made.holds = true
		}
	}
	return made, nil
}

// BodiesFit refuses a recipe whose records would not fit in the objects the
// requests carry, for the reasons JSONFits gives.
func BodiesFit(rec recipe.Recipe, sent []string) error {
	apart := set(sent)
	return objectsFit(rec, nesting{
		inside:  func(child string) bool { return !apart[child] },
		instead: "send the entity with that name to an address of its own",
	})
}

// Travels reports whether the records of a table reach any request: one of their
// own, or the one of a record they belong to.
func Travels(rec recipe.Recipe, sent []string, entity string) bool {
	own := set(sent)
	// No chain of parents is longer than the list of tables.
	for range rec.Entities {
		if own[entity] {
			return true
		}
		described, known := rec.Entity(entity)
		if !known {
			return false
		}
		entity = parentOf(described)
	}
	return false
}

// parentOf is the table the records of an entity belong to, or empty.
func parentOf(entity recipe.Entity) string {
	if len(entity.Parents) == 0 {
		return ""
	}
	return entity.Parents[0].Entity
}

func set(names []string) map[string]bool {
	held := make(map[string]bool, len(names))
	for _, name := range names {
		held[name] = true
	}
	return held
}

// Begin starts a table.
func (b *Bodies) Begin(planned dataset.Table) error {
	table, err := b.json.tableOf(planned)
	if err != nil {
		return err
	}
	b.json.current = table
	b.json.tables = append(b.json.tables, table)
	return nil
}

// Write hands on the body of the record, or keeps the record until every one it
// needs is there.
func (b *Bodies) Write(record dataset.Record) error {
	table := b.json.current
	b.json.keys.record(table.entity, table.planned, writtenValues(record))
	if record.Object != nil && record.Object.Before != nil {
		b.json.keys.undone(table.entity, table.planned, record.Object.Before.Values)
	}
	at := table.written
	table.written++
	switch {
	case b.holds:
		table.rows = append(table.rows, record)
	case b.sent[table.planned.Entity]:
		return b.hand(table, placed{record: record, at: at})
	}
	return nil
}

// End closes a table. There is nothing to close.
func (b *Bodies) End(dataset.Table) error { return nil }

// Finish hands on the bodies that waited.
func (b *Bodies) Finish() error {
	if !b.holds {
		return nil
	}
	b.json.relate()
	for _, table := range b.json.tables {
		if !b.sent[table.planned.Entity] {
			continue
		}
		for at, record := range table.rows {
			if b.json.halted() {
				return b.json.ended
			}
			if err := b.hand(table, placed{record: record, at: at}); err != nil {
				return err
			}
		}
	}
	return nil
}

// hand writes the body of one record and passes it on.
func (b *Bodies) hand(table *jsonTable, row placed) error {
	records := append([]request.Rows{{Entity: table.planned.Entity, From: row.at + 1, To: row.at + 1}},
		inside(table, []int{row.at})...)
	body := Body{Records: records, Object: row.record.Body(), undone: func() []byte {
		b.json.undone = true
		defer func() { b.json.undone = false }()
		return b.written(table, row)
	}}
	if body.Object != dataset.BodyEmpty {
		body.Bytes = b.written(table, row)
	}
	// Asked after the walk, because a stop among the records inside leaves the
	// body short.
	if b.json.ended != nil {
		return b.json.ended
	}
	return b.take(body)
}

// written is the object of one record, with the records inside it.
func (b *Bodies) written(table *jsonTable, row placed) []byte {
	var page bytes.Buffer
	into := document{to: bufio.NewWriter(&page), packed: true}
	var children []nested
	if b.holds {
		children = gather(table.children, row.at)
	}
	b.json.writeAlone(into, table, row.record, children)
	// A buffer in memory refuses nothing.
	_ = into.to.Flush()
	return page.Bytes()
}

// inside is every record written inside the given rows of a table, at any depth,
// a table at a time.
func inside(table *jsonTable, rows []int) []request.Rows {
	var found []request.Rows
	for _, child := range table.children {
		var positions []int
		for _, at := range rows {
			positions = append(positions, child.family.at[child.family.starts[at]:child.family.starts[at+1]]...)
		}
		found = append(found, together(child.planned.Entity, positions)...)
		found = append(found, inside(child, positions)...)
	}
	return found
}

// together says positions in a table as rows, consecutive ones at once.
func together(entity string, positions []int) []request.Rows {
	var spans []request.Rows
	for _, at := range positions {
		row, last := at+1, len(spans)-1
		if last >= 0 && spans[last].To == row-1 {
			spans[last].To = row
			continue
		}
		spans = append(spans, request.Rows{Entity: entity, From: row, To: row})
	}
	return spans
}
