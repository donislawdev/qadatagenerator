// Package corrupt is the use case behind the second pillar: damage that
// declares what a test should expect of it.
//
// # One ordered damage, exactly one entry
//
// Everything here exists to make that true. The Selector chooses the rows and
// orders damage in them, and whatever happens next, an entry comes back from the
// Engine: applied, with the values, or not applied, with a reason. A kind of
// damage the policy asked for and no table can carry is ordered nowhere and
// named once with its reason (Selector.Skipped). There is no path through this
// package that returns nothing, and that is deliberate rather than tidy. A
// dataset where twenty seven of forty ordered defects happened looks exactly
// like a complete one and will be trusted as one, so the failure this code has
// to make impossible is not damage going wrong but damage going missing.
//
// # Where the refusals come from
//
// Seven of them, and only the last belongs to a mutator:
//
//   - the catalog does not describe this damage at all
//   - this build has no implementation for it
//   - the run cannot do what the entry requires
//   - the entry does not cover this kind of field
//   - the entry does not cover this numbering scheme
//   - the policy leaves alone every column the entry covers
//   - the mutator itself declined, for a reason only it could know
//
// All but the first and the last are answered from data rather than from code,
// and before a row is chosen (possible.go). The entry declares what it requires
// and what it applies to, so those questions are asked once here rather than
// once per mutator, and a mutator that never has to ask them cannot answer them
// inconsistently.
package corrupt

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// Mutators is where behaviour comes from.
//
// It is a port rather than the adapter itself, because a use case may not know
// where its implementations live. It also lets a test hand in damage that
// behaves in a stated way, which is the only way to exercise what this package
// does with each answer.
type Mutators interface {
	// Lookup returns the mutator for an identifier and whether this build
	// has one.
	Lookup(id catalog.ID) (mutator.Mutator, bool)
}

// Providers is where numbering schemes come from.
//
// A second port beside the mutators, and for the same reason: a use case may not
// know where implementations live. It answers by the identifier the catalog and
// the schema both use, so nothing here has to know that a scheme is a Go type in
// an adapter.
type Providers interface {
	// Of returns the provider behind a scheme identifier and whether this
	// build has one. A build without it is not a fault: the catalog names
	// schemes nobody has implemented yet, and a mutator handed nothing
	// refuses in a sentence rather than guessing.
	Of(scheme string) (provider.Provider, bool)
}

// Order is one damage a policy asked for, in one place.
type Order struct {
	// Mutator is the catalog identifier of the damage.
	Mutator catalog.ID
	// Entity, Row and Field say where. Row is one based, as it is in the
	// manifest, because a person reading the manifest counts from one.
	Entity string
	Row    int
	Field  string
	// Instead holds the other columns this damage covers in the same entity,
	// in schema order. They are tried, in an order drawn for this row, when
	// the damage finds the value in Field unfit (ApplyInRow says why).
	Instead []string
	// ID is what this entry will be called in the manifest, so that a test
	// can refer to the case.
	ID string
	// Partner is the other row a set level defect spans, one based, or zero
	// when the damage involves one record.
	//
	// Set integrity is never about a single row. A duplicated key involves two
	// of them and naming one is useless to whoever has to go and look, which is
	// why the manifest refuses an L5 entry that names only one place. The
	// engine cannot work the partner out, because it sees one value at a time,
	// so whoever chooses where damage lands chooses this too.
	Partner int
	// path is the place in the object the entry points at when no column stands
	// behind it. The engine fills it in once the damage has chosen the place.
	path string
}

// Engine turns ordered damage into damage done and said.
type Engine struct {
	catalog   catalog.Catalog
	mutators  Mutators
	providers Providers
	// can is what this run is able to do, gathered from the writer, the
	// schema, the providers and the corpus taking part in it.
	can capability.Set
	// source is the run's randomness, handed on to a mutator that has to
	// choose between several pieces of damage that are all correct.
	//
	// The engine holds it for the same reason the selector does: which rows
	// are damaged and which of several swaps is made are both draws about this
	// run, and both have to give the same answer twice for one seed. A mutator
	// cannot hold one, because it is a value in a map built once and shared by
	// every run in the process.
	source seed.Source
	// reach says which outputs show the damage of each table, by its name. Nil
	// is a run with one output that can do for every table what the run can.
	reach map[string]Reach
}

