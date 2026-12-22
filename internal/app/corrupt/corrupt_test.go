package corrupt_test

import (
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/app/corrupt"
	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// stated is damage that behaves exactly as a test says, which is the only way
// to exercise what this package does with each answer a mutator can give.
type stated struct {
	id      catalog.ID
	outcome mutator.Outcome
}

func (s stated) ID() catalog.ID                        { return s.id }
func (s stated) Damage(mutator.Target) mutator.Outcome { return s.outcome }

type registry map[catalog.ID]mutator.Mutator

func (r registry) Lookup(id catalog.ID) (mutator.Mutator, bool) {
	found, ok := r[id]
	return found, ok
}

// noSchemes is a build carrying no numbering scheme, which is what most of the
// catalog needs and what the take and corrupt mode starts from.
type noSchemes struct{}

func (noSchemes) Of(string) (provider.Provider, bool) { return nil, false }

// schemes is a build that carries the named ones.
type schemes map[string]provider.Provider

func (s schemes) Of(scheme string) (provider.Provider, bool) {
	found, ok := s[scheme]
	return found, ok
}

// aScheme is a provider that does nothing but be recognisable, so that a test
// can ask whether the right one arrived rather than whether any did.
type aScheme struct{ id string }

func (a aScheme) ID() string                              { return a.id }
func (aScheme) Capabilities() []capability.Name           { return nil }
func (aScheme) Generate(provider.Request) (string, error) { return "", nil }
func (aScheme) Validate(string) provider.Verdict          { return provider.Valid() }

const damageID catalog.ID = "L2.type.string_in_numeric"

func entry() catalog.Entry {
	return catalog.Entry{
		ID:      damageID,
		Layer:   catalog.FieldShape,
		Summary: "Puts text where the schema declares a number.",
		AppliesTo: catalog.AppliesTo{
			FieldTypes: []string{"integer", "decimal"},
			Formats:    []string{catalog.Any},
			Providers:  []string{catalog.Any},
		},
		Expectation: catalog.Rejection,
		Confidence:  catalog.Hard,
		Reversible:  true,
		Requires:    []capability.Name{capability.SchemaFieldType},
		Example:     catalog.Example{Before: "1250", After: "n/a"},
	}
}

func described(t *testing.T, entries ...catalog.Entry) catalog.Catalog {
	t.Helper()
	built, problems := catalog.New("0.1", "draft", entries)
	if len(problems) > 0 {
		t.Fatalf("the fixture catalog was refused: %v", problems)
	}
	return built
}

func order() corrupt.Order {
	return corrupt.Order{ID: "d1", Mutator: damageID, Entity: "invoice", Row: 4, Field: "amount"}
}

func numeric() recipe.FieldInfo { return recipe.FieldInfo{Name: "amount", Type: "integer"} }

func able() capability.Set { return capability.NewSet(capability.SchemaFieldType) }

// counting is a register that remembers how often it was asked.
type counting struct {
	held  registry
	asked int
}

func (c *counting) Lookup(id catalog.ID) (mutator.Mutator, bool) {
	c.asked++
	return c.held.Lookup(id)
}

// 🔴 The engine asked the register twice for one ordered defect, and the second
// ask threw away the answer to whether there was anything to find. It was safe,
// and only because the first ask had happened inside the refusal under the
// identifier of the catalog entry while the second used the identifier of the
// order. Those are the same string because the catalog holds every entry under
// its own identifier, which is true, is guarded, and belongs to another package
// entirely.
//
// So this holds the number rather than the reasoning. One ask means the mutator
// that runs is the one whose existence was checked, and it takes a second
// search out of the path walked once per ordered defect per row.
func TestOneOrderedDefectAsksTheRegisterForItsMutatorOnce(t *testing.T) {
	register := &counting{held: registry{damageID: stated{damageID, mutator.Done("n/a")}}}
	engine := corrupt.New(described(t, entry()), register, noSchemes{}, able(), seed.New("corrupt test"))

	value, defect := engine.Apply(order(), numeric(), "1250", seed.Coordinate{})
	if !defect.Applied || value != "n/a" {
		t.Fatalf("the damage did not happen, so this says nothing about the asking: %s",
			defect.FailureReason)
	}
	if register.asked != 1 {
		t.Errorf("one ordered defect asked the register %d times", register.asked)
	}
}

func TestDamageThatHappenedIsRecordedWithBothValues(t *testing.T) {
	engine := corrupt.New(described(t, entry()),
		registry{damageID: stated{damageID, mutator.Done("n/a")}}, noSchemes{}, able(), seed.New("corrupt test"))

	value, defect := engine.Apply(order(), numeric(), "1250", seed.Coordinate{})
	if value != "n/a" {
		t.Errorf("the value came back as %q", value)
	}
	if !defect.Applied {
		t.Fatalf("the entry says nothing happened: %s", defect.FailureReason)
	}
	if defect.ValueBefore != "1250" || defect.ValueAfter != "n/a" {
		t.Errorf("the entry carries %q -> %q", defect.ValueBefore, defect.ValueAfter)
	}
	if defect.Expectation != catalog.Rejection || defect.Confidence != catalog.Hard {
		t.Errorf("the verdict was not copied from the entry: %v %v", defect.Expectation, defect.Confidence)
	}
	if defect.Rationale != entry().Summary {
		t.Errorf("the rationale is %q", defect.Rationale)
	}
	if defect.Location.Entity != "invoice" || defect.Location.Row != 4 || defect.Location.Field != "amount" {
		t.Errorf("the entry points at %+v", defect.Location)
	}
}

// Damage that cannot be undone from the manifest does not carry the original.
// Carrying it would offer a way back that does not exist.
// An application is firmly expected to take an unusual value where people type
// it, and only softly where they choose it from a list, whether the damage
// happened or not. Damage that has to be refused stays firm on both columns.
func TestAChoiceFromAListIsExpectedToBeTakenOnlySoftly(t *testing.T) {
	unusual := entry()
	unusual.Expectation = catalog.Acceptance
	for _, tc := range []struct {
		name    string
		entry   catalog.Entry
		choice  bool
		outcome mutator.Outcome
		want    catalog.Confidence
	}{
		{"typed", unusual, false, mutator.Done("n/a"), catalog.Hard},
		{"chosen", unusual, true, mutator.Done("n/a"), catalog.Soft},
		{"chosen and not done", unusual, true, mutator.Unfit("nothing to change"), catalog.Soft},
		{"chosen and wrong", entry(), true, mutator.Done("n/a"), catalog.Hard},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := corrupt.New(described(t, tc.entry), registry{damageID: stated{damageID, tc.outcome}},
				noSchemes{}, able(), seed.New("corrupt test"))
			field := numeric()
			field.Choice = tc.choice
			_, defect := engine.Apply(order(), field, "1250", seed.Coordinate{})
			if defect.Confidence != tc.want || defect.Expectation != tc.entry.Expectation {
				t.Errorf("the entry expects %v, %v, want %v, %v",
					defect.Expectation, defect.Confidence, tc.entry.Expectation, tc.want)
			}
			if said := defect.Rationale != tc.entry.Summary; said != (tc.want != tc.entry.Confidence) {
				t.Errorf("the rationale and the confidence disagree about the change: %q", defect.Rationale)
			}
		})
	}
}

