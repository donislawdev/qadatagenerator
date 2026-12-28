package openapi

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// shop is a description using what real ones use: references, parts put
// together, a shape chosen by a value, a server with a variable and a token.
const shop = `
openapi: 3.0.3
servers:
  - url: https://{region}.shop.example/v1/
    variables: { region: { default: eu } }
security: [ { token: [] } ]
paths:
  /customers:
    get: { operationId: listCustomers }
    post:
      operationId: createCustomer
      requestBody: { $ref: '#/components/requestBodies/Customer' }
  /customers/{id}/photo:
    put:
      operationId: putPhoto
      requestBody: { content: { image/png: { schema: { type: string, format: binary } } } }
  /pets:
    post:
      security: [ {}, { key: [] } ]
      requestBody:
        content:
          application/merge-patch+json; charset=utf-8: # punctuation: test data
            schema:
              oneOf: [ { $ref: '#/components/schemas/Cat' }, { $ref: '#/components/schemas/Dog' } ]
              discriminator: { propertyName: kind, mapping: { feline: '#/components/schemas/Cat' } }
components:
  securitySchemes:
    token: { type: http, scheme: bearer }
    key: { type: apiKey, in: header, name: X-Key }
  requestBodies:
    Customer: { content: { application/json: { schema: { $ref: '#/components/schemas/Customer' } } } }
  schemas:
    Person:
      type: object
      required: [name]
      properties:
        id: { type: integer, readOnly: true }
        name: { type: string, minLength: 2, maxLength: 40 }
    Customer:
      allOf:
        - $ref: '#/components/schemas/Person'
        - type: object
          required: [age, tags]
          properties:
            name: { maxLength: 30, pattern: '^[A-Z]' }
            age: { type: number, minimum: 18, exclusiveMinimum: true, maximum: 120 }
            nick: { type: string, nullable: true }
            plan: { type: string, enum: [free, "1.10", null] }
            price: { enum: [1.10, 2] }
            boss: { $ref: '#/components/schemas/Customer' }
            other: { $ref: 'more.yaml#/Thing' }
            gone: { $ref: '#/components/schemas/Gone' }
            lines: { type: array, minItems: 1, maxItems: 5, items: { type: object, properties: { sku: { type: string } } } }
            labels: { type: object, additionalProperties: { type: string } }
    Cat: { type: object, properties: { kind: { type: string }, claws: { type: integer, format: int32 } } }
    Dog: { type: object, properties: { kind: { type: string } } }
`

func opened(t *testing.T, text string) *Document {
	t.Helper()
	read, err := Read("api.yaml", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return read
}

func operation(t *testing.T, of *Document, name string) Operation {
	t.Helper()
	for _, each := range of.Operations() {
		if each.Name() == name {
			return each
		}
	}
	t.Fatalf("no operation is called %s", name)
	return Operation{}
}

func TestTheOperationsAreNamedAndToldApart(t *testing.T) {
	shop := opened(t, shop)
	var all, usable []string
	for _, each := range shop.Operations() {
		all = append(all, each.Name())
	}
	for _, each := range shop.Usable() {
		usable = append(usable, each.Name())
	}
	if got, want := strings.Join(all, "|"), "createCustomer|listCustomers|putPhoto|POST /pets"; got != want {
		t.Errorf("the operations are %s, want %s", got, want)
	}
	if got, want := strings.Join(usable, "|"), "createCustomer|POST /pets"; got != want {
		t.Errorf("a recipe can be made of %s, want %s", got, want)
	}
	for name, says := range map[string]string{"listCustomers": "sends no body", "putPhoto": "image/png"} {
		if err := operation(t, shop, name).Refused(); err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%s is refused with %v, which does not say %q", name, err, says)
		}
	}
}

func TestTheTargetIsWhatTheFileSays(t *testing.T) {
	shop := opened(t, shop)
	if got, want := shop.Target(operation(t, shop, "createCustomer")),
		(Target{Address: "https://eu.shop.example/v1/customers", Auth: Bearer, Scheme: "token"}); got != want {
		t.Errorf("the target is %+v, want %+v", got, want)
	}
	if got := shop.Target(operation(t, shop, "POST /pets")); got.Auth != Open {
		t.Errorf("a request may come without a key, and the target asks for %+v", got)
	}
}

