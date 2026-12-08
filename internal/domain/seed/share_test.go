package seed_test

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// spreadPercents are the shares the tests below spread: both ends, the ones the
// owner reported, shares whose blocks are not whole rows, and both sides of a
// half, where the rows left out start being the ones spread.
var spreadPercents = []float64{0, 0.01, 1, 5, 10, 15, 33.33, 40, 50, 60, 66.67, 90, 99, 99.99, 100}

// bounds is the share of n rows rounded down and up, from the share held to a
// hundredth of a percent.
func bounds(percent float64, rows int64) (int64, int64) {
	held := int64(math.Round(percent * 100))
	return rows * held / 10000, (rows*held + 9999) / 10000
}

// outOfBounds walks the first thousand rows with takes and reports the first
// count of rows so far that is not the share rounded down or up, or that is not
// the share exactly where the share is a whole number of rows.
func outOfBounds(percent float64, takes func(row int64) bool, within func(rows int64) int64) error {
	taken := int64(0)
	for row := range int64(1000) {
		if takes(row) {
			taken++
		}
		rows := row + 1
		low, high := bounds(percent, rows)
		if taken < low || taken > high {
			return fmt.Errorf("the first %d rows had %d taken, and the share is %d to %d", rows, taken, low, high)
		}
		if within != nil && within(rows) != taken {
			return fmt.Errorf("the first %d rows had %d taken, and Within said %d", rows, taken, within(rows))
		}
	}
	return nil
}

// 🔴 Of the first n rows a share takes the share of n, rounded down or up, and
// exactly the share where that is a whole number of rows.
//
// Every count from one row to a thousand is asked, which is every table of up
// to a thousand rows, because a share takes the same rows whatever the size of
// the table. Within is held to the same walk, since a screen says it before a
// run.
//
// The canary walks the rule a share followed until 2026-12-08, a chance for
// each row, and requires it to leave the bounds somewhere: ninety percent of ten
// rows leaving all ten empty is that rule.
func TestAShareTakesTheShareOfEveryFirstRows(t *testing.T) {
	strayed := false
	for _, from := range []string{"0", "1", "zażółć"} {
		for _, percent := range spreadPercents {
			at := seed.Coordinate{Entity: "customer", Field: "coupon", Purpose: "empty:block"}
			share := seed.New(from).Share(at, percent)
			if err := outOfBounds(percent, share.Takes, share.Within); err != nil {
				t.Errorf("%v%% under seed %q: %v", percent, from, err)
			}
			chance := func(row int64) bool {
				place := at
				place.Row = row
				return float64(seed.New(from).IntN(place, 10000)) < percent*100
			}
			if outOfBounds(percent, chance, nil) != nil {
				strayed = true
			}
		}
	}
	if !strayed {
		t.Error("a chance for each row stayed within the bounds for every share, so this would not notice it")
	}
}

// placesInFirstBlock is how many different rows of the first block the share
// takes, or leaves out above a half, under forty seeds.
func placesInFirstBlock(takes func(from string) func(row int64) bool, block, keep int64) int {
	var places []int64
	for index := range 40 {
		taken := takes(fmt.Sprint(index))
		for row := range block {
			if (taken(row) && keep == 1) || (!taken(row) && keep == 0) {
				if !slices.Contains(places, row) {
					places = append(places, row)
				}
			}
		}
	}
	return len(places)
}

// The seed decides where in its block a share takes a row, rather than the
// share standing at fixed places down the table.
//
// At ten percent a block is ten rows and the row taken can be any of them, and
// at ninety percent the row left out can. Under forty seeds at least eight of
// the ten places are met in each, which a uniform draw misses about one time in
// thirteen thousand: 120 ways to leave three places out, at 0.7 to the fortieth
// power each.
//
// The canary takes the first row of every block, which keeps every count above
// and would read the same, and requires it to be caught here.
func TestAShareSpreadsItsRowsByTheSeed(t *testing.T) {
	at := seed.Coordinate{Entity: "customer", Field: "coupon", Purpose: "empty:block"}
	spread := func(percent float64) func(string) func(int64) bool {
		return func(from string) func(int64) bool { return seed.New(from).Share(at, percent).Takes }
	}
	if got := placesInFirstBlock(spread(10), 10, 1); got < 8 {
		t.Errorf("ten percent took its row from %d of the first ten places under forty seeds", got)
	}
	if got := placesInFirstBlock(spread(90), 10, 0); got < 8 {
		t.Errorf("ninety percent left its row out at %d of the first ten places under forty seeds", got)
	}
	first := func(string) func(int64) bool { return func(row int64) bool { return row%10 == 0 } }
	if got := placesInFirstBlock(first, 10, 1); got >= 8 {
		t.Errorf("taking the first row of every block met %d places, so this would not notice it", got)
	}
}

// 🔴 The rows a share takes have not moved since they were written down.
//
// Every share of empty values and every share of damaged rows takes its rows
// here, so a change to which rows is a change somebody's dataset shows under the
// same seed. That goes to the changelog, and these lists are written again only
// on purpose.
func TestTheRowsAShareTakesHaveNotMoved(t *testing.T) {
	cases := []struct {
		from    string
		at      seed.Coordinate
		percent float64
		want    []int64
	}{
		{"run-1", seed.Coordinate{Entity: "customer", Field: "coupon", Purpose: "empty:block"}, 15,
			[]int64{3, 8, 15, 25, 27}},
		{"run-1", seed.Coordinate{Entity: "customer", Purpose: "corrupt:block"}, 40,
			[]int64{1, 3, 6, 8, 10, 13, 15, 18, 21, 24, 26, 29}},
		{"zażółć", seed.Coordinate{Entity: "kontrahent", Field: "nazwa", Purpose: "empty:block"}, 90,
			[]int64{0, 1, 2, 3, 4, 5, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 21, 22, 23, 24, 25, 26, 27, 28, 29}},
	}
	for _, each := range cases {
		share := seed.New(each.from).Share(each.at, each.percent)
		var got []int64
		for row := range int64(30) {
			if share.Takes(row) {
				got = append(got, row)
			}
		}
		if !slices.Equal(got, each.want) {
			t.Errorf("%v%% under seed %q at %+v takes rows %v of the first thirty, and %v was written down",
				each.percent, each.from, each.at, got, each.want)
		}
	}
}
