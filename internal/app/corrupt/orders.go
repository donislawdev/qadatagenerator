package corrupt

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// Selector decides what damage a policy asks for and where it lands.
//
// # Three separate choices, three different mechanisms
//
// Which rows are damaged is drawn from the seed. Which damage they get is taken
// from the catalog in a walk that visits every kind a table can carry once
// before any repeats. Which field it lands on comes from what the entry says it
// applies to. They are separate because they answer to different things, and
// collapsing them would tie the amount of damage to the size of the catalog.
//
// # Why the mutator is taken in order rather than drawn
//
// Drawing as many orders as there are entries leaves about a third of the
// entries untouched, which is the coupon collector rather than bad luck.
// Somebody writing layers: [L2, L3] is asking for the line of defence to be
// covered, not sampled, so every kind of damage a table can carry gets its entry
// in the manifest before any of them repeats.
//
// # Why the walk spreads the layers and starts at a drawn place
//
// Walked in identifier order from the first entry, a file of three rows with
// every layer named gets the first three entries of one layer and nothing else,
// for every seed. So the walk spreads each layer's entries evenly over its length
// (walkOf says how), which lets a few rows touch as many layers as there are
// rows, and the place it starts is drawn from the seed, so another seed reaches
// other entries.
//
// # Why every table has a walk of its own
//
// Tables hold different columns, so they carry different damage. The walk of one
// also stays where it is when another table grows or shrinks: with one walk over
// the whole dataset, a recipe asking for ten more customers would have moved the
// damage of every order after them.
//
// # Why damage no table can carry is ordered nowhere
//
// The share of rows is a promise about how much of the data is damaged. An order
// that cannot be carried out in any row used to take a chosen row all the same,
// so asking for a tenth of the rows damaged one or two in a hundred (B-498). Such
// damage is named once with its reason, in Skipped, and the rows go to the damage
// that can happen. Naming it is not optional: leaving it out without a word would
// be the silence this product exists to find in other people's tools.
type Selector struct {
	policy recipe.Policy
	source seed.Source
	share  share
	// walks are the tables of the dataset by name, and order is their names in
	// the order the run makes them.
	walks map[string]*walk
	order []string
	// skipped is the damage no table can carry, in the order of the layers.
	skipped []manifest.Skipped
}

// walk is what one table can carry and how far along it the run is.
type walk struct {
	rows  int
	kinds []possible
	// start is where the walk begins, drawn from the seed.
	start int
	// taken counts the rows chosen so far, which is what walks the kinds.
	//
	// It is state, and state means this has to be used by one caller in row
	// order. That holds today because a run produces rows in order, and the
	// alternative, deriving the position from the row number alone, would make
	// the walk skip most of the kinds exactly when few rows are damaged.
	taken int
}

// NewSelector prepares the choices for one run over the tables of a dataset.
//
// The entries are those of the layers the policy named, each layer in
// identifier order, so that the walk is the same on every machine. A layer with
// no entries contributes nothing here and is refused earlier, by validate.
//
// The engine is taken whole, because which damage a table can carry is the
// engine's own answer. Two answers to that question would be two chances for a
// row to be promised damage the engine then refuses.
func NewSelector(policy recipe.Policy, view recipe.SchemaView, engine Engine,
	tables []dataset.Table) (*Selector, error) {
	portion, err := shareOf(policy.Rows)
	if err != nil {
		return nil, err
	}
	if err := somethingToDamage(policy, view); err != nil {
		return nil, err
	}
	selector := &Selector{
		policy: policy, source: engine.source, share: portion,
		walks: make(map[string]*walk, len(tables)),
	}
	places := placesOf(policy, view, tables)
	layered := selector.sortOut(engine, places)
	for at, place := range places {
		kinds := walkOf(layered[at])
		selector.order = append(selector.order, place.entity)
		selector.walks[place.entity] = &walk{
			rows: place.rows, kinds: kinds, start: startOf(selector.source, place.entity, len(kinds)),
		}
	}
	return selector, nil
}

// placesOf is the tables of the dataset with their columns, the ones the policy
// leaves alone apart from the rest.
func placesOf(policy recipe.Policy, view recipe.SchemaView, tables []dataset.Table) []place {
	places := make([]place, 0, len(tables))
	for _, table := range tables {
		at := place{entity: table.Entity, rows: table.Rows}
		for _, field := range view.FieldsOf(table.Entity) {
			if slices.Contains(policy.ExcludeFields, field.Name) {
				at.closed = append(at.closed, field)
			} else {
				at.open = append(at.open, field)
			}
		}
		places = append(places, at)
	}
	return places
}

