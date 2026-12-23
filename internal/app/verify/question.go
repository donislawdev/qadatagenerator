package verify

// Question is one thing the comparison could not settle, with every entry it
// could not settle for that reason in one table.
//
// # Why the entries are gathered
//
// The reason usually belongs to the way the whole dataset was made or answered,
// so it repeats on every entry it touches. A dataset with several kinds of
// damage in each record gave over a thousand lines saying the same sentence
// about a different row, and the disagreements above them scrolled out of sight.
type Question struct {
	Entity  string
	Reason  string
	Entries []Unsettled
}

// Questions is what the comparison could not settle, one for each reason in
// each table, in the order the entries come.
func (r Report) Questions() []Question {
	type key struct{ entity, reason string }
	at := map[key]int{}
	var asked []Question
	for _, open := range r.Unsettled {
		by := key{open.Entity, open.Reason}
		index, known := at[by]
		if !known {
			index = len(asked)
			at[by] = index
			asked = append(asked, Question{Entity: open.Entity, Reason: open.Reason})
		}
		asked[index].Entries = append(asked[index].Entries, open)
	}
	return asked
}

// Rows names the rows of the question the way a shortfall names its rows.
func (q Question) Rows() string {
	numbers := make([]int, 0, len(q.Entries))
	for _, open := range q.Entries {
		numbers = append(numbers, open.Row)
	}
	return rowsSaid(Spans(numbers))
}
