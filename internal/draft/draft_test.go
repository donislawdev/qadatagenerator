package draft_test

import (
	"encoding/json"
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/donislawdev/qadatagenerator/internal/adapter/format"
	"github.com/donislawdev/qadatagenerator/internal/adapter/openapi"
	"github.com/donislawdev/qadatagenerator/internal/adapter/recipeyaml"
	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
	"github.com/donislawdev/qadatagenerator/internal/draft"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/produce"
)

// api is a description with one operation, taking that schema.
func api(schema string) string {
	return `{"openapi":"3.1.0","paths":{"/customers":{"post":{"operationId":"createCustomer","requestBody":` +
		`{"content":{"application/json":{"schema":` + schema + `}}}}}}}`
}

// record is a schema of an object with one property.
func record(name, property string) string {
	said, _ := json.Marshal(name)
	return `{"type":"object","properties":{` + string(said) + `:` + property + `}}`
}

func drafted(text, locale string) (draft.Draft, error) {
	document, err := openapi.Read("openapi.json", []byte(text))
	if err != nil {
		return draft.Draft{}, err
	}
	operation, err := draft.Choose(document, "")
	if err != nil {
		return draft.Draft{}, err
	}
	return draft.Write(draft.Order{Document: document, Operation: operation, Locale: locale})
}

func mustDraft(t *testing.T, text, locale string) draft.Draft {
	t.Helper()
	made, err := drafted(text, locale)
	if err != nil {
		t.Fatalf("%v (%s)", err, fault.InsteadOf(err))
	}
	return made
}

// runs reads a recipe the way validate and generate do and plans its run, and
// says what is wrong with it.
func runs(text string) (recipe.Recipe, error) {
	read := recipeyaml.Decode([]byte(text)).ReadBy(values.New("", ""))
	if len(read.Problems) > 0 {
		return recipe.Recipe{}, fmt.Errorf("the recipe has a problem at %s: %s", read.Problems[0].Where, read.Problems[0].What)
	}
	source := values.New(read.Recipe.Locale, read.Recipe.Seed)
	if _, err := produce.Prepare(read.Recipe, source, generate.NeverStops{}); err != nil {
		return recipe.Recipe{}, err
	}
	return read.Recipe, format.Fits(read.Recipe, source)
}

func mustRun(t *testing.T, made draft.Draft) recipe.Recipe {
	t.Helper()
	read, err := runs(made.Text)
	if err != nil {
		t.Fatalf("%v\n%s", err, made.Text)
	}
	return read
}

// drawn are values of a field, drawn the way a run draws them.
func drawn(t *testing.T, field recipe.Field, locale string) []string {
	t.Helper()
	source := values.New(locale, "another seed than the one it was tried with")
	var all []string
	for row := range int64(200) {
		request := generate.FieldRequest(field)
		request.At = seed.Coordinate{Entity: "customers", Field: field.Name, Row: row, Purpose: "value"}
		if len(field.Values) > 0 {
			all = append(all, field.Values[int(row)%len(field.Values)])
			continue
		}
		value, err := source.Produce(request)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, value)
	}
	return all
}

