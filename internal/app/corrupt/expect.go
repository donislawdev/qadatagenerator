package corrupt

import (
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// Expected is what a run of a policy over one table will order, worked out
// before the run by the rules the run follows.
type Expected struct {
	// Rows is how many rows the table holds.
	Rows int
	// Chosen is how many of them the share chooses for damage.
	Chosen int
	// Defects is how many defects the run orders in them, which is the number a
	// finished run reports as ordered. How many of them reach the data is known
	// only by running, because damage can decline the value it is given.
	Defects int
	// Unpartnered is how many defects about the integrity of a set cannot be
	// ordered, counted the way Selector.Unpartnered counts them.
	Unpartnered int
}

// Expect works out what a run of a policy will order in a table of the entity
// holding rows rows, without running it.
//
// # Why this is a count and not an estimate
//
// Until 2026-11-30 every surface refused to put a number on the rows a share
// chooses, on the reasoning that a number the real run then missed would be
// worse than none, and a small file where the share chose nothing was the case
// that refusal left unexplained (DEC-345). The rows a share chooses are the ones
// the run chooses, worked out from the same spread, and since 2026-12-08 the
// spread says how many without being asked about every row (DEC-362), so a
// table of millions costs a screen nothing.
//
// The walk over the entries and the number each row is given are the
// selector's own rules, through the same functions, so this and Orders cannot
// disagree about which damage a chosen row receives.
func Expect(policy recipe.Policy, described catalog.Catalog, source seed.Source, entity string,
	rows int) (Expected, error) {
	portion, err := shareOf(policy.Rows)
	if err != nil {
		return Expected{}, err
	}
	expected := Expected{Rows: rows}
	entries := entriesOf(policy, described)
	if len(entries) == 0 {
		return expected, nil
	}
	expected.Chosen = int(portion.over(source, entity).Within(int64(rows)))
	start := startOf(source, entries)
	each := min(perRowOf(policy), len(entries))
	for taken := range expected.Chosen {
		for i := range each {
			if spans(entries[(start+taken+i)%len(entries)].Layer, rows) {
				expected.Defects++
			} else {
				expected.Unpartnered++
			}
		}
	}
	return expected, nil
}
