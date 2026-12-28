package openapi

import (
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// maxSchemas is how many schemas one body unfolds into at most, and maxSteps
// how many names and values are looked at on the way.
//
// A schema that points at two others, each pointing at two more, is short to
// write and has no end to read. The largest bodies of real services hold some
// hundreds. The second limit is for one long list that a thousand short parts
// point at, and a long text counts as many steps, one for every stepText bytes
// of it.
const (
	maxSchemas = 20_000
	maxSteps   = 2_000_000
	stepText   = 64
)

// Kind is what a value is in JSON, as far as its schema says.
type Kind uint8

const (
	// Unsaid is a value the file says nothing about.
	Unsaid Kind = iota
	Text
	Whole
	Decimal
	Boolean
	Object
	List
	// Null is a value that can only be null.
	Null
)

// Stop is why a schema was not read further.
type Stop uint8

const (
	// NotStopped means it was read whole.
	NotStopped Stop = iota
	// Circle means it holds itself.
	Circle
	// Elsewhere means it stands in another file.
	Elsewhere
	// Missing means it points at something this file does not have.
	Missing
	// Never means no value satisfies it, which is how a file says that a
	// property may not be there.
	Never
)

// Bound is one end of a range.
type Bound struct {
	Value *big.Rat
	// Open means the end itself is not allowed.
	Open bool
}

// Value is one allowed value.
type Value struct {
	Text string
	// Quoted means it is text in JSON, so "1" rather than 1.
	Quoted bool
}

// Property is one member of an object.
type Property struct {
	Name     string
	Required bool
	Schema   *Schema
}

// Schema is what the file says of one value, with every reference followed and
// every part it is put together from joined into one.
type Schema struct {
	Kind Kind
	// Nullable means null is taken as well.
	Nullable bool
	// ReadOnly means only the API sets it, so a request leaves it out.
	ReadOnly bool

	Format   string
	Patterns []string
	// Allowed is the list of values, when only those are taken. Listed tells an
	// empty one apart from none.
	Allowed []Value
	Listed  bool

	MinLength, MaxLength int
	HasMaxLength         bool
	Low, High            *Bound
	MultipleOf           *big.Rat

	Properties []Property
	// Map means an object whose members have names of the sender's choosing.
	Map bool

	Items              *Schema
	MinItems, MaxItems int
	HasMaxItems        bool

	// Shapes is how many shapes the file lets the value have, when there is
	// more than one. The first is the one read.
	Shapes int
	// Unread is every rule of the file that is not in this answer.
	Unread []string
	Stop   Stop

	types    []string
	typed    bool
	nullSaid bool
	required []string
	// place is where in Properties a name is, and asked every name in required.
	place map[string]int
	asked map[string]bool
}

// unread are the rules a schema can hold that this reader leaves out. A value
// made from the answer can break one of them, so the answer names them.
var unread = []string{"not", "if", "dependentRequired", "dependentSchemas", "dependencies", "patternProperties",
	"propertyNames", "contains", "prefixItems", "minProperties", "maxProperties", "uniqueItems", "$dynamicRef"}

// resolving reads one body.
type resolving struct {
	document       *Document
	schemas, steps int
	// open are the references being followed, so one met again inside itself is
	// a circle. One set for the whole way down, because a copy for every step
	// of a long chain is as much memory as the chain is long, squared.
	open map[string]bool
}

// spent reports whether the body is past what this build reads.
func (r *resolving) spent() bool { return r.schemas > maxSchemas || r.steps > maxSteps }

// look counts the values of lists that are about to be walked.
func (r *resolving) look(lists ...*node) {
	for _, list := range lists {
		for _, each := range list.each() {
			if r.steps += 1 + len(each.said())/stepText; r.spent() {
				return
			}
		}
	}
}

func (d *Document) schema(from *node) (*Schema, error) {
	r := &resolving{document: d, open: map[string]bool{}}
	made := &Schema{}
	r.read(made, from)
	if r.spent() {
		return nil, fault.New(fault.Config, "the body is put together from more than "+strconv.Itoa(maxSchemas)+
			" parts, which is more than this build reads").
			DoInstead("write the recipe by hand, or cut the description down to the part you test")
	}
	finish(made)
	return made, nil
}

// read adds what a schema says to what is known of the value.
//
// Everything a schema is put together from ends here: a reference, every part
// of allOf, the first shape of oneOf and anyOf, and the keywords beside them.
// All of them describe one value, so all of them add to one answer.
func (r *resolving) read(into *Schema, from *node) {
	r.schemas++
	r.look(from.at("required"), from.at("enum"), from.at("type"), from.at("oneOf"), from.at("anyOf"))
	if r.spent() || into.Stop != NotStopped {
		return
	}
	if from.is(boolean) && !from.yes() {
		into.Stop = Never
		return
	}
	if reference := from.at("$ref").said(); reference != "" {
		r.reference(into, reference)
		if r.document.old {
			// In 3.0 whatever stands beside a reference is not read.
			return
		}
	}
	r.keywords(into, from)
	r.members(into, from)
	for _, part := range from.at("allOf").each() {
		if r.read(into, part); r.spent() {
			return
		}
	}
	r.firstShape(into, from.at("oneOf"), from.at("discriminator"))
	r.firstShape(into, from.at("anyOf"), from.at("discriminator"))
}

func (r *resolving) reference(into *Schema, reference string) {
	if !strings.HasPrefix(reference, "#") {
		into.Stop = Elsewhere
		return
	}
	target, found := r.document.pointed(reference)
	switch {
	case !found:
		into.Stop = Missing
	case r.open[reference]:
		into.Stop = Circle
	default:
		r.open[reference] = true
		r.read(into, target)
		delete(r.open, reference)
	}
}

// firstShape reads the first of the shapes a value may have. A shape that is
// only null says that null is taken, and is not one of them.
func (r *resolving) firstShape(into *Schema, shapes, discriminator *node) {
	var offered []*node
	var kinds []string
	for _, shape := range shapes.each() {
		if onlyNull(shape) {
			into.nullSaid = true
			continue
		}
		offered, kinds = append(offered, shape), append(kinds, shape.at("type").said())
	}
	if len(offered) == 0 {
		return
	}
	if len(offered) > 1 && !oneNumber(kinds) {
		into.Shapes = max(into.Shapes, len(offered))
	}
	r.read(into, offered[0])
	if !r.spent() {
		r.tellApart(into, offered[0], discriminator)
	}
}

// tellApart gives the property that says which shape a value has the one value
// that names the shape read.
func (r *resolving) tellApart(into *Schema, shape, discriminator *node) {
	name, mapping := discriminator.at("propertyName").said(), discriminator.at("mapping")
	if name == "" {
		return
	}
	if mapping != nil {
		r.steps += len(mapping.keys)
	}
	if value := namedShape(shape.at("$ref").said(), mapping); value != "" {
		told := into.property(name).Schema
		told.Allowed, told.Listed = []Value{{Text: value, Quoted: true}}, true
	}
}

// oneNumber reports the types of a number that may also be sent as text, which is
// one value written in two ways and not two shapes. Tools write every number of
// a service so when its reader takes both.
func oneNumber(kinds []string) bool {
	return len(kinds) == 2 && (kinds[0] == "integer" || kinds[0] == "number") && kinds[1] == "string"
}

func onlyNull(shape *node) bool {
	kinds := shape.at("type")
	if kinds.is(list) && len(kinds.items) == 1 {
		kinds = kinds.items[0]
	}
	return kinds.said() == "null"
}

// namedShape is the value that tells the shape apart: the one the file maps to
// it, or the last part of its reference.
func namedShape(reference string, mapping *node) string {
	if reference == "" {
		return ""
	}
	last := reference[strings.LastIndex(reference, "/")+1:]
	if mapping.is(object) {
		for _, value := range mapping.keys {
			if to := mapping.at(value).said(); to == reference || to == last {
				return value
			}
		}
	}
	return unescaped(last)
}

// keywords adds the rules about the value itself.
func (r *resolving) keywords(into *Schema, from *node) {
	into.narrowTypes(from.at("type"))
	into.nullSaid = into.nullSaid || from.at("nullable").yes()
	into.ReadOnly = into.ReadOnly || from.at("readOnly").yes()
	if into.Format == "" {
		into.Format = from.at("format").said()
	}
	if into.Format == "" && from.at("contentEncoding").said() == "base64" {
		into.Format = "byte"
	}
	r.pattern(into, from.at("pattern").said())
	if allowed := from.at("enum"); allowed.is(list) {
		into.allow(allowed.items)
	}
	if only := from.at("const"); only != nil {
		into.allow([]*node{only})
	}
	into.narrowLengths(from)
	into.narrowRange(from)
	if step := decimal(from.at("multipleOf")); step != nil && step.Sign() > 0 && into.MultipleOf == nil {
		into.MultipleOf = step
	}
	into.notRead(from)
}

// pattern adds one more pattern a text has to match, once.
func (r *resolving) pattern(into *Schema, pattern string) {
	if pattern == "" {
		return
	}
	r.steps += len(into.Patterns) * (1 + len(pattern)/stepText)
	if !slices.Contains(into.Patterns, pattern) {
		into.Patterns = append(into.Patterns, pattern)
	}
}

// narrowLengths keeps the tighter of two rules about how long a text or a list
// is.
func (s *Schema) narrowLengths(from *node) {
	if least, said := count(from.at("minLength")); said {
		s.MinLength = max(s.MinLength, least)
	}
	s.MaxLength, s.HasMaxLength = tighter(s.MaxLength, s.HasMaxLength, from.at("maxLength"))
	if least, said := count(from.at("minItems")); said {
		s.MinItems = max(s.MinItems, least)
	}
	s.MaxItems, s.HasMaxItems = tighter(s.MaxItems, s.HasMaxItems, from.at("maxItems"))
}

// notRead keeps the names of the rules given here that this build does not
// follow. One that is given as false asks for nothing.
func (s *Schema) notRead(from *node) {
	for _, rule := range unread {
		held := from.at(rule)
		if held == nil || held.is(boolean) && !held.yes() || slices.Contains(s.Unread, rule) {
			continue
		}
		s.Unread = append(s.Unread, rule)
	}
}

// members adds the properties of an object and the values of a list.
func (r *resolving) members(into *Schema, from *node) {
	if held := from.at("properties"); held.is(object) {
		for _, name := range held.keys {
			r.steps += len(name) / stepText
			if r.read(into.property(name).Schema, held.at(name)); r.spent() {
				return
			}
		}
	}
	if r.required(into, from.at("required")); r.spent() {
		return
	}
	if open := from.at("additionalProperties"); open.is(object) || open.yes() {
		into.Map = true
	}
	if held := from.at("items"); held != nil {
		if into.Items == nil {
			into.Items = &Schema{}
		}
		r.read(into.Items, held)
	}
}

// required notes the names a request has to carry, each once.
func (r *resolving) required(into *Schema, names *node) {
	for _, name := range names.each() {
		if !name.is(text) || into.asked[name.text] {
			continue
		}
		// A name nothing describes becomes a member as well (finish), so each is
		// counted as one.
		if r.schemas++; r.spent() {
			return
		}
		if into.asked == nil {
			into.asked = map[string]bool{}
		}
		into.asked[name.text] = true
		into.required = append(into.required, name.text)
	}
}

// property is the member of that name, made when it is not there yet.
func (s *Schema) property(name string) *Property {
	at, known := s.place[name]
	if !known {
		if s.place == nil {
			s.place = map[string]int{}
		}
		at = len(s.Properties)
		s.place[name] = at
		s.Properties = append(s.Properties, Property{Name: name, Schema: &Schema{}})
	}
	return &s.Properties[at]
}

// narrowTypes keeps the types every part of the schema agrees on.
func (s *Schema) narrowTypes(from *node) {
	var said []string
	switch {
	case from.is(text):
		said = []string{from.text}
	case from.is(list):
		for _, each := range from.items {
			if kind := each.said(); !slices.Contains(said, kind) && len(said) <= len(kinds) {
				said = append(said, kind)
			}
		}
	default:
		return
	}
	if !s.typed {
		s.types, s.typed = said, true
		return
	}
	var both []string
	for _, kind := range s.types {
		if kept, fits := narrower(kind, said); fits && !slices.Contains(both, kept) {
			both = append(both, kept)
		}
	}
	s.types = both
}

// narrower is the type a value has when it is of this kind and of one of the
// types said, and whether there is one. A whole number is a number, so the
// narrower of the two stays.
func narrower(kind string, said []string) (string, bool) {
	switch {
	case slices.Contains(said, kind):
		return kind, true
	case kind == "integer" && slices.Contains(said, "number"), kind == "number" && slices.Contains(said, "integer"):
		return "integer", true
	}
	return "", false
}

// allow keeps the values every list of the schema has.
func (s *Schema) allow(values []*node) {
	var allowed []Value
	for _, each := range values {
		switch each.kind {
		case text:
			allowed = append(allowed, Value{Text: each.text, Quoted: true})
		case number, boolean:
			allowed = append(allowed, Value{Text: each.text})
		case nothing:
			s.nullSaid = true
		case object, list:
			if !slices.Contains(s.Unread, "enum") {
				s.Unread = append(s.Unread, "enum")
			}
		}
	}
	if s.Listed {
		also := make(map[Value]bool, len(allowed))
		for _, value := range allowed {
			also[value] = true
		}
		allowed = slices.DeleteFunc(slices.Clone(s.Allowed), func(value Value) bool { return !also[value] })
	}
	s.Allowed, s.Listed = allowed, true
}

// narrowRange keeps the tightest ends. In 3.0 exclusiveMinimum says whether
// minimum itself is taken, and since 3.1 it is an end of its own.
func (s *Schema) narrowRange(from *node) {
	for _, end := range []struct {
		held             **Bound
		inclusive, apart string
		tighter          int
	}{
		{&s.Low, "minimum", "exclusiveMinimum", 1},
		{&s.High, "maximum", "exclusiveMaximum", -1},
	} {
		if value := decimal(from.at(end.inclusive)); value != nil {
			narrow(end.held, Bound{Value: value, Open: from.at(end.apart).yes()}, end.tighter)
		}
		if value := decimal(from.at(end.apart)); value != nil {
			narrow(end.held, Bound{Value: value, Open: true}, end.tighter)
		}
	}
}

func narrow(held **Bound, given Bound, tighter int) {
	if *held == nil {
		*held = &given
		return
	}
	switch compared := given.Value.Cmp((*held).Value) * tighter; {
	case compared > 0:
		*held = &given
	case compared == 0 && given.Open:
		*held = &given
	}
}

// decimal is a number of the file, exactly, or nil when there is none or it is
// far outside what any field holds. The size is asked first, because a number
// of a few characters can stand for one of a million digits.
func decimal(from *node) *big.Rat {
	if !from.is(number) || len(from.text) > 400 {
		return nil
	}
	size, err := strconv.ParseFloat(from.text, 64)
	if err != nil || math.IsNaN(size) || math.Abs(size) > 1e30 || size != 0 && math.Abs(size) < 1e-30 {
		return nil
	}
	exact, known := new(big.Rat).SetString(from.text)
	if !known {
		return nil
	}
	return exact
}

// count is a whole number that is not negative.
func count(from *node) (int, bool) {
	value := decimal(from)
	if value == nil || !value.IsInt() || value.Sign() < 0 {
		return 0, false
	}
	if value.Num().IsInt64() && value.Num().Int64() <= math.MaxInt32 {
		return int(value.Num().Int64()), true
	}
	return math.MaxInt32, true
}

func tighter(held int, has bool, from *node) (int, bool) {
	most, said := count(from)
	if !said || has && held <= most {
		return held, has
	}
	return most, true
}

// finish works out what only the whole answer says: what kind of value it is,
// whether null is taken, and which members a request has to carry.
func finish(s *Schema) {
	named := slices.DeleteFunc(slices.Clone(s.types), func(kind string) bool { return kind == "null" })
	s.Kind = kindOf(s, named)
	if s.typed && len(s.types) == 0 {
		// Two parts of the schema ask for types no value has at once.
		s.Stop = Never
	}
	// A schema that names no type takes null, unless it gives a list without it.
	s.Nullable = s.nullSaid || slices.Contains(s.types, "null") || !s.typed && !s.Listed
	if len(named) > 1 && !oneNumber(named) {
		s.Shapes = max(s.Shapes, len(named))
	}
	for _, name := range s.required {
		s.property(name).Required = true
	}
	for _, property := range s.Properties {
		finish(property.Schema)
	}
	if s.Items != nil {
		finish(s.Items)
	}
}

var kinds = map[string]Kind{"string": Text, "integer": Whole, "number": Decimal, "boolean": Boolean,
	"object": Object, "array": List}

func kindOf(s *Schema, named []string) Kind {
	if len(named) > 0 {
		// A list of types is read as the first of them.
		return kinds[named[0]]
	}
	switch {
	case s.typed:
		return Null
	case len(s.Properties) > 0 || s.Map:
		return Object
	case s.Items != nil:
		return List
	case s.Listed && len(s.Allowed) > 0:
		return ofValues(s.Allowed)
	case s.MinLength > 0 || s.HasMaxLength || len(s.Patterns) > 0 || s.Format != "":
		return Text
	case s.Low != nil || s.High != nil || s.MultipleOf != nil:
		return Decimal
	}
	return Unsaid
}

// ofValues is the kind of a list of values that names no type.
func ofValues(allowed []Value) Kind {
	switch first := allowed[0]; {
	case first.Quoted:
		return Text
	case first.Text == "true", first.Text == "false":
		return Boolean
	case strings.ContainsAny(first.Text, ".eE"):
		return Decimal
	}
	return Whole
}
