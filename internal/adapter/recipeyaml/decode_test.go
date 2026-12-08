package recipeyaml_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/donislawdev/qadatagenerator/internal/adapter/recipeyaml"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
)

// partsOf returns the four pieces of a problem with their names, in a fixed
// order, so a failure says which piece grew.
func partsOf(found recipe.Problem) []struct{ name, text string } {
	return []struct{ name, text string }{
		{"where", found.Where}, {"what", found.What},
		{"allowed", found.Allowed}, {"hint", found.Hint},
	}
}

// oneRecipe is the smallest usable recipe, used by the layout tests below.
const oneRecipe = "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y }\n"

// # Why a mark from Notepad is ordinary rather than exotic
//
// Notepad on Windows writes a byte order mark by default, and the people this
// tool is for are testers on Windows. A recipe arriving with one was written
// normally.
//
// Measured before this was stripped: the mark became part of the first key, so
// the recipe was refused for not declaring a schema version, and the hint told
// the reader to add a line that was already the first line of their file. The
// second message, which named the real culprit, was unreadable because the
// mark does not render.
func TestARecipeSavedByNotepadIsRead(t *testing.T) {
	marked := append([]byte{0xEF, 0xBB, 0xBF}, oneRecipe...)

	if result := recipeyaml.Decode(marked); !result.Valid() {
		t.Fatalf("a recipe carrying a byte order mark was refused: %+v", result.Problems)
	}

	// Only the leading one. Further into the file it is ordinary text that a
	// value has every right to carry, and quietly eating it would change
	// somebody's data.
	inValue := "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: \"y\uFEFFz\" }\n"
	if result := recipeyaml.Decode([]byte(inValue)); !result.Valid() {
		t.Fatalf("a mark inside a value was treated as a problem: %+v", result.Problems)
	}
}

// # The silence this closes
//
// The decoder takes the first document of a file and drops the rest without a
// word. Measured before this guard: a file declaring two entities reported one
// entity, no problems and exit zero. Somebody gets half the recipe they wrote
// and a run that says everything went well.
// The tables a recipe asks the SQL form to create reach the model, and a
// recipe that does not ask for them asks for none.
func TestTablesAskedForInARecipeReachTheModel(t *testing.T) {
	base := "version: \"0.1\"\nentities:\n  a:\n    count: 1\n    fields:\n      x: { type: integer }\n" +
		"output:\n  format: sql\n  dialect: sqlite\n"
	for _, given := range []struct {
		lines string
		want  bool
	}{{"", false}, {"  create_tables: true\n", true}, {"  create_tables: false\n", false}} {
		result := recipeyaml.Decode([]byte(base + given.lines))
		if !result.Valid() {
			t.Fatalf("%q was refused: %+v", given.lines, result.Problems)
		}
		if result.Recipe.Output.CreateTables != given.want {
			t.Errorf("%q read as create_tables %v", given.lines, result.Recipe.Output.CreateTables)
		}
	}
}

func TestAFileHoldingTwoRecipesIsRefusedRatherThanHalfRead(t *testing.T) {
	two := oneRecipe + "---\n" + strings.Replace(oneRecipe, "  a:", "  b:", 1)

	result := recipeyaml.Decode([]byte(two))
	if result.Valid() {
		t.Fatal("a file holding two recipes was accepted, so half of it was dropped without a word")
	}
	if len(result.Problems) != 1 || !strings.Contains(result.Problems[0].What, "holds 2 recipes") {
		t.Fatalf("expected one problem naming the count, got %+v", result.Problems)
	}
}

// The other half of the same rule, and it is the half that is easy to get
// wrong. Counting raw documents rather than the ones carrying content refuses
// layouts somebody had every right to write, which was measured here rather
// than taken from a neighbouring project that hit a different shape of it.
func TestTheLayoutsThatAreStillOneRecipeKeepWorking(t *testing.T) {
	layouts := []struct{ name, text string }{
		{"a bare recipe", oneRecipe},
		{"a leading separator", "---\n" + oneRecipe},
		{"a leading comment before a separator", "# header\n---\n" + oneRecipe},
		{"a trailing separator", oneRecipe + "---\n"},
		{"a trailing comment", oneRecipe + "# footer\n"},
	}

	for _, layout := range layouts {
		t.Run(layout.name, func(t *testing.T) {
			if result := recipeyaml.Decode([]byte(layout.text)); !result.Valid() {
				t.Fatalf("refused: %+v", result.Problems)
			}
		})
	}
}

