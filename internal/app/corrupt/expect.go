package corrupt

import (
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// Tally is how the draws choosing rows fell over one table, counted once, so
// that how many rows any share chooses is answered without drawing again.
//
// # Why a count of draws and not the rows themselves
//
// A share is held against each row's draw, so the rows a share chooses are the
// rows whose draw came out under it. Counting the rows at each value of the draw
// answers that for every share at once, in rowParts steps whatever the size of
// the table, and a screen asks again at every keystroke in the share.
//
// The draws depend on the seed, the entity and the number of rows, and on
// nothing a person changes while choosing what to damage. A tally is therefore
// worked out once per seed, while the file is being read.
type Tally struct {
	// rows is how many rows the table holds.
	rows int
	// byDraw counts the rows whose draw came out at each value.
	byDraw []int
}

// tallyStopEvery is how many rows are drawn between two questions to whatever
// may stop the count. Drawing one row takes about a tenth of a microsecond
// (internal/domain/seed), so this answers a stop within a few milliseconds.
const tallyStopEvery = 1 << 14

// TallyOf draws for every row of one table, the way a run draws for it.
//
// stop is asked every tallyStopEvery rows, because the table is somebody else's
// and they chose its size.
func TallyOf(source seed.Source, entity string, rows int, stop Halt) (Tally, error) {
	tally := Tally{rows: rows, byDraw: make([]int, rowParts)}
	for row := range rows {
		if row%tallyStopEvery == 0 {
			if err := stop.Stopped(); err != nil {
				return Tally{}, err
			}
		}
		tally.byDraw[rowDraw(source, entity, row)]++
	}
	return tally, nil
}

// chosenBy is how many rows a share chooses.
func (t Tally) chosenBy(portion share) int {
	if portion.all {
		return t.rows
	}
	chosen := 0
	for drawn, count := range t.byDraw {
		if portion.takes(int64(drawn)) {
			chosen += count
		}
	}
	return chosen
}

// Expected is what a run of a policy over one table will order, worked out
// before the run from the same draws the run makes.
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

// Expect works out what a run of a policy will order in a table, without
// running it.
//
// # Why this is a count and not an estimate
//
// Which rows are damaged is a draw, and until 2026-11-30 every surface refused
// to put a number on it, on the reasoning that a number the real run then
// missed would be worse than none. The draw is made from the seed, the entity
// and the row, and from nothing else, so the same draws made here are the ones
// the run makes. What a share chooses is then certain, and a small file where it
// chooses nothing was the case the refusal to count left unexplained (DEC-345).
//
// The walk over the entries and the number each row is given are the
// selector's own rules, through the same functions, so this and Orders cannot
// disagree about which damage a chosen row receives.
func Expect(policy recipe.Policy, described catalog.Catalog, source seed.Source, tally Tally) (Expected, error) {
	portion, err := shareOf(policy.Rows)
	if err != nil {
		return Expected{}, err
	}
	expected := Expected{Rows: tally.rows}
	entries := entriesOf(policy, described)
	if len(entries) == 0 {
		return expected, nil
	}
	expected.Chosen = tally.chosenBy(portion)
	start := startOf(source, entries)
	each := min(perRowOf(policy), len(entries))
	for taken := range expected.Chosen {
		for i := range each {
			if spans(entries[(start+taken+i)%len(entries)].Layer, tally.rows) {
				expected.Defects++
			} else {
				expected.Unpartnered++
			}
		}
	}
	return expected, nil
}
