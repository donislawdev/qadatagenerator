package generate

import (
	"fmt"

	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// uniqueTries is how many times a unique field is drawn again, and how many
// times a row is built again for its key, before the run stops drawing.
//
// # Why a limit rather than drawing until it works
//
// A field asked to be unique across more rows than it has possible values can
// never be satisfied, and a loop looking for the impossible looks exactly like
// a slow run. The limit turns that into a named outcome. Where the values are
// known the run then walks to a free one, and where they are not it says what
// happened, which is the difference between a tool a person can act on and one
// they have to kill.
//
// Twenty is high enough that an ordinary collision costs nothing and low enough
// that a hopeless field is reported in the same second.
const uniqueTries = 20

// Run produces the dataset described by a plan and hands it to a writer.
//
// # Why the plan comes in rather than being worked out here
//
// The two phases answer different questions and only the second one touches the
// world. Keeping them apart is what makes a dry run the same arithmetic as a
// real run rather than an estimate that can drift away from it.
//
// # Where it can be stopped
//
// Between tables and between rows, and inside a value whose arithmetic takes
// long enough to ask (Request.Stopped). A run that stops at any of them has
// produced nothing that anybody has seen: the bytes are still under a temporary
// name and the caller throws them away. A value asks because a bcrypt hash at
// a high cost takes minutes or hours, and a key pressed to stop it would
// otherwise wait that long (DEC-368).
func Run(plan Plan, rec recipe.Recipe, values Values, writer Writer, stop Halt) error {
	source := seed.New(rec.Seed)
	for _, planned := range plan.Entities {
		if ended := stop.Stopped(); ended != nil {
			return ended
		}
		entity, known := rec.Entity(planned.Entity)
		if !known {
			return fault.New(fault.Runtime, "the plan names an entity the recipe does not have: "+
				planned.Entity)
		}
		if err := writeTable(planned, entity, values, writer, source, stop); err != nil {
			return err
		}
	}
	return writer.Finish()
}

// writeTable produces one table.
func writeTable(planned dataset.Table, entity recipe.Entity, values Values, writer Writer,
	source seed.Source, stop Halt) error {
	if err := writer.Begin(planned); err != nil {
		return err
	}
	table, err := newTableRun(planned, entity, values, source, stop)
	if err != nil {
		return err
	}
	for row := 0; row < planned.Rows; row++ {
		// A table left without its End is not a problem here: what a stopped run
		// wrote never gets its real name, so an unfinished table is thrown away
		// rather than shipped as a complete one.
		if ended := stop.Stopped(); ended != nil {
			return ended
		}
		built, absent, err := table.row(row)
		if err != nil {
			return err
		}
		record := dataset.Record{Values: built, Absent: absent, Parent: dataset.NoParent}
		if planned.Parent != "" {
			record.Parent = planned.Ownership.ParentOf(row)
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	return writer.End(planned)
}

// tableRun is what the rows of one table share while they are produced.
type tableRun struct {
	entity recipe.Entity
	rows   int
	// rules are the ones the run keeps, declared and implied together, worked
	// out once per table rather than per row, because the answer depends on
	// the recipe and the build and on nothing a row holds.
	rules  []recipe.Rule
	bound  map[string]bool
	values Values
	source seed.Source
	taken  *uniqueSet
	// key is nil when the run does not hold the primary key, see keyParts.
	key *keySet
	// domains are those of the unique fields whose domain is the same in
	// every row, asked the first time one of their rows walks, see domainOf.
	domains map[string]askedDomain
	// stop is the Halt of the run, handed to every value so that one whose
	// arithmetic takes long can ask it in the middle (Request.Stopped).
	stop Halt
}

// newTableRun prepares one table, with its rules in the order a row is drawn in.
// The plan has refused a circle already, so the error here is reached only by a
// run handed a plan that did not come from Prepare.
func newTableRun(planned dataset.Table, entity recipe.Entity, values Values,
	source seed.Source, stop Halt) (*tableRun, error) {
	rules, err := inAgreementOrder(entity, Rules(entity, values), values)
	if err != nil {
		return nil, err
	}
	table := &tableRun{entity: entity, rows: planned.Rows, rules: rules, bound: boundFields(rules),
		values: values, source: source, taken: newUniqueSet(entity), domains: make(map[string]askedDomain),
		stop: stop}
	if parts, held := keyParts(entity, values); held {
		table.key = newKeySet(parts)
	}
	return table, nil
}

// row produces one record, holding the primary key when the run holds it.
//
// # Why the whole row is built again for its key
//
// A key that repeats is a property of the row, not of one value, and the parts
// of a key can be bound to other columns: a PESEL follows the date of birth and
// the gender. Building the row again with the parts of the key drawn at a new
// address, and everything else at its own, gives the same values everywhere
// else and lets every agreement be worked out once more from what changed. What
// unique columns claimed in the attempt is given back first, so the second
// build sees the table as the first one did.
//
// The second slice marks the cells given no value at all, and is nil when every
// cell has one (dataset.Record.Absent).
func (t *tableRun) row(row int) ([]string, []bool, error) {
	for attempt := 0; attempt < uniqueTries; attempt++ {
		built, absent, err := t.build(row, attempt, nil)
		if err != nil {
			return nil, nil, err
		}
		if t.key == nil || t.key.claim(built) {
			t.taken.keep()
			values, marks := t.ordered(built, absent)
			return values, marks, nil
		}
		t.taken.release()
	}
	forced, err := t.key.walk(t, row)
	if err != nil {
		return nil, nil, err
	}
	built, absent, err := t.build(row, 0, forced)
	if err != nil {
		return nil, nil, err
	}
	t.key.claim(built)
	t.taken.keep()
	values, marks := t.ordered(built, absent)
	return values, marks, nil
}

// build produces the values of one row.
//
// Fields that agree with nothing come first and fields bound by a consistency
// rule come second, because the second kind is generated from the first. The
// rules are in the order inAgreementOrder gave them, so a field reading another
// bound field is drawn after it, the postal code after the state that follows
// its city (DEC-283).
//
// Forced values are the parts of a key the run chose by walking, and they take
// the place of a draw.
//
// The second map holds the fields given no value at all, and stays nil in a
// row where every field has one, which is most rows of most recipes.
func (t *tableRun) build(row, attempt int, forced map[string]string) (map[string]string, map[string]bool, error) {
	built := make(map[string]string, len(t.entity.Fields))
	var absent map[string]bool
	keep := func(name, value string, given bool) {
		built[name] = value
		switch {
		case given:
			delete(absent, name)
		case absent == nil:
			absent = map[string]bool{name: true}
		default:
			absent[name] = true
		}
	}
	for _, field := range t.entity.Fields {
		if t.bound[field.Name] {
			continue
		}
		if value, chosen := forced[field.Name]; chosen {
			keep(field.Name, value, true)
			continue
		}
		value, given, err := t.oneValue(field, row, attempt, provider.Agreement{})
		if err != nil {
			return nil, nil, err
		}
		keep(field.Name, value, given)
	}

	for _, rule := range t.rules {
		field, known := t.entity.Field(rule.Field)
		if !known {
			continue
		}
		agreement, err := agreementFor(rule, t.entity, built, t.bound, t.values)
		if err != nil {
			return nil, nil, err
		}
		value, given, err := t.oneValue(field, row, attempt, agreement)
		if err != nil {
			return nil, nil, err
		}
		keep(field.Name, value, given)
	}
	return built, absent, nil
}

// ordered lays the values of a row out in the order of the fields, with the
// marks of the cells given no value in the same order, or nil when there are
// none.
func (t *tableRun) ordered(built map[string]string, absent map[string]bool) ([]string, []bool) {
	ordered := make([]string, 0, len(t.entity.Fields))
	var marks []bool
	for at, field := range t.entity.Fields {
		ordered = append(ordered, built[field.Name])
		if !absent[field.Name] {
			continue
		}
		if marks == nil {
			marks = make([]bool, len(t.entity.Fields))
		}
		marks[at] = true
	}
	return ordered, marks
}

// agreementFor gathers what a bound field has to agree with, keyed by role.
//
// # Why an empty value binds nothing
//
// A column with a share of empty values is blank in some rows, and a blank
// says nothing about the person. Until 2026-10-21 it was bound all the same,
// so a recipe giving the gender ten per cent of empty values and a PESEL that
// matches it stopped on the first blank row, because no scheme can encode a
// gender of nothing. The value is now left unbound in that row, the way it is
// in a recipe with no gender column at all: the PESEL draws a gender and a
// first name is drawn from both lists.
func agreementFor(rule recipe.Rule, entity recipe.Entity, built map[string]string,
	bound map[string]bool, values Values) (provider.Agreement, error) {
	subject, _ := entity.Field(rule.Field)
	roles := make(map[string]string, len(rule.With))
	for _, with := range rule.With {
		field, known := entity.Field(with)
		if !known {
			continue
		}
		// 🔴 Loud rather than an agreement with a hole in it. A bound column
		// not drawn yet would look exactly like a blank one, and the value
		// would be drawn as if it agreed with nothing.
		value, drawn := built[with]
		if !drawn && bound[with] && readsValueOf(entity, values, subject.Generator, with) {
			return provider.Agreement{}, fault.New(fault.Runtime, "entities."+entity.Name+": "+
				rule.Field+" was about to be drawn before "+with+", whose value it reads, so "+
				"the rules of this table were not put in order")
		}
		if value == "" {
			continue
		}
		role, plays := values.RoleOf(field.Generator)
		if !plays {
			continue
		}
		roles[role] = value
	}
	return provider.NewAgreement(roles), nil
}

// oneValue produces the value of one field, honouring emptiness and uniqueness.
//
// A part of the key built again for its key is drawn at an address of its own,
// value:key#1 and on, and every other field at the address it always has.
//
// The second result says whether the field was given a value at all. A cell
// left empty by its share, or blank because nothing fills it, has none, which
// is not the same as a value that is the empty text (dataset.Record.Absent).
func (t *tableRun) oneValue(field recipe.Field, row, attempt int, agrees provider.Agreement) (string, bool, error) {
	purpose := "value"
	if attempt > 0 && t.key.holds(field.Name) {
		purpose = fmt.Sprintf("value:key#%d", attempt)
	}
	request := requestFor(t.entity.Name, field, row, purpose)
	request.Agrees = agrees
	request.Halt = t.stop
	if leftEmpty(field, request.At, t.source) {
		return "", false, nil
	}
	if leftBlank(field, t.values) {
		// An expression, or a type this build cannot fill. Both are named in
		// the plan, so the empty column is stated rather than silent.
		return "", false, nil
	}
	var value string
	var err error
	if field.Unique {
		value, err = t.uniqueValue(field, request)
	} else {
		value, err = t.values.Produce(request)
	}
	return value, true, err
}

// requestFor is what the source is asked for one field, the same question from
// the plan and from the run.
func requestFor(entity string, field recipe.Field, row int, purpose string) Request {
	request := FieldRequest(field)
	request.At = seed.Coordinate{Entity: entity, Row: int64(row), Field: field.Name, Purpose: purpose}
	return request
}

// FieldRequest is what a field asks of the source of values, without the
// address of one value in it. A question about every row of the field, such as
// the shape of its values, is asked with this, and the run adds the address.
func FieldRequest(field recipe.Field) Request {
	return Request{
		Generator: field.Generator, Type: field.Type, Values: field.Values,
		At:        seed.Coordinate{Field: field.Name},
		MaxLength: field.MaxLength, HasMaxLength: field.HasMaxLength,
		Unit:     string(field.Unit()),
		MinValue: field.MinValue, MaxValue: field.MaxValue,
		Settings: field.Parameters,
	}
}

// leftBlank reports whether this build leaves the field empty in every row,
// because it is an expression or a type with nothing to fill it.
func leftBlank(field recipe.Field, values Values) bool {
	return field.Expression != "" ||
		(field.Generator == "" && len(field.Values) == 0 && !values.ProducesType(field.Type))
}

// uniqueValue draws again until the value is one no earlier row took.
//
// # What this costs and why it is still the right trade
//
// Drawing again makes the value of a row depend on the rows before it, so a
// unique field cannot be produced in parallel. The alternative, numbering
// instead of drawing, would make every row depend on every earlier one for the
// value itself rather than only for the retry, and that breaks the promise that
// adding a field leaves the other columns where they were.
func (t *tableRun) uniqueValue(field recipe.Field, request Request) (string, error) {
	base := request.At.Purpose
	for try := 0; try < uniqueTries; try++ {
		attempt := request
		if try > 0 {
			attempt.At.Purpose = fmt.Sprintf("%s:unique#%d", base, try)
		}
		value, err := t.values.Produce(attempt)
		if err != nil {
			return "", err
		}
		if t.taken.claim(field.Name, value) {
			return value, nil
		}
	}
	return t.walkUnique(field, request)
}

// walkUnique takes the next free value of a known domain, from a place the
// seed draws, once drawing has run out of luck.
func (t *tableRun) walkUnique(field recipe.Field, request Request) (string, error) {
	where := "entities." + t.entity.Name + ".fields." + field.Name
	domain, known := t.domainOf(field, request)
	if !known {
		return "", fault.New(fault.Data, fmt.Sprintf(
			"%s is unique and %d draws in a row landed on a value already used, at row %d of %d. "+
				"This build does not count how many values the field can take, so it cannot tell "+
				"whether any are left", where, uniqueTries, request.At.Row+1, t.rows)).
			DoInstead("lower the count, drop unique, or draw the field from a list under values")
	}
	walker := t.taken.walkerFor(field.Name, domain)
	start := t.drawnPlace(request.At, request.At.Purpose+":unique#walk", domain.Size)
	place, found := walker.next(start, func(at int64) bool {
		return t.taken.free(field.Name, domain.At(at))
	})
	if !found {
		return "", fault.New(fault.Data, fmt.Sprintf(
			"%s is unique and every one of the %d values it can take in this row is already used, "+
				"at row %d of %d", where, domain.Size, request.At.Row+1, t.rows)).
			DoInstead("lower the count, drop unique, or widen what the field draws from")
	}
	value := domain.At(place)
	t.taken.claim(field.Name, value)
	return value, nil
}

// drawnPlace is where a walk starts, drawn at an address of its own.
func (t *tableRun) drawnPlace(at seed.Coordinate, purpose string, size int64) int64 {
	if size <= 0 {
		return 0
	}
	return t.source.IntN(seed.Coordinate{Entity: at.Entity, Row: at.Row, Field: at.Field,
		Purpose: purpose}, size)
}

// leftEmpty decides whether this row leaves the field blank.
//
// The share is spread over the rows of the column (seed.Share), so ninety
// percent of ten rows leaves nine of them empty, and a larger count leaves the
// first rows as they were. It is drawn at an address of its own rather than from
// the value itself, so that changing what a field draws from does not move which
// rows are empty.
func leftEmpty(field recipe.Field, at seed.Coordinate, source seed.Source) bool {
	if !field.HasEmptyShare || field.EmptyShare <= 0 || field.Required {
		return false
	}
	return source.Share(seed.Coordinate{Entity: at.Entity, Field: at.Field, Purpose: "empty:block"},
		field.EmptyShare).Takes(at.Row)
}