// sortOut asks of every entry of the named layers which tables can carry it. It
// returns the ones each table can, layer by layer, and keeps the ones none can,
// with the reason.
func (s *Selector) sortOut(engine Engine, places []place) [][][]possible {
	layers := LayersOf(s.policy)
	layered := make([][][]possible, len(places))
	for at := range places {
		layered[at] = make([][]possible, len(layers))
	}
	for depth, layer := range layers {
		for _, entry := range engine.catalog.InLayer(catalog.Layer(layer)) {
			carried, kind, why := engine.land(entry, places)
			for at := range places {
				if could, can := carried[at]; can {
					layered[at][depth] = append(layered[at][depth], could)
				}
			}
			if len(carried) == 0 {
				s.skipped = append(s.skipped, manifest.Skipped{
					Mutator: entry.ID, Layer: entry.Layer, FailureKind: kind, FailureReason: why,
				})
			}
		}
	}
	return layered
}

// LayersOf is the layers a policy names, each of them once, in the order they
// were named. A layer written twice asks for nothing more than one written once.
func LayersOf(policy recipe.Policy) []string {
	var layers []string
	for _, layer := range policy.Layers {
		if !slices.Contains(layers, layer) {
			layers = append(layers, layer)
		}
	}
	return layers
}

// Skipped is the damage the policy asked for that no table of the dataset can
// carry, each with its reason, in the order of the layers.
func (s *Selector) Skipped() []manifest.Skipped { return slices.Clone(s.skipped) }

// startOf is the place in the walk of a table the first chosen row takes its
// damage from, drawn from the seed.
func startOf(source seed.Source, entity string, kinds int) int {
	if kinds == 0 {
		return 0
	}
	return int(source.IntN(seed.Coordinate{Entity: entity, Purpose: "corrupt:walk"}, int64(kinds)))
}

// perRow is how many defects one chosen row of a table is ordered. A row never
// gets one kind of damage twice, so a table that can carry two gets two at most.
func (s *Selector) perRow(of *walk) int {
	if s.policy.PerRow == perRowAny {
		return min(perRowManyCount, len(of.kinds))
	}
	return min(1, len(of.kinds))
}

// walkOf lays the kinds of damage of the named layers out in the order the
// selector walks them, spreading each layer evenly over the walk.
//
// Entry j of a layer holding n entries is placed at (j + phase) / n of the way
// along, and the walk follows those places. A layer's entries then stand about
// one n-th of the walk apart wherever it starts, so a few consecutive steps
// meet as many layers as there are steps, until the largest layer crowds them.
// The phase is the layer's position among those named over one more than their
// number, so that no two layers start at the same place. With one phase for
// all, the largest layer held both ends of the walk and the two steps across
// the seam landed in it twice.
//
// Measured 2026-11-13 on the catalog as it stood then, eight layers of 5, 5, 9,
// 7, 7, 6, 6 and 7 entries: from every one of the 52 starting places, three and four
// consecutive steps meet as many layers, and five steps at least four. Taking
// the layers in turn, round after round, gave three layers from 50 of the 52,
// because only the largest layers are left at the end of the last rounds.
//
// Places are compared as fractions of whole numbers, so the order is exact and
// the same on every machine. A tie goes to the layer named first.
func walkOf(layers [][]possible) []possible {
	type placed struct {
		kind possible
		// The place is over / under, kept as a fraction.
		over, under int64
		layer       int
	}
	slots := int64(len(layers) + 1)
	var all []placed
	for layer, kinds := range layers {
		size := int64(len(kinds))
		for j, kind := range kinds {
			all = append(all, placed{
				kind: kind, over: int64(j)*slots + int64(layer) + 1, under: size * slots, layer: layer,
			})
		}
	}
	slices.SortStableFunc(all, func(a, b placed) int {
		if order := cmp.Compare(a.over*b.under, b.over*a.under); order != 0 {
			return order
		}
		return cmp.Compare(a.layer, b.layer)
	})
	walk := make([]possible, 0, len(all))
	for _, each := range all {
		walk = append(walk, each.kind)
	}
	return walk
}

// somethingToDamage refuses a policy that has excluded everything it could
// touch.
//
// # Why this is a failure at the start rather than a reason beside every kind
//
// A policy whose exclusions leave an entity with no fields orders damage that
// can never land, and saying so once is worth more than saying it once for
// every kind of damage in a manifest. It is also the shape of a typo: a name in
// exclude_fields that matches nothing looks identical to one that matches
// everything, and only the arithmetic tells them apart.
//
// # Why every entity is walked rather than the first one that survives
//
// 🔴 It used to answer as soon as one entity kept a field, which made the check
// about the first entity in the recipe rather than about the recipe. An
// exclusion emptying the second entity passed here, the run generated every row
// and wrote every temporary file, and the failure arrived at the end as an
// entry the manifest model refused. That reached the reader as exit code 1 with
// a sentence telling them to report a defect in the tool, for a fault that was
// in their own file and was visible before a single row existed.
func somethingToDamage(policy recipe.Policy, view recipe.SchemaView) error {
	var emptied []string
	for _, entity := range view.EntityNames() {
		fields := view.FieldsOf(entity)
		if len(fields) > 0 && everyFieldExcluded(policy, fields) {
			emptied = append(emptied, entity)
		}
	}
	if len(emptied) == 0 {
		return nil
	}
	held := "the entity has"
	if len(emptied) > 1 {
		held = "those entities have"
	}
	return fault.New(fault.Config, fmt.Sprintf(
		"policy.exclude_fields leaves nothing to damage in %s, because it names every "+
			"field %s",
		strings.Join(emptied, ", "), held)).
		DoInstead("remove a name from the list, or drop the policy")
}