func TestIrreversibleDamageDoesNotCarryTheOriginal(t *testing.T) {
	oneWay := entry()
	oneWay.Reversible = false
	engine := corrupt.New(described(t, oneWay),
		registry{damageID: stated{damageID, mutator.Done("n/a")}}, noSchemes{}, able(), seed.New("corrupt test"))

	_, defect := engine.Apply(order(), numeric(), "1250", seed.Coordinate{})
	if defect.HasValueBefore || defect.ValueBefore != "" {
		t.Errorf("the original came back as %q", defect.ValueBefore)
	}
	if !defect.HasValueAfter {
		t.Error("the damaged value is missing, and it is what a test compares against")
	}
}

// This is the whole of what this package has to guarantee. Whatever went wrong,
// an entry comes back saying so, and the data is left as it was.
func TestEveryWayDamageCanFailStillProducesAnEntry(t *testing.T) {
	cases := []struct {
		what   string
		engine corrupt.Engine
		says   string
	}{
		{"the catalog does not describe it",
			corrupt.New(described(t, entry()), registry{}, noSchemes{}, able(), seed.New("corrupt test")), "no entry in the corruption catalog"},
		{"this build has no implementation",
			corrupt.New(described(t, entry()), registry{}, noSchemes{}, able(), seed.New("corrupt test")), "carries no implementation"},
		{"the run cannot do what it needs",
			corrupt.New(described(t, entry()),
				registry{damageID: stated{damageID, mutator.Done("n/a")}}, noSchemes{}, capability.NewSet(), seed.New("corrupt test")),
			"this damage needs a declared type for every column, which this run does not have"},
		{"the mutator declined",
			corrupt.New(described(t, entry()),
				registry{damageID: stated{damageID, mutator.Skipped("the value is already n/a")}}, noSchemes{}, able(), seed.New("corrupt test")),
			"the value is already n/a"},
	}

	for _, one := range cases {
		t.Run(one.what, func(t *testing.T) {
			asked := order()
			if strings.HasPrefix(one.what, "the catalog") {
				asked.Mutator = "L9.invented.by_nobody"
			}
			value, defect := one.engine.Apply(asked, numeric(), "1250", seed.Coordinate{})

			if value != "1250" {
				t.Errorf("the data was changed to %q by damage that did not happen", value)
			}
			if defect.Applied {
				t.Fatal("the entry claims the damage happened")
			}
			if defect.FailureReason == "" {
				t.Fatal("nothing happened and nothing says why, which is the silence this forbids")
			}
			if !strings.Contains(defect.FailureReason, one.says) {
				t.Errorf("the reason does not say %q: %s", one.says, defect.FailureReason)
			}
			if defect.ID == "" || defect.Mutator == "" {
				t.Error("the entry cannot be referred to or attributed")
			}
		})
	}
}

