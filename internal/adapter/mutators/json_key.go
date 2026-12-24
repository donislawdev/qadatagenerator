package mutators

import (
	"strconv"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/jsontext"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
)

// Damage to the keys of a JSON object: one that is missing, one that stands
// there twice, and one nobody asked for.
//
// A comma separated file has no way to write any of the three, so the value of
// the record stays as it was and only a writer of objects shows the damage
// (dataset.Object).

// The catalog entries these implement.
const (
	jsonMissingKeyID   catalog.ID = "L2.json.missing_key"
	jsonDuplicateKeyID catalog.ID = "L1.json.duplicate_key"
	jsonUnknownKeyID   catalog.ID = "L2.json.unknown_key"
)

// jsonMissingKey leaves the key of a field out of the object.
//
// Whether the field is required is not asked here. The entry says it needs a
// required one, and the engine has already asked the column.
type jsonMissingKey struct{}

// ID is the catalog identifier.
func (jsonMissingKey) ID() catalog.ID { return jsonMissingKeyID }

// Damage takes the key away, whatever its value is.
func (jsonMissingKey) Damage(mutator.Target) mutator.Outcome {
	return mutator.Reshaped(dataset.Cell{Gone: true})
}

// secondValueParameter is the knob of the entry about a repeated key. Its
// default is null.
const secondValueParameter = "second_value"

// jsonDuplicateKey writes the key of a field a second time, with another value.
//
// The first one keeps the value of the record. A reader that takes the first
// and a reader that takes the last then disagree about the record, which is
// what the entry is there to show.
type jsonDuplicateKey struct{}

// ID is the catalog identifier.
func (jsonDuplicateKey) ID() catalog.ID { return jsonDuplicateKeyID }

// Damage repeats the key.
func (jsonDuplicateKey) Damage(target mutator.Target) mutator.Outcome {
	second := jsontext.Null
	if given, isText := target.Params.Text(secondValueParameter); isText {
		second = jsontext.Quote(given)
	}
	if target.Value == "" {
		// A field with no value is written as null, so the second key would
		// say what the first one does.
		return mutator.Unfit("the value is empty, so a second key would not disagree with the first")
	}
	return mutator.Reshaped(dataset.Cell{JSON: second, Twice: true})
}

// The knobs of the entry about a key the schema does not have.
const (
	addedKeyParameter   = "key"
	addedValueParameter = "value"
)

// jsonUnknownKey adds a member no field stands behind.
type jsonUnknownKey struct{}

// ID is the catalog identifier.
func (jsonUnknownKey) ID() catalog.ID { return jsonUnknownKeyID }

// Damage adds the key, with a number after it when the object already has one
// of that name.
func (jsonUnknownKey) Damage(target mutator.Target) mutator.Outcome {
	wanted, named := target.Params.Text(addedKeyParameter)
	value, given := target.Params.Text(addedValueParameter)
	if !named || !given || wanted == "" {
		return mutator.Skipped("no key and value were given to add to the object")
	}
	key := wanted
	for next := 2; target.Keys[key]; next++ {
		key = wanted + "_" + strconv.Itoa(next)
	}
	return mutator.Added(dataset.Member{Key: key, JSON: jsontext.Quote(value)})
}
