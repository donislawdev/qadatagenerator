package cli

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// 🔴 Both dry runs say which files a real run would find in its directory and
// what that run would do about them, and a run refused for one of them names
// the flags that answer it (B-444). The window has said both since 8d, and the
// command line kept the words the two surfaces share, which name a tick box it
// does not have.

func TestADryRunOfGenerateSaysWhatIsAlreadyThere(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "data")
	path := recipeIn(t, dir, smallRecipe(out))
	saysWhatIsThere(t, out, func(extra ...string) outcome {
		return run(append(append([]string{commandGenerate}, extra...), path)...)
	})
}

func TestADryRunOfCorruptSaysWhatIsAlreadyThere(t *testing.T) {
	into := t.TempDir()
	source := somebodyElsesFile(t, 40)
	saysWhatIsThere(t, into, func(extra ...string) outcome {
		return run(append(append([]string{commandCorrupt, "--layers", "L3", "--out", into},
			extra...), source)...)
	})
}

// saysWhatIsThere runs one verb into dir four times: a dry run into nothing, a
// real run, the dry runs that follow it, and a real run that is refused.
//
// The dry run into nothing goes first and is the control: a line said whatever
// the directory holds would pass every other check here and say nothing about
// the directory. The files are the ones the real run left, read from the disk
// rather than listed here, so the line is held against what is there.
func saysWhatIsThere(t *testing.T, dir string, verb func(extra ...string) outcome) {
	t.Helper()
	clean := verb("--dry-run")
	if clean.code != 0 || strings.Contains(clean.log, "already there") {
		t.Fatalf("a dry run into an empty directory ended with %d and said %q", clean.code, clean.log)
	}
	if first := verb(); first.code != 0 {
		t.Fatalf("the first run ended with %d: %s", first.code, first.log)
	}
	left := filesIn(t, dir)

	// Under --quiet, because a warning that hides there never happened.
	stops := verb("--dry-run", "--quiet")
	if stops.code != 0 {
		t.Errorf("a dry run finding files ended with %d rather than nought: %s", stops.code, stops.log)
	}
	if !strings.Contains(stops.log, "stop without writing anything, unless you add --overwrite") {
		t.Errorf("a dry run finding files did not say the run would stop: %q", stops.log)
	}
	replaces := verb("--dry-run", "--overwrite")
	if !strings.Contains(replaces.log, "would replace what is already there") ||
		strings.Contains(replaces.log, "stop without writing") {
		t.Errorf("a dry run with --overwrite did not say the run would replace: %q", replaces.log)
	}
	for _, name := range left {
		there := filepath.Join(dir, name)
		if !strings.Contains(stops.log, there) || !strings.Contains(replaces.log, there) {
			t.Errorf("%s is there and a dry run did not name it: %q and %q", there, stops.log, replaces.log)
		}
	}

	refused := verb()
	if refused.code != int(codeIO) || !strings.Contains(refused.log, doAboutTaken) {
		t.Errorf("a run refused for a file already there ended with %d and said %q",
			refused.code, refused.log)
	}
}

// The move naming the flags belongs to the refusal for a file already there and
// to nothing else. Asked of another failure first, so a move given to every
// failure of writing would fail here rather than read as the right answer.
func TestOnlyAFileAlreadyThereIsAnsweredWithTheFlags(t *testing.T) {
	other := fault.New(fault.IO, "the disk is full").DoInstead("free some room")
	if move := nextMoveFor(other, fault.IO, commandGenerate); move != "free some room" {
		t.Fatalf("another failure of writing is answered with %q", move)
	}
	taken := fault.New(fault.IO, "data/customer.csv already exists").
		DoInstead("allow replacing").Marked(errors.New("unrelated mark"))
	if move := nextMoveFor(taken, fault.IO, commandGenerate); move == doAboutTaken {
		t.Fatalf("a failure carrying another mark is answered with the flags")
	}
}