// # The finding this exists for, found by review rather than by a test
//
// A recipe is untrusted input and it has a size limit. The report about it had
// none. Measured on 2026-08-02: two hundred kilobytes of value in, two hundred
// kilobytes of message out, and with the machine readable flag that lands on
// the data channel where somebody's pipeline parses it.
func TestALongValueDoesNotComeBackAsALongMessage(t *testing.T) {
	long := strings.Repeat("A", 100_000)
	result := recipeyaml.Decode([]byte("version: \"" + long + "\"\n"))

	if result.Valid() {
		t.Fatal("a schema version this build does not speak was accepted")
	}
	if len(result.Problems) == 0 {
		t.Fatal("no problem was reported, so this test is measuring nothing")
	}
	for _, found := range result.Problems {
		for _, part := range partsOf(found) {
			if size := utf8.RuneCountInString(part.text); size > 260 {
				t.Errorf("the %s of a problem is %d characters, so the report grows with the input",
					part.name, size)
			}
		}
	}
}

// The report is what a pipeline parses, so a message cut in the middle of a
// character would put invalid UTF-8 into a public contract. Polish names,
// emoji and every alphabet this tool exists to generate are multi byte.
func TestShorteningAMessageNeverSplitsACharacter(t *testing.T) {
	long := strings.Repeat("ł", 100_000)
	result := recipeyaml.Decode([]byte("version: \"" + long + "\"\n"))

	if len(result.Problems) == 0 {
		t.Fatal("no problem was reported, so this test is measuring nothing")
	}
	for _, found := range result.Problems {
		for _, part := range partsOf(found) {
			if !utf8.ValidString(part.text) {
				t.Errorf("the %s of a problem is not valid UTF-8, so a character was cut in half", part.name)
			}
		}
	}
}

// The shape the format document describes has to be readable, or the document
// is describing something this build does not accept.
func TestTheDocumentedShapeIsAccepted(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "documented.yaml"))
	if err != nil {
		t.Fatalf("cannot read the fixture: %v", err)
	}
	result := recipeyaml.Decode(data)
	if !result.Valid() {
		for _, found := range result.Problems {
			t.Errorf("%s: %s", found.Where, found.What)
		}
		t.FailNow()
	}

	if got := len(result.Recipe.Entities); got != 3 {
		t.Fatalf("expected three entities, got %d", got)
	}
	if result.Recipe.Seed != "release-2026-08" {
		t.Errorf("the seed did not survive: %q", result.Recipe.Seed)
	}
}

// A bound is kept as the decimal text of the number written, which is what
// lets whoever makes the value count its places and hold a large whole number
// exactly. A whole number written with a point loses only the point.
func TestABoundIsKeptAsTheNumberWritten(t *testing.T) {
	result := decode(t, `
version: "0.1"
entities:
  line:
    count: 3
    fields:
      quantity: { type: integer, min_value: 1, max_value: 999999999999999999 }
      refund:   { type: decimal, min_value: -5.25, max_value: 0 }
      rate:     { type: decimal, max_value: 2.0 }
`)
	line, _ := result.Recipe.Entity("line")
	for _, want := range []struct{ field, low, high string }{
		{"quantity", "1", "999999999999999999"},
		{"refund", "-5.25", "0"},
		{"rate", "", "2"},
	} {
		got, _ := line.Field(want.field)
		if got.MinValue != want.low || got.MaxValue != want.high {
			t.Errorf("%s is bounded by %q and %q, and the recipe wrote %q and %q",
				want.field, got.MinValue, got.MaxValue, want.low, want.high)
		}
	}
}

// A list under values is where a value comes from on its own, and a type
// beside it says what every entry is (DEC-266). Until 2026-10-26 the reader
// carried the list and refused the field for naming no source.
func TestAListUnderValuesIsASourceOnItsOwnOrWithAType(t *testing.T) {
	result := decode(t, `
version: "0.1"
entities:
  account:
    count: 3
    fields:
      status: { values: ["active", "closed", "frozen"] }
      tier:   { type: integer, values: ["1", "2"] }
`)
	account, _ := result.Recipe.Entity("account")
	status, _ := account.Field("status")
	if strings.Join(status.Values, ",") != "active,closed,frozen" {
		t.Errorf("the list did not reach the model in the order written: %q", status.Values)
	}
	if tier, _ := account.Field("tier"); tier.Type != "integer" || len(tier.Values) != 2 {
		t.Errorf("the type beside the list was lost: %+v", tier)
	}
}