// The entry declares the field types it covers, so a mutator meant for numbers
// aimed at a name is refused here rather than inside every mutator.
func TestDamageAimedAtAFieldItDoesNotCoverIsRefusedWithBothSides(t *testing.T) {
	engine := corrupt.New(described(t, entry()),
		registry{damageID: stated{damageID, mutator.Done("n/a")}}, noSchemes{}, able(), seed.New("corrupt test"))

	_, defect := engine.Apply(order(), recipe.FieldInfo{Name: "surname", Type: "string"}, "Nowak", seed.Coordinate{})
	if defect.Applied {
		t.Fatal("text was written over a name by damage meant for numbers")
	}
	for _, want := range []string{"the field is string", "integer or decimal"} {
		if !strings.Contains(defect.FailureReason, want) {
			t.Errorf("the reason does not say %q: %s", want, defect.FailureReason)
		}
	}
}

// identifierEntry is damage meant for two numbering schemes and not for others,
// which is how the eight entries naming schemes are written in the catalog.
func identifierEntry() catalog.Entry {
	scheme := entry()
	scheme.AppliesTo.FieldTypes = []string{"identifier"}
	scheme.AppliesTo.Providers = []string{"PL.pesel", "PL.nip"}
	return scheme
}

// 🔴 The entry declares the schemes it covers, and being an identifier is not
// enough to be one of them.
//
// Every national identifier in a dataset is a field of type identifier, and they
// disagree about what they carry: the social security number has no check digit
// at all. Damage aimed at a check digit that landed there would change a digit,
// leave a value the issuer still calls well formed, and write a hard expectation
// of rejection beside it. Nothing would reject it, so the test reading that
// manifest would report a failure that is ours rather than theirs.
func TestDamageAimedAtASchemeItDoesNotCoverIsRefusedWithBothSides(t *testing.T) {
	engine := corrupt.New(described(t, identifierEntry()),
		registry{damageID: stated{damageID, mutator.Done("666123457")}}, noSchemes{}, able(), seed.New("corrupt test"))

	_, defect := engine.Apply(order(),
		recipe.FieldInfo{Name: "ssn", Type: "identifier", Scheme: "US.ssn"},
		"666123456", seed.Coordinate{})
	if defect.Applied {
		t.Fatal("a check digit was broken in a scheme that has none")
	}
	for _, want := range []string{"the field holds US.ssn values", "PL.pesel or PL.nip"} {
		if !strings.Contains(defect.FailureReason, want) {
			t.Errorf("the reason does not say %q: %s", want, defect.FailureReason)
		}
	}
}