// New assembles an engine.
func New(described catalog.Catalog, implementations Mutators, schemes Providers,
	can capability.Set, source seed.Source) Engine {
	return Engine{catalog: described, mutators: implementations, providers: schemes,
		can: can, source: source}
}

// Apply carries out one ordered damage and returns the entry describing it.
//
// The value it returns is the damaged one when the damage changed the value,
// and the original otherwise, so a caller that writes the result back is
// correct in both cases without asking which it got.
func (e Engine) Apply(order Order, field recipe.FieldInfo, value string, at seed.Coordinate) (string, manifest.Defect) {
	change, entry, _ := e.attempt(order, Cell{Field: field, Value: value, At: at}, Row{})
	if change == nil || !change.OfValue() {
		return value, entry
	}
	return change.Value, entry
}

// attempt is Apply on one cell of a row. It returns what is to be written back,
// nil when the damage did not happen, and says whether the damage declined for
// what the value itself shows, or would have overrun the column, which are the
// refusals another column might not repeat.
func (e Engine) attempt(order Order, on Cell, row Row) (*Change, manifest.Defect, bool) {
	field := on.Field
	entry, described := e.catalog.Lookup(order.Mutator)
	if !described {
		return nil, undescribed(order), false
	}
	entry = expectedOf(entry, field)

	// 🔴 Asked for once, here, and handed to the refusal below rather than
	// asked for again after it.
	//
	// It used to be looked up twice, and the second one dropped the answer to
	// whether there was anything to find. That was safe only because the
	// refusal had asked the same question first, under the identifier of the
	// entry rather than of the order, and those two are the same string only
	// because the catalog holds every entry under its own identifier. That is a
	// true invariant of a different package, relied on here without being
	// named. One lookup removes the reliance and takes a second search out of
	// the path walked once per ordered defect per row.
	damage, implemented := e.mutators.Lookup(order.Mutator)
	if kind, why := e.refuse(entry, field, order.Entity, implemented); kind != "" {
		return nil, refused(entry, order, kind, why), false
	}
	if on.Damaged {
		return nil, refused(entry, order, manifest.DeclinedByMutator, alreadyDamaged), true
	}

	outcome := damage.Damage(mutator.Target{
		Value:    on.Value,
		Field:    field,
		At:       on.At,
		Source:   e.source,
		Params:   parametersOf(entry),
		Provider: e.schemeOf(field),
		Beside:   e.besideOf(field, row.Cell),
		Keys:     row.Keys,
	})
	if added := outcome.Member(); added != nil {
		// No column stands behind the key, so its name is the only place the
		// entry can point at, and it is known only now.
		order.path = added.Key
	}
	if !outcome.Applied() {
		return nil, refused(entry, order, manifest.DeclinedByMutator, outcome.Reason()), outcome.ValueUnfit()
	}
	if why := row.refuses(outcome); why != "" {
		return nil, refused(entry, order, manifest.DeclinedByMutator, why), false
	}
	if why := overruns(entry, field, outcome.Value()); why != "" {
		return nil, refused(entry, order, manifest.DeclinedByMutator, why), true
	}
	defect := applied(entry, order, on.Value, outcome)
	if e.onlyInRequests(entry, order.Entity) {
		defect.OnlyIn = manifest.InRequests
	}
	return changeOf(field.Name, outcome), defect, false
}

// alreadyDamaged is why a value takes no second damage.
//
// 🔴 An entry says what value its damage left. A second damage on top would make
// that a value the file does not hold, and verify would then say of an
// application that kept every value as it was sent that it had changed one. So
// the order moves on to another column the damage covers, as it does from any
// value it cannot use.
const alreadyDamaged = "another damage of this record already changed this value, and a value " +
	"carries one damage at most, so that the data holds what this manifest says"