// customer is the body the shop takes for a new customer: its properties by
// name, and the names in order.
func customer(t *testing.T) (map[string]*Property, []string) {
	t.Helper()
	shop := opened(t, shop)
	body, err := shop.Body(operation(t, shop, "createCustomer"))
	if err != nil {
		t.Fatal(err)
	}
	of := map[string]*Property{}
	var names []string
	for at := range body.Schema.Properties {
		one := &body.Schema.Properties[at]
		of[one.Name], names = one, append(names, one.Name)
	}
	return of, names
}

// Everything the body is put together from ends in one answer.
func TestTheBodyIsJoinedFromItsParts(t *testing.T) {
	of, names := customer(t)
	if got, want := strings.Join(names, " "), "id name age nick plan price boss other gone lines labels tags"; got != want {
		t.Errorf("the properties are %s, want %s", got, want)
	}
	name := of["name"].Schema
	if !of["name"].Required || name.MinLength != 2 || name.MaxLength != 30 || len(name.Patterns) != 1 || name.Kind != Text {
		t.Errorf("the name is %+v", name)
	}
	if age := of["age"].Schema; age.Kind != Decimal || !age.Low.Open || age.Low.Value.RatString() != "18" || age.High.Open {
		t.Errorf("the age is %+v", age)
	}
	if !of["nick"].Schema.Nullable || name.Nullable || !of["id"].Schema.ReadOnly {
		t.Error("what may be null or is only read was not told apart")
	}
	if plan := of["plan"].Schema; !plan.Nullable || len(plan.Allowed) != 2 || plan.Allowed[1] != (Value{"1.10", true}) {
		t.Errorf("the plan is %+v", plan)
	}
	if price := of["price"].Schema; price.Kind != Decimal || price.Allowed[0] != (Value{"1.10", false}) {
		t.Errorf("the price is %+v", price)
	}
}

func TestAPropertySaysWhereItsReadingStopped(t *testing.T) {
	of, _ := customer(t)
	for name, stop := range map[string]Stop{"boss": Circle, "other": Elsewhere, "gone": Missing, "name": NotStopped} {
		if got := of[name].Schema.Stop; got != stop {
			t.Errorf("%s stopped at %d, want %d", name, got, stop)
		}
	}
}

func TestAPropertyOfManyValuesIsToldFromOne(t *testing.T) {
	of, _ := customer(t)
	lines := of["lines"].Schema
	if lines.Kind != List || lines.MinItems != 1 || lines.MaxItems != 5 || lines.Items.Kind != Object {
		t.Errorf("the lines are %+v", lines)
	}
	if labels := of["labels"].Schema; labels.Kind != Object || !labels.Map {
		t.Errorf("the labels are %+v", labels)
	}
	if tags := of["tags"]; !tags.Required || tags.Schema.Kind != Unsaid {
		t.Errorf("a required name nothing describes is %+v", tags)
	}
}

func TestTheFirstShapeIsReadAndNamesItself(t *testing.T) {
	shop := opened(t, shop)
	body, err := shop.Body(operation(t, shop, "POST /pets"))
	if err != nil {
		t.Fatal(err)
	}
	if body.Schema.Shapes != 2 || len(body.Schema.Properties) != 2 {
		t.Fatalf("the body is %+v", body.Schema)
	}
	if kind := body.Schema.Properties[0]; kind.Name != "kind" || kind.Schema.Allowed[0].Text != "feline" {
		t.Errorf("the shape names itself %+v", kind.Schema)
	}
}

// A whole number is a number, so a value both parts of a schema take has one
// type however they are listed.
func TestTypesNarrowedToOneAreOne(t *testing.T) {
	for types, want := range map[string]struct {
		kind   Kind
		shapes int
	}{
		`{"type": ["number", "integer"]}, {"type": "integer"}`:              {Whole, 0},
		`{"type": ["integer", "number"]}, {"type": ["integer", "null"]}`:    {Whole, 0},
		`{"type": ["integer", "boolean"]}, {"type": ["number", "boolean"]}`: {Whole, 2},
	} {
		read := opened(t, `{"openapi": "3.1.0", "paths": {"/a": {"post": {"requestBody": {"content": {"application/json":
			{"schema": {"allOf": [`+types+`]}}}}}}}}`)
		body, err := read.Body(operation(t, read, "POST /a"))
		if err != nil {
			t.Fatal(err)
		}
		if got := body.Schema; got.Kind != want.kind || got.Shapes != want.shapes {
			t.Errorf("%s is read as kind %v in %d shapes, want %v in %d", types, got.Kind, got.Shapes, want.kind, want.shapes)
		}
	}
}