// A column of the right type following no published scheme is the ordinary case
// in the take and corrupt mode, where nothing has said what the values obey. The
// refusal has to read as a sentence about the data rather than naming an empty
// string.
func TestAFieldFollowingNoSchemeIsRefusedInWords(t *testing.T) {
	engine := corrupt.New(described(t, identifierEntry()),
		registry{damageID: stated{damageID, mutator.Done("x")}}, noSchemes{}, able(), seed.New("corrupt test"))

	_, defect := engine.Apply(order(),
		recipe.FieldInfo{Name: "reference", Type: "identifier"}, "1234563218", seed.Coordinate{})
	if defect.Applied {
		t.Fatal("damage meant for two schemes was applied to a column following neither")
	}
	if !strings.Contains(defect.FailureReason, "values of no numbering scheme") {
		t.Errorf("the reason reads badly for a column with no scheme: %s", defect.FailureReason)
	}
}

// declaring is a scheme that declares the capabilities given about its values.
type declaring struct {
	aScheme
	can []capability.Name
}

func (d declaring) Capabilities() []capability.Name { return d.can }

// checkDigitEntry is damage that names no scheme and needs a check digit, which
// is how the two check digit entries of the catalog are written (DEC-374).
func checkDigitEntry() catalog.Entry {
	needs := entry()
	needs.AppliesTo.FieldTypes = []string{"identifier"}
	needs.Requires = []capability.Name{capability.IdentifierCheckDigit}
	return needs
}

// aBuildWithTwoSchemes carries a scheme with a check digit and one without.
func aBuildWithTwoSchemes() schemes {
	return schemes{
		"PL.pesel": declaring{aScheme{"PL.pesel"}, []capability.Name{capability.IdentifierCheckDigit}},
		"US.ssn":   declaring{aScheme{"US.ssn"}, []capability.Name{capability.IdentifierReservedRange}},
	}
}

// 🔴 A capability of a numbering scheme is asked of the scheme of the column,
// not of the run.
//
// The run carries a check digit because a PESEL takes part in it. A column of
// social security numbers beside it has none, and a digit changed there leaves a
// number its issuer still calls well formed under a hard expectation of
// rejection. Until DEC-374 the catalog kept that away with a list of schemes in
// the entry, and the entry names none now, so this is what keeps it away.
func TestACapabilityOfASchemeIsAskedOfTheSchemeOfTheColumn(t *testing.T) {
	engine := corrupt.New(described(t, checkDigitEntry()),
		registry{damageID: stated{damageID, mutator.Done("damaged")}}, aBuildWithTwoSchemes(),
		capability.NewSet(capability.IdentifierCheckDigit), seed.New("corrupt test"))

	refused := []struct {
		field recipe.FieldInfo
		holds string
	}{
		{recipe.FieldInfo{Name: "ssn", Type: "identifier", Scheme: "US.ssn"}, "US.ssn values"},
		{recipe.FieldInfo{Name: "reference", Type: "identifier"}, "values of no numbering scheme"},
		// A scheme this build does not carry declares nothing.
		{recipe.FieldInfo{Name: "other", Type: "identifier", Scheme: "XX.unknown"}, "XX.unknown values"},
	}
	for _, one := range refused {
		_, defect := engine.Apply(order(), one.field, "123456789", seed.Coordinate{})
		if defect.Applied {
			t.Errorf("a check digit was broken in %s, which has none", one.field.Name)
			continue
		}
		want := "the field holds " + one.holds + " and this damage needs an identifier with a check digit"
		if defect.FailureKind != manifest.SchemeNotCovered || !strings.Contains(defect.FailureReason, want) {
			t.Errorf("%s: the refusal is %s %q, want %s saying %q", one.field.Name,
				defect.FailureKind, defect.FailureReason, manifest.SchemeNotCovered, want)
		}
	}

	_, done := engine.Apply(order(),
		recipe.FieldInfo{Name: "pesel", Type: "identifier", Scheme: "PL.pesel"}, "85011412345", seed.Coordinate{})
	if !done.Applied {
		t.Errorf("a column whose scheme has a check digit was refused: %s", done.FailureReason)
	}
}

