package mutators

import (
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
)

// Damage to a JSON object as a whole: one that does not end, one that is not
// there, and one said to be something else.

// The catalog entries these implement.
const (
	jsonUnclosedBraceID  catalog.ID = "L1.json.unclosed_brace"
	jsonEmptyBodyID      catalog.ID = "L1.json.empty_body"
	httpWrongContentType catalog.ID = "L0.http.wrong_content_type"
)

// jsonBody is damage that needs nothing from the record, because it happens
// around it. What it does is a word for the writer (dataset.Body), which is the
// only one that has the object.
type jsonBody struct {
	id   catalog.ID
	left dataset.Body
}

var (
	jsonUnclosedBrace = jsonBody{id: jsonUnclosedBraceID, left: dataset.BodyUnclosed}
	jsonEmptyBody     = jsonBody{id: jsonEmptyBodyID, left: dataset.BodyEmpty}
	jsonMislabelled   = jsonBody{id: httpWrongContentType, left: dataset.BodyMislabelled}
)

// ID is the catalog identifier.
func (j jsonBody) ID() catalog.ID { return j.id }

// Damage says what is to become of the object.
func (j jsonBody) Damage(mutator.Target) mutator.Outcome { return mutator.Rebodied(j.left) }
