package draft

import (
	"math/big"

	"github.com/donislawdev/qadatagenerator/internal/adapter/infer"
	"github.com/donislawdev/qadatagenerator/internal/adapter/openapi"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
)

// usualRanges are the ranges of numbers whose name says how large they are, for
// a description that gives none. Without one an age would be drawn up to a
// million.
var usualRanges = map[string][2]int64{
	"age": {18, 90}, "wiek": {18, 90}, "quantity": {1, 10}, "qty": {1, 10}, "ilosc": {1, 10},
	"count": {1, 10}, "year": {2000, 2030}, "rok": {2000, 2030}, "month": {1, 12}, "day": {1, 28},
	"percent": {0, 100}, "percentage": {0, 100}, "discountpercent": {0, 100},
	"latitude": {-90, 90}, "lat": {-90, 90}, "longitude": {-180, 180}, "lng": {-180, 180}, "lon": {-180, 180},
	"rating": {1, 5}, "score": {0, 100}, "port": {1024, 65535},
}

// The numbers this build draws: whole ones, and ones with two places, which are
// counted here in hundredths.
const (
	// wholeMost and decimalMost are the largest ones drawn without a bound,
	// 999999 and 999.99, in units of each. A range that begins above them needs
	// an end of its own.
	wholeMost   = 999_999
	decimalMost = 99_999
	// farthest is the largest bound written into a recipe. A description made by
	// a tool often gives the ends of the type its language uses, and those are
	// no rule about the value.
	farthest = 1_000_000_000_000
	// width is how far past the only end given the range goes.
	width = 1000
)

// numeric is a field for a number, inside the range the description gives.
func numeric(name string, schema *openapi.Schema) (column, string) {
	kind, scale := values.TypeInteger, int64(1)
	if schema.Kind == openapi.Decimal {
		kind, scale = values.TypeDecimal, 100
	}
	field := recipe.Field{Type: kind}
	low, high := ends(name, schema, scale)
	if low != nil && high != nil && low.Cmp(high) > 0 {
		return between(field, schema)
	}
	if step := schema.MultipleOf; step != nil && !steps(scale, step) {
		return multiples(field, step, low, high, scale)
	}
	if low != nil {
		field.MinValue = written(low, scale)
	}
	if high != nil {
		field.MaxValue = written(high, scale)
	}
	return column{field: field}, ""
}

// ends are the smallest and the largest number to draw, in units, or nil where
// what this build draws by itself is already inside.
func ends(name string, schema *openapi.Schema, scale int64) (*big.Int, *big.Int) {
	low, high := inward(schema.Low, scale, 1), inward(schema.High, scale, -1)
	if usual, known := usualRanges[infer.Folded(lastOf(name))]; known {
		low, high = narrowed(low, high, big.NewInt(usual[0]*scale), big.NewInt(usual[1]*scale))
	}
	most := big.NewInt(wholeMost)
	if scale > 1 {
		most = big.NewInt(decimalMost)
	}
	switch {
	case low != nil && high == nil && low.Cmp(most) >= 0:
		high = new(big.Int).Add(low, big.NewInt(width*scale))
	case high != nil && low == nil && high.Sign() < 0:
		low = new(big.Int).Sub(high, big.NewInt(width*scale))
	}
	return low, high
}

// narrowed fills in the end the description leaves out with the usual one. A
// range with both ends is the description's own, and one that lies outside the
// usual range is not about the thing the name usually means.
func narrowed(low, high, usualLow, usualHigh *big.Int) (*big.Int, *big.Int) {
	switch {
	case low != nil && high != nil, low != nil && low.Cmp(usualHigh) >= 0, high != nil && high.Cmp(usualLow) <= 0:
		return low, high
	case low == nil:
		low = usualLow
	case low.Cmp(usualLow) < 0:
		low = usualLow
	}
	if high == nil || high.Cmp(usualHigh) > 0 {
		high = usualHigh
	}
	return low, high
}

