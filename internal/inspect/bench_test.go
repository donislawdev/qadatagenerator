package inspect_test

import (
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/inspect"
)

// BenchmarkTheMostValuesOneRequestTakes answers MaxValues values of the kinds a
// pasted list holds: correct and broken numbers, nine digits that are
// ambiguous, and words. The worst case is the value nothing accepts, which asks
// every scheme twice and recomputes every check digit.
func BenchmarkTheMostValuesOneRequestTakes(b *testing.B) {
	mix := []string{peselValid, peselBroken, nineDigits, ibanBroken, "hello", nipDashedBroken, isbnValid}
	values := make([]string, inspect.MaxValues)
	for i := range values {
		values[i] = mix[i%len(mix)]
	}
	b.ResetTimer()
	for range b.N {
		if _, refused := inspect.Inspect(inspect.Request{Values: values}); refused.Refused() {
			b.Fatal(refused)
		}
	}
}