// TestTheValuesOfADraftKeepTheRulesOfTheDescription holds the values of a field
// to rules written here a second time, by hand, because the package holds them
// to its own reading of the description before it proposes them.
func TestTheValuesOfADraftKeepTheRulesOfTheDescription(t *testing.T) {
	cases := []struct {
		name, property, locale string
		// shape is what every value has to look like, and least and most how
		// many characters it has.
		shape       string
		least, most int
	}{
		{"email", `{"type":"string","format":"email","maxLength":60}`, "", `^[^@ ]+@example\.(com|org|net)$`, 3, 60},
		{"postalCode", `{"type":"string","pattern":"^\\d{2}-\\d{3}$"}`, "en-US", `^\d\d-\d{3}$`, 6, 6},
		{"zip", `{"type":"string","pattern":"^\\d{5}(-\\d{4})?$"}`, "pl-PL", `^\d{5}(-\d{4})?$`, 5, 10},
		{"phone", `{"type":"string"}`, "", `^202-555-01\d\d$`, 12, 12},
		{"phone", `{"type":"string","pattern":"^\\+[1-9]\\d{1,14}$"}`, "", `^\+120255501\d\d$`, 12, 12},
		{"phone", `{"type":"string","pattern":"^\\+48\\d{9}$"}`, "", `^\+48\d{9}$`, 12, 12},
		{"firstName", `{"type":"string","minLength":2,"maxLength":30}`, "", `^\p{L}`, 2, 30},
		{"country", `{"type":"string","minLength":2,"maxLength":2}`, "", `^[A-Z]{2}$`, 2, 2},
		{"currency", `{"type":"string","pattern":"^[A-Z]{3}$"}`, "", `^[A-Z]{3}$`, 3, 3},
		{"createdAt", `{"type":"string","format":"date-time"}`, "", `^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$`, 20, 20},
		{"when", `{"type":"string","format":"date"}`, "", `^\d{4}-\d\d-\d\d$`, 10, 10},
		{"opens", `{"type":"string","format":"time"}`, "", `^\d\d:\d\d:\d\dZ$`, 9, 9},
		{"ref", `{"type":"string","format":"uuid"}`, "", `^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-`, 36, 36},
		{"site", `{"type":"string","format":"uri"}`, "", `^https://example\.com/`, 20, 40},
		{"address", `{"type":"string","format":"ipv4"}`, "", `^192\.0\.2\.\d$`, 9, 9},
		{"address", `{"type":"string","format":"ipv6"}`, "", `^2001:db8::\d{4}$`, 14, 14},
		{"file", `{"type":"string","format":"byte"}`, "", `^[A-Za-z0-9+/]{8}$`, 8, 8},
		{"note", `{"type":"string","minLength":100,"maxLength":120}`, "", ``, 100, 120},
		{"note", `{"type":"string","minLength":50}`, "", ``, 50, 200},
		{"note", `{"type":"string","maxLength":3}`, "", ``, 1, 3},
		{"code", `{"type":"string","pattern":"^[A-Z]{3}-\\d{4}$"}`, "", `^[A-Z]{3}-\d{4}$`, 8, 8},
		{"slug", `{"type":"string","pattern":"^[a-z]+(-[a-z]+)*$"}`, "", `^[a-z]+(-[a-z]+)*$`, 1, 60},
		{"hex", `{"type":"string","pattern":"^#[0-9a-f]{6}$"}`, "", `^#[0-9a-f]{6}$`, 7, 7},
		{"day", `{"type":"string","pattern":"^\\d{4}-\\d{2}-\\d{2}$"}`, "", `^\d{4}-(0[1-9]|1[0-2])-([0-2]\d|3[01])$`, 10, 10},
		{"span", `{"type":"string","pattern":"^-?(\\d+\\.)?\\d{2}:\\d{2}:\\d{2}(\\.\\d{1,7})?$"}`, "", `^([01]\d|2[0-3]):[0-5]\d:[0-5]\d$`, 8, 8},
		{"plus4", `{"type":"string","pattern":"^\\d{5}(-\\d{4})?$"}`, "", `^\d{5}$`, 5, 5},
		{"plus4", `{"type":"string","pattern":"^\\d{5}(-\\d{4})?$","minLength":10}`, "", `^\d{5}-\d{4}$`, 10, 10},
		{"note", `{"type":"string","pattern":"^[^<>]*$"}`, "", `^Text \d{6}$`, 11, 11},
		{"mark", `{"type":"string","pattern":"^=[+]@$"}`, "", `^=[+]@$`, 3, 3},
		// Every place takes the lowest letter alone, and a list may be made up
		// only where the API refuses the word put outside of one.
		{"small", `{"type":"string","pattern":"^[a-z]{4}$"}`, "", `^[a-z]{4}$`, 4, 4},
	}
	for _, one := range cases {
		t.Run(one.name+" "+one.property, func(t *testing.T) {
			made := mustDraft(t, api(record(one.name, one.property)), one.locale)
			if len(made.Unmet) > 0 {
				t.Fatalf("no value was found\n%s", made.Text)
			}
			field := mustRun(t, made).Entities[0].Fields[0]
			shape := regexp.MustCompile(one.shape)
			for _, value := range drawn(t, field, one.locale) {
				length := utf8.RuneCountInString(value)
				if !shape.MatchString(value) || length < one.least || length > one.most {
					t.Fatalf("%q does not keep %s, %d to %d characters\n%s", value, one.shape, one.least, one.most, made.Text)
				}
			}
		})
	}
}