// overruns returns why a damaged value cannot stand in its column, or nothing
// when it can.
//
// # Why the engine asks rather than each mutator
//
// A column that declares a maximum length refuses a longer value, rightly, and
// for its length. Damage about something else would then be answered by the
// length check, so the manifest would promise an acceptance the application is
// right to withhold, or a rejection it gives for a reason other than the one
// the entry names. Damage to text grows the value: a decomposed accent adds a
// character, an emoji two or more, a Turkish i one byte. Asked here, the
// question covers every mutator, including those not written yet, rather than
// relying on each of them to remember it.
//
// # Why damage that needs the limit is left alone
//
// An entry that requires schema.max-length is about the limit, and going past
// it is the damage. No other entry is about length, whatever it does to one.
//
// # Why it moves on like an unfit value
//
// Whether the result overruns follows from the length of the value and the
// limit of the column, both known before the damage, and it says nothing about
// the application. Another covered column of the row, with a shorter value or
// no limit, may carry the same damage (DEC-297).
func overruns(entry catalog.Entry, field recipe.FieldInfo, damaged string) string {
	if field.Fits(damaged) || slices.Contains(entry.Requires, capability.SchemaMaxLength) {
		return ""
	}
	if field.Unit() == recipe.Graphemes {
		return fmt.Sprintf("with this damage the value would be %d characters long, and the "+
			"column allows at most %d graphemes. This build counts a grapheme as a character, "+
			"so it cannot promise that the value fits",
			recipe.Characters.Count(damaged), field.MaxLength)
	}
	return fmt.Sprintf("with this damage the value would be %d %s long, and the column allows "+
		"at most %d, so the application would be right to refuse it for its length rather "+
		"than for this damage", field.Unit().Count(damaged), field.Unit(), field.MaxLength)
}

// Cell is one column of the row being damaged, as the engine needs it.
type Cell struct {
	Field recipe.FieldInfo
	Value string
	// Damaged says an earlier order of this row already changed the value.
	Damaged bool
	// At is the address the damage draws from in this column.
	At seed.Coordinate
}

// ApplyInRow carries out one order against a row. It returns the entry, and the
// change to write back with true, or false when nothing is to be written.
//
// # Why an unfit value moves the order on to another column
//
// An order names the column drawn for it and the other columns its damage
// covers. A mutator that finds the value unfit, such as a value with no letter
// for damage made of letters, has read that off the value alone, so another
// covered column of the same row may well take the damage. Leaving the order
// refused while a column that could carry it sits beside it would make the
// manifest report the draw rather than the data.
//
// A damaged value longer than its column allows moves on the same way, because
// whether it would be is a matter of the value's length and the column's limit
// (overruns says more).
//
// Nothing else moves on. A decline that came from trying the damage, such as a
// swap of digits the scheme still accepts, is a finding about this row, and
// carrying the damage on until some column notices it would erase exactly that.
// So the search stops at the first column that does not answer unfit, whatever
// it answers, and the entry is that answer. Every other refusal is about the
// damage or the run and would read the same in every column anyway.
//
// # Why the next column is drawn rather than taken in turn
//
// Each next column is drawn from those not yet tried, so the column that takes
// the damage is equally likely to be any of those that would. Walking on from
// the first would not be: a column standing right after a run of columns the
// damage declines would collect every row they turn away. It is drawn only
// after a decline, so an order that lands at once costs the one draw the
// selector made.
//
// When every column finds its value unfit, the entry is the refusal from the
// column drawn first, because that is where the order was aimed.
func (e Engine) ApplyInRow(order Order, row Row) (manifest.Defect, Change, bool) {
	first, _ := e.applyAt(order, order.Field, row)
	if !first.unfit {
		return first.entry, first.change, first.wrote
	}
	remaining := slices.Clone(order.Instead)
	tried := false
	for round := 1; len(remaining) > 0; round++ {
		drawn := int(e.source.IntN(seed.Coordinate{
			Entity: order.Entity, Row: int64(order.Row), Field: string(order.Mutator),
			Purpose: "corrupt:field:" + strconv.Itoa(round),
		}, int64(len(remaining))))
		next := remaining[drawn]
		remaining = slices.Delete(remaining, drawn, drawn+1)
		attempt, addressed := e.applyAt(order, next, row)
		if !addressed {
			continue
		}
		tried = true
		if !attempt.unfit {
			return attempt.entry, attempt.change, attempt.wrote
		}
	}
	refusal := first.entry
	if tried {
		// The entry names one column, and without this a reader would ask why
		// the damage was not put in another one that looks as if it could.
		refusal.FailureReason += ". " + otherColumnsTried
	}
	return refusal, Change{}, false
}

