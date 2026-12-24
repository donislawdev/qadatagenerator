package corrupt

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// Which damage a dataset can carry at all, worked out before any row is chosen.
//
// # Why it is asked before the rows and not per row
//
// Whether this build implements a damage, and whether any column suits it, is
// the same for every row. Until 2026-12-23 it was asked after a row had been
// chosen, so damage that could not happen anywhere used the row up: a policy
// asking for a tenth of 200 rows damaged three of them, and the other seventeen
// carried an entry saying that this build has no such damage (B-498).
//
// # What is not worked out here
//
// Whether a value suits the damage. That is read off the value, and it can
// differ from one row to the next, so it stays an entry at the row it was
// ordered in.

// possible is one kind of damage a table can carry, and the columns that can
// take it, in schema order. There are none for damage aimed at no column.
type possible struct {
	entry   catalog.Entry
	columns []string
}

// place is a table as that question sees it.
type place struct {
	entity string
	rows   int
	// open are the columns damage may reach, and closed the ones the policy
	// says to leave alone.
	open   []recipe.FieldInfo
	closed []recipe.FieldInfo
}

// step is how far a column gets through what a kind of damage asks of it.
//
// The order is the order the questions are asked in, and it is what makes one
// column a nearer miss than another: a dataset with a social security number
// and damage meant for a PESEL has a column of exactly the right type, and
// naming a column of names instead would send somebody looking for a type they
// already have.
type step int

const (
	wrongType step = iota
	wrongScheme
	schemeLacks
	columnLacks
	suited
)

// against asks one column everything an entry needs of a column. It returns the
// question the column stopped at, with the capabilities that were missing there.
func (e Engine) against(entry catalog.Entry, field recipe.FieldInfo) (step, []capability.Name) {
	if !entry.CoversFieldType(field.Type) {
		return wrongType, nil
	}
	if !entry.CoversProvider(field.Scheme) {
		return wrongScheme, nil
	}
	if missing := schemeCannot(entry.Requires, field, e.providers); len(missing) > 0 {
		return schemeLacks, missing
	}
	if missing := columnCannot(entry.Requires, field); len(missing) > 0 {
		return columnLacks, missing
	}
	return suited, nil
}

// suiting names the columns that can take the damage of an entry.
func (e Engine) suiting(entry catalog.Entry, fields []recipe.FieldInfo) []string {
	var names []string
	for _, field := range fields {
		if reached, _ := e.against(entry, field); reached == suited {
			names = append(names, field.Name)
		}
	}
	return names
}

// land says which tables can carry the damage of an entry, by their position
// among the places, or why none of them can.
func (e Engine) land(entry catalog.Entry, places []place) (map[int]possible, manifest.FailureKind, string) {
	_, implemented := e.mutators.Lookup(entry.ID)
	if kind, why := e.runCannot(entry, implemented); kind != "" {
		return nil, kind, why
	}
	carried := map[int]possible{}
	for at, table := range places {
		if could, can := e.carries(entry, table); can {
			carried[at] = could
		}
	}
	if len(carried) > 0 {
		return carried, "", ""
	}
	shown := e.shown(entry, places)
	if len(shown) == 0 {
		return nil, manifest.RunLacksCapability, tableCannot(entry)
	}
	kind, why := e.nowhere(entry, shown)
	return nil, kind, why
}

// carries reports whether a table can carry the damage of an entry, with the
// columns that can take it. The run has been asked before (runCannot).
func (e Engine) carries(entry catalog.Entry, at place) (possible, bool) {
	if !spans(entry.Layer, at.rows) || !e.shows(entry, at.entity) {
		return possible{}, false
	}
	if !aimsAtAField(entry) {
		return possible{entry: entry}, true
	}
	columns := e.suiting(entry, at.open)
	return possible{entry: entry, columns: columns}, len(columns) > 0
}

