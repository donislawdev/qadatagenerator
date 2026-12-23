package seed

import "math"

// wholeShare is a hundred percent counted in hundredths of a percent.
const wholeShare = 10000

// Share is a share of the rows of a table, spread over them by the seed.
//
// # What it promises
//
// Of the first n rows it takes the share of n, rounded down or up, and exactly
// the share whenever that is a whole number of rows: nine of ten at ninety
// percent and five of ten at half. Whether a row is taken depends on the row and
// never on how many rows follow it, so a larger table takes the same rows among
// its first ones and adds rows at the end. That second promise is on the website
// and the owner chose it over rounding a half up on 2026-12-08 (DEC-362).
//
// # Why a share is spread rather than drawn for each row
//
// Until 2026-12-08 every row drew on its own whether a share took it, so a share
// held only on average. Ninety percent of ten rows left all ten empty about one
// time in three, which is 0.9 to the tenth power, and half of ten rows came out
// at five one time in four. Rounding the share of the whole table instead would
// make the rows taken depend on the size of the table, so the first rows of a
// larger table would change. Both promises together leave one shape, and this
// is it.
//
// # How
//
// The rows are cut into blocks at the rows where the share of the rows so far
// reaches the next whole number, and one row of every block is taken, at a place
// in the block drawn from the seed. A block ends exactly where the share of the
// rows before it is whole, which is what makes the count exact there, and only
// the block a table ends inside can fall either way. At ten percent a block is
// ten rows long and one of them, anywhere, is taken.
//
// Above a half the blocks would be one or two rows long and the rows left out
// would stand at fixed places. So above a half the rows left out are spread the
// same way and every other row is taken, which keeps the places drawn.
type Share struct {
	source Source
	at     Coordinate
	// part is the share the blocks spread, in hundredths of a percent, at most
	// half of the whole, and flipped says the blocks spread the rows left out.
	part    int64
	flipped bool
}

// Share returns a share of percent, from nought to a hundred and held to a
// hundredth of a percent, spread by the seed at a coordinate.
//
// The row of the coordinate is not used: every block is drawn at the
// coordinate with its own number as the row.
func (s Source) Share(c Coordinate, percent float64) Share {
	share := Share{source: s, at: c}
	switch {
	case !(percent > 0): // rather than <= 0, so that not a number is no share either
	case percent >= 100:
		share.part = wholeShare
	default:
		share.part = int64(math.Round(percent * 100))
	}
	if share.part*2 > wholeShare {
		share.part, share.flipped = wholeShare-share.part, true
	}
	return share
}

// Takes reports whether the share takes a row, counted from nought.
func (s Share) Takes(row int64) bool {
	if row < 0 {
		return false
	}
	return s.picked(row) != s.flipped
}

// Within is how many of the first rows of a table the share takes.
//
// It is worked out from the block the rows end in, without asking about every
// row, so a screen can say it at every key press over a table of millions.
func (s Share) Within(rows int64) int64 {
	if rows <= 0 {
		return 0
	}
	picked := int64(0)
	if s.part > 0 {
		// Every block before this one ends at or before the last row asked about.
		block := rows * s.part / wholeShare
		picked = block
		if start := s.start(block); start < rows && start+s.place(block) < rows {
			picked++
		}
	}
	if s.flipped {
		return rows - picked
	}
	return picked
}

// picked reports whether a row is the one its block picks.
func (s Share) picked(row int64) bool {
	if s.part <= 0 {
		return false
	}
	block := row * s.part / wholeShare
	return row == s.start(block)+s.place(block)
}

// start is the first row of a block: the first row at which the share of the
// rows so far reaches the block's number.
func (s Share) start(block int64) int64 {
	return (block*wholeShare + s.part - 1) / s.part
}

// place is where in its block a block picks its row, drawn from the seed.
func (s Share) place(block int64) int64 {
	at := s.at
	at.Row = block
	return s.source.IntN(at, s.start(block+1)-s.start(block))
}