// otherColumnsTried closes the reason of a refusal that every covered column of
// the row gave.
const otherColumnsTried = "The other columns of this row that this damage covers were tried " +
	"as well, and none of them could carry it"

// attemptAt is one try of an order on one column.
type attemptAt struct {
	entry  manifest.Defect
	change Change
	wrote  bool
	// unfit says the damage declined for what the value itself shows, or
	// would have left it longer than the column allows.
	unfit bool
}

// applyAt carries out an order on one named column of a row, and says whether
// the row has that column.
//
// Damage aimed at no column of this row still gets an answer from the engine,
// and the answer is an entry with a reason. A value is not written back then,
// since there is no cell to write it to, and what the damage did to the object
// as a whole is.
func (e Engine) applyAt(order Order, field string, row Row) (attemptAt, bool) {
	aimed := order
	aimed.Field, aimed.Instead = field, nil
	found, addressed := row.Cell(field)
	change, entry, unfit := e.attempt(aimed, found, row)
	if change == nil || !addressed && !change.OfObject() {
		return attemptAt{entry: entry, unfit: unfit}, addressed
	}
	change.Field = field
	return attemptAt{entry: entry, change: *change, wrote: true}, addressed
}

// expectedOf is the entry with the confidence it has on this column.
//
// The catalog says how firmly an application has to take a value that is only
// unusual, and it says so about text somebody types. A choice from a short list
// is not typed: a form compares what it gets with its own list, and one that
// refuses a gender written in another normalisation form is doing its job.
// Expected firmly, that was reported as a defect of a correct application
// (measured on 2026-12-22 with one written for the purpose). Only ever made
// softer, and only for acceptance: damage that has to be refused has to be
// refused here as well.
func expectedOf(entry catalog.Entry, field recipe.FieldInfo) catalog.Entry {
	if field.Choice && entry.Expectation == catalog.Acceptance && entry.Confidence == catalog.Hard {
		entry.Confidence = catalog.Soft
		entry.Summary += " " + choiceRationale
	}
	return entry
}

// choiceRationale follows the summary of an entry expectedOf made softer.
const choiceRationale = "This column holds a choice from a list, so an application that takes only what is on " +
	"its list may refuse it."

// besideOf is the value of the same row a column belongs to, as it stands now,
// so an earlier order of this row that damaged it is seen. It is empty for a
// column that belongs to none.
func (e Engine) besideOf(field recipe.FieldInfo, cell func(field string) (Cell, bool)) mutator.Neighbour {
	if field.CardIn == "" || cell == nil {
		return mutator.Neighbour{}
	}
	found, addressed := cell(field.CardIn)
	if !addressed {
		return mutator.Neighbour{}
	}
	return mutator.Neighbour{Value: found.Value, Provider: e.schemeOf(found.Field)}
}

// schemeOf returns the provider behind a column, or nothing.
//
// Nothing is answered rather than refused, because a mutator that does not need
// a scheme is the ordinary case and most of the catalog is that. The one that
// needs it says so by asking, and refuses in its own words when the answer is
// empty.
func (e Engine) schemeOf(field recipe.FieldInfo) provider.Provider {
	if e.providers == nil || field.Scheme == "" {
		return nil
	}
	found, has := e.providers.Of(field.Scheme)
	if !has {
		return nil
	}
	return found
}