// Column order follows the recipe, so a field list that comes back sorted
// would quietly reorder somebody's output.
func TestFieldOrderIsTheOrderTheUserWrote(t *testing.T) {
	result := decode(t, `
version: "0.1"
entities:
  customer:
    fields:
      zeta:  { generator: a }
      alpha: { generator: b }
      mid:   { generator: c }
`)
	entity := result.Recipe.Entities[0]
	want := []string{"zeta", "alpha", "mid"}
	got := entity.FieldNames()
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("expected %v, got %v", want, got)
	}
}

// A person fixing a recipe wants the list, not one line at a time.
func TestEveryProblemIsReportedAtOnce(t *testing.T) {
	result := recipeyaml.Decode([]byte(`
version: "0.1"
nonsense: 1
entities:
  customer:
    count: -1
    fields:
      a: {}
      b: { generator: x, expression: "y" }
`))
	if len(result.Problems) < 4 {
		for _, found := range result.Problems {
			t.Logf("%s: %s", found.Where, found.What)
		}
		t.Fatalf("expected at least four problems in one pass, got %d", len(result.Problems))
	}
}

func TestProblems(t *testing.T) {
	cases := []struct {
		name  string
		yaml  string
		where string
		what  string
	}{
		{
			name:  "a number where the schema version belongs",
			yaml:  "version: 1.0\nentities:\n  a:\n    fields:\n      x: { generator: y }\n",
			where: "version",
			what:  "has to be text",
		},
		{
			name:  "a seed YAML read as octal",
			yaml:  "version: \"0.1\"\nseed: 010\nentities:\n  a:\n    fields:\n      x: { generator: y }\n",
			where: "seed",
			// The message shows the 8 the user never wrote, which is the
			// whole reason a number is refused here.
			//
			// This used to be caught only because a seed has to be text, so a
			// number in that place was a type error. A count is a number, so
			// the same spelling went through: measured on 2026-08-12 through
			// the built binary, count: 010 produced eight rows and exit code
			// nought. Every number is now checked by how it was written, and
			// this case is answered by that check rather than by the type.
			what: "is read as 8",
		},
		{
			name:  "a count YAML read as octal, which used to pass silently",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    count: 010\n    fields:\n      x: { generator: y }\n",
			where: "entities.a.count",
			what:  "written as 010 is read as 8",
		},
		{
			name:  "a number written in hexadecimal",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    count: 0x10\n    fields:\n      x: { generator: y }\n",
			where: "entities.a.count",
			what:  "is read as 16",
		},
		{
			name:  "a number carrying digit separators",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    count: 1_0\n    fields:\n      x: { generator: y }\n",
			where: "entities.a.count",
			what:  "is read as 10",
		},
		{
			name:  "a schema version this build does not speak",
			yaml:  "version: \"9.9\"\nentities:\n  a:\n    fields:\n      x: { generator: y }\n",
			where: "version",
			what:  "does not speak recipe schema 9.9",
		},
		{
			name:  "no schema version at all",
			yaml:  "entities:\n  a:\n    fields:\n      x: { generator: y }\n",
			where: "version",
			what:  "does not say which schema version",
		},
		{
			name:  "an unknown key at the top",
			yaml:  "version: \"0.1\"\nentitites:\n  a: {}\n",
			where: "entitites",
			what:  "no such key",
		},
		{
			name:  "an unknown key in an entity",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    countt: 5\n    fields:\n      x: { generator: y }\n",
			where: "entities.a.countt",
			what:  "no such key",
		},
		{
			name:  "an unknown key in the output",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y }\noutput:\n  compression: none\n",
			where: "output.compression",
			what:  "no such key",
		},
		{
			name:  "a locale with no providers behind it",
			yaml:  "version: \"0.1\"\nlocale: de-DE\nentities:\n  a:\n    fields:\n      x: { generator: y }\n",
			where: "locale",
			what:  "does not know de-DE",
		},
		// Refused since 2026-10-26 (DEC-266) while conditions are not
		// evaluated. It used to pass with a warning, and the run damaged every
		// row, the ones the condition left out included.
		{
			name:  "a condition on which rows to damage",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y }\npolicy:\n  layers: [L2]\n  only_when: \"false\"\n",
			where: "policy.only_when",
			what:  "does not evaluate conditions yet",
		},
		// The three delimiters since 2026-10-26. The first passed validate and
		// was refused by generate, the other two passed both and wrote a file
		// whose records and fields could not be told apart.
		{
			name:  "a delimiter of two characters",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y }\noutput:\n  delimiter: ab\n",
			where: "output.delimiter",
			what:  "other than a quote or a line end",
		},
		{
			name:  "a line feed for a delimiter",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y }\noutput:\n  delimiter: \"\\n\"\n",
			where: "output.delimiter",
			what:  "other than a quote or a line end",
		},
		{
			name:  "a quote for a delimiter",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y }\noutput:\n  delimiter: '\"'\n",
			where: "output.delimiter",
			what:  "other than a quote or a line end",
		},
		{
			name:  "a format this build cannot write",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y }\noutput:\n  format: xlsx\n",
			where: "output.format",
			what:  "does not know xlsx",
		},
		{
			name:  "a field with nowhere for its value to come from",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { unique: true }\n",
			where: "entities.a.fields.x",
			what:  "does not say where its value comes from",
		},
		{
			name:  "a field with two sources",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: g, expression: \"e\" }\n",
			where: "entities.a.fields.x",
			what:  "says twice where its value comes from",
		},
		{
			name:  "a share without a percent sign",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: g, empty: \"15\" }\n",
			where: "entities.a.fields.x.empty",
			what:  "has to end with a percent sign",
		},
		{
			name:  "a share outside the range",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: g, empty: 150% }\n",
			where: "entities.a.fields.x.empty",
			what:  "outside nought to a hundred",
		},
		{
			name:  "a count below zero",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    count: -1\n    fields:\n      x: { generator: y }\n",
			where: "entities.a.count",
			what:  "below zero",
		},
		{
			name:  "a rule tying a field that does not exist",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y }\n    consistency:\n      - x matches: ghost\n",
			where: "entities.a.consistency[0]",
			what:  "no field ghost",
		},
		{
			name:  "a way of following a field that does not exist",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y }\n    consistency:\n      - x wibbles: x\n",
			where: "entities.a.consistency[0]",
			what:  "no such way of following",
		},
		{
			name:  "a relation to an entity that was never declared",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    belongs_to: { ghost: 0-5 }\n    fields:\n      x: { generator: y }\n",
			where: "entities.a.belongs_to.ghost",
			what:  "no such entity",
		},
		{
			name:  "a range that runs backwards",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y }\n  b:\n    belongs_to: { a: 5-1 }\n    fields:\n      y: { generator: y }\n",
			where: "entities.b.belongs_to.a",
			what:  "runs backwards",
		},
		{
			name:  "an expression reaching a parent that is not declared",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { expression: \"${ghost.name}\" }\n",
			where: "entities.a.fields.x.expression",
			what:  "does not belong to ghost",
		},
		{
			name:  "an expression reaching a field the parent does not have",
			yaml:  "version: \"0.1\"\nentities:\n  p:\n    fields:\n      real: { generator: y }\n  c:\n    belongs_to: { p: 0-1 }\n    fields:\n      x: { expression: \"${p.ghost}\" }\n",
			where: "entities.c.fields.x.expression",
			what:  "p has no field ghost",
		},
		{
			name:  "a file that is not YAML at all",
			yaml:  "version: \"0.1\"\n  bad indentation\n",
			where: "",
			what:  "line 2 is not valid YAML",
		},
		{
			name:  "an empty file",
			yaml:  "",
			where: "",
			what:  "the recipe is empty",
		},
		{
			name:  "a recipe with no entities",
			yaml:  "version: \"0.1\"\n",
			where: "entities",
			what:  "declares no entities",
		},
		{
			name:  "a primary key naming a field that does not exist",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    primary_key: ghost\n    fields:\n      x: { generator: y }\n",
			where: "entities.a.primary_key",
			what:  "has no field ghost",
		},
		{
			name:  "a primary key naming the same field twice",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    primary_key: [x, x]\n    fields:\n      x: { generator: y }\n",
			where: "entities.a.primary_key",
			what:  "names x twice",
		},
		{
			name:  "a field that is required and also asked to be empty",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y, required: true, empty: 15% }\n",
			where: "entities.a.fields.x",
			what:  "required and is also asked to be empty",
		},
		{
			// 🔴 An empty value is a value, so the second row given one repeats
			// the first. The run never noticed because emptiness is decided
			// before uniqueness is asked, so the column came out holding
			// nothing but empty values under a heading declaring every one of
			// them different, and the run ended with nought.
			name:  "a field that must be unique and is also asked to be empty",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y, unique: true, empty: 100% }\n",
			where: "entities.a.fields.x",
			what:  "unique and is also asked to be empty",
		},
		{
			name:  "a maximum length of nothing",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y, max_length: 0 }\n",
			where: "entities.a.fields.x.max_length",
			what:  "not above zero",
		},
		{
			// 🔴 A limit is not only described, it is built. Damage that goes
			// past it puts that many characters in one cell, and until the
			// ceiling existed the format took any number the machine could hold.
			name:  "a maximum length larger than a value could be built to reach",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y, max_length: 1000001 }\n",
			where: "entities.a.fields.x.max_length",
			what:  "larger than this build will build a value to reach",
		},
		{
			name:  "a unit for a length that was never declared",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y, counted_in: bytes }\n",
			where: "entities.a.fields.x.counted_in",
			what:  "does not declare",
		},
		{
			name:  "a unit this build does not know",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y, max_length: 10, counted_in: furlongs }\n",
			where: "entities.a.fields.x.counted_in",
			what:  "does not know furlongs",
		},
		{
			// validate called this usable while generate refused it, which
			// the writer's rule asked here now settles.
			name:  "an encoding this build does not write",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y }\noutput:\n  encoding: windows-1250\n",
			where: "output.encoding",
			what:  "this build writes UTF-8",
		},
		{
			// A guess would be a file that changes values in every database
			// but the guessed one (DEC-341), so the line that was written is
			// the one the refusal points at.
			name:  "the sql form without a database",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y }\noutput:\n  format: sql\n",
			where: "output.format",
			what:  "does not say which",
		},
		{
			name:  "a database the sql form does not write for",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y }\noutput:\n  format: sql\n  dialect: oracle\n",
			where: "output.dialect",
			what:  "oracle",
		},
		{
			name:  "tables asked for in words",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y }\noutput:\n  create_tables: \"yes\"\n",
			where: "output.create_tables",
			what:  "true or false",
		},
		{
			name:  "a bound written as text",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { type: integer, max_value: \"100\" }\n",
			where: "entities.a.fields.x.max_value",
			what:  "gives the text \"100\"",
		},
		{
			name:  "a bound YAML reads as infinity",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { type: decimal, min_value: -.inf }\n",
			where: "entities.a.fields.x.min_value",
			what:  "has to be a number",
		},
		{
			name:  "a bound with a point too large to arrive as written",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { type: decimal, max_value: 12345678901234.5 }\n",
			where: "entities.a.fields.x.max_value",
			what:  "read exactly only when it is written without a decimal point",
		},
		{
			name:  "a bound beside a generator",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y, max_value: 5 }\n",
			where: "entities.a.fields.x.max_value",
			what:  "takes its value from the generator y",
		},
		{
			name:  "a bound beside a list",
			yaml:  "version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { type: integer, values: [\"1\", \"2\"], min_value: 1 }\n",
			where: "entities.a.fields.x.min_value",
			what:  "takes its value from the list under values",
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			result := recipeyaml.Decode([]byte(test.yaml))
			for _, found := range result.Problems {
				if found.Where == test.where && strings.Contains(found.What, test.what) {
					return
				}
			}
			for _, found := range result.Problems {
				t.Logf("got %q: %s", found.Where, found.What)
			}
			t.Fatalf("no problem at %q saying %q", test.where, test.what)
		})
	}
}

