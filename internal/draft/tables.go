package draft

import (
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/format"
	"github.com/donislawdev/qadatagenerator/internal/adapter/openapi"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// DefaultLocale is where the people and places of a recipe come from when nobody
// says otherwise.
const DefaultLocale = "en-US"

// mostFields is how many fields a recipe made here has at most. A form with two
// hundred is a large one.
const mostFields = 1000

// table is one entity of the recipe: the body itself, or a list of objects in it.
type table struct {
	name string
	// parent is the table whose records hold these, and from and to how many
	// of them each holds.
	parent   string
	from, to int
	// within is how many records of it one body holds at most.
	within  int
	columns []column
	out     []LeftOut
	// set are the properties only the API sets.
	set []string
}

// column is one field and the sentences above it.
type column struct {
	field recipe.Field
	says  []string
}

// maker turns the schema of a body into tables.
type maker struct {
	values values.Source
	locale string
	tables []*table
	unmet  []string
	fields int
	// unfolded is how large the expressions of the body are so far (readable).
	unfolded int
}

func newMaker(locale string) *maker {
	return &maker{values: values.New(locale, "draft"), locale: locale}
}

// number writes a count.
func number(count int) string { return strconv.Itoa(count) }

// body makes every table of a body. The table of the body itself is named last,
// because its name may not be the name of anything inside it.
func (m *maker) body(name string, record *openapi.Schema) error {
	main := &table{within: 1}
	m.tables = append(m.tables, main)
	m.object(main, "", record)
	if m.fields > mostFields {
		return fault.New(fault.Config, "the body has more than "+number(mostFields)+" properties").
			DoInstead("cut the description down to the part you test")
	}
	switch {
	case len(main.columns) == 0 && len(m.tables) > 1:
		return fault.New(fault.Config, "the body holds nothing but lists of objects, and a recipe needs a field beside them").
			DoInstead("choose an operation that takes one such object, or write a recipe for the objects by hand")
	case len(main.columns) == 0:
		return fault.New(fault.Config, "the body has no property a recipe could fill"+onlyLeftOut(main)).
			DoInstead("choose another operation, or write the recipe by hand")
	}
	main.name = m.free(name)
	for _, table := range m.tables[1:] {
		if table.parent == "" {
			table.parent = main.name
		}
	}
	return nil
}

func onlyLeftOut(main *table) string {
	if len(main.out) == 0 {
		return ""
	}
	return ". " + main.out[0].Name + " " + main.out[0].Why
}

// free is a name for the table of the body that nothing inside it has: a record
// of a list names the record it belongs to under that name.
func (m *maker) free(name string) string {
	taken := map[string]bool{}
	for _, table := range m.tables {
		taken[table.name] = true
		for _, column := range table.columns {
			first, _, _ := strings.Cut(column.field.Name, ".")
			taken[first] = true
		}
	}
	for tried := name; ; tried += "_body" {
		if !taken[tried] {
			return tried
		}
	}
}

// entityName is the last word of the path that names a thing rather than one of
// them, so /shops/{shop}/customers/{id} is customers.
func entityName(path string) string {
	name := ""
	for part := range strings.SplitSeq(path, "/") {
		part = strings.Map(func(r rune) rune {
			switch {
			case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-', r == '{':
				return r
			}
			return -1
		}, part)
		if part != "" && !strings.Contains(part, "{") {
			name = part
		}
	}
	if name == "" {
		return "body"
	}
	return name
}

// object adds the members of an object to a table, under the names a nested
// object is written with: address.city.
func (m *maker) object(into *table, under string, of *openapi.Schema) {
	for _, property := range of.Properties {
		if m.fields > mostFields {
			return
		}
		m.member(into, under, property)
	}
}

func (m *maker) member(into *table, under string, property openapi.Property) {
	name, schema := under+property.Name, property.Schema
	if schema.ReadOnly {
		into.set = append(into.set, fault.Named(name))
		return
	}
	if why := unnameable(into, name, property.Name); why != "" {
		into.leave(name, why, property.Required)
		return
	}
	if schema.Stop != openapi.NotStopped {
		if schema.Stop != openapi.Never || property.Required {
			into.leave(name, stopped[schema.Stop], property.Required)
		}
		return
	}
	switch schema.Kind {
	case openapi.Object:
		m.nested(into, name, property)
	case openapi.List:
		m.list(into, under, property)
	case openapi.Null:
		into.leave(name, "allows nothing but null", property.Required)
	default:
		m.fields++
		made, why := m.column(name, property)
		if why != "" {
			into.leave(name, why, property.Required)
			return
		}
		into.columns = append(into.columns, made)
	}
}

func (t *table) leave(name, why string, required bool) {
	t.out = append(t.out, LeftOut{Name: fault.Named(name), Why: why, Required: required})
}

// unnameable says why no field can have that name. A dot is how a recipe writes
// one object inside another, and a record of a list names the record it belongs
// to under the name of its table.
func unnameable(into *table, name, last string) string {
	first, _, _ := strings.Cut(name, ".")
	switch {
	case last == "":
		return "has no name"
	case strings.Contains(last, "."):
		return "has a dot in its name, which a recipe reads as an object inside an object"
	case into.parent != "" && first == into.parent:
		return "has the name of the list its record belongs to"
	case strings.Count(name, ".") >= format.DeepestPath:
		return "is more objects deep than this build writes"
	}
	return ""
}

func (m *maker) nested(into *table, name string, property openapi.Property) {
	if len(property.Schema.Properties) == 0 {
		into.leave(name, "is an object whose members the sender names, which a recipe cannot describe", property.Required)
		return
	}
	columns, out := len(into.columns), len(into.out)
	m.object(into, name+".", property.Schema)
	if len(into.columns) == columns && len(into.out) == out {
		into.leave(name, "holds only what the API sets itself", false)
	}
}

// list makes a table of a list of objects. The records of a table stand under
// its name in the record they belong to, so the list has to stand in the record
// itself and its name has to be free.
func (m *maker) list(into *table, under string, property openapi.Property) {
	name, schema := under+property.Name, property.Schema
	leave := func(why string) { into.leave(name, why, property.Required) }
	switch items := schema.Items; {
	case schema.HasMaxItems && schema.MaxItems == 0:
		leave("is a list that has to be empty")
	case items == nil || items.Stop == openapi.NotStopped && items.Kind != openapi.Object:
		leave("is a list of plain values, which a recipe cannot describe")
	case items.Stop != openapi.NotStopped:
		leave("is a list of something that " + stopped[items.Stop])
	case under != "":
		leave("is a list inside an object, and a recipe can put a list only in the record itself")
	case m.named(property.Name):
		leave("has the name of another list in the same body")
	default:
		m.table(into, property.Name, schema, leave)
	}
}

func (m *maker) named(name string) bool {
	for _, table := range m.tables {
		if table.name == name {
			return true
		}
	}
	return false
}

const (
	// usualMost is how many records a list without an upper limit gets at most.
	usualMost = 3
	// mostWithin is how many records of one list a body holds at most, over all
	// the lists it stands in. A thousand in each of a thousand is a million of
	// them in every request.
	mostWithin = 1000
)

func (m *maker) table(into *table, name string, schema *openapi.Schema, leave func(string)) {
	made := &table{name: name, parent: into.name, from: max(schema.MinItems, 1)}
	made.to = max(made.from, usualMost)
	if schema.HasMaxItems {
		made.to = max(made.from, min(made.to, schema.MaxItems))
	}
	// Divided rather than multiplied, because a description may ask for two
	// billion.
	if made.to > mostWithin/into.within {
		made.to = made.from
	}
	if made.from > mostWithin/into.within {
		leave("needs more than " + number(mostWithin) + " objects in one body, which is too many for a first version")
		return
	}
	made.within = into.within * made.to
	at := len(m.tables)
	m.tables = append(m.tables, made)
	m.object(made, "", schema.Items)
	if len(made.columns) == 0 {
		m.tables = m.tables[:at]
		leave("is a list of objects with nothing in them a recipe could fill")
	}
}

// leftOut is everything the recipe has no field for, over every table.
func (m *maker) leftOut() []LeftOut {
	var all []LeftOut
	for at, table := range m.tables {
		for _, one := range table.out {
			if at > 0 {
				one.Name = fault.Named(table.name) + "." + one.Name
			}
			all = append(all, one)
		}
	}
	return all
}