// refuse asks what is answered before any damage runs, and returns the kind and
// the sentence for the manifest.
//
// The selector asks the same questions of every column before it orders
// anything, through the same functions, so an order it made is not refused here.
// They are asked again because the engine answers for any order handed to it,
// and damage put where it does not belong is a promise the manifest cannot keep.
//
// Whether the damage is implemented is answered by the caller, which has already
// asked the register for the mutator and hands the answer in rather than having
// this ask the same question again. That is not tidiness: the mutator that runs
// is then the one whose existence was checked, rather than a second one found
// under a second identifier that happens to be the same string.
//
// An empty kind means nothing here refuses, which is the one answer that lets
// the caller go on to the mutator.
func (e Engine) refuse(entry catalog.Entry, field recipe.FieldInfo, entity string,
	implemented bool) (manifest.FailureKind, string) {
	if kind, why := e.runCannot(entry, implemented); kind != "" {
		return kind, why
	}
	if !e.shows(entry, entity) {
		return manifest.RunLacksCapability, tableCannot(entry)
	}
	// Damage to a record or to its object names no column, so there is none to
	// hold it against. Named one anyway, it is refused below like any other.
	if field.Name == "" && !aimsAtAField(entry) {
		return "", ""
	}
	reached, missing := e.against(entry, field)
	switch reached {
	case wrongType:
		return manifest.FieldTypeNotCovered, fmt.Sprintf(
			"the field is %s and this damage applies to %s",
			describeType(field.Type), strings.Join(entry.AppliesTo.FieldTypes, " or "))
	case wrongScheme:
		return manifest.SchemeNotCovered, fmt.Sprintf(
			"the field holds %s and this damage applies to %s",
			describeProvider(field.Scheme), strings.Join(entry.AppliesTo.Providers, " or "))
	case schemeLacks:
		return manifest.SchemeNotCovered, fmt.Sprintf(
			"the field holds %s and this damage needs %s",
			describeProvider(field.Scheme), inWords(missing, capability.Name.Words))
	case columnLacks:
		return manifest.RunLacksCapability, fmt.Sprintf(
			"this damage needs to land on a column %s, and the column %q is not one",
			inWords(missing, capability.Name.ColumnWords), field.Name)
	case suited:
	}
	return "", ""
}

// schemeCannot returns the scheme scoped capabilities the scheme of this column
// does not declare, out of what an entry requires.
//
// The run is the wrong thing to ask for these, for the same reason as for the
// ones of a column: a run holding a PESEL carries a check digit, and a column of
// social security numbers beside it has none. The scheme answers by what it
// declares, so a new scheme with a check digit is covered by the damage that
// needs one without an edit of the catalog (DEC-374).
func schemeCannot(required []capability.Name, field recipe.FieldInfo, schemes Providers) []capability.Name {
	var scheme provider.Provider
	if schemes != nil && field.Scheme != "" {
		if found, has := schemes.Of(field.Scheme); has {
			scheme = found
		}
	}
	return provider.Lacks(scheme, required)
}

// columnCannot returns the field scoped capabilities this column does not
// supply, out of what an entry requires.
//
// 🔴 The run is the wrong thing to ask for these too. A run carries
// schema.max-length when ANY column declares a limit, so damage that goes past a
// limit would pass a check that is true of the recipe and false of the column it
// landed on. Measured on the walkthrough: damage that empties a value went to a
// column that is not required, because another column of the recipe is.
//
// Which of them are a column's business comes from the registry rather than
// from a list here. A list here would be a second copy of a classification the
// model already holds, and the two would part company the first time a
// capability was added.
func columnCannot(required []capability.Name, field recipe.FieldInfo) []capability.Name {
	wanted := capability.FieldScoped(required)
	if len(wanted) == 0 {
		return nil
	}
	return capability.NewSet(recipe.CapabilitiesOfField(field)...).Missing(wanted)
}

