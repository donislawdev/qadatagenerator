package format

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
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
	// bare says which values of the column are written without quotes.
	bare bare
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
			next = &member{quoted: quoteJSON(name), field: field, column: column}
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

// bare says whether a value of a column is written as it is rather than in
// quotes. A column of text has none, and every value of it goes in quotes.
type bare func(value string) bool

// typed gives each member what its column writes without quotes, by the name of
// the field.
func typed(members []*member, bares map[string]bare) {
	for _, one := range members {
		if len(one.inside) == 0 {
			one.bare = bares[one.field]
		}
		typed(one.inside, bares)
	}
}

// baresIn is what each field of an entity writes without quotes, by its name.
func baresIn(entity recipe.Entity, values generate.Values) map[string]bare {
	bares := map[string]bare{}
	for _, field := range entity.Fields {
		if written := bareOf(field, values); written != nil {
			bares[field.Name] = written
		}
	}
	return bares
}

// bareOf is what a field writes without quotes: numbers in a field of numbers,
// true and false in a field of them, nothing in any other. Digits that name
// something, such as a national identifier or a postal code, are text.
func bareOf(field recipe.Field, values generate.Values) bare {
	switch values.ShapeOf(generate.FieldRequest(field)).Kind {
	case generate.ShapeInteger, generate.ShapeDecimal:
		return jsonNumber
	case generate.ShapeBoolean:
		return jsonBoolean
	case generate.ShapeText, generate.ShapeDate, generate.ShapeTime, generate.ShapeDateTime,
		generate.ShapeInstant, generate.ShapeUUID:
	}
	return nil
}

// parentBare is what a row writes without quotes when it names its parent: what
// the one field of its key does, or a number when the parent declares no key
// and is named by its row number.
func parentBare(parent recipe.Entity, values generate.Values) bare {
	switch len(parent.PrimaryKey) {
	case 0:
		return jsonNumber
	case 1:
		if field, known := parent.Field(parent.PrimaryKey[0]); known {
			return bareOf(field, values)
		}
	}
	return nil
}

// null is how this form writes a cell that holds no value at all, which is not
// the same as one holding the empty text (dataset.Record.Absent).
const null = "null"

// valueOf writes the value of a member.
func (m *member) valueOf(record dataset.Record) string {
	if m.column >= len(record.Values) || record.AbsentAt(m.column) {
		return null
	}
	return jsonValue(record.Values[m.column], m.bare)
}

// jsonValue writes a value as it is when its column says so, and in quotes
// otherwise.
func jsonValue(value string, written bare) string {
	if written != nil && written(value) {
		return value
	}
	return quoteJSON(value)
}

// jsonBoolean reports whether a text is one of the two words JSON has for a
// boolean.
func jsonBoolean(value string) bool { return value == "true" || value == "false" }

// jsonNumber reports whether a text is a number exactly as JSON writes one.
//
// The standard library knows the grammar, and the two ends are looked at first
// because it also takes a number with spaces around it.
func jsonNumber(value string) bool {
	if value == "" {
		return false
	}
	first, last := value[0], value[len(value)-1]
	return (first == '-' || digit(first)) && digit(last) && json.Valid([]byte(value))
}

func digit(symbol byte) bool { return symbol >= '0' && symbol <= '9' }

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
	for _, entity := range rec.Entities {
		if err := objectFits(rec, entity); err != nil {
			return err
		}
	}
	return nil
}

// objectFits asks it of one entity.
func objectFits(rec recipe.Recipe, entity recipe.Entity) error {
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
		if child, known := rec.Entity(name); known && belongsTo(child, entity.Name) && !rec.Output.FilePerEntity {
			return refused(field.Name, wants+", whose records are written inside each "+
				entity.Name+" under that name"+twice,
				"rename the field, or set output.file_per_entity to write each table to its own file")
		}
	}
	return nil
}

// belongsTo reports whether the records of an entity belong to another one.
func belongsTo(entity recipe.Entity, parent string) bool {
	return len(entity.Parents) > 0 && entity.Parents[0].Entity == parent
}
