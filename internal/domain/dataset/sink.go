package dataset

// Sink is where a run hands its records: a table announced, its records one at
// a time, the table closed, and the whole set finished once.
//
// It is the method set the writers of both modes already share, written once
// here so that one wrapper serves both. The port of the generator and the port
// of the corruption engine keep their own names, because each says what its own
// run promises about the order of the calls, and a Sink is either of them
// without a conversion.
type Sink interface {
	// Begin announces a table and its columns.
	Begin(table Table) error
	// Write takes one record.
	Write(record Record) error
	// End closes a table.
	End(table Table) error
	// Finish is called once, after the last table.
	Finish() error
}

// Counter wants to hear of every record a run has handed on, so that a person
// can be told how far a run has got while it goes on (UX-GUI-005).
type Counter interface {
	// Wrote is told once for every record the sink took. It is called on
	// whatever goroutine does the work, so it has to be safe to call there.
	Wrote()
}

// CountedBy hands the sink back as it is, unless watcher is a Counter, in which
// case every record the sink takes is told to the watcher.
//
// # Why the watcher is asked rather than handed in
//
// The one thing that wants to count is the window, and the one thing it already
// hands every run is its way to stop it. Asking that for a Counter keeps the
// signature of every run as it is, and a run from the command line, whose way to
// stop is a signal, counts nothing and pays nothing for it.
//
// # Why a record is counted after the sink took it
//
// A record the sink refused ends the run, so a count that went up first would
// say one record more than the run wrote.
func CountedBy(sink Sink, watcher any) Sink {
	counter, counts := watcher.(Counter)
	if !counts {
		return sink
	}
	return counted{Sink: sink, counter: counter}
}

// counted is a sink that tells a counter of every record it took.
type counted struct {
	Sink
	counter Counter
}

// Write hands the record on and counts it once it was taken.
func (c counted) Write(record Record) error {
	if err := c.Sink.Write(record); err != nil {
		return err
	}
	c.counter.Wrote()
	return nil
}
