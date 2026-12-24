// Package mutator is the contract every piece of damage implements.
//
// The catalog says what a mutator is and what a test should conclude from it.
// This says what a mutator does. Nothing joins the two except the identifier,
// which is what lets the catalog grow without the engine being touched.
//
// # Why this was not written until there was a mutator to write it from
//
// An interface designed before its first user is a guess about what that user
// needs. This project has already paid for one: an interface for reserved
// ranges was written a day ahead of the mutator that wanted it, and the mutator
// turned out to need a side the interface did not have. So this was left
// deliberately unwritten while the catalog landed, and it is shaped by the
// first entry implemented rather than by what seemed likely.
//
// The first entry taught one thing that changed the shape. Whether a mutator
// suits a field is already written down in the catalog, in applies_to, so
// asking each mutator to decide it again would put a second copy of a published
// field inside the code, once per mutator. The engine asks the entry, and by
// the time a mutator is called the question is settled. What is left for the
// mutator is the part only it can know.
//
// # Silence cannot be returned from here
//
// Damage either happened or it did not, and either way something comes back
// saying so. There is no third answer and no error: a mutator that could return
// nothing would be a mutator whose result the engine could drop, and a dropped
// result is a defect that never reaches the manifest. That is the one failure
// this whole product exists to make impossible.
package mutator