// The position in a message has to name the rule the user wrote. A rule that
// could not be read leaves no entry behind it, so counting entries afterwards
// would send somebody to the wrong line.
func TestARuleThatCouldNotBeReadDoesNotShiftThePositions(t *testing.T) {
	result := recipeyaml.Decode([]byte(`
version: "0.1"
entities:
  a:
    fields:
      x: { generator: y }
    consistency:
      - x wibbles: x
      - x matches: ghost
`))
	var found bool
	for _, problem := range result.Problems {
		if problem.Where == "entities.a.consistency[1]" && strings.Contains(problem.What, "ghost") {
			found = true
		}
		if problem.Where == "entities.a.consistency[0]" && strings.Contains(problem.What, "ghost") {
			t.Fatal("the second rule was reported as the first")
		}
	}
	if !found {
		t.Fatal("the problem in the second rule was not reported against it")
	}
}

// One bad line must not hide a second problem on the same line, because that
// turns one fix into two rounds.
func TestABadRangeDoesNotHideAMissingParent(t *testing.T) {
	result := recipeyaml.Decode([]byte(`
version: "0.1"
entities:
  a:
    belongs_to: { ghost: 5-1 }
    fields:
      x: { generator: y }
`))
	var backwards, missing bool
	for _, problem := range result.Problems {
		backwards = backwards || strings.Contains(problem.What, "runs backwards")
		missing = missing || strings.Contains(problem.What, "no such entity")
	}
	if !backwards || !missing {
		t.Fatalf("expected both problems, got backwards=%v missing=%v", backwards, missing)
	}
}

