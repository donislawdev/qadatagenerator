package recipeyaml

import (
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// generatorsOfThisBuild is the registry the surfaces hand ReadBy.
var generatorsOfThisBuild = values.New("", "")

// decode reads a recipe written in a test, the first line of the text being
// the empty one after the opening quote.
func decode(t *testing.T, text string) Result {
	t.Helper()
	return Decode([]byte(text))
}

// noteAt is the unchecked note about one place, and whether there is one.
func noteAt(result Result, place string) (string, bool) {
	for _, note := range result.Unchecked {
		if note.Where == place {
			return note.Reason, true
		}
	}
	return "", false
}

// A setting the generator takes is looked at, so it is no longer reported as
// unchecked, in the result and in the recipe that travels on from it.
func TestASettingTheGeneratorTakesIsNoLongerUnchecked(t *testing.T) {
	read := decode(t, `
version: "0.1"
entities:
  product:
    fields:
      sku: { generator: sku, pattern: "SKU-####" }
`)
	place := "entities.product.fields.sku.pattern"
	if _, noted := noteAt(read, place); !noted {
		t.Fatal("before ReadBy the setting is not noted as unchecked, so this test checks nothing")
	}
	checked := read.ReadBy(generatorsOfThisBuild)
	if _, noted := noteAt(checked, place); noted {
		t.Errorf("sku takes a pattern and it is still reported as unchecked: %+v", checked.Unchecked)
	}
	if len(checked.Recipe.Unchecked) != len(checked.Unchecked) {
		t.Errorf("the recipe carries %d unchecked notes and the result %d", len(checked.Recipe.Unchecked), len(checked.Unchecked))
	}
	if !checked.Valid() {
		t.Errorf("a pattern sku takes made the recipe unusable: %+v", checked.Problems)
	}
}

// A value the generator refuses is a problem on the line it was written on,
// with what to write instead, and the recipe cannot be used.
func TestARefusedSettingIsAProblemOnItsLine(t *testing.T) {
	read := decode(t, `
version: "0.1"
entities:
  product:
    fields:
      name: { generator: first_name }
      sku:
        generator: sku
        pattern: "SKU"
`).ReadBy(generatorsOfThisBuild)
	if read.Valid() || len(read.Problems) != 1 {
		t.Fatalf("a pattern with nothing to draw gave %+v", read.Problems)
	}
	found := read.Problems[0]
	if found.Where != "entities.product.fields.sku.pattern" || found.Line != 9 ||
		!strings.Contains(found.What, `"SKU" has no #`) || found.Hint == "" {
		t.Errorf("the refusal is %+v, and should name the place, line 9, the pattern and what to do", found)
	}
	if _, noted := noteAt(read, found.Where); noted {
		t.Error("a refused setting is also reported as unchecked, which says nobody looked at it")
	}
}

// A setting takes one value. A list or a section is a problem on its line and
// never reaches the generator, because its text is the Go spelling of the
// list, and a pattern read [A ##] as characters to copy into the data (B-462).
func TestASettingWrittenAsAListOrASectionIsAProblemOnItsLine(t *testing.T) {
	read := decode(t, `
version: "0.1"
entities:
  product:
    fields:
      listed: { generator: sku, pattern: [A, "##"] }
      sectioned:
        generator: sku
        pattern:
          shape: "##"
`).ReadBy(generatorsOfThisBuild)
	want := map[string]struct {
		line  int
		shape string
	}{
		"entities.product.fields.listed.pattern":    {6, "a list"},
		"entities.product.fields.sectioned.pattern": {9, "a section with keys under it"},
	}
	if read.Valid() || len(read.Problems) != len(want) {
		t.Fatalf("a list and a section given as a pattern gave %+v", read.Problems)
	}
	for _, found := range read.Problems {
		expected, named := want[found.Where]
		if !named || found.Line != expected.line || !strings.Contains(found.What, "written as "+expected.shape) ||
			!strings.Contains(found.What, "takes one value") || found.Allowed == "" || found.Hint == "" {
			t.Errorf("the problem is %+v, and should name the place, line %d, %s and what to write", found, expected.line, expected.shape)
		}
		if _, noted := noteAt(read, found.Where); noted {
			t.Errorf("%s is refused and also reported as unchecked", found.Where)
		}
	}
	for _, entity := range read.Recipe.Entities {
		for _, field := range entity.Fields {
			if len(field.Parameters) != 0 {
				t.Errorf("%s carries %+v to its generator, and nothing refused may reach it", field.Name, field.Parameters)
			}
		}
	}
}

// costing is a registry with one generator taking a whole number, because no
// generator of this build takes one yet and the rule for it has to be held
// before the first one does (DEC-367).
type costing struct{}

func (costing) SettingsOf(generator string) []string {
	if generator == "hash" {
		return []string{"cost"}
	}
	return nil
}

func (costing) FillerOf(string) (string, bool) { return "", false }

func (costing) CheckSetting(_, _, value string) error {
	if value != "10" {
		return fault.New(fault.Config, "cost is "+value+", and cost takes a whole number from 4 to 31")
	}
	return nil
}

func (costing) WholeNumber(generator, name string) bool { return generator == "hash" && name == "cost" }

func (costing) CheckTogether(string, []recipe.Parameter) (string, error) { return "", nil }

// Two years that each pass and stand in the wrong order are one problem, on
// the line of the last one, or of the first when the recipe gives no last. A
// year refused on its own is not refused a second time for the order.
func TestYearsInTheWrongOrderAreAProblemOnOneLine(t *testing.T) {
	read := decode(t, `
version: "0.1"
entities:
  payment:
    fields:
      both:
        generator: card_expiry
        first_year: 2035
        last_year: 2031
      alone: { generator: card_expiry, first_year: 2045 }
      outside: { generator: card_expiry, first_year: 2100, last_year: 2031 }
      fine: { generator: card_expiry, first_year: 2031, last_year: 2031, year_digits: 4 }
`).ReadBy(generatorsOfThisBuild)
	if len(read.Problems) != 3 {
		t.Fatalf("two pairs out of order and a year out of bounds gave %d problems: %+v", len(read.Problems), read.Problems)
	}
	for i, want := range []struct {
		where string
		line  int
		says  string
	}{
		// Problems come sorted by the place they stand at.
		{"entities.payment.fields.alone.first_year", 10, "first_year is 2045 and last_year is 2039 when it is not given"},
		{"entities.payment.fields.both.last_year", 9, "first_year is 2035 and last_year is 2031"},
		{"entities.payment.fields.outside.first_year", 11, "a whole number from 2000 to 2099"},
	} {
		found := read.Problems[i]
		if found.Where != want.where || found.Line != want.line || !strings.Contains(found.What, want.says) || found.Hint == "" {
			t.Errorf("problem %d is %+v, and should stand at %s on line %d and say %q", i, found, want.where, want.line, want.says)
		}
	}
	if len(read.Unchecked) != 0 {
		t.Errorf("settings card_expiry takes are reported as unchecked: %+v", read.Unchecked)
	}
}

// A whole number written in quotes is refused the way count: "10" is, on its
// line and with the number to write instead. Written as a number it is
// checked by the generator, and text that is no number at all is left to the
// generator's own refusal, which says what the setting takes.
func TestAWholeNumberWrittenAsTextIsAProblemOnItsLine(t *testing.T) {
	read := decode(t, `
version: "0.1"
entities:
  login:
    fields:
      quoted: { generator: hash, cost: "10" }
      plain: { generator: hash, cost: 10 }
      words: { generator: hash, cost: "ten" }
`).ReadBy(costing{})
	if len(read.Problems) != 2 {
		t.Fatalf("a quoted number, a number and a word gave %+v", read.Problems)
	}
	quoted, words := read.Problems[0], read.Problems[1]
	if quoted.Where != "entities.login.fields.quoted.cost" || quoted.Line != 6 ||
		!strings.Contains(quoted.What, "number written as text") || !strings.Contains(quoted.Hint, "without quotes, such as cost: 10") {
		t.Errorf("the quoted number gave %+v", quoted)
	}
	if words.Where != "entities.login.fields.words.cost" || !strings.Contains(words.What, "cost is ten") {
		t.Errorf("the word gave %+v, and should be the generator's own refusal", words)
	}
	for _, entity := range read.Recipe.Entities {
		for _, field := range entity.Fields {
			if want := field.Name != "plain"; field.Parameters[0].Text != want {
				t.Errorf("%s is carried as text %v", field.Name, field.Parameters[0].Text)
			}
		}
	}
}

// A setting the generator does not take stays unchecked, and the reason says
// what it does take, so a misspelling is one look away.
func TestASettingTheGeneratorDoesNotTakeStaysUncheckedWithTheReason(t *testing.T) {
	read := decode(t, `
version: "0.1"
entities:
  product:
    fields:
      name: { generator: first_name, pattern: "###" }
      sku: { generator: sku, patern: "###" }
      code: { type: string, pattern: "###" }
`).ReadBy(generatorsOfThisBuild)
	for place, says := range map[string]string{
		"entities.product.fields.name.pattern": "first_name takes no settings",
		"entities.product.fields.sku.patern":   "sku takes only pattern",
		"entities.product.fields.code.pattern": "a field without a generator takes no settings",
	} {
		reason, noted := noteAt(read, place)
		if !noted || !strings.HasPrefix(reason, says) || !strings.Contains(reason, "misspelling") {
			t.Errorf("%s is noted %v with %q, and should say %q", place, noted, reason, says)
		}
	}
	if !read.Valid() {
		t.Errorf("a setting nothing takes is a note, not a problem: %+v", read.Problems)
	}
}

// A field described by its type alone hands its settings to the generator that
// fills the type, so type: date takes the format generator: date does and
// refuses what it refuses. A list of values is drawn from as written, so its
// type fills nothing and its settings are not read.
func TestATypeAGeneratorFillsTakesTheSettingsOfThatGenerator(t *testing.T) {
	read := decode(t, `
version: "0.1"
entities:
  order:
    fields:
      placed: { type: date, date_format: DD.MM.YYYY, first_date: 2026-01-01 }
      packed: { type: time, time_format: YYYY }
      sent: { type: datetime, first_date: 2030-01-01, last_date: 2026-01-01 }
      key: { type: uuid, dates: edge }
      due: { type: date, values: [2026-01-01], date_format: YYYY }
`).ReadBy(generatorsOfThisBuild)
	places := make([]string, len(read.Problems))
	for i, problem := range read.Problems {
		places[i] = problem.Where
	}
	if want := []string{"entities.order.fields.packed.time_format", "entities.order.fields.sent.last_date"}; !slices.Equal(places, want) {
		t.Errorf("problems stand at %v rather than at %v", places, want)
	}
	for place, says := range map[string]string{
		"entities.order.fields.key.dates":       "uuid takes no settings",
		"entities.order.fields.due.date_format": "a field without a generator takes no settings",
	} {
		if reason, noted := noteAt(read, place); !noted || !strings.HasPrefix(reason, says) {
			t.Errorf("%s is noted %v with %q, and should say %q", place, noted, reason, says)
		}
	}
	if len(read.Unchecked) != 2 {
		t.Errorf("settings the types take are reported as unchecked: %+v", read.Unchecked)
	}
}

// ### after a space is a YAML comment, so an unquoted pattern arrives as null.
// It is kept as nothing written, and refused as empty with the advice to quote
// it, rather than quoted back as a value nobody wrote.
func TestAnUnquotedPatternArrivesEmptyAndIsToldToBeQuoted(t *testing.T) {
	read := decode(t, `
version: "0.1"
entities:
  product:
    fields:
      sku:
        generator: sku
        pattern: ###-??
`)
	if got := read.Recipe.Entities[0].Fields[0].Parameters[0].Value; got != "" {
		t.Fatalf("a null setting was carried as %q", got)
	}
	checked := read.ReadBy(generatorsOfThisBuild)
	if len(checked.Problems) != 1 || !strings.Contains(checked.Problems[0].What, "empty") ||
		!strings.Contains(checked.Problems[0].Hint, "in quotes") {
		t.Fatalf("an unquoted pattern gave %+v", checked.Problems)
	}
}

// ReadBy answers with a new result and leaves the one it was given alone, so a
// surface keeping both cannot see the second through the first.
func TestReadByLeavesTheResultItWasGivenAlone(t *testing.T) {
	read := decode(t, `
version: "0.1"
entities:
  product:
    fields:
      sku: { generator: sku, pattern: "SKU" }
`)
	problems, unchecked := len(read.Problems), len(read.Unchecked)
	read.ReadBy(generatorsOfThisBuild)
	if len(read.Problems) != problems || len(read.Unchecked) != unchecked || len(read.Recipe.Unchecked) != unchecked {
		t.Fatalf("ReadBy changed the result it was given: %+v", read)
	}
}

// A setting named like a key every field has would never reach its generator,
// because the reader takes the key first.
func TestNoSettingIsNamedLikeAKeyEveryFieldHas(t *testing.T) {
	if !slices.Contains(fieldKeys, "unique") {
		t.Fatal("the keys of a field are not where this test looks for them")
	}
	for _, name := range values.SettingNames() {
		if slices.Contains(fieldKeys, name) {
			t.Errorf("the setting %s is named like a key of every field, so no generator would ever receive it", name)
		}
	}
}