// The version since 3.1 writes null as a type, an open end as a number and a
// rule beside a reference. JSON and YAML say the same.
func TestTheNewerVersionAndJSONAreReadTheSame(t *testing.T) {
	const newer = `{"openapi": "3.1.0", "paths": {"/a": {"patch": {"requestBody": {"content": {"application/json":
		{"schema": {"properties": {
			"b": {"anyOf": [{"type": "null"}, {"type": "string", "maxLength": 9}]},
			"a": {"type": ["integer", "null"], "exclusiveMinimum": 0},
			"c": {"$ref": "#/components/schemas/C", "maxLength": 3},
			"d": {"const": 5}}}}}}}}},
		"components": {"schemas": {"C": {"type": "string", "maxLength": 7}}}}`
	read := opened(t, newer)
	body, err := read.Body(operation(t, read, "PATCH /a"))
	if err != nil {
		t.Fatal(err)
	}
	got := body.Schema.Properties
	if len(got) != 4 || got[0].Name != "b" || got[1].Name != "a" {
		t.Fatalf("the properties are %+v", got)
	}
	if b := got[0].Schema; !b.Nullable || b.Shapes != 0 || b.MaxLength != 9 || b.Kind != Text {
		t.Errorf("a value that may be null is %+v", b)
	}
	if a := got[1].Schema; !a.Nullable || a.Kind != Whole || !a.Low.Open {
		t.Errorf("a number above zero is %+v", a)
	}
	if c := got[2].Schema; c.MaxLength != 3 {
		t.Errorf("a rule beside a reference was not read: %+v", c)
	}
	if d := got[3].Schema; d.Kind != Whole || d.Nullable || d.Allowed[0].Text != "5" {
		t.Errorf("the only value allowed is %+v", d)
	}
	if read.Target(operation(t, read, "PATCH /a")).Address != "" {
		t.Error("a file without a server names an address")
	}
}

func TestAFileThatIsNotADescriptionIsRefusedInItsOwnWords(t *testing.T) {
	wide := &strings.Builder{}
	wide.WriteString("openapi: 3.0.0\npaths:\n")
	for range maxKeys + 1 {
		wide.WriteString("  a: 1\n")
	}
	cases := map[string]struct{ text, says string }{
		"empty":              {"", "no line saying openapi"},
		"a list":             {"- 1\n- 2\n", "no line saying openapi"},
		"a recipe":           {"version: \"0.1\"\nentities: {}\n", "no line saying openapi"},
		"the older format":   {"swagger: \"2.0\"\n", "Swagger 2.0"},
		"a later version":    {"openapi: 4.0.0\n", "reads 3.0, 3.1 and 3.2"},
		"JSON cut short":     {`{"openapi": "3.0.0", "paths": {`, "not complete JSON"},
		"JSON and more":      {`{"openapi": "3.0.0"} {}`, "not complete JSON"},
		"broken YAML":        {"openapi: 3.0.0\npaths: [1, 2\n", "not YAML"},
		"another encoding":   {"openapi: \"3.0.0\" # \xb3\xf3d\xbc\n", "UTF-8"},
		"deep brackets":      {"a: " + strings.Repeat("[", 200) + strings.Repeat("]", 200), "deep"},
		"deep JSON":          {`{"a": ` + strings.Repeat("[", 200) + strings.Repeat("]", 200) + "}", "deep"},
		"dashes on one line": {"a:\n  " + strings.Repeat("- ", 200) + "1\n", "deep"},
		"too many values":    {"a: [" + strings.Repeat("1,", maxValues) + "1]", "values"},
		"too many in JSON":   {`{"a": [` + strings.Repeat("1,", maxValues) + "1]}", "values"},
		"too wide":           {wide.String(), "keys in one place"},
		"too large":          {"#" + strings.Repeat("x", MaxSize), "MB"},
	}
	for name, one := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Read("api.yaml", []byte(one.text))
			if err == nil {
				t.Fatal("it was read")
			}
			if fault.KindOf(err) != fault.Config || fault.InsteadOf(err) == "" || !strings.Contains(err.Error(), one.says) {
				t.Errorf("it is refused with %v (%v), which should say %q", err, fault.InsteadOf(err), one.says)
			}
		})
	}
}

