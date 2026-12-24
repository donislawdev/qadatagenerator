package corrupt

import (
	"fmt"
	"slices"

	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
)

// Which outputs of a run show the damage of one table.
//
// # Why it is asked of the table and not of the run
//
// A run can write the data as CSV and the same records as requests holding
// JSON. A key left out of an object is then something a request can show and the
// file cannot. A table whose records stand inside another record is written as
// JSON as well, and none of its records is a document of its own, so a brace
// missing there would break the record around it. One set of abilities for the
// whole run says neither.

// Reach is what the writers of one table can do.
type Reach struct {
	// File is what the writer of the data file can do with the table.
	File capability.Set
	// Requests is what the writer of the requests can do with it, and holds
	// nothing in a run that writes none.
	Requests capability.Set
}

// Within returns the engine told what the writers can do table by table.
func (e Engine) Within(tables map[string]Reach) Engine {
	e.reach = tables
	return e
}

// shows reports whether any output shows the damage of an entry in a table.
func (e Engine) shows(entry catalog.Entry, entity string) bool {
	if e.reach == nil {
		return true
	}
	needed := ofWriter(entry)
	at := e.reach[entity]
	return at.File.Covers(needed) || at.Requests.Covers(needed)
}

// onlyInRequests reports whether the requests show the damage of an entry in a
// table and the data file does not.
func (e Engine) onlyInRequests(entry catalog.Entry, entity string) bool {
	return e.reach != nil && !e.reach[entity].File.Covers(ofWriter(entry))
}

// ofWriter is what an entry requires of the writer of the data.
func ofWriter(entry catalog.Entry) []capability.Name {
	var needed []capability.Name
	for _, name := range entry.Requires {
		if supplier, _ := capability.SupplierOf(name); supplier == capability.Writer {
			needed = append(needed, name)
		}
	}
	return needed
}

// shown keeps the tables whose damage of an entry some output shows.
func (e Engine) shown(entry catalog.Entry, places []place) []place {
	return slices.DeleteFunc(slices.Clone(places), func(at place) bool { return !e.shows(entry, at.entity) })
}

// tableCannot is why damage does not go in a table no output shows it in.
func tableCannot(entry catalog.Entry) string {
	return fmt.Sprintf("this damage needs %s, and no table it could be put in is written that way",
		inWords(ofWriter(entry), capability.Name.Words))
}