// inward is an end of the range in units, moved to the nearest one inside it.
// An end farther than any recipe needs is none.
func inward(end *openapi.Bound, scale, toward int64) *big.Int {
	if end == nil {
		return nil
	}
	units := new(big.Rat).Mul(end.Value, new(big.Rat).SetInt64(scale))
	if new(big.Rat).Abs(units).Cmp(new(big.Rat).SetInt64(farthest*scale)) > 0 {
		return nil
	}
	// The quotient is rounded down, and the smallest end has to go up.
	whole := new(big.Int).Div(units.Num(), units.Denom())
	exact := units.IsInt()
	switch {
	case !exact && toward > 0, exact && end.Open && toward > 0:
		whole.Add(whole, big.NewInt(1))
	case exact && end.Open:
		whole.Sub(whole, big.NewInt(1))
	}
	return whole
}

// written is a number of units as a recipe writes it.
func written(units *big.Int, scale int64) string {
	if scale == 1 {
		return units.String()
	}
	return new(big.Rat).SetFrac(units, big.NewInt(scale)).FloatString(2)
}

// steps reports whether every number drawn is a multiple of the step anyway, as
// every price in cents is of 0.01.
func steps(scale int64, step *big.Rat) bool {
	return new(big.Rat).Quo(big.NewRat(1, scale), step).IsInt()
}

// between is a field for a range too narrow for the numbers this build draws,
// such as 0.001 to 0.002: the number in the middle, written out.
func between(field recipe.Field, schema *openapi.Schema) (column, string) {
	if schema.Kind == openapi.Whole || schema.Low == nil || schema.High == nil || schema.Low.Value.Cmp(schema.High.Value) > 0 {
		return column{}, "allows no number at all"
	}
	middle := new(big.Rat).Add(schema.Low.Value, schema.High.Value)
	middle.Mul(middle, big.NewRat(1, 2))
	text, exact := decimalText(middle)
	if !exact || schema.Low.Value.Cmp(schema.High.Value) == 0 && (schema.Low.Open || schema.High.Open) {
		return column{}, "allows no number a recipe can write"
	}
	field.Values = []string{text}
	return column{field: field}, ""
}

// mostMultiples is how many multiples of a step are written out.
const mostMultiples = 10

// multiples is a field for the multiples of a step, written out because a
// recipe has no word for them.
func multiples(field recipe.Field, step *big.Rat, low, high *big.Int, scale int64) (column, string) {
	from := new(big.Rat)
	if low != nil {
		from.SetFrac(low, big.NewInt(scale))
	}
	// The first multiple that is not below the smallest number.
	times := new(big.Rat).Quo(from, step)
	first := new(big.Int).Div(times.Num(), times.Denom())
	if !times.IsInt() {
		first.Add(first, big.NewInt(1))
	}
	var most *big.Rat
	if high != nil {
		most = new(big.Rat).SetFrac(high, big.NewInt(scale))
	}
	if low == nil && (most == nil || most.Cmp(step) >= 0) {
		// Zero is a multiple of everything and says nothing.
		first.SetInt64(1)
	}
	for at := range int64(mostMultiples) {
		value := new(big.Rat).SetInt(new(big.Int).Add(first, big.NewInt(at)))
		value.Mul(value, step)
		if most != nil && value.Cmp(most) > 0 {
			break
		}
		if text, exact := decimalText(value); exact {
			field.Values = append(field.Values, text)
		}
	}
	if len(field.Values) == 0 {
		return column{}, "allows no number a recipe can write"
	}
	return column{field: field}, ""
}

// decimalText is a number written out in full, and false when it takes more
// places than anybody would write.
func decimalText(value *big.Rat) (string, bool) {
	for places := range 13 {
		text := value.FloatString(places)
		if back, _ := new(big.Rat).SetString(text); back.Cmp(value) == 0 {
			return text, true
		}
	}
	return "", false
}