// everyFieldExcluded answers whether a policy has taken away everything an
// entity could offer.
func everyFieldExcluded(policy recipe.Policy, fields []recipe.FieldInfo) bool {
	for _, field := range fields {
		if !slices.Contains(policy.ExcludeFields, field.Name) {
			return false
		}
	}
	return true
}

// Orders returns the damage asked for in one row, in the order it will be
// applied.
//
// An empty answer means this row was not chosen, which is the ordinary case for
// most rows of most runs, or that its table can carry none of the damage.
func (s *Selector) Orders(entity string, row int) []Order {
	at, known := s.walks[entity]
	if !known || len(at.kinds) == 0 || !s.chosen(entity, row) {
		return nil
	}
	position := at.start + at.taken
	at.taken++

	count := s.perRow(at)
	orders := make([]Order, 0, count)
	for i := range count {
		kind := at.kinds[(position+i)%len(at.kinds)]
		field, instead := s.fieldFor(kind, entity, row)
		orders = append(orders, Order{
			Mutator: kind.entry.ID,
			Entity:  entity,
			// The manifest counts rows from one, because a person reading it
			// counts from one.
			Row:     row + 1,
			Field:   field,
			Instead: instead,
			ID:      identify(entity, row+1, kind.entry.ID),
			Partner: partnerOf(kind.entry.Layer, row, at.rows),
		})
	}
	return orders
}

// partnerOf returns the other row a set level defect spans, or nothing for
// damage that involves one record.
//
// The partner is the next row, cyclically, so it is the same on every machine
// and needs no knowledge of the data. A table of one row has nobody to span, so
// no damage of that layer is ordered there (Engine.carries).
func partnerOf(layer catalog.Layer, row, ofRows int) int {
	if layer != catalog.SetLevel {
		return 0
	}
	return (row+1)%ofRows + 1
}

// spans reports whether damage of that layer can be ordered in a table of that
// many rows. Only damage to the integrity of a set needs a second row: an entry
// naming one place for it would be a promise nobody can check.
func spans(layer catalog.Layer, ofRows int) bool {
	return layer != catalog.SetLevel || ofRows >= 2
}

// chosen says whether this row is damaged.
//
// The share is spread over the rows at an address of its own, so changing what
// a field draws from does not move which rows are damaged, and a larger table
// damages the same first rows. The generator leaves the rows of a share of empty
// values empty the same way.
func (s *Selector) chosen(entity string, row int) bool {
	if s.share.all {
		return true
	}
	return s.share.over(s.source, entity).Takes(int64(row))
}

// fieldFor picks the column a kind of damage is aimed at in one row, and the
// other columns that can take it, which the engine tries when the damage
// declines the value in the first. It answers empty when the entry damages
// something other than a field.
//
// Some entries at L0, L1 and L5 declare that they apply to no field type at
// all. Those damage the bytes, the container or the set, so naming a column for
// them would put a location in the manifest that the specification says such a
// layer does not carry.
//
// The column is drawn rather than taken in order, so that two entries aimed at
// the same kind of field do not always land on the same one.
//
// 🔴 The row is part of the address, so one entry ordered on many rows spreads
// over every column it covers. Without it the draw is one per entry for the
// whole run, and damage made of letters landed on a column of national
// identifiers read as text in every row it was ordered, and refused every time,
// while the columns of names beside it never got it (measured 2026-11-13 on a
// file of 200 rows).
func (s *Selector) fieldFor(kind possible, entity string, row int) (string, []string) {
	if len(kind.columns) == 0 {
		return "", nil
	}
	at := seed.Coordinate{
		Entity: entity, Row: int64(row), Field: string(kind.entry.ID), Purpose: "corrupt:field",
	}
	drawn := int(s.source.IntN(at, int64(len(kind.columns))))
	instead := slices.Delete(slices.Clone(kind.columns), drawn, drawn+1)
	return kind.columns[drawn], instead
}

// aimsAtAField reports whether an entry damages a field at all.
func aimsAtAField(entry catalog.Entry) bool {
	for _, declared := range entry.AppliesTo.FieldTypes {
		if declared == catalog.None {
			return false
		}
	}
	return len(entry.AppliesTo.FieldTypes) > 0
}