// A file that repeats itself is short to write. Each of these would unfold
// without end if anything here copied what it points at.
func TestAFileThatHoldsItselfIsStoppedByACount(t *testing.T) {
	const front = "openapi: 3.1.0\npaths: { /a: { post: { requestBody: { content: { application/json: { schema: { $ref: '#/s0' } } } } } } }\n"
	twice := &strings.Builder{}
	twice.WriteString(front)
	for at := range 40 {
		next := string(rune('0'+(at+1)/10)) + string(rune('0'+(at+1)%10))
		here := string(rune('0'+at/10)) + string(rune('0'+at%10))
		if at == 0 {
			here = "0"
		}
		twice.WriteString("s" + here + ": { properties: { a: { $ref: '#/s" + next + "' }, b: { $ref: '#/s" + next + "' } } }\n")
	}
	names := strings.Repeat("x, ", 5000)
	long := front + "s0: { allOf: [" + strings.Repeat("{ $ref: '#/s1' }, ", 5000) + "] }\ns1: { required: [" + names + "] }\n"
	for name, text := range map[string]string{"two of the next one": twice.String(), "a long list again and again": long} {
		read := opened(t, text)
		if _, err := read.Body(operation(t, read, "POST /a")); err == nil || !strings.Contains(err.Error(), "parts") {
			t.Errorf("%s is refused with %v", name, err)
		}
	}
	for name, text := range map[string]string{
		"an alias of what holds it": front + "s0: &a { properties: { b: *a } }\n",
		"a reference to itself":     front + "s0: { $ref: '#/s0' }\n",
		"aliases of aliases": front + "s0: { type: object }\nx: &x [1,1,1,1,1,1,1,1]\ny: &y [*x,*x,*x,*x,*x,*x,*x,*x]\n" +
			"z: &z [*y,*y,*y,*y,*y,*y,*y,*y]\nw: [*z,*z,*z,*z,*z,*z,*z,*z]\n",
	} {
		read := opened(t, text)
		if _, err := read.Body(operation(t, read, "POST /a")); err != nil {
			t.Errorf("%s is refused with %v", name, err)
		}
	}
}

// TestNoFileCostsTheProductOfTwoOfItsParts covers files where one long part is
// pointed at from many places. Each is short, and each took gigabytes or the
// better part of a minute before it was counted.
func TestNoFileCostsTheProductOfTwoOfItsParts(t *testing.T) {
	const front = "openapi: 3.2.0\npaths: { /a: { post: { requestBody: { content: { application/json: { schema: { $ref: '#/s' } } } } } } }\n"
	many := func(count int, each string) string { return strings.Repeat(each+", ", count) }
	numbered := func(count int, each string) string {
		var all strings.Builder
		for at := range count {
			fmt.Fprintf(&all, each+", ", at)
		}
		return all.String()
	}
	pointing := front + "s: { properties: { " + numbered(4000, "p%d: { $ref: '#/x' }") + "} }\n"
	for name, one := range map[string]struct{ text, says string }{
		"a merge of many keys": {"openapi: 3.0.0\nm: &m { " + numbered(4900, "k%d: 1") + "}\nl:\n" +
			strings.Repeat("  - <<: *m\n", 400), "values"},
		"a merge of many mappings": {"openapi: 3.0.0\nm: &m {}\nl: &l [ " + many(4900, "*m") + "]\nn:\n" +
			strings.Repeat("  - <<: *l\n", 400), "values"},
		"paths to many methods": {"openapi: 3.2.0\nx: { additionalOperations: { " + numbered(300, "M%d: {}") + "} }\npaths: { " +
			numbered(300, "/a%d: { $ref: '#/x' }") + "}\n", "operations"},
		"many shapes":   {pointing + "x: { oneOf: [ " + many(4900, "{}") + "] }\n", "parts"},
		"many types":    {pointing + "x: { type: [ " + many(4900, "string") + "] }\n", "parts"},
		"many required": {front + "s: { required: [ " + numbered(maxSchemas, "n%d") + "] }\n", "parts"},
		"a long name":   {pointing + "x: { required: [ " + strings.Repeat("n", 100_000) + " ] }\n", "parts"},
		"many names of shapes": {pointing + "x: { oneOf: [ { $ref: '#/y' }, {} ], discriminator: { propertyName: k, mapping: { " +
			numbered(4900, "m%d: z") + "} } }\ny: {}\n", "parts"},
	} {
		t.Run(name, func(t *testing.T) {
			read, err := Read("api.yaml", []byte(one.text))
			if err == nil {
				_, err = read.Body(operation(t, read, "POST /a"))
			}
			if err == nil || !strings.Contains(err.Error(), one.says) || fault.InsteadOf(err) == "" {
				t.Errorf("it is refused with %v, which should say %q", err, one.says)
			}
		})
	}
}

