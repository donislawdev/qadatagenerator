package requests

import (
	"cmp"

	"github.com/donislawdev/qadatagenerator/internal/adapter/format"
	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/request"
)

// Writer writes the records of a run as requests.
//
// It takes the records the way every writer of a run does, and the entries of the
// manifest beside them, because a request carries what the manifest says about the
// records in it: what is wrong with them and what the application should answer.
type Writer struct {
	bodies   *format.Bodies
	to       writer
	settings Settings
	// travels says which entities reach a request, so that damage nobody sends is
	// not kept.
	travels map[string]bool
	// harmed is the damage of the records no request has carried yet.
	harmed map[place]harm
	// sent counts the requests, and again the ones among them that send a record
	// once more as it was.
	sent, again int
}

// Contract checks.
var _ generate.Writer = (*Writer)(nil)

type place struct {
	entity string
	row    int
}

type harm struct {
	damage  []request.Damage
	outlook manifest.Outlook
}

// Job is what a writer is made from.
type Job struct {
	Recipe   recipe.Recipe
	Values   generate.Values
	Settings Settings
	// Title is what the requests are of, for the name a person reads in the tool.
	// A recipe may have no name, and then they are of this program.
	Title string
	// Files is the set of the whole run, so that the requests appear together
	// with the data or not at all.
	Files *store.Set
	Stop  generate.Halt
}

// New opens the files of the tool and returns the writer that fills them.
func New(job Job) (*Writer, error) {
	made := &Writer{settings: job.Settings, travels: map[string]bool{}, harmed: map[place]harm{}}
	sent := job.Settings.entities()
	for _, entity := range job.Recipe.Entities {
		made.travels[entity.Name] = format.Travels(job.Recipe, sent, entity.Name)
	}
	bodies, err := format.NewBodies(job.Recipe, job.Values, sent, job.Stop, made.take)
	if err != nil {
		return nil, err
	}
	made.bodies = bodies
	made.to, err = job.Settings.Tool.open(kit{title: cmp.Or(job.Title, "QA Data Generator"), Settings: job.Settings, files: job.Files,
		variables: variablesOf(job.Settings.To)})
	if err != nil {
		return nil, err
	}
	return made, nil
}

// Beside returns a writer that hands every record to the writer of the data and
// then to this one, so both are written from one pass over the records.
func (w *Writer) Beside(data generate.Writer) generate.Writer { return both{data: data, requests: w} }

type both struct{ data, requests generate.Writer }

func (b both) Begin(table dataset.Table) error {
	if err := b.data.Begin(table); err != nil {
		return err
	}
	return b.requests.Begin(table)
}

func (b both) Write(record dataset.Record) error {
	if err := b.data.Write(record); err != nil {
		return err
	}
	return b.requests.Write(record)
}

func (b both) End(table dataset.Table) error {
	if err := b.data.End(table); err != nil {
		return err
	}
	return b.requests.End(table)
}

func (b both) Finish() error {
	if err := b.data.Finish(); err != nil {
		return err
	}
	return b.requests.Finish()
}

// Capabilities is what the requests can show of the damage of an entity, and
// nothing when its records reach none.
//
// A record sent on its own is a document of its own, and has a header beside it.
// One inside another record has neither.
func (s Settings) Capabilities(rec recipe.Recipe, entity string) []capability.Name {
	sent := s.entities()
	for _, own := range sent {
		if own == entity {
			return []capability.Name{capability.FormatJSON, capability.FormatJSONRecord, capability.OutputRequest}
		}
	}
	if format.Travels(rec, sent, entity) {
		return []capability.Name{capability.FormatJSON}
	}
	return nil
}

// Add keeps what was done to a record until the request that carries it.
func (w *Writer) Add(defect manifest.Defect) error {
	at := defect.Location
	if !defect.Applied || !w.travels[at.Entity] {
		return nil
	}
	named := at.Field
	if named == "" {
		named = at.Path
	}
	held := w.harmed[place{at.Entity, at.Row}]
	held.damage = append(held.damage, request.Damage{Entity: at.Entity, Row: at.Row, At: named,
		Mutator: defect.Mutator, Rationale: defect.Rationale})
	held.outlook = held.outlook.With(defect)
	w.harmed[place{at.Entity, at.Row}] = held
	return nil
}

// Begin starts a table.
func (w *Writer) Begin(table dataset.Table) error { return w.bodies.Begin(table) }

// Write takes a record.
func (w *Writer) Write(record dataset.Record) error { return w.bodies.Write(record) }

// End closes a table.
func (w *Writer) End(table dataset.Table) error { return w.bodies.End(table) }

// Finish writes the requests that waited and closes the files.
func (w *Writer) Finish() error {
	if err := w.bodies.Finish(); err != nil {
		return err
	}
	return w.to.end()
}

// Sent is how many requests were written, and how many of them send a damaged
// record once more as it was.
func (w *Writer) Sent() (all, originals int) { return w.sent, w.again }

// take makes the request of one body, and the second one without the damage
// where it would show something.
func (w *Writer) take(body format.Body) error {
	made := request.Request{Records: body.Records, Body: body.Bytes, Type: typeOf(body.Object)}
	for _, rows := range body.Records {
		for row := rows.From; row <= rows.To && len(w.harmed) > 0; row++ {
			at := place{rows.Entity, row}
			if held, hurt := w.harmed[at]; hurt {
				made.Damage = append(made.Damage, held.damage...)
				made.Outlook = made.Outlook.And(held.outlook)
				delete(w.harmed, at)
			}
		}
	}
	if err := w.send(made); err != nil {
		return err
	}
	if !w.settings.Originals || !made.CanBeProved() {
		return nil
	}
	w.again++
	return w.send(request.Request{Records: body.Records, Body: body.Original(), Type: request.TypeJSON, Original: true})
}

// send numbers a request and writes it down.
//
// The limit is asked about here as well as before the run, because how many
// records are sent twice is known only once the damage is done.
func (w *Writer) send(made request.Request) error {
	w.sent++
	if most := w.settings.Tool.Most; most > 0 && w.sent > most {
		return w.settings.tooMany(w.sent)
	}
	made.Number = w.sent
	return w.to.add(made)
}

// typeOf is what a request says its body is.
func typeOf(object dataset.Body) string {
	if object == dataset.BodyMislabelled {
		return request.TypeText
	}
	return request.TypeJSON
}
