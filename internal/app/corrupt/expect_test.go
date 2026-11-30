package corrupt_test

import (
	"fmt"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/app/corrupt"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// replayed is what a run orders, read off the selector a run uses, row by row.
//
// A row was chosen when it got at least one order or left a defect about the
// integrity of a set unordered, because a chosen row fills every place it is
// given with one or the other.
func replayed(t *testing.T, described catalog.Catalog, policy recipe.Policy, from string,
	rows int) corrupt.Expected {
	t.Helper()
	made, err := corrupt.NewSelector(policy, described, aView("name"), seed.New(from))
	if err != nil {
		t.Fatalf("the selector refused this policy: %v", err)
	}
	ran := corrupt.Expected{Rows: rows}
	for row := range rows {
		before := made.Unpartnered()
		orders := made.Orders("customer", row, rows)
		ran.Defects += len(orders)
		if len(orders) > 0 || made.Unpartnered() > before {
			ran.Chosen++
		}
	}
	ran.Unpartnered = made.Unpartnered()
	return ran
}

// expected is what Expect says a run of that policy will order.
func expected(t *testing.T, described catalog.Catalog, policy recipe.Policy, from string,
	rows int) corrupt.Expected {
	t.Helper()
	tally, err := corrupt.TallyOf(seed.New(from), "customer", rows, corrupt.NeverStops{})
	if err != nil {
		t.Fatalf("the draws could not be counted: %v", err)
	}
	said, err := corrupt.Expect(policy, described, seed.New(from), tally)
	if err != nil {
		t.Fatalf("Expect refused a policy the selector took: %v", err)
	}
	return said
}

// 🔴 What a surface says a run will order is what the run orders.
//
// The count is shown before the run and the run then reports its own, and the
// two sit a few lines apart on one screen. Every pairing of a table size, a
// share, a setting for defects per row, the layers named and a seed is replayed
// through the selector a run uses, including a table of one row where damage to
// a set has no second row to span, and a share of nought.
//
// Run once 2026-11-30 against a count that gave every row its full setting
// without the cap of a short walk: the catalog of two entries caught it.
//
// The canary replays under another seed and requires some pairing to differ,
// which is the proof that a count worked out from the wrong draws is caught
// here rather than agreeing by accident.
func TestTheCountBeforeARunIsWhatTheRunOrders(t *testing.T) {
	real, all, _ := realLayers(t)
	// Two entries, fewer than a row is given when it may carry any number, so
	// the walk caps what one row is ordered.
	small := aCatalog(t, "L2.a.one", "L5.b.two")
	cases := []struct {
		described catalog.Catalog
		layers    []string
	}{{real, []string{"L2", "L3"}}, {real, []string{"L5"}}, {real, all}, {small, []string{"L2", "L5"}}}
	shares := []string{"", "0%", "5%", "33.3%", "50%", "100%"}
	perRows := []string{"", "any"}
	seeds := []string{"0", "7", "banana"}
	tables := []int{0, 1, 2, 3, 7, 40, 500}

	differs := false
	for _, each := range cases {
		described, layers := each.described, each.layers
		for _, share := range shares {
			for _, perRow := range perRows {
				for _, from := range seeds {
					for _, rows := range tables {
						policy := recipe.Policy{Layers: layers, Rows: share, PerRow: perRow}
						said := expected(t, described, policy, from, rows)
						ran := replayed(t, described, policy, from, rows)
						name := fmt.Sprintf("layers %v, rows %q, per row %q, seed %q, %d rows",
							layers, share, perRow, from, rows)
						if said != ran {
							t.Errorf("%s: said %+v before the run, and the run ordered %+v", name, said, ran)
						}
						if other := replayed(t, described, policy, from+"-other", rows); other != said {
							differs = true
						}
					}
				}
			}
		}
	}
	if !differs {
		t.Error("the count agreed with a run under another seed in every pairing, " +
			"so this would not notice a count worked out from the wrong draws")
	}
}

// A small share of a small file can choose nothing, and the count says so.
//
// This is the run the audit of 2026-11-25 made from the window: a file of two
// records, the share left at five percent and seed nought, ordered no defect
// and reported success. The count has to say nought for it, from the same
// entity name the run draws under.
func TestASmallShareOfASmallFileChoosesNothing(t *testing.T) {
	described, _, _ := realLayers(t)
	tally, err := corrupt.TallyOf(seed.New("0"), "kontakty", 2, corrupt.NeverStops{})
	if err != nil {
		t.Fatalf("the draws could not be counted: %v", err)
	}
	policy := recipe.Policy{Layers: []string{"L2", "L3"}, Rows: corrupt.DefaultShare()}
	said, err := corrupt.Expect(policy, described, seed.New("0"), tally)
	if err != nil {
		t.Fatalf("Expect refused the default share: %v", err)
	}
	if said.Chosen != 0 || said.Defects != 0 || said.Rows != 2 {
		t.Errorf("five percent of two records with seed nought should choose none of two, and it said %+v", said)
	}
	every, err := corrupt.Expect(recipe.Policy{Layers: policy.Layers, Rows: "100%"},
		described, seed.New("0"), tally)
	if err != nil || every.Chosen != 2 || every.Defects != 2 {
		t.Errorf("a hundred percent of two records should choose both and order two, and it said %+v, %v", every, err)
	}
}

// The default share a surface puts in its field is the one an empty share is
// read as.
func TestTheDefaultShareIsWhatNothingMeans(t *testing.T) {
	described, _, _ := realLayers(t)
	tally, err := corrupt.TallyOf(seed.New("0"), "customer", 2000, corrupt.NeverStops{})
	if err != nil {
		t.Fatalf("the draws could not be counted: %v", err)
	}
	layers := []string{"L2"}
	empty, _ := corrupt.Expect(recipe.Policy{Layers: layers}, described, seed.New("0"), tally)
	named, err := corrupt.Expect(recipe.Policy{Layers: layers, Rows: corrupt.DefaultShare()},
		described, seed.New("0"), tally)
	if err != nil {
		t.Fatalf("the default share %q is refused: %v", corrupt.DefaultShare(), err)
	}
	if empty != named || empty.Chosen == 0 {
		t.Errorf("an empty share chose %+v and %q chose %+v", empty, corrupt.DefaultShare(), named)
	}
}

// Counting the draws over somebody else's file can be stopped, as reading it
// can, and a stopped count says why rather than answering with a partial one.
func TestCountingTheDrawsCanBeStopped(t *testing.T) {
	halt := &stopsAfter{after: 1}
	_, err := corrupt.TallyOf(seed.New("0"), "customer", 1<<20, halt)
	if fault.KindOf(err) != fault.Interrupted {
		t.Fatalf("a stopped count answered %v", err)
	}
	if halt.asks != 2 {
		t.Errorf("the count asked whether to stop %d times before stopping, and two was expected", halt.asks)
	}
}

// A share that cannot be read is refused here as well, rather than counted as
// nought.
func TestAnUnreadableShareIsRefusedByTheCount(t *testing.T) {
	described, _, _ := realLayers(t)
	if _, err := corrupt.Expect(recipe.Policy{Layers: []string{"L2"}, Rows: "banana"},
		described, seed.New("0"), corrupt.Tally{}); fault.KindOf(err) != fault.Config {
		t.Errorf("an unreadable share was answered with %v", err)
	}
}
