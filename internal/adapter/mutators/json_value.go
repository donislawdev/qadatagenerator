package mutators

import (
	"strconv"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/jsontext"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
)

// Damage to how a value is written in JSON: nothing where a value has to be, a
// value in quotes, a value in a list, and a number a double cannot hold.

// The catalog entries these implement.
const (
	jsonNullValueID       catalog.ID = "L2.json.null_value"
	jsonNumberAsTextID    catalog.ID = "L2.json.number_as_text"
	jsonBooleanAsTextID   catalog.ID = "L2.json.boolean_as_text"
	jsonListForValueID    catalog.ID = "L2.json.list_for_value"
	jsonBeyondPrecisionID catalog.ID = "L2.json.number_beyond_precision"
)

// jsonNullValue writes null in place of the value.
type jsonNullValue struct{}

// ID is the catalog identifier.
func (jsonNullValue) ID() catalog.ID { return jsonNullValueID }

// Damage replaces the value with null.
func (jsonNullValue) Damage(target mutator.Target) mutator.Outcome {
	if target.Value == "" {
		return mutator.Unfit("the value is empty, and a field with no value may already be written as null")
	}
	return mutator.Reshaped(dataset.Cell{JSON: jsontext.Null})
}

// jsonAsText puts in quotes a value JSON writes without them.
//
// One type for numbers and booleans, because the damage is the same and only
// the columns it reaches differ, which the entries say.
type jsonAsText struct {
	id catalog.ID
	// kind is what the value has to be in JSON for quotes to change anything,
	// and called names it in a refusal.
	kind   jsontext.Kind
	called string
}

var (
	jsonNumberAsText  = jsonAsText{id: jsonNumberAsTextID, kind: jsontext.Number, called: "a number"}
	jsonBooleanAsText = jsonAsText{id: jsonBooleanAsTextID, kind: jsontext.Boolean, called: "true or false"}
)

// ID is the catalog identifier.
func (j jsonAsText) ID() catalog.ID { return j.id }

// Damage writes the value in quotes.
func (j jsonAsText) Damage(target mutator.Target) mutator.Outcome {
	if target.Field.InJSON != j.kind || !j.kind.Bare(target.Value) {
		return mutator.Unfit("JSON does not write this value as " + j.called + ", so it is in quotes already")
	}
	return mutator.Respelled(target.Value, jsontext.Quote(target.Value))
}

// jsonListForValue puts the value in a list of one.
type jsonListForValue struct{}

// ID is the catalog identifier.
func (jsonListForValue) ID() catalog.ID { return jsonListForValueID }

// Damage wraps the value, which stands in the list the way it would without it.
func (jsonListForValue) Damage(target mutator.Target) mutator.Outcome {
	if target.Value == "" {
		return mutator.Unfit("the value is empty, so a list of it would hold nothing to notice")
	}
	return mutator.Reshaped(dataset.Cell{JSON: "[" + target.Field.InJSON.Write(target.Value) + "]"})
}

// jsonBeyondPrecision writes a whole number a double cannot hold.
//
// # Why every record gets another one
//
// The usual column for this is an identifier, and two records with one
// identifier are refused for that and rightly, while the entry expects the
// number to be taken. So each record gets the odd number two further on than the
// record before it. Above the fifty third power of two a double holds only even
// numbers, so every one of them is a number it would change.
type jsonBeyondPrecision struct{}

// ID is the catalog identifier.
func (jsonBeyondPrecision) ID() catalog.ID { return jsonBeyondPrecisionID }

// Damage writes the number of this record, by the position the record has.
func (jsonBeyondPrecision) Damage(target mutator.Target) mutator.Outcome {
	first, given := target.Params.Whole(replacementParameter)
	if !given {
		return mutator.Skipped("no number was given to write")
	}
	written := strconv.FormatInt(int64(first)+2*target.At.Row, 10)
	if written == target.Value {
		return mutator.Unfit("the value is already this number, so writing it again would change nothing")
	}
	return mutator.Respelled(written, written)
}
