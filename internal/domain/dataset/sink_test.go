package dataset

import (
	"errors"
	"testing"
)

// taking is a sink that takes records until it is told to refuse.
type taking struct {
	took    int
	refuses bool
}

func (s *taking) Begin(Table) error { return nil }
func (s *taking) Write(Record) error {
	if s.refuses {
		return errors.New("refused")
	}
	s.took++
	return nil
}
func (s *taking) End(Table) error { return nil }
func (s *taking) Finish() error   { return nil }

// tally is a watcher that counts.
type tally struct{ heard int }

func (c *tally) Wrote() { c.heard++ }

// 🔴 The count is of the records the sink TOOK, so a screen counting a run
// never says one more than the run wrote (UX-GUI-005).
func TestACountedSinkCountsWhatItTookAndNothingElse(t *testing.T) {
	sink, counter := &taking{}, &tally{}
	counted := CountedBy(sink, counter)

	for range 3 {
		if err := counted.Write(Record{}); err != nil {
			t.Fatalf("a sink that takes records refused one: %v", err)
		}
	}
	if counter.heard != 3 || sink.took != 3 {
		t.Errorf("three records written: the sink took %d and the counter heard %d", sink.took, counter.heard)
	}

	sink.refuses = true
	if err := counted.Write(Record{}); err == nil {
		t.Fatal("the refusal of the sink did not reach the run")
	}
	if counter.heard != 3 {
		t.Errorf("a record the sink refused was counted, so the count says %d of 3 written", counter.heard)
	}
}

// A watcher that does not count, the way a run from the command line is
// stopped, gets the sink back as it was and pays nothing.
func TestASinkWithNobodyCountingIsHandedBackAsItWas(t *testing.T) {
	sink := &taking{}
	if got := CountedBy(sink, struct{}{}); got != Sink(sink) {
		t.Errorf("a watcher that does not count got a wrapped sink %T", got)
	}
	if got := CountedBy(sink, nil); got != Sink(sink) {
		t.Errorf("no watcher at all got a wrapped sink %T", got)
	}
}
