package corrupt

// Expected is what a run will order over the whole dataset, worked out before
// the run by the rules the run follows.
type Expected struct {
	// Rows is how many rows the dataset holds, over all its tables.
	Rows int
	// Chosen is how many of them will be ordered damage.
	Chosen int
	// Defects is how many defects the run orders in them, which is the number a
	// finished run reports as ordered. How many of them reach the data is known
	// only by running, because damage can decline the value it is given.
	Defects int
}

// Expected works out what the run will order, without running it and without
// moving the walks.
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
// It is asked of the selector the run would use, so this and Orders cannot
// disagree about which damage a table can carry.
//
// A table that can carry none of the damage has no chosen rows, because nothing
// happens in them.
func (s *Selector) Expected() Expected {
	var expected Expected
	for _, entity := range s.order {
		at := s.walks[entity]
		expected.Rows += at.rows
		if len(at.kinds) == 0 {
			continue
		}
		chosen := int(s.share.over(s.source, entity).Within(int64(at.rows)))
		expected.Chosen += chosen
		expected.Defects += chosen * s.perRow(at)
	}
	return expected
}