import (
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// Target is one value a mutator has been asked to damage, with everything it
// is allowed to know about it.
type Target struct {
	// Value is what is there now.
	Value string
	// Field is what the schema says about the column it sits in. It arrives
	// the same way whether a recipe declared it or it was worked out from
	// somebody else's file, which is why the engine takes a schema view and
	// never a recipe.
	Field recipe.FieldInfo
	// At is the address of this value. Randomness is derived from it, so a
	// mutator that chooses between variants chooses the same one every time
	// for one seed.
	At seed.Coordinate
	// Source is the run's randomness, which At is an address into.
	//
	// # Why this arrived later than the sentence above it
	//
	// The sentence above promised a derivation this struct could not carry
	// out. A coordinate is where to draw, and a source is what to draw from,
	// and for as long as there was no mutator that chose between variants
	// nothing noticed that only half of the pair was here. The first one that
	// chooses is the transposition, whose entry declares a random position and
	// means it: the pair of digits it swaps has to differ between two seeds
	// and be the same between two runs of one seed.
	//
	// Deriving from the coordinate alone would have satisfied the second half
	// and quietly failed the first, which is the worse of the two failures. A
	// run would then produce the same swap in the same row whatever seed it
	// was given, and nothing about the output would say so.
	Source seed.Source
	// Provider is the numbering scheme behind the column, nil when the column
	// follows none or when this build has no implementation of the one it
	// names.
	//
	// # Why the whole provider and not the one method a mutator wants
	//
	// The schemes differ in what they can be asked. One encodes a date, another
	// a gender, another has blocks nobody is issued from, and the contract
	// carries a separate interface for each of those. A mutator asks for the
	// one it needs with a type assertion, which is the same question the
	// provider contract already answers in both directions when a provider is
	// checked.
	//
	// That assertion also settles the nil case without a second check: a column
	// following no scheme fails it exactly as a scheme that cannot do what was
	// asked, and both are the same refusal to whoever reads the manifest.
	//
	// # Why the engine resolves it rather than the mutator
	//
	// A mutator may not know where implementations live. The same rule put the
	// registry of damage behind a port, and this is the second one through the
	// same door.
	Provider provider.Provider
	// Beside is the value of the same row this one belongs to, empty when the
	// column names none (recipe.FieldInfo.CardIn).
	//
	// Damage that puts two columns out of step has to know the other one. A
	// security code of four digits is wrong beside one card and right beside
	// another, and a file somebody brings may hold pairs that disagree already,
	// where changing the code could put it right.
	Beside Neighbour
	// Keys are the names the object of this record already has, for damage that
	// adds one. A second member under a name already taken would be another
	// damage than the one ordered.
	Keys map[string]bool
	// Params are the knobs, with the catalog's defaults already applied.
	//
	// The catalog is the only thing that fills them. This said "and the
	// policy's overrides on top" until 2026-09-06, and nothing in this build
	// does that: a policy carries the layers to attack, the share of rows, the
	// columns to leave alone and the condition a row has to meet, and it has
	// nowhere to put a knob. A sentence promising a setting nobody can write
	// is worse than no sentence, because it reads as a feature to whoever goes
	// looking for one.
	Params Parameters
}

// Neighbour is a value in another column of the same row, as it stands when the
// damage runs, with the numbering scheme behind that column.
type Neighbour struct {
	Value    string
	Provider provider.Provider
}

// Parameters are a mutator's knobs.
//
// The values are untyped because the catalog carries several kinds of scalar.
// Readers are added here as a mutator needs one, rather than in advance, so
// that the ones that exist are the ones something uses.
type Parameters map[string]any

// Text reads a parameter as text and says whether it was there and was text.
//
// The second result is not decoration. A mutator asked to write a replacement
// it was never given has nothing to write, and inventing one would be this tool
// deciding what damage to do.
func (p Parameters) Text(name string) (string, bool) {
	written, ok := p[name].(string)
	return written, ok
}

// Whole reads a parameter as a whole number and says whether it was there and
// was one.
//
// # Why three types and not one
//
// Measured on 2026-08-11: the catalog reader hands whole numbers over as
// uint64, which is what the YAML library produces for an unsigned literal. A
// negative one would arrive as int64, and a parameter built in a test is
// written as a plain int. All three mean the same thing to a mutator, and a
// reader that knew only the one the catalog happens to use today would refuse a
// value somebody wrote by hand and look like a defect in their policy.
//
// A fraction is deliberately not one of them. Truncating 2.5 to 2 would be this
// tool deciding how much damage to do, and the catalog carries fractions for
// other parameters, so the two kinds have to stay apart.
func (p Parameters) Whole(name string) (int, bool) {
	switch value := p[name].(type) {
	case int:
		return value, true
	case int64:
		return int(value), true
	case uint64:
		return int(value), true
	default:
		return 0, false
	}
}

// Outcome is what a mutator did. It is built by one of the constructors below,
// so a combination that says two things at once cannot be written down.
//
// It holds no pointer, so that two of them can be compared: the same damage
// asked for twice has to answer the same.
type Outcome struct {
	value    string
	hasValue bool
	cell     dataset.Cell
	hasCell  bool
	// added is a member put in the object, with no key when none was.
	added   dataset.Member
	body    dataset.Body
	applied bool
	unfit   bool
	reason  string
}

// Done reports damage that happened, carrying the value that took the old
// one's place.
func Done(value string) Outcome { return Outcome{value: value, hasValue: true, applied: true} }

// Respelled reports damage to how a value is written in JSON, carrying the
// exact text written there and the value a reader finds in it. The value of the
// record stays as it was, for the forms that have no objects.
func Respelled(value, written string) Outcome {
	respelled := Reshaped(dataset.Cell{JSON: written})
	respelled.value, respelled.hasValue = value, true
	return respelled
}

// Reshaped reports damage that left no single value in the cell of an object:
// the key is gone, it stands twice, or it holds a null or a list.
func Reshaped(cell dataset.Cell) Outcome { return Outcome{cell: cell, hasCell: true, applied: true} }

// Added reports a member put in the object that no column stands behind.
func Added(member dataset.Member) Outcome { return Outcome{added: member, applied: true} }

// Rebodied reports damage to the object as a whole.
func Rebodied(body dataset.Body) Outcome { return Outcome{body: body, applied: true} }

// Skipped reports damage that did not happen, carrying why.
//
// The reason reaches the manifest and from there a person reading a report, so
// it is a sentence about the data rather than about the code.
func Skipped(reason string) Outcome { return Outcome{reason: reason} }

// Unfit reports damage that did not happen because the value as it stands
// cannot carry it, which can be read off the value before any damage is done:
// it is empty, it holds no letter for damage made of letters, it already is
// what the damage would make of it.
//
// # Why this is not Skipped
//
// The engine may try an unfit order on another column of the same row that the
// damage covers, and it never does that for Skipped. The line matters because
// some declines are findings about the row. Damage that asked a validator
// whether it would be noticed, and heard no, has learnt something about this
// value, and moving the damage to the next column until one notices would erase
// it. So a decline that came from trying the damage, or from asking anything
// beyond the value, is Skipped.
func Unfit(reason string) Outcome { return Outcome{reason: reason, unfit: true} }

// Applied reports whether the damage happened.
func (o Outcome) Applied() bool { return o.applied }

// ValueUnfit reports whether the damage did not happen for what the value
// itself shows, and so might happen in another column.
func (o Outcome) ValueUnfit() bool { return o.unfit }

// Value is what took the old value's place, meaningful only when HasValue.
func (o Outcome) Value() string { return o.value }

// HasValue reports whether anything a text can say took the old value's place.
// It is false for damage that left a list there or no key at all, and for
// damage that did not happen.
func (o Outcome) HasValue() bool { return o.hasValue }

// Cell is how the cell stands in the object now, nil when its value says so.
func (o Outcome) Cell() *dataset.Cell {
	if !o.hasCell {
		return nil
	}
	return &o.cell
}

// Member is what was added to the object, nil when nothing was.
func (o Outcome) Member() *dataset.Member {
	if o.added.Key == "" {
		return nil
	}
	return &o.added
}

// Body is what became of the object as a whole.
func (o Outcome) Body() dataset.Body { return o.body }

// OfValue reports whether the damage was done to the value of a field, however
// it stands there now, rather than to the object around it.
func (o Outcome) OfValue() bool { return o.hasValue || o.hasCell }

// Reason is why the damage did not happen, meaningful only when it did not.
func (o Outcome) Reason() string { return o.reason }

// Mutator is one piece of damage.
type Mutator interface {
	// ID is the catalog identifier this implements. The entry beside it
	// carries everything else, including what a test should expect.
	ID() catalog.ID

	// Damage returns what happened. It is called only after the engine has
	// found the entry applicable, so it may assume the field suits it and
	// refuse only for reasons the catalog cannot express.
	Damage(target Target) Outcome
}
