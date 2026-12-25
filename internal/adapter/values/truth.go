package values

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// truths are the two values of a field declared as boolean, in the words JSON
// writes them with and every form of a file keeps.
var truths = []string{"false", "true"}

// truth draws one of the two values of a field declared as boolean.
func (s Source) truth(req generate.Request) string {
	return truths[s.seed.IntN(coordinate(req, ":truth"), int64(len(truths)))]
}

// truthFits refuses a boolean the recipe bounds like a number, or limits to
// fewer characters than its longer value takes.
//
// A limit of four leaves room for true alone, and a column that is always true
// is not what a boolean says it is, so it is refused rather than filled.
func truthFits(req generate.Request) error {
	if _, err := spanOf(req); err != nil {
		return err
	}
	for _, value := range truths {
		if !fits(value, req) {
			return fault.New(fault.Config, fmt.Sprintf(
				"a field declared as %s takes values of up to %d %s, and the field accepts %d",
				TypeBoolean, measure(value, req.Unit), req.Unit, req.MaxLength)).
				DoInstead("raise max_length, or leave it out")
		}
	}
	return nil
}

// truthDomain is the two values, or nothing when the field cannot hold them,
// which is the answer the draw gives.
func truthDomain(req generate.Request) generate.Domain {
	if truthFits(req) != nil {
		return generate.Domain{Key: TypeBoolean}
	}
	return listDomain(TypeBoolean, truths)
}

// notTruth says why a value written under values cannot stand in a field
// declared as boolean, or nothing when it can.
//
// The two words are the only ones, although databases take yes, on and 1 as
// well: the object forms write a boolean without quotes, and JSON has no other
// words for it.
func notTruth(value string) string {
	if slices.Contains(truths, value) {
		return ""
	}
	return strconv.Quote(value) + " is neither true nor false"
}