// A generator setting cannot be checked before the generators exist. Carrying
// it in silence would let a misspelled unique turn itself off without a word.
func TestGeneratorSettingsAreCarriedAndReportedAsUnchecked(t *testing.T) {
	result := decode(t, `
version: "0.1"
entities:
  a:
    fields:
      x: { generator: birth_date, age: 18-75, uniqe: true }
`)
	field := result.Recipe.Entities[0].Fields[0]
	if len(field.Parameters) != 2 {
		t.Fatalf("expected both settings to be carried, got %+v", field.Parameters)
	}
	var sawMisspelling bool
	for _, skipped := range result.Unchecked {
		if strings.Contains(skipped.Where, "uniqe") {
			sawMisspelling = true
		}
	}
	if !sawMisspelling {
		t.Fatal("a misspelled generic key has to be visible, not swallowed as a setting")
	}
}

// A reference that is not a field may be a value the tool supplies. Saying so
// beats calling it an error and beats saying nothing.
func TestAnUnresolvedReferenceIsReportedAsUnchecked(t *testing.T) {
	result := decode(t, `
version: "0.1"
entities:
  a:
    fields:
      x: { expression: "${random_domain}" }
`)
	if len(result.Unchecked) != 1 || !strings.Contains(result.Unchecked[0].What, "random_domain") {
		t.Fatalf("expected one note about the reference, got %+v", result.Unchecked)
	}
}