// 🔴 A capability that belongs to a column is asked of the column, not of the
// run.
//
// A run carries schema.max-length when ANY column declares a limit. Damage that
// goes past a limit, landing on a column that has none, would otherwise pass a
// check that is true of the recipe and false of the place it landed. Measured
// on the walkthrough before this existed: damage that empties a value went to a
// column that is not required, in a run whose capability came from another
// column entirely.
func TestACapabilityThatBelongsToAColumnIsAskedOfTheColumn(t *testing.T) {
	needsLimit := entry()
	needsLimit.AppliesTo.FieldTypes = []string{"string"}
	needsLimit.Requires = []capability.Name{capability.SchemaMaxLength}
	engine := corrupt.New(described(t, needsLimit),
		registry{damageID: stated{damageID, mutator.Done("Nowakkkkkk")}}, noSchemes{},
		capability.NewSet(capability.SchemaMaxLength), seed.New("corrupt test"))

	// The run can do it, because some other column declares a limit. This one
	// does not.
	_, defect := engine.Apply(order(),
		recipe.FieldInfo{Name: "surname", Type: "string"}, "Nowak", seed.Coordinate{})
	if defect.Applied {
		t.Fatal("damage about a maximum length was applied to a column that declares none")
	}
	want := `this damage needs to land on a column with a declared maximum length, and the ` +
		`column "surname" is not one`
	if defect.FailureReason != want {
		t.Errorf("the reason is %q, want %q", defect.FailureReason, want)
	}

	// The same damage on a column that does declare one goes ahead.
	_, done := engine.Apply(order(), recipe.FieldInfo{
		Name: "surname", Type: "string", MaxLength: 9, HasMaxLength: true,
	}, "Nowak", seed.Coordinate{})
	if !done.Applied {
		t.Errorf("a column declaring a limit was refused anyway: %s", done.FailureReason)
	}
}

// A field with no declared type is what the take and corrupt mode will hand in
// before anything has worked one out, so the refusal has to read sensibly
// rather than naming an empty string.
func TestAFieldWithNoDeclaredTypeIsRefusedInWords(t *testing.T) {
	engine := corrupt.New(described(t, entry()),
		registry{damageID: stated{damageID, mutator.Done("n/a")}}, noSchemes{}, able(), seed.New("corrupt test"))

	_, defect := engine.Apply(order(), recipe.FieldInfo{Name: "amount"}, "1250", seed.Coordinate{})
	if !strings.Contains(defect.FailureReason, "of no declared type") {
		t.Errorf("the reason reads badly for an unknown type: %s", defect.FailureReason)
	}
}

// 🔴 Every way damage can fail carries a kind a machine can act on, and the
// kinds are told apart.
//
// The sentence beside it is written for a person and will be reworded whenever
// a reword makes it clearer. Anything downstream that had to tell "this build
// cannot do it yet" from "your recipe does not carry what it needs" would
// otherwise be matching on English prose, which is the pattern that already
// gave this project a real defect in the routing number oracle.
func TestEveryRefusalCarriesTheKindThatMatches(t *testing.T) {
	scheme := identifierEntry()
	cases := []struct {
		what   string
		engine corrupt.Engine
		field  recipe.FieldInfo
		want   manifest.FailureKind
	}{
		{"the catalog does not describe it",
			corrupt.New(described(t, entry()), registry{}, noSchemes{}, able(), seed.New("corrupt test")),
			numeric(), manifest.Undescribed},
		{"this build has no implementation",
			corrupt.New(described(t, entry()), registry{}, noSchemes{}, able(), seed.New("corrupt test")),
			numeric(), manifest.Unimplemented},
		{"the run cannot do what it needs",
			corrupt.New(described(t, entry()),
				registry{damageID: stated{damageID, mutator.Done("n/a")}}, noSchemes{}, capability.NewSet(), seed.New("corrupt test")),
			numeric(), manifest.RunLacksCapability},
		{"the entry does not cover this field type",
			corrupt.New(described(t, entry()),
				registry{damageID: stated{damageID, mutator.Done("n/a")}}, noSchemes{}, able(), seed.New("corrupt test")),
			recipe.FieldInfo{Name: "surname", Type: "string"}, manifest.FieldTypeNotCovered},
		{"the entry does not cover this scheme",
			corrupt.New(described(t, scheme),
				registry{damageID: stated{damageID, mutator.Done("x")}}, noSchemes{}, able(), seed.New("corrupt test")),
			recipe.FieldInfo{Name: "ssn", Type: "identifier", Scheme: "US.ssn"}, manifest.SchemeNotCovered},
		{"the mutator declined",
			corrupt.New(described(t, entry()),
				registry{damageID: stated{damageID, mutator.Skipped("nothing to do here")}}, noSchemes{}, able(), seed.New("corrupt test")),
			numeric(), manifest.DeclinedByMutator},
	}

	seen := map[manifest.FailureKind]bool{}
	for _, one := range cases {
		t.Run(one.what, func(t *testing.T) {
			asked := order()
			if strings.HasPrefix(one.what, "the catalog") {
				asked.Mutator = "L9.invented.by_nobody"
			}
			_, defect := one.engine.Apply(asked, one.field, "1250", seed.Coordinate{})
			if defect.FailureKind != one.want {
				t.Errorf("the kind came back as %q, want %q: %s",
					defect.FailureKind, one.want, defect.FailureReason)
			}
			seen[defect.FailureKind] = true
		})
	}
	// Six ways in and six kinds out. A build that answered two of them with one
	// kind would look right in every case above taken on its own.
	if len(seen) != len(cases) {
		t.Errorf("%d ways of failing produced %d kinds, so some of them are indistinguishable",
			len(cases), len(seen))
	}
}