// TestNumbersStayInsideTheRangeOfTheDescription does the same for numbers.
func TestNumbersStayInsideTheRangeOfTheDescription(t *testing.T) {
	cases := []struct{ name, property, low, high, step string }{
		{"n", `{"type":"integer"}`, "0", "999999", "1"},
		{"n", `{"type":"integer","minimum":5,"maximum":7}`, "5", "7", "1"},
		{"n", `{"type":"integer","exclusiveMinimum":5,"exclusiveMaximum":7}`, "6", "6", "1"},
		{"n", `{"type":"integer","minimum":5000000}`, "5000000", "5001000", "1"},
		{"n", `{"type":"integer","maximum":-5}`, "-1005", "-5", "1"},
		{"n", `{"type":"integer","minimum":-9223372036854775808,"maximum":9223372036854775807}`, "0", "999999", "1"},
		{"n", `{"type":"integer","multipleOf":25,"minimum":30}`, "50", "275", "25"},
		{"n", `{"type":"number","minimum":5000}`, "5000", "6000", "0.01"},
		{"n", `{"type":"number","minimum":0,"maximum":1}`, "0", "1", "0.01"},
		{"n", `{"type":"number","exclusiveMinimum":0}`, "0.01", "999.99", "0.01"},
		{"n", `{"type":"number","minimum":0.001,"maximum":0.002}`, "0.0015", "0.0015", "0.0001"},
		{"n", `{"type":"number","multipleOf":0.05,"maximum":1}`, "0.05", "0.5", "0.05"},
		{"n", `{"type":"integer","multipleOf":10,"maximum":5}`, "0", "0", "10"},
		{"age", `{"type":"integer"}`, "18", "90", "1"},
		{"age", `{"type":"integer","minimum":0,"maximum":150}`, "0", "150", "1"},
		{"quantity", `{"type":"integer","minimum":1}`, "1", "10", "1"},
		{"quantity", `{"type":"integer","minimum":500}`, "500", "999999", "1"},
		{"latitude", `{"type":"number"}`, "-90", "90", "0.01"},
	}
	number := func(text string) *big.Rat {
		value, ok := new(big.Rat).SetString(text)
		if !ok {
			t.Fatalf("%q is not a number", text)
		}
		return value
	}
	for _, one := range cases {
		t.Run(one.name+" "+one.property, func(t *testing.T) {
			made := mustDraft(t, api(record(one.name, one.property)), "")
			for _, value := range drawn(t, mustRun(t, made).Entities[0].Fields[0], "") {
				got := number(value)
				if got.Cmp(number(one.low)) < 0 || got.Cmp(number(one.high)) > 0 ||
					!new(big.Rat).Quo(got, number(one.step)).IsInt() {
					t.Fatalf("%s is not from %s to %s by %s\n%s", value, one.low, one.high, one.step, made.Text)
				}
			}
		})
	}
}

