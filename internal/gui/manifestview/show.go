package manifestview

// Show is which entries the table lists, and in what order (DEC-350,
// UX-GUI-008).
//
// # Why a chooser of five rather than sorting by a click on a column
//
// The toolkit's table reports no click on its heading, and buttons put there
// broke the keyboard of parts.KeyTable and added a stop for Tab per column. A
// chooser over the table is one stop, says what the table is showing in words
// while it shows it, and carries the count of each choice, so that how many
// entries disagree is known before choosing.
//
// The zero value is every entry in the order of the manifest, which is what
// the table showed before there was a choice.
type Show int

const (
	// ShowAll lists every entry in the order damage was attempted.
	ShowAll Show = iota
	// ShowProblemsFirst lists every entry, those that need attention first,
	// each group in the order of the manifest.
	ShowProblemsFirst
	// ShowDisagree lists the entries the application answered against the
	// manifest or did not answer for.
	ShowDisagree
	// ShowNotSettled lists the entries the comparison could not judge.
	ShowNotSettled
	// ShowNotApplied lists the damage the run ordered and could not do.
	ShowNotApplied
)

// Trouble is what needs a reader's attention about one entry, and NoTrouble
// for one that needs none.
//
// One entry has one trouble at most, so the counts of the choices add up to
// the entries that need attention and no entry is listed under two of them.
type Trouble int

const (
	// NoTrouble is an entry that was applied and, once a response is open,
	// answered the way the manifest expects.
	NoTrouble Trouble = iota
	// Disagrees is an applied entry the application answered against the
	// manifest, or did not answer for at all.
	//
	// 🔴 One trouble for both, because verify reports a record nobody answered
	// for as a finding and the tally over the table counts it under
	// "disagree". A choice "Disagree" leaving those entries out would list
	// fewer than the tally beside it says there are.
	Disagrees
	// NotSettled is an applied entry with an answer the comparison could not
	// judge, because the response did not carry what it needed.
	NotSettled
	// NotApplied is damage the run could not do, which no application could
	// have answered for.
	NotApplied
)

// troubleFirst is the order ShowProblemsFirst lists entries in: a claim about
// the application first, then a question the response left open, then a limit
// of the run, then everything that needs nothing.
var troubleFirst = []Trouble{Disagrees, NotSettled, NotApplied, NoTrouble}

// troubleShown is the one trouble each narrowing choice lists. The two choices
// absent from it list every entry.
var troubleShown = map[Show]Trouble{
	ShowDisagree:   Disagrees,
	ShowNotSettled: NotSettled,
	ShowNotApplied: NotApplied,
}

// Order is the entries one choice lists, as positions in Rows, in the order
// the table shows them.
//
// A choice nobody defined lists every entry, so a value from a newer screen
// state shows the whole manifest rather than an empty table.
func (s Screen) Order(show Show) []int {
	order := make([]int, 0, len(s.Rows))
	if show == ShowProblemsFirst {
		for _, trouble := range troubleFirst {
			for at, row := range s.Rows {
				if row.Trouble == trouble {
					order = append(order, at)
				}
			}
		}
		return order
	}
	wanted, narrows := troubleShown[show]
	for at, row := range s.Rows {
		if !narrows || row.Trouble == wanted {
			order = append(order, at)
		}
	}
	return order
}

// Counted is how many entries have one trouble.
func (s Screen) Counted(trouble Trouble) int {
	counted := 0
	for _, row := range s.Rows {
		if row.Trouble == trouble {
			counted++
		}
	}
	return counted
}

// listing is the entries the table lists and where each entry stands in it.
//
// # Why both directions are kept
//
// The table asks by its own row, and the card, the selection and the mark of
// the keyboard are kept by entry, because the card says "entry 5 of 117" by
// the number the manifest gave it whatever the table is showing. A change of
// choice has to find the chosen entry's new row, and the card has to know on
// every arrow key whether the entry it reads out is still listed. A search of
// the list would cost the length of the manifest each time, and a manifest of
// a hundred thousand entries is ordinary here.
type listing struct {
	order []int
	where []int
}

// listed is the listing of one choice over the rows of a screen.
func listed(screen Screen, show Show) listing {
	order := screen.Order(show)
	where := make([]int, len(screen.Rows))
	for at := range where {
		where[at] = -1
	}
	for position, entry := range order {
		where[entry] = position
	}
	return listing{order: order, where: where}
}

// rows is how many rows the table has.
func (l listing) rows() int { return len(l.order) }

// entry is the entry one row of the table shows, and false for a row the table
// does not have.
func (l listing) entry(position int) (int, bool) {
	if position < 0 || position >= len(l.order) {
		return 0, false
	}
	return l.order[position], true
}

// position is the row of the table one entry stands on, and false for an entry
// the choice leaves out.
func (l listing) position(entry int) (int, bool) {
	if entry < 0 || entry >= len(l.where) || l.where[entry] < 0 {
		return 0, false
	}
	return l.where[entry], true
}

// same reports whether two listings list the same entries in the same order,
// which is when a comparison opened beside the manifest moves nothing in the
// table.
func (l listing) same(other listing) bool {
	if len(l.order) != len(other.order) || len(l.where) != len(other.where) {
		return false
	}
	for at, entry := range l.order {
		if other.order[at] != entry {
			return false
		}
	}
	return true
}