func TestTheSchemaViewShowsLessThanTheModel(t *testing.T) {
	result := decode(t, `
version: "0.1"
entities:
  p:
    fields:
      k: { type: uuid, unique: true }
  c:
    belongs_to: { p: 0-5 }
    fields:
      v: { generator: g, age: 18-75 }
      w: { type: date }
    consistency:
      - v matches: w
`)
	var view recipe.SchemaView = result.Recipe
	if names := view.EntityNames(); strings.Join(names, ",") != "p,c" {
		t.Fatalf("expected the declared order, got %v", names)
	}
	fields := view.FieldsOf("c")
	if len(fields) != 2 || fields[0].Name != "v" || fields[1].Name != "w" {
		t.Fatalf("unexpected fields: %+v", fields)
	}
	parents := view.ParentsOf("c")
	if len(parents) != 1 || parents[0].Entity != "p" || parents[0].Max != 5 {
		t.Fatalf("unexpected parents: %+v", parents)
	}
	if rules := view.RulesOf("c"); len(rules) != 1 || rules[0].Kind != recipe.Matches {
		t.Fatalf("unexpected rules: %+v", rules)
	}
	if view.FieldsOf("nobody") != nil {
		t.Error("an entity that does not exist has no fields rather than a guess")
	}
}

// The three constraints a mutator needs in order to break them have to reach
// the engine, and the engine reads the schema view rather than the recipe.
func TestTheConstraintsAMutatorBreaksReachTheSchemaView(t *testing.T) {
	result := decode(t, `
version: "0.1"
entities:
  customer:
    primary_key: [id, branch]
    fields:
      id:     { type: uuid }
      branch: { type: integer }
      name:   { generator: n, required: true, max_length: 30 }
      note:   { generator: n, max_length: 64, counted_in: bytes }
      status: { type: enum, values: [new, active, closed] }
`)
	var view recipe.SchemaView = result.Recipe

	if key := view.PrimaryKeyOf("customer"); strings.Join(key, ",") != "id,branch" {
		t.Errorf("the key has to keep the order it was written in, got %v", key)
	}
	if view.PrimaryKeyOf("nobody") != nil {
		t.Error("an entity that does not exist has no key rather than a guess")
	}

	byName := map[string]recipe.FieldInfo{}
	for _, field := range view.FieldsOf("customer") {
		byName[field.Name] = field
	}

	name := byName["name"]
	if !name.Required || name.MaxLength != 30 {
		t.Errorf("the declared constraints did not survive: %+v", name)
	}
	// Left unwritten in the recipe, so the default has to appear rather than
	// an empty unit the engine would have to interpret for itself.
	if name.LengthUnit != recipe.Characters {
		t.Errorf("expected the default unit, got %q", name.LengthUnit)
	}
	if unit := byName["note"].LengthUnit; unit != recipe.Bytes {
		t.Errorf("expected bytes, got %q", unit)
	}
	if values := byName["status"].Values; strings.Join(values, ",") != "new,active,closed" {
		t.Errorf("the declared value set did not reach the view: %v", values)
	}

	// A field with no limit has to be distinguishable from one limited to
	// zero, which is why the flag exists beside the number.
	if byName["id"].HasMaxLength {
		t.Error("a field without a limit reports one")
	}
}

