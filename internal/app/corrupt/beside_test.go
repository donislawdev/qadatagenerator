package corrupt_test

import (
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/intl"
	"github.com/donislawdev/qadatagenerator/internal/app/corrupt"
	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

const neighbourlyID catalog.ID = "L4.beside.reported"

// neighbourly is damage that writes what stood beside the value, so a test can
// read off the result what the engine handed over.
type neighbourly struct{}

func (neighbourly) ID() catalog.ID { return neighbourlyID }

func (neighbourly) Damage(target mutator.Target) mutator.Outcome {
	scheme := "none"
	if target.Beside.Provider != nil {
		scheme = target.Beside.Provider.ID()
	}
	return mutator.Done(target.Beside.Value + "|" + scheme)
}

// 🔴 A column that belongs to a card is damaged with the number of the same row
// in hand, as that number stands now, and any other column with nothing.
//
// Without it the damage to a security code would have to guess the brand, and a
// guess beside a card of the other brand puts the pair right instead of wrong.
func TestTheDamageSeesTheCardOfItsOwnRow(t *testing.T) {
	engine := corrupt.New(aCatalog(t, neighbourlyID), registry{neighbourlyID: neighbourly{}},
		schemes{"card": intl.Card{}}, capability.NewSet(), seed.New("beside"))
	numbers := map[int]string{1: "4242424242424242", 2: "378282246310005"}

	for _, given := range []struct {
		what   string
		row    int
		cardIn string
		want   string
	}{
		{"the first row", 1, "pan", "4242424242424242|card"},
		{"the second row", 2, "pan", "378282246310005|card"},
		{"a column that belongs to no card", 1, "", "|none"},
		{"a card the row does not have", 1, "ghost", "|none"},
	} {
		cell := func(field string) (corrupt.Cell, bool) {
			switch field {
			case "pan":
				return corrupt.Cell{Value: numbers[given.row],
					Field: recipe.FieldInfo{Name: "pan", Type: "identifier", Scheme: "card"}}, true
			case "code":
				return corrupt.Cell{Value: "123",
					Field: recipe.FieldInfo{Name: "code", Type: "string", CardIn: given.cardIn}}, true
			}
			return corrupt.Cell{}, false
		}
		order := corrupt.Order{ID: "d1", Mutator: neighbourlyID, Entity: "payment", Row: given.row, Field: "code"}
		if entry, change, _ := engine.ApplyInRow(order, corrupt.Row{Cell: cell}); change.Value != given.want {
			t.Errorf("%s: the damage saw %q beside the value, want %q (%s)",
				given.what, change.Value, given.want, entry.FailureReason)
		}
	}
}