// TestTheShapesOtherToolsWriteAreRead covers how the descriptions made by .NET
// and by libraries for Java, Python and TypeScript write what a hand would write
// in one word: a number that may come as text, a value that may be null, a named
// list of values.
func TestTheShapesOtherToolsWriteAreRead(t *testing.T) {
	const ref = `{"$ref":"#/components/schemas/Inner"}`
	for property, want := range map[string]string{
		`{"pattern":"^-?(?:0|[1-9]\\d*)$","type":["integer","string"],"format":"int32"}`:                 "v: { type: integer }",
		`{"pattern":"^-?(?:0|[1-9]\\d*)$","type":["null","integer","string"]}`:                           "v: { type: integer }",
		`{"anyOf":[{"type":"number","exclusiveMinimum":0},{"type":"string","pattern":"^(?!^[-+.]*$)"}]}`: "v: { type: decimal, min_value: 0.01 }",
		`{"anyOf":[{"type":"string","format":"date"},{"type":"null"}]}`:                                  "v: { generator: date }",
		`{"oneOf":[{"type":"null"},` + ref + `]}`:                                                        "v.name: { generator: sku",
		`{"allOf":[` + ref + `],"nullable":true,"description":"x"}`:                                      "v.name: { generator: sku",
		`{"type":["array","null"],"items":` + ref + `}`:                                                  "belongs_to: { customers: 1-3 }",
		`{"$ref":"#/components/schemas/Kind"}`:                                                           `v: { values: ["A", "B"] }`,
		`{"const":"fixed"}`:                                                                              `v: { values: ["fixed"] }`,
		`{"type":"string","enum":["A",null],"nullable":true}`:                                            `v: { values: ["A"] }`,
		`{"type":"boolean","default":false}`:                                                             "v: { type: boolean }",
	} {
		text := strings.TrimSuffix(api(`{"type":"object","properties":{"v":`+property+`,"x":{"type":"string"}}}`), "}") +
			`,"components":{"schemas":{"Kind":{"enum":["A","B"]},"Inner":{"type":"object","properties":{"name":{"type":"string"}}}}}}`
		made := mustDraft(t, text, "")
		mustRun(t, made)
		if !strings.Contains(made.Text, want) || strings.Contains(made.Text, "shapes") {
			t.Errorf("%s is not %s without a word about shapes\n%s", property, want, made.Text)
		}
	}
}

// TestAListMadeUpHereIsOneTheAPIWouldHoldTo keeps the manifest honest. Damage
// puts a word outside every list into a field with one and promises that the
// API refuses it, so a list written by this package and not by the description
// may stand only where the rules of the description refuse that word.
func TestAListMadeUpHereIsOneTheAPIWouldHoldTo(t *testing.T) {
	const outside = "UNKNOWN"
	for _, property := range []string{
		`{"type":"string"}`, `{"type":"string","minLength":90}`, `{"type":"string","pattern":"^[A-Za-z]+$"}`,
		`{"type":"string","pattern":"[A-Z]"}`, `{"type":"string","pattern":"^.{3,}$"}`,
	} {
		for _, name := range []string{"phone", "note"} {
			made := mustDraft(t, api(record(name, property)), "")
			field := mustRun(t, made).Entities[0].Fields[0]
			var schema struct {
				Pattern   string
				MinLength int
			}
			if err := json.Unmarshal([]byte(property), &schema); err != nil {
				t.Fatal(err)
			}
			taken := len(outside) >= schema.MinLength && regexp.MustCompile(schema.Pattern).MatchString(outside)
			if len(field.Values) > 0 && taken {
				t.Errorf("%s %s has a list, and the API would take %s\n%s", name, property, outside, made.Text)
			}
		}
	}
}