// The engine and the manifest are held together here. An entry this package can
// produce and the manifest cannot record would be damage that happened and
// could not be written down.
func TestNoEntryThisEngineProducesIsOneTheManifestWouldRefuse(t *testing.T) {
	engines := map[string]corrupt.Engine{
		"applied": corrupt.New(described(t, entry()),
			registry{damageID: stated{damageID, mutator.Done("n/a")}}, noSchemes{}, able(), seed.New("corrupt test")),
		"declined": corrupt.New(described(t, entry()),
			registry{damageID: stated{damageID, mutator.Skipped("nothing to do here")}}, noSchemes{}, able(), seed.New("corrupt test")),
		"unimplemented": corrupt.New(described(t, entry()), registry{}, noSchemes{}, able(), seed.New("corrupt test")),
	}

	for what, engine := range engines {
		t.Run(what, func(t *testing.T) {
			_, defect := engine.Apply(order(), numeric(), "1250", seed.Coordinate{})
			envelope := manifest.Run{
				GeneratedAt: "2026-08-05T10:14:22Z", Seed: "s", Locale: "pl-PL",
				CatalogVersion: "0.1", RowsTotal: 10, RowsMutated: 1,
			}
			if _, problems := manifest.New("0.1", envelope, []manifest.Defect{defect}); len(problems) > 0 {
				t.Errorf("the manifest refuses an entry this engine produced: %v", problems)
			}
		})
	}
}

// Damage the catalog does not describe still reaches the manifest with a layer,
// because the manifest refuses an entry without one and the identifier carries
// it in front.
func TestDamageNobodyDescribedStillCarriesAReadableLayer(t *testing.T) {
	engine := corrupt.New(described(t, entry()), registry{}, noSchemes{}, able(), seed.New("corrupt test"))
	asked := order()
	asked.Mutator = "L4.invented.by_nobody"

	_, defect := engine.Apply(asked, numeric(), "1250", seed.Coordinate{})
	if defect.Layer != catalog.Business {
		t.Errorf("the layer came back as %q", defect.Layer)
	}
}

// The catalog owns the defaults. A mutator handed none would have to invent
// one, which is this tool deciding how much damage to do.
func TestTheCatalogsDefaultsReachTheMutator(t *testing.T) {
	withKnob := entry()
	withKnob.Parameters = []catalog.Parameter{
		{Name: "value", Default: "n/a", Description: "The text written in place of the number."},
	}
	var seen mutator.Parameters
	engine := corrupt.New(described(t, withKnob),
		registry{damageID: watching{damageID, &seen}}, noSchemes{}, able(), seed.New("corrupt test"))

	engine.Apply(order(), numeric(), "1250", seed.Coordinate{})
	if written, ok := seen.Text("value"); !ok || written != "n/a" {
		t.Errorf("the mutator was handed %v", seen)
	}
}

