package guard_test

import (
	"slices"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/corpus"
	// The command line, and through it every generator and every provider, so
	// that every package the program starts has started before the line below.
	_ "github.com/donislawdev/qadatagenerator/internal/cli"
)

// heldAtStart is what had been read out of the lists once every package of the
// program had started and before any test ran. Go sets the variables of a
// package after every package it imports, so this runs after all of them.
var heldAtStart = corpus.Held()

// Nothing reads a list of reference data before somebody asks for a value.
//
// A register built while the program starts is paid for by every command,
// including the ones that never touch it. The postal codes of the United
// States cost 41 ms and 25 MB at every start until 2026-12-14, the run that
// prints the version included (DEC-371). A register is built on first use
// through corpus.Once instead, and this notices one that is not.
func TestNothingReadsAListWhileTheProgramStarts(t *testing.T) {
	for _, list := range heldAtStart {
		t.Errorf("%s is read while the program starts, so every command pays for it. Build what is "+
			"made of it on first use, with corpus.Once", list)
	}

	// The canary. Held has to name a list that was read, or the loop above
	// passes by looking at nothing.
	if _, found := corpus.Load("en-US", "postal-places"); !found {
		t.Fatal("the list the canary reads is missing from the build")
	}
	if !slices.Contains(corpus.Held(), "en-US/postal-places") {
		t.Error("corpus.Held does not name a list that was just read, so the check above cannot fail")
	}
}