// TestWhatARecipeCannotDescribeIsNamed holds the draft to saying what it leaves
// out, and to calling out what the API requires.
func TestWhatARecipeCannotDescribeIsNamed(t *testing.T) {
	made := mustDraft(t, api(`{"type":"object","required":["photoUrls","name","maybe"],"properties":{
		"id":{"type":"integer","readOnly":true},
		"name":{"type":"string"},
		"maybe":{"type":["string","null"]},
		"photoUrls":{"type":"array","items":{"type":"string"}},
		"labels":{"type":"object","additionalProperties":{"type":"string"}},
		"a.b":{"type":"string"},
		"far":{"$ref":"other.json#/x"},
		"gone":{"$ref":"#/nowhere"},
		"address":{"type":"object","properties":{"rooms":{"type":"array","items":{"type":"object","properties":{"n":{"type":"integer"}}}}}},
		"orders":{"type":"array","minItems":2,"maxItems":4,"items":{"type":"object","required":["sku"],"properties":{
			"sku":{"type":"string"},"customers_body":{"type":"string"},"customers":{"type":"string"},
			"codes":{"type":"array","items":{"type":"integer"}}}}}}}`), "")
	read := mustRun(t, made)
	out := leftOutOf(made)
	want := []string{"photoUrls required", "labels", "a.b", "far", "gone", "address.rooms", "orders.codes"}
	if !slices.Equal(out, want) {
		t.Errorf("left out %q, want %q\n%s", out, want, made.Text)
	}
	for _, name := range want {
		name, _, _ = strings.Cut(strings.TrimPrefix(name, "orders."), " ")
		if !strings.Contains(made.Text, name+" ") {
			t.Errorf("the recipe says nothing about %s\n%s", name, made.Text)
		}
	}
	if warned := strings.Join(made.Warnings(), "\n"); !strings.Contains(warned, "photoUrls") || strings.Contains(warned, "labels") {
		t.Errorf("the warnings are %q", warned)
	}
	if notes := strings.Join(made.Notes(), "\n"); strings.Contains(notes, "photoUrls") || !strings.Contains(notes, "labels") {
		t.Errorf("the notes are %q", notes)
	}
	// The table of the body may not share its name with anything inside it.
	if read.Entities[0].Name != "customers_body_body" || len(read.Entities) != 2 {
		t.Errorf("the tables are %q and more, %d in all", read.Entities[0].Name, len(read.Entities))
	}
	for _, field := range read.Entities[0].Fields {
		if field.Required != (field.Name == "name") {
			t.Errorf("%s is required: %t", field.Name, field.Required)
		}
	}
}

// leftOutOf is what a draft says it left out, in order.
func leftOutOf(made draft.Draft) []string {
	var out []string
	for _, one := range made.LeftOut {
		said := one.Name
		if one.Required {
			said += " required"
		}
		out = append(out, said)
	}
	return out
}

func names(of recipe.Entity) []string {
	var all []string
	for _, field := range of.Fields {
		all = append(all, field.Name)
	}
	return all
}

// TestAFieldNothingFitsKeepsItsLongestLength holds the field a person is told to
// rewrite to the length the description gives, which the damage that goes past
// it and the columns of a database need.
func TestAFieldNothingFitsKeepsItsLongestLength(t *testing.T) {
	for property, want := range map[string]int{
		`{"type":"string","pattern":"^[\u0105\u0119]{4}$","maxLength":2}`:   2,
		`{"type":"string","minLength":30,"maxLength":10}`:                   10,
		`{"type":"string","format":"uuid","minLength":300,"maxLength":400}`: 400,
		`{"type":"string","format":"uuid","minLength":300}`:                 0,
	} {
		made := mustDraft(t, api(record("a", property)), "")
		if len(made.Unmet) != 1 {
			t.Errorf("%s was met, so this looks at nothing\n%s", property, made.Text)
		}
		if field := mustRun(t, made).Entities[0].Fields[0]; field.MaxLength != want || field.HasMaxLength != (want > 0) {
			t.Errorf("%s gives a field that takes %d characters, want %d\n%s", property, field.MaxLength, want, made.Text)
		}
	}
}

