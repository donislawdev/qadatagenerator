package format

import (
	"slices"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/jsontext"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// What one row is as an object.
//
// # Why a dot in a name opens an object
//
// An interface over HTTP rarely takes a flat body, and a recipe has no other
// way to say that a city belongs to an address. A field called address.city is
// therefore the member city of an object called address (DEC-397). The comma
// separated and the SQL form have no objects, so there the name stays whole.
//
// # Why a number and a boolean have no quotes, and only sometimes
//
// An application that checks types refuses "age": "42" and "active": "true", so
// a column of either in quotes would have it refuse every row, damaged or not.
// A value in such a column that is not what the column holds stays text: abc
// among numbers is exactly what damage puts there, and 007 is not a number JSON
// has. Nothing is rounded or written again, so 10.50 stays 10.50.

// member is one member of the object a row is written as.
type member struct {
	// quoted is the key, ready to be written.
	quoted string
	// field is the whole name of the field, which a refusal has to say.
	field string
	// column is where the value stands in the record. It means nothing for an
	// object, which has members of its own instead.
	column int
	// kind is what the values of the column are in JSON.
	kind jsontext.Kind
	// inside are the members of an object, and none for a value. named is the
	// same members by key, because a table can have thousands of columns and
	// each of them asks whether its key is taken.
	inside []*member
	named  map[string]*member
}

// pathOf is where a field stands in the object: the objects around it, the
// outermost first, and its own key at the end.
//
// A name with nothing before or after one of its dots does not say what it
// would be inside, so it is one key as it stands.
func pathOf(field string) []string {
	parts := strings.Split(field, ".")
	for _, part := range parts {
		if part == "" {
			return []string{field}
		}
	}
	return parts
}

// deepestPath is how many keys a name may lead through. The indentation of a
// file grows with every one of them, and readers of JSON give up somewhere:
// the one in .NET at 64 with its default settings.
const deepestPath = 32

// membersOf puts the fields of a table into the object a row becomes, in the
// order of the fields. An object stands where the first of its fields does.
//
// When two fields want one place it answers with the pair, the later one
// first, and the members made so far.
func membersOf(fields []string) ([]*member, [2]string) {
	root := &member{}
	for column, field := range fields {
		if taken := root.put(field, column); taken != "" {
			return root.inside, [2]string{field, taken}
		}
	}
	return root.inside, [2]string{}
}

// put gives a field its place, or names the field already standing in it.
func (m *member) put(field string, column int) string {
	at := m
	path := pathOf(field)
	for depth, name := range path {
		last := depth == len(path)-1
		next, taken := at.named[name]
		switch {
		case !taken:
			next = &member{quoted: jsontext.Quote(name), field: field, column: column}
			at.hold(name, next)
		case last || len(next.inside) == 0:
			return next.field
		}
		at = next
	}
	return ""
}

func (m *member) hold(name string, held *member) {
	if m.named == nil {
		m.named = map[string]*member{}
	}
	m.named[name] = held
	m.inside = append(m.inside, held)
}

// typed gives each member the kind of its column, by the name of the field.
func typed(members []*member, kinds map[string]jsontext.Kind) {
	for _, one := range members {
		one.kind = kinds[one.field]
		typed(one.inside, kinds)
	}
}

// kindsIn is what the values of each field of an entity are in JSON, by the name
// of the field.
func kindsIn(entity recipe.Entity, values generate.Values) map[string]jsontext.Kind {
	kinds := make(map[string]jsontext.Kind, len(entity.Fields))
	for _, field := range entity.Fields {
		kinds[field.Name] = kindOf(field, values)
	}
	return kinds
}

func kindOf(field recipe.Field, values generate.Values) jsontext.Kind {
	return values.ShapeOf(generate.FieldRequest(field)).Kind.InJSON()
}

// parentKind is what a row writes when it names its parent: what the one field
// of its key is, or a number when the parent declares no key and is named by its
// row number.
func parentKind(parent recipe.Entity, values generate.Values) jsontext.Kind {
	switch len(parent.PrimaryKey) {
	case 0:
		return jsontext.Number
	case 1:
		if field, known := parent.Field(parent.PrimaryKey[0]); known {
			return kindOf(field, values)
		}
	}
	return jsontext.Text
}

// valueOf writes the value of a member. A cell that holds no value at all is not
// the same as one holding the empty text (dataset.Record.Absent).
func (m *member) valueOf(record dataset.Record) string {
	if m.column >= len(record.Values) || record.AbsentAt(m.column) {
		return jsontext.Null
	}
	return m.kind.Write(record.Values[m.column])
}

// writtenValues are the values of a record as its object shows them, which is
// what a record of another table has to name this one by. They differ from the
// values it holds only where damage wrote another number in the object. A child
// naming the old number would be refused for a parent nobody has seen, and
// nothing was done to that child.
func writtenValues(record dataset.Record) []string {
	written := record.Values
	for column := range record.Values {
		cell, damaged := record.CellAt(column)
		if !damaged || cell.Twice || !jsontext.Number.Bare(cell.JSON) {
			continue
		}
		if &written[0] == &record.Values[0] {
			written = slices.Clone(written)
		}
		written[column] = cell.JSON
	}
	return written
}

// JSONFits refuses a recipe whose rows would not fit in an object, and says
// nothing about a recipe asking for another form.
//
// # What does not fit
//
// Everything that would give one object two members of one name: a field called
// address beside address.city, a field sharing a name with the column that
// names the parent, and in the nested shape a field sharing a name with an
// entity whose records are written inside its own. A parent with a field named
// after a child entity used to get the field and then the array under one name,
// and the run ended with success. Found by an outside review on 2026-10-22.
// What a reader does with two members of one name is up to the reader, which is
// why it is refused rather than renamed.
//
// It is exported so that validate can ask the question the writer asks, and the
// two cannot answer differently about one recipe.
func JSONFits(rec recipe.Recipe) error {
	if rec.Output.Format != NameJSON && rec.Output.Format != NameJSONL {
		return nil
	}
	return objectsFit(rec, nesting{
		inside:  func(string) bool { return !rec.Output.FilePerEntity },
		instead: "set output.file_per_entity to write each table to its own file",
	})
}

// nesting is which tables have their records written inside the record they
// belong to, and what to do to have them written on their own.
type nesting struct {
	inside  func(child string) bool
	instead string
}

// objectsFit asks it of every entity.
func objectsFit(rec recipe.Recipe, nested nesting) error {
	for _, entity := range rec.Entities {
		if err := objectFits(rec, entity, nested); err != nil {
			return err
		}
	}
	return nil
}

// objectFits asks it of one entity.
func objectFits(rec recipe.Recipe, entity recipe.Entity, nested nesting) error {
	refused := func(field, why, instead string) error {
		return fault.New(fault.Config, recipe.FieldAt(entity.Name, field)+": the field "+why).
			DoInstead(instead)
	}
	for _, field := range entity.Fields {
		if deep := len(pathOf(field.Name)); deep > deepestPath {
			return refused(field.Name, "stands "+strconv.Itoa(deep-1)+" objects deep, one for each dot in "+
				"its name, and this build writes at most "+strconv.Itoa(deepestPath-1),
				"use fewer dots in the name")
		}
	}
	if _, pair := membersOf(entity.FieldNames()); pair[0] != "" {
		return refused(pair[0], "and "+pair[1]+" want the same place in one object, because a dot in a "+
			"name puts a field inside an object called what stands before the dot",
			"rename one of the two fields")
	}
	for _, field := range entity.Fields {
		name := pathOf(field.Name)[0]
		wants := "has the name of the entity " + name
		if name != field.Name {
			wants = "goes inside an object with the name of the entity " + name
		}
		twice := ", so one object would hold two members called " + name
		// A field with exactly the name of the parent is refused in every form
		// (recipe.Entity.ParentColumnCollision), and before this is asked.
		if belongsTo(entity, name) {
			return refused(field.Name, wants+", and each "+entity.Name+" names the "+name+
				" it belongs to under that name"+twice, "rename the field")
		}
		if child, known := rec.Entity(name); known && belongsTo(child, entity.Name) && nested.inside(name) {
			return refused(field.Name, wants+", whose records are written inside each "+
				entity.Name+" under that name"+twice,
				"rename the field, or "+nested.instead)
		}
	}
	return nil
}

// belongsTo reports whether the records of an entity belong to another one.
func belongsTo(entity recipe.Entity, parent string) bool {
	return len(entity.Parents) > 0 && entity.Parents[0].Entity == parent
}
