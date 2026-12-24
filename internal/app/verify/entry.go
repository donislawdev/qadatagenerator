package verify

import (
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
)

// Entries is a report made ready to be asked about one entry of the manifest at
// a time, for a surface that shows every entry and not only the ones that
// disagree.
//
// # Why the findings are looked up rather than searched for
//
// Until 2026-10-27 every entry walked every finding to find its own, so a
// comparison in which every entry disagreed cost the square of its size.
// Measured that day on a manifest of one table and one damage per row, every
// one of them answered wrongly: building the screen took 1.01 s for twenty
// thousand entries and 6.28 s for fifty thousand, the median of three runs
// after a first one thrown away. The key is the one the walk matched on, and
// of two findings with one key the first is kept, which is the one the walk
// would have found.
type Entries struct {
	report    Report
	findings  map[entryKey]*Finding
	unsettled map[entryKey]*Unsettled
}

// Outcome is what became of one entry in the comparison. An entry the
// application answered as the manifest expected has neither a finding nor an
// open question.
type Outcome struct {
	// Answer is what the application said about the record the entry is in, and
	// Answered whether it said anything.
	Answer   response.Row
	Answered bool
	// Finding is how the answer disagrees with the manifest, or nil. A record
	// nobody answered for and an answer without a verdict are not here, because
	// both are about the record and not about the entry.
	Finding *Finding
	// Open is why the comparison could not judge the entry, or nil.
	Open *Unsettled
}

// entryKey is what tells one entry's finding from another's: the table, the
// row, the column and the damage together. Any three of those can repeat inside
// one manifest, since one row carries several damages, one damage is used in
// many rows and two tables both have a row 1, so a key of fewer would attach
// somebody else's finding to an entry that agreed.
type entryKey struct {
	entity  string
	row     int
	field   string
	mutator catalog.ID
}

// ByEntry is the report ready to be asked about its entries.
func (r Report) ByEntry() *Entries {
	made := &Entries{
		report:    r,
		findings:  make(map[entryKey]*Finding, len(r.Findings)),
		unsettled: make(map[entryKey]*Unsettled, len(r.Unsettled)),
	}
	for at := range r.Findings {
		finding := &r.Findings[at]
		key := entryKey{entity: finding.Entity, row: finding.Row, field: finding.Field, mutator: finding.Mutator}
		if _, taken := made.findings[key]; !taken {
			made.findings[key] = finding
		}
	}
	for at := range r.Unsettled {
		open := &r.Unsettled[at]
		key := entryKey{entity: open.Entity, row: open.Row, field: open.Field, mutator: open.Mutator}
		if _, taken := made.unsettled[key]; !taken {
			made.unsettled[key] = open
		}
	}
	return made
}

// Of is what became of one entry.
func (e *Entries) Of(defect manifest.Defect) Outcome {
	answer, answered := e.report.Answer(defect)
	if !answered || answer.Verdict == response.Errored {
		return Outcome{Answer: answer, Answered: answered}
	}
	key := entryKey{entity: defect.Location.Entity, row: defect.Location.Row,
		field: defect.Location.Named(), mutator: defect.Mutator}
	return Outcome{Answer: answer, Answered: true, Finding: e.findings[key], Open: e.unsettled[key]}
}