// TestADescriptionCannotWriteTheRecipe puts text that would end a comment, a
// key or a value into every place a description has.
func TestADescriptionCannotWriteTheRecipe(t *testing.T) {
	hostile := []string{"a\nseed: x", "a\r\n  evil: 1", "a\u2028seed: x", "a\u0085seed: x", `a": { generator: pesel }, "b`,
		"a # b", "a: b", "a\x1b[2J", "- a", "{a", "'a", "&a", "*a", "!a", "%a", "yes", "null", "1", "~", " a ", "a\tb", "\ufeffa", "#a"}
	for _, bad := range hostile {
		said, _ := json.Marshal(bad)
		text := `{"openapi":"3.0.0","paths":{"/customers":{"post":{"operationId":` + string(said) + `,"requestBody":{"content":{` +
			`"application/json":{"schema":{"type":"object","required":["ok"],"properties":{"ok":{"type":"string"},` + string(said) +
			`:{"type":"string"},"listed":{"type":"string","enum":["x",` + string(said) + `]},"shaped":{"type":"string","pattern":` +
			string(said) + `},"kind":{"type":"string","format":` + string(said) + `},"left":{"type":"object","properties":{` +
			string(said) + `:{"type":"array","items":{"type":"string"}}}},"items_":{"type":"array","items":{"type":"object",` +
			`"properties":{` + string(said) + `:{"type":"string"}}}}}}}}}}}}}`
		document, err := openapi.Read("open\napi: 1.yaml", []byte(text))
		if err != nil {
			t.Fatal(err)
		}
		made, err := draft.Write(draft.Order{Document: document, Operation: document.Operations()[0]})
		if err != nil {
			t.Errorf("%q: %v", bad, err)
			continue
		}
		read := mustRun(t, made)
		if len(read.Entities) != 2 || !slices.Equal(names(read.Entities[0]), []string{"ok", bad, "listed", "shaped", "kind"}) ||
			!slices.Equal(names(read.Entities[1]), []string{bad}) || !slices.Equal(read.Entities[0].Fields[2].Values, []string{"x", bad}) {
			t.Errorf("%q wrote into the recipe\n%s", bad, made.Text)
		}
		for _, line := range append(append(strings.Split(made.Text, "\n"), made.Warnings()...), made.Notes()...) {
			if at := strings.IndexFunc(line, func(r rune) bool { return r < ' ' || r >= 0x7f && r <= 0x9f || r == 0x2028 }); at >= 0 {
				t.Errorf("%q left %q in the line %q", bad, line[at:at+1], line)
			}
		}
	}
}

// TestManyBracketsDoNotStopARecipe covers what the reader of recipes counts
// before it reads: brackets that never close and dashes in a row, in a value, a
// name and a comment.
func TestManyBracketsDoNotStopARecipe(t *testing.T) {
	brackets, dashes := strings.Repeat("[{", 60), strings.Repeat("- ", 90)
	said, _ := json.Marshal(map[string]any{"type": "object", "properties": map[string]any{
		brackets:  map[string]any{"type": "string"},
		dashes:    map[string]any{"type": "string"},
		"listed":  map[string]any{"enum": []string{brackets, dashes}},
		"comment": map[string]any{"type": "string", "pattern": "(?=" + brackets},
	}})
	read := mustRun(t, mustDraft(t, api(string(said)), ""))
	fields := map[string]recipe.Field{}
	for _, field := range read.Entities[0].Fields {
		fields[field.Name] = field
	}
	if len(fields) != 4 || fields[brackets].Name == "" || fields[dashes].Name == "" ||
		!slices.Equal(fields["listed"].Values, []string{brackets, dashes}) {
		t.Errorf("the recipe reads back as %q", names(read.Entities[0]))
	}
}