// undescribed is the entry for damage the catalog does not know.
//
// It is still an entry. An identifier nobody describes should have been refused
// when the policy was read, so reaching here means something upstream let it
// through, and answering with silence would hide that instead of showing it.
func undescribed(order Order) manifest.Defect {
	return manifest.Defect{
		ID:            order.ID,
		Location:      locationOf(order),
		Mutator:       order.Mutator,
		Layer:         catalog.Layer(layerPrefix(order.Mutator)),
		Applied:       false,
		Expectation:   catalog.Rejection,
		Confidence:    catalog.Soft,
		Rationale:     "Damage this build cannot describe was ordered.",
		FailureReason: "no entry in the corruption catalog carries this identifier",
		FailureKind:   manifest.Undescribed,
	}
}

// applied is the entry for damage that happened.
func applied(e catalog.Entry, order Order, before string, outcome mutator.Outcome) manifest.Defect {
	entry := manifest.Defect{
		ID:         order.ID,
		Location:   locationOf(order),
		Mutator:    e.ID,
		Layer:      e.Layer,
		Applied:    true,
		JSONAfter:  writtenBy(outcome),
		ValueAfter: outcome.Value(), HasValueAfter: outcome.HasValue(),
		Expectation: e.Expectation,
		Confidence:  e.Confidence,
		Rationale:   e.Summary,
	}
	// The original is not carried for damage that cannot be undone from the
	// manifest, because carrying it would offer a way back that does not exist,
	// and damage that reached no value has none to carry.
	if e.Reversible && outcome.OfValue() {
		entry.ValueBefore, entry.HasValueBefore = before, true
	}
	return entry
}

// refused is the entry for damage that did not happen, with the kind and the
// reason.
func refused(e catalog.Entry, order Order, kind manifest.FailureKind, why string) manifest.Defect {
	return manifest.Defect{
		ID:            order.ID,
		Location:      locationOf(order),
		Mutator:       e.ID,
		Layer:         e.Layer,
		Applied:       false,
		Expectation:   e.Expectation,
		Confidence:    e.Confidence,
		Rationale:     e.Summary,
		FailureReason: why,
		FailureKind:   kind,
	}
}

func locationOf(order Order) manifest.Location {
	where := manifest.Location{Entity: order.Entity, Row: order.Row, Field: order.Field, Path: order.path}
	if order.Partner > 0 {
		where.Related = []manifest.Location{{Entity: order.Entity, Row: order.Partner}}
	}
	return where
}

// parametersOf takes the defaults the catalog declares.
//
// A policy that overrides one of them puts its value on top, and that belongs
// to whoever reads the policy rather than here.
func parametersOf(entry catalog.Entry) mutator.Parameters {
	params := make(mutator.Parameters, len(entry.Parameters))
	for _, declared := range entry.Parameters {
		params[declared.Name] = declared.Default
	}
	return params
}

// layerPrefix reads the layer out of an identifier, for the one entry built
// without a catalog entry behind it.
func layerPrefix(id catalog.ID) string {
	written := string(id)
	if cut := strings.IndexByte(written, '.'); cut > 0 {
		return written[:cut]
	}
	return written
}

// describeType says what a field is, in words, including when it says nothing.
func describeType(fieldType string) string {
	if strings.TrimSpace(fieldType) == "" {
		return "of no declared type"
	}
	return fieldType
}

// describeProvider says which numbering scheme a field follows, in words.
//
// A column following none is the ordinary case rather than a fault, so the
// sentence has to read as a statement about the data. Whoever reads it is
// deciding whether their recipe asked for the wrong thing, and "the field holds
// values of no numbering scheme" tells them that, while an empty name in the
// middle of a sentence tells them nothing.
func describeProvider(id string) string {
	if strings.TrimSpace(id) == "" {
		return "values of no numbering scheme"
	}
	return id + " values"
}

// inWords joins what several capabilities are, in words, for a sentence a
// person reads: "a, b and c".
//
// Joined with and, because a refusal lists everything that is missing and the
// damage needs all of it. The names themselves stay out of the sentence, for
// the reason given beside the words.
func inWords(names []capability.Name, words func(capability.Name) string) string {
	written := make([]string, 0, len(names))
	for _, name := range names {
		written = append(written, words(name))
	}
	return fault.Listed(written)
}