// A share of zero and a required field are different statements, and the
// contradiction check must not collapse them. This is the degenerate input
// that a naive check would reject.
func TestRequiredWithAnExplicitShareOfNothingIsLegal(t *testing.T) {
	result := recipeyaml.Decode([]byte(`
version: "0.1"
entities:
  a:
    fields:
      x: { generator: y, required: true, empty: 0% }
`))
	for _, found := range result.Problems {
		t.Errorf("expected no problem, got %s: %s", found.Where, found.What)
	}
	field := result.Recipe.Entities[0].Fields[0]
	if !field.Required || !field.HasEmptyShare || field.EmptyShare != 0 {
		t.Fatalf("both statements have to survive: %+v", field)
	}
}

func decode(t *testing.T, source string) recipeyaml.Result {
	t.Helper()
	result := recipeyaml.Decode([]byte(source))
	if !result.Valid() {
		for _, found := range result.Problems {
			t.Errorf("%s: %s", found.Where, found.What)
		}
		t.FailNow()
	}
	return result
}

// A recipe arrives from somebody else's repository, so in a pipeline it can
// come through a pull request. Reading a deliberately nested document costs
// time growing with the square of its size, and that cost belongs to the YAML
// library rather than to anything here, so the only lever is the size of the
// input before the parser sees it.
// 🔴 The filler is an ordinary letter and it used to be an open bracket. That
// change is not tidying, it is the fix for a test that could take the machine
// down with it.
//
// Measured on 2026-08-02: the parser needs memory growing with the SQUARE of
// how deeply square brackets nest, so this payload cost about ninety gigabytes
// whenever anything let it reach the parser. Nothing did during an ordinary
// run, since the size limit refuses it first. The mutation that proves the
// size limit works removes exactly that refusal, and on the run that followed
// the operating system killed the process. It killed the owner's session too.
//
// The lesson is worth more than the fix: a test payload built to be expensive
// is a loaded weapon pointed at whoever mutates the guard in front of it. This
// one proves the limit by the MESSAGE it produces, which needs no expense at
// all.
func TestARecipeTooLargeToReadIsRefusedBeforeParsing(t *testing.T) {
	oversized := make([]byte, recipeyaml.MaxSize+1)
	for i := range oversized {
		oversized[i] = 'a'
	}

	start := time.Now()
	result := recipeyaml.Decode(oversized)
	elapsed := time.Since(start)

	if result.Valid() {
		t.Fatal("a recipe past the limit was accepted")
	}
	if len(result.Problems) != 1 || !strings.Contains(result.Problems[0].What, "larger than") {
		t.Fatalf("expected one problem naming the limit, got %+v", result.Problems)
	}
	// The refusal has to be cheap. Taking the slow path and then refusing
	// would leave the cost this exists to avoid.
	if elapsed > time.Second {
		t.Errorf("the refusal took %v, so the parser was handed the input after all", elapsed)
	}

	// One byte under the limit still goes to the parser, or the guard would be
	// refusing things nobody asked it to.
	fine := recipeyaml.Decode([]byte("version: \"0.1\"\nentities:\n  a:\n    fields:\n      x: { generator: y }\n"))
	if !fine.Valid() {
		t.Fatalf("an ordinary recipe was refused: %+v", fine.Problems)
	}
}