// TestAnExpressionTooLargeToUseIsNamed covers patterns that are short to write
// and unfold into more than is worth matching, alone and together.
func TestAnExpressionTooLargeToUseIsNamed(t *testing.T) {
	const unused = "Not checked against the pattern"
	if made := mustDraft(t, api(record("code", `{"type":"string","pattern":"`+strings.Repeat("(a?){1000}", 20)+`"}`)), ""); !strings.Contains(made.Text, unused) {
		t.Errorf("the recipe says nothing about a pattern it did not use\n%s", made.Text)
	}
	properties := map[string]any{}
	for at := range 60 {
		properties[fmt.Sprintf("f%d", at)] = map[string]any{"type": "string", "pattern": "^[^x]{0,1000}[^y]{0,1000}[^z]{0,1000}$"}
	}
	said, _ := json.Marshal(map[string]any{"type": "object", "properties": properties})
	made := mustDraft(t, api(string(said)), "")
	mustRun(t, made)
	if count := strings.Count(made.Text, unused); count == 0 || count == len(properties) {
		t.Errorf("%d of %d patterns were not used, and it should be some of them", count, len(properties))
	}
}

// TestListsInsideListsStayFewRecords holds a recipe to a number of records a
// person would send: a thousand in each of a thousand is a million in one body.
func TestListsInsideListsStayFewRecords(t *testing.T) {
	list := func(least int, inside string) string {
		return fmt.Sprintf(`{"type":"array","minItems":%d,"items":{"type":"object","properties":{"n":{"type":"integer"}%s}}}`, least, inside)
	}
	outer := list(500, `,"inner":`+list(400, "")+`,"few":`+list(2, "")+`,"huge":`+list(2_000_000_000, ""))
	if _, err := drafted(api(record("outer", outer)), ""); err == nil || !strings.Contains(err.Error(), "nothing but lists") {
		t.Errorf("a body that is only a list is refused with %v", err)
	}
	made := mustDraft(t, api(`{"type":"object","properties":{"n":{"type":"integer"},"outer":`+outer+`}}`), "")
	mustRun(t, made)
	var out []string
	for _, one := range made.LeftOut {
		out = append(out, one.Name)
	}
	if !slices.Equal(out, []string{"outer.inner", "outer.huge"}) || !strings.Contains(made.Text, "500-500") || !strings.Contains(made.Text, "2-2") {
		t.Errorf("left out %q\n%s", out, made.Text)
	}
}