// watching records what it was handed, so that a test can ask what reached it.
type watching struct {
	id   catalog.ID
	seen *mutator.Parameters
}

func (w watching) ID() catalog.ID { return w.id }

func (w watching) Damage(target mutator.Target) mutator.Outcome {
	*w.seen = target.Params
	return mutator.Done("n/a")
}

// 🔴 The scheme behind a column reaches the mutator that damages it.
//
// Damage that has to build a value rather than only rewrite one cannot do it
// without the scheme: flipping the gender a national identifier encodes means
// recomputing its check digit, and only the provider knows how. A build where
// this arrived empty would leave every such mutator refusing for a reason that
// looks like the recipe's fault and is ours.
func TestTheSchemeBehindAColumnReachesTheMutator(t *testing.T) {
	var seen provider.Provider
	engine := corrupt.New(described(t, identifierEntry()),
		registry{damageID: peeking{damageID, &seen}},
		schemes{"PL.pesel": aScheme{"PL.pesel"}}, able(), seed.New("corrupt test"))

	engine.Apply(order(), recipe.FieldInfo{
		Name: "pesel", Type: "identifier", Scheme: "PL.pesel",
	}, "85011412345", seed.Coordinate{})

	if seen == nil {
		t.Fatal("the mutator was handed no scheme for a column that follows one")
	}
	if seen.ID() != "PL.pesel" {
		t.Errorf("the mutator was handed %s", seen.ID())
	}
}

// A column following a scheme this build does not carry hands the mutator
// nothing, rather than something that cannot answer. The mutator refuses in its
// own words, which is one refusal instead of two ways of saying it.
func TestAColumnWhoseSchemeThisBuildLacksHandsTheMutatorNothing(t *testing.T) {
	var seen provider.Provider
	engine := corrupt.New(described(t, identifierEntry()),
		registry{damageID: peeking{damageID, &seen}}, schemes{}, able(), seed.New("corrupt test"))

	engine.Apply(order(), recipe.FieldInfo{
		Name: "pesel", Type: "identifier", Scheme: "PL.pesel",
	}, "85011412345", seed.Coordinate{})

	if seen != nil {
		t.Errorf("a scheme arrived from a build that carries none: %s", seen.ID())
	}
}

// peeking records the scheme it was handed.
type peeking struct {
	id   catalog.ID
	seen *provider.Provider
}

func (p peeking) ID() catalog.ID { return p.id }

func (p peeking) Damage(target mutator.Target) mutator.Outcome {
	*p.seen = target.Provider
	return mutator.Done("85011412352")
}

// listening is a mutator that keeps the randomness it was handed.
type listening struct {
	id   catalog.ID
	seen *seed.Source
}

func (l listening) ID() catalog.ID { return l.id }

func (l listening) Damage(target mutator.Target) mutator.Outcome {
	*l.seen = target.Source
	return mutator.Done("n/a")
}

// 🔴 The run seed reaches the mutator that draws with it.
//
// This is the half of the wiring that fails silently. A mutator handed no
// source at all still works: the zero value of a source is a real one, built
// on an empty seed, so every draw keeps answering and keeps answering the same
// way for one place. What stops is the seed mattering, and a run whose damage
// ignored the seed it was given would look exactly like a run whose damage
// honoured it.
//
// So the question is asked as a difference rather than as a presence. Two
// engines built on two seeds have to hand their mutator randomness that draws
// apart, which cannot happen if the field is left behind or filled from
// anywhere but the run.
func TestTheRunSeedReachesTheMutator(t *testing.T) {
	handed := func(withSeed string) uint64 {
		var seen seed.Source
		engine := corrupt.New(described(t, entry()),
			registry{damageID: listening{damageID, &seen}}, noSchemes{}, able(),
			seed.New(withSeed))
		engine.Apply(order(), numeric(), "1250", seed.Coordinate{})
		return seen.Uint64(seed.Coordinate{Entity: "any", Field: "any"})
	}
	if first, second := handed("one"), handed("two"); first == second {
		t.Fatal("two runs on different seeds handed their mutator randomness that draws the " +
			"same number, so the seed is not reaching the damage")
	}
}