// A long chain of references is unusual and still one value. What it takes has
// to grow with its length and not with the square of it.
func TestALongChainOfReferencesIsReadInLittleMemory(t *testing.T) {
	const long = 15_000
	var chain strings.Builder
	chain.WriteString(`{"openapi":"3.1.0","paths":{"/a":{"post":{"requestBody":{"content":{"application/json":{"schema":{"$ref":"#/s0"}}}}}}}`)
	for at := range long {
		fmt.Fprintf(&chain, `,"s%d":{"$ref":"#/s%d"}`, at, at+1)
	}
	fmt.Fprintf(&chain, `,"s%d":{"type":"boolean"}}`, long)
	read := opened(t, chain.String())
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	body, err := read.Body(operation(t, read, "POST /a"))
	runtime.ReadMemStats(&after)
	if err != nil || body.Schema.Kind != Boolean {
		t.Fatalf("the chain ends at %+v, %v", body.Schema, err)
	}
	if used := after.TotalAlloc - before.TotalAlloc; used > 100<<20 {
		t.Errorf("it took %d MB", used>>20)
	}
}

// Operations that point at one body share what was found in it.
func TestABodyManyOperationsPointAtIsLookedThroughOnce(t *testing.T) {
	read := opened(t, "openapi: 3.0.0\nx: { content: { text/plain: {}, application/json: { schema: {} } } }\n"+
		"paths: { /a: { post: { requestBody: { $ref: '#/x' } }, put: { requestBody: { $ref: '#/x' } } } }\n")
	if all := read.Usable(); len(all) != 2 || all[0].takes != all[1].takes || all[0].takes.media != "application/json" {
		t.Errorf("the operations are %+v", all)
	}
}

// A window is given any file, and only one that is meant as a description may be
// taken for one: everything else goes on to the reader of recipes.
func TestAFileIsTakenForADescriptionByItsKey(t *testing.T) {
	dir := t.TempDir()
	for name, one := range map[string]struct {
		text  string
		found bool
		read  bool
	}{
		"yaml":           {"info: {}\nopenapi: 3.0.0\npaths: {}\n", true, true},
		"yaml with mark": {"\ufeffopenapi: 3.0.0\r\npaths: {}\r\n", true, true},
		"json":           {`{"info":{},"openapi":"3.1.0","paths":{}}`, true, true},
		"swagger":        {`{"swagger":"2.0"}`, true, false},
		"broken":         {"openapi: [\n", true, false},
		"recipe":         {"version: \"0.1\"\nentities: { openapi: { count: 1 } }\n", false, true},
		"empty":          {"", false, true},
	} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(one.text), 0o600); err != nil {
			t.Fatal(err)
		}
		document, found, err := Find(path)
		if found != one.found || (err == nil) != one.read || (document != nil) != (one.found && one.read) {
			t.Errorf("%s: found %v, document %v, %v", name, found, document != nil, err)
		}
	}
	for _, path := range []string{dir, filepath.Join(dir, "none")} {
		if _, found, err := Find(path); found || err != nil {
			t.Errorf("%s: found %v, %v", path, found, err)
		}
		if _, err := ReadFile(path); fault.KindOf(err) != fault.IO {
			t.Errorf("%s: %v", path, err)
		}
	}
}

// FuzzRead asks for one thing of any file at all: an answer. What comes back is
// a refusal with its advice, or a description every part of which can be asked
// about.
func FuzzRead(f *testing.F) {
	f.Add([]byte(shop))
	f.Add([]byte(`{"openapi": "3.1.0", "paths": {"/a": {"post": {"requestBody": {"$ref": "#/a%2Fb~1c~0"}}}}}`))
	f.Add([]byte("openapi: 3.0\npaths: { /a: { post: { requestBody: { content: { '*/*': { schema: { <<: [*a, &b {}] } } } } } } }\n"))
	f.Add([]byte("openapi: 3.2.0\npaths: { /a: { additionalOperations: { COPY: {} }, $ref: '#/paths/~1a' } }\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		read, err := Read("api.yaml", data)
		if err != nil {
			if fault.InsteadOf(err) == "" {
				t.Errorf("refused without advice: %v", err)
			}
			return
		}
		for _, each := range read.Operations() {
			read.Target(each)
			if _, err := read.Body(each); err != nil && fault.InsteadOf(err) == "" {
				t.Errorf("refused without advice: %v", err)
			}
		}
	})
}