// TestAnOperationIsFoundByItsNameOrItsAddress covers what a person types.
func TestAnOperationIsFoundByItsNameOrItsAddress(t *testing.T) {
	const body = `{"content":{"application/json":{"schema":{"type":"object","properties":{"a":{"type":"string"}}}}}}`
	document, err := openapi.Read("api.json", []byte(`{"openapi":"3.0.0","paths":{
		"/a":{"post":{"operationId":"one","requestBody":`+body+`},"get":{"operationId":"look"}},
		"/b":{"put":{"requestBody":`+body+`}},
		"/c":{"post":{"operationId":"twice","requestBody":`+body+`},"put":{"operationId":"twice","requestBody":`+body+`}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	for wanted, address := range map[string]string{"one": "POST /a", " one ": "POST /a", "post /a": "POST /a", "PUT  /b": "PUT /b",
		"PUT /c": "PUT /c"} {
		found, err := draft.Choose(document, wanted)
		if err != nil || found.Address() != address {
			t.Errorf("%q found %q, %v", wanted, found.Address(), err)
		}
	}
	for wanted, told := range map[string]string{"": `one, "PUT /b", twice, twice`, "two": `one, "PUT /b"`, "twice": "by its method and path",
		"look": "sends one with POST", "POST": "choose from", "/a": "choose from"} {
		_, err := draft.Choose(document, wanted)
		if fault.KindOf(err) != fault.Usage || !strings.Contains(fault.InsteadOf(err), told) {
			t.Errorf("%q gives %v, with the advice %q", wanted, err, fault.InsteadOf(err))
		}
	}
}

// TestTheRequestsOfADraftCanBeSent holds the address in the command shown to
// what the requests take, whatever the path holds.
func TestTheRequestsOfADraftCanBeSent(t *testing.T) {
	schema := `{"content":{"application/json":{"schema":{"type":"object","properties":{"a":{"type":"string"}}}}}}`
	for _, one := range []struct{ server, path, address string }{
		{"https://api.shop.example/v1/", "/a", "https://api.shop.example/v1/a"},
		{"/v1", "/a", "http://localhost:8080/a"},
		{"https://api.shop.example", "/shops/{shop}/a/{id}", "https://api.shop.example/shops/1/a/1"},
		{"https://api.shop.example", "/a b", "http://localhost:8080/customers"},
		{"https://me:secret@api.shop.example", "/a/{id}", "http://localhost:8080/a/1"},
		{"https://api.shop.example/`v1`", "/a", "http://localhost:8080/a"},
		{"https://api.shop.example", "/" + strings.Repeat("a", 5000), "http://localhost:8080/customers"},
	} {
		server, _ := json.Marshal(one.server)
		path, _ := json.Marshal(one.path)
		made := mustDraft(t, `{"openapi":"3.0.0","servers":[{"url":`+string(server)+`}],"paths":{`+string(path)+
			`:{"post":{"requestBody":`+schema+`}}}}`, "")
		if made.Send.Address != one.address || requests.CheckAddress(made.Send.Address) != nil {
			t.Errorf("%s%.40s is sent to %q", one.server, one.path, made.Send.Address)
		}
		if strings.Contains(strings.Join(append(made.Notes(), made.Text), ""), "secret") {
			t.Error("a password in the description was copied")
		}
	}
}

// FuzzWrite looks for a description whose recipe cannot be read back or run.
// Text the reader refuses is no failure, and a recipe that does not read is.
func FuzzWrite(f *testing.F) {
	f.Add("email", "^[a-z]+@", "email", "a", 0, 40, false)
	f.Add("a\nseed: x", `^[A-Z]{3}-\d+$`, "date-time", "yes", 3, 0, true)
	f.Add("phone", `^(\+48)?(\d{3} ){2}`, "", "=1+1", 200, 90000, false)
	f.Add("customers", `[^a]|b*(c+)*`, "ipv4", "\x1b[2J", -1, -5, true)
	f.Add("phone", "^({){90}$", "", "- - - - - ", 39, 90160, true)
	f.Add("plan", "", "", "", 0, 0, false)
	f.Add("plan", "", "", "0", 0, 1, false)
	f.Fuzz(func(t *testing.T, name, pattern, form, value string, least, most int, nested bool) {
		property := map[string]any{"type": "string", "pattern": pattern, "format": form, "minLength": least, "maxLength": most}
		body := map[string]any{"type": "object", "required": []string{name}, "properties": map[string]any{
			name: property, "listed": map[string]any{"enum": []any{value, least}}, "n": map[string]any{"type": "number", "minimum": least,
				"exclusiveMaximum": most, "multipleOf": 0.5}, "plain": map[string]any{"type": "string"}}}
		if nested {
			body["properties"].(map[string]any)["rows"] = map[string]any{"type": "array", "minItems": least, "items": map[string]any{
				"type": "object", "properties": map[string]any{name: property}}}
			body["properties"].(map[string]any)["in"] = map[string]any{"type": "object", "properties": map[string]any{name: property}}
		}
		said, err := json.Marshal(body)
		if err != nil {
			t.Skip()
		}
		made, err := drafted(api(string(said)), "")
		if err != nil {
			if fault.KindOf(err) == fault.Runtime {
				t.Fatal(err)
			}
			return
		}
		if _, err := runs(made.Text); err != nil {
			t.Fatalf("%v\n%s", err, made.Text)
		}
	})
}
