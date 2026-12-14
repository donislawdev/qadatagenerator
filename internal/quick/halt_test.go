package quick

import (
	"errors"
	"slices"
	"testing"
)

// countingHalt stops the drawing once it has been told of a given number of
// values, and counts every one it is told of.
type countingHalt struct {
	wrote, stopAfter int
	stop             error
}

func (h *countingHalt) Stopped() error {
	if h.wrote >= h.stopAfter {
		return h.stop
	}
	return nil
}

func (h *countingHalt) Wrote() { h.wrote++ }

// DEC-368: a surface that can stop the drawing is asked before every value and
// told of each one drawn, and the stop it answers with ends the drawing and
// comes back as it was.
func TestRunUntilIsAskedBeforeEveryValueAndToldOfEach(t *testing.T) {
	asked := Request{Generator: "pesel", Seed: "for-the-test", Count: 10}
	stop := errors.New("stopped for the test")

	for _, after := range []int{0, 3, 10} {
		halt := &countingHalt{stopAfter: after, stop: stop}
		produced, err := RunUntil(asked, halt)
		if !errors.Is(err, stop) || produced != nil || halt.wrote != after {
			t.Errorf("stopped after %d values, RunUntil drew %d, gave %d back and answered %v",
				after, halt.wrote, len(produced), err)
		}
	}

	whole, err := RunUntil(asked, &countingHalt{stopAfter: asked.Count + 1, stop: stop})
	want, wantErr := Run(asked)
	if err != nil || wantErr != nil || !slices.Equal(whole, want) {
		t.Errorf("never stopped, RunUntil gave %v (%v) where Run gives %v (%v)", whole, err, want, wantErr)
	}
}