// nowhere says why no table of the data can carry the damage of an entry, in
// both forms a manifest keeps.
//
// The reason closest to working goes first, because it is the one somebody can
// act on: a column that suits and that the policy closes, before a column that
// nearly suits, before no column of the right type at all.
func (e Engine) nowhere(entry catalog.Entry, places []place) (manifest.FailureKind, string) {
	if !aimsAtAField(entry) || len(e.across(entry, places, open)) > 0 {
		return manifest.RunLacksCapability, "this damage is about two records of one table, and no " +
			"table it could be put in holds more than one"
	}
	if shut := e.across(entry, places, closed); len(shut) > 0 {
		return manifest.ExcludedByPolicy, "the policy leaves alone the only columns that could take " +
			"this damage: " + few(shut)
	}
	near, missing, reached := e.nearest(entry, places)
	switch reached {
	case wrongScheme:
		return manifest.SchemeNotCovered, fmt.Sprintf(
			"the nearest column of this data, %s, holds %s, and this damage applies to %s",
			near.name, describeProvider(near.scheme), strings.Join(entry.AppliesTo.Providers, " or "))
	case schemeLacks:
		return manifest.SchemeNotCovered, fmt.Sprintf(
			"the nearest column of this data, %s, holds %s, and this damage needs %s",
			near.name, describeProvider(near.scheme), inWords(missing, capability.Name.Words))
	case columnLacks:
		return manifest.RunLacksCapability, fmt.Sprintf(
			"this damage needs a column %s, and no column of this data that it applies to is one",
			inWords(capability.FieldScoped(entry.Requires), capability.Name.ColumnWords))
	case wrongType, suited:
	}
	return manifest.FieldTypeNotCovered, fmt.Sprintf(
		"this damage applies to columns of type %s, and no column of this data is known to be one",
		strings.Join(entry.AppliesTo.FieldTypes, " or "))
}

// open and closed choose which columns of a table a question is about.
func open(at place) []recipe.FieldInfo   { return at.open }
func closed(at place) []recipe.FieldInfo { return at.closed }

// across names every column of the data that suits an entry, out of the ones
// chosen.
func (e Engine) across(entry catalog.Entry, places []place, which func(place) []recipe.FieldInfo) []string {
	var names []string
	for _, at := range places {
		for _, name := range e.suiting(entry, which(at)) {
			names = append(names, columnIn(places, at, name))
		}
	}
	return names
}

// missed is the column a kind of damage came closest to, as a reason names it.
type missed struct{ name, scheme string }

// nearest is the column that got furthest through what an entry asks, the first
// of them in the order of the tables. Damage that asks the scheme of a column
// misses nearest on a column that has a scheme, so among equals that one goes
// first: the first column of text beside a social security number is a name.
func (e Engine) nearest(entry catalog.Entry, places []place) (missed, []capability.Name, step) {
	asksTheScheme := len(capability.SchemeScoped(entry.Requires)) > 0
	var near missed
	var lacks []capability.Name
	best := wrongType
	for _, at := range places {
		for _, field := range at.open {
			reached, missing := e.against(entry, field)
			if reached == wrongType || reached < best {
				continue
			}
			if reached == best && (!asksTheScheme || near.scheme != "" || field.Scheme == "") {
				continue
			}
			best, lacks = reached, missing
			near = missed{name: columnIn(places, at, field.Name), scheme: field.Scheme}
		}
	}
	return near, lacks, best
}

// columnIn is a column as a reason names it, with its table when the data has
// several.
func columnIn(places []place, at place, column string) string {
	if len(places) > 1 {
		return strconv.Quote(at.entity + "." + column)
	}
	return strconv.Quote(column)
}

// namedColumns is how many columns a reason names before it counts the rest.
const namedColumns = 3

// few lists columns in a sentence, the first few by name.
func few(names []string) string {
	if len(names) <= namedColumns {
		return fault.Listed(names)
	}
	return strings.Join(names[:namedColumns], ", ") + " and " + strconv.Itoa(len(names)-namedColumns) + " more"
}

// runCannot asks the two questions about an entry that no column and no row can
// change: whether this build implements it, and whether the run can do what it
// requires. An empty kind means it can.
func (e Engine) runCannot(entry catalog.Entry, implemented bool) (manifest.FailureKind, string) {
	if !implemented {
		return manifest.Unimplemented,
			"this build carries no implementation of this damage, only its description"
	}
	if missing := e.can.Missing(entry.Requires); len(missing) > 0 {
		return manifest.RunLacksCapability, fmt.Sprintf(
			"this damage needs %s, which this run does not have", inWords(missing, capability.Name.Words))
	}
	return "", ""
}
