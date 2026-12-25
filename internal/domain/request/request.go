// Package request is one thing sent to an application over HTTP: which records
// stand in it, what its body is, and how the application should answer.
//
// # What it does not know
//
// Nothing here says which tool sends it. Postman, curl and the others each have
// a file format of their own, and those live in an adapter. This is what all of
// them are written from, so that two of them cannot disagree about what was sent
// or what to expect.
package request

import (
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
)

// Rows are consecutive records of one entity, the first and the last included.
//
// A request carries the records that belong to its own as well, and those always
// stand together: the children of one record are planned one after another. So a
// request with a thousand of them says two numbers and not a thousand.
type Rows struct {
	Entity   string
	From, To int
}

// Count is how many records they are.
func (r Rows) Count() int { return r.To - r.From + 1 }

// Damage is one thing done to a record of the request, as much of it as a person
// reading a report of the run needs.
type Damage struct {
	Entity string
	Row    int
	// At is the column or the key, and empty for damage to the whole record.
	At      string
	Mutator catalog.ID
	// Rationale is the sentence the manifest says it with.
	Rationale string
}

// Request is one request.
type Request struct {
	// Number counts the requests of a run from one, in the order they are sent.
	Number int
	// Records are the record it is made from and then the ones inside it.
	Records []Rows
	Body    []byte
	// Type is what the request says its body is.
	Type string
	// Damage is what was done to its records, in the order of the manifest.
	Damage []Damage
	// Outlook is how the application should answer.
	Outlook manifest.Outlook
	// Original marks a record sent once more as it was before its damage, right
	// after the damaged one. When the damaged one is refused and this one taken,
	// the damage is what the application refused.
	Original bool
}

// The types a body is sent as.
const (
	TypeJSON = "application/json"
	// TypeText is what a body is called when the damage is in its name rather
	// than in the body.
	TypeText = "text/plain"
)

// Want is which answers a request passes with.
type Want string

const (
	// Taken passes when the application takes the record.
	Taken Want = "accepted"
	// Refused passes when the application refuses the record.
	Refused Want = "rejected"
	// Either passes when the application judged the record at all. The manifest
	// has an expectation, and whether it holds depends on the rules of the
	// application, so failing on it would be this tool deciding those rules.
	Either Want = "either"
)

// Wants is the closed set.
func Wants() []Want { return []Want{Taken, Refused, Either} }

// Want is which answers this request passes with. It is the rule a comparison
// with the manifest fails a run by (manifest.Outlook).
func (r Request) Want() Want {
	switch {
	case r.Original:
		return Taken
	case !r.Outlook.Certain():
		return Either
	case r.Outlook.Rejects():
		return Refused
	}
	return Taken
}

// CanBeProved reports whether sending the record once more without its damage
// would show anything: one damage and no other, and one that should be refused.
// With two, a refusal does not say which of them it was for.
func (r Request) CanBeProved() bool {
	return !r.Original && len(r.Damage) == 1 && r.Outlook.Rejects()
}
