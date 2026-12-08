package background

import (
	"testing"
	"time"
)

// 🔴 A run in flight is looked at again and again, and once the screen stops
// looking no look arrives any more, so a run that ended is not counted on a
// screen that has moved on (UX-GUI-005).
func TestLookingAtARunStopsWhenItIsToldTo(t *testing.T) {
	looks := make(chan struct{}, 64)
	stop := every(time.Millisecond, func() {}, func(look func()) {
		look()
		looks <- struct{}{}
	})

	for range 3 {
		select {
		case <-looks:
		case <-time.After(5 * time.Second):
			t.Fatal("no look arrived within five seconds of a clock ticking every millisecond")
		}
	}

	stop()
	stop()
	// A look already on its way when stop was called may still arrive, which
	// is why a look asks whether there is still a run. After that, nothing.
	time.Sleep(20 * time.Millisecond)
	for len(looks) > 0 {
		<-looks
	}
	time.Sleep(20 * time.Millisecond)
	if late := len(looks); late != 0 {
		t.Errorf("%d looks arrived well after the screen stopped looking", late)
	}
}

// The count the screen reads is the count the run made, on another goroutine.
func TestAStopperCountsTheRecordsARunWrote(t *testing.T) {
	stopper := NewStopper()
	if stopper.Written() != 0 {
		t.Fatalf("a run that has not started has written %d records", stopper.Written())
	}
	done := make(chan struct{})
	go func() {
		for range 1000 {
			stopper.Wrote()
		}
		close(done)
	}()
	<-done
	if got := stopper.Written(); got != 1000 {
		t.Errorf("a run that wrote 1000 records is said to have written %d", got)
	}
}