// # The hole this closes, and the size limit did not close it
//
// The size limit was set from a measurement of time. Memory was never measured
// and it behaves worse: it grows with the square of how deeply square brackets
// nest, on that one shape and no other.
//
// Measured on 2026-08-02, before this guard existed:
//
//	8 000 brackets    8 kB   101 MB
//	16 000 brackets  16 kB   406 MB
//
// So a sixteen kilobyte recipe, comfortably inside a two hundred and fifty six
// kilobyte limit, already cost four hundred megabytes, and one at the limit
// cost tens of gigabytes. A recipe arrives through a pull request. That is the
// user's build machine killed by the operating system, which is the failure
// the threat model names first and the one that says least about why.
//
// The payload here is deliberately modest. It is seventy eight times over the
// limit, which proves the guard, and costs a few tens of megabytes if somebody
// ever mutates the guard away. A test may not be a weapon.
func TestARecipeNestedTooDeeplyIsRefusedBeforeParsing(t *testing.T) {
	nested := []byte(strings.Repeat("[", 5000))

	start := time.Now()
	result := recipeyaml.Decode(nested)
	elapsed := time.Since(start)

	if result.Valid() {
		t.Fatal("a recipe nested past the limit was accepted")
	}
	if len(result.Problems) != 1 || !strings.Contains(result.Problems[0].What, "nests brackets") {
		t.Fatalf("expected one problem naming the nesting, got %+v", result.Problems)
	}
	if elapsed > time.Second {
		t.Errorf("the refusal took %v, so the parser was handed the input after all", elapsed)
	}

	// Nesting a recipe actually uses has to survive, or the guard is refusing
	// the format rather than an attack. A consistency rule is one level deep
	// and a list of values inside one is two.
	fine := recipeyaml.Decode([]byte(
		"version: \"0.1\"\nentities:\n  a:\n    fields:\n" +
			"      pesel: { generator: y }\n" +
			"      birth_date: { generator: y }\n" +
			"      gender: { generator: y }\n" +
			"    consistency:\n      - pesel matches: [birth_date, gender]\n"))
	if !fine.Valid() {
		t.Fatalf("an ordinary recipe was refused: %+v", fine.Problems)
	}
}

// The policy is the second pillar's half of a recipe, and every key of it has
// to survive the read or the run does something other than what was asked.
//
// only_when is not among them since 2026-10-26: it is refused while conditions
// are not evaluated (DEC-266), and the table of refusals holds that case.
func TestThePolicySurvivesTheRead(t *testing.T) {
	decoded := recipeyaml.Decode([]byte(`
version: "0.1"
seed: "s"
entities:
  customer:
    count: 2
    fields:
      name: { generator: first_name }
policy:
  layers: [L2, L3]
  rows: 5%
  per_row: exactly_one
  exclude_fields: [id]
`))
	if len(decoded.Problems) > 0 {
		t.Fatalf("a recipe with a policy was refused: %v", decoded.Problems)
	}
	policy := decoded.Recipe.Policy
	if !policy.Asks() {
		t.Fatal("the policy orders no damage")
	}
	if len(policy.Layers) != 2 || policy.Layers[0] != "L2" || policy.Layers[1] != "L3" {
		t.Errorf("layers came back as %v", policy.Layers)
	}
	if policy.Rows != "5%" || policy.PerRow != "exactly_one" {
		t.Errorf("policy came back as %+v", policy)
	}
	if len(policy.ExcludeFields) != 1 || policy.ExcludeFields[0] != "id" {
		t.Errorf("exclude_fields came back as %v", policy.ExcludeFields)
	}
}

// A recipe asking for correct data only is the whole of the first pillar, so no
// policy is an ordinary recipe rather than an incomplete one.
func TestARecipeWithNoPolicyIsUsable(t *testing.T) {
	decoded := recipeyaml.Decode([]byte(`
version: "0.1"
seed: "s"
entities:
  customer:
    count: 2
    fields:
      name: { generator: first_name }
`))
	if len(decoded.Problems) > 0 {
		t.Fatalf("a recipe with no policy was refused: %v", decoded.Problems)
	}
	if decoded.Recipe.Policy.Asks() {
		t.Error("a recipe with no policy claims to order damage")
	}
}

// A policy section that names no layers orders nothing, and a run doing nothing
// while the recipe appears to ask for damage is the silence this tool exists to
// find elsewhere.
func TestAPolicyThatOrdersNothingIsRefused(t *testing.T) {
	decoded := recipeyaml.Decode([]byte(`
version: "0.1"
seed: "s"
entities:
  customer:
    count: 2
    fields:
      name: { generator: first_name }
policy:
  rows: 5%
`))
	if len(decoded.Problems) == 0 {
		t.Fatal("a policy naming no layers was accepted")
	}
	found := false
	for _, problem := range decoded.Problems {
		if problem.Where == "policy.layers" {
			found = true
		}
	}
	if !found {
		t.Errorf("nothing points at the missing layers: %v", decoded.Problems)
	}
}
