package store_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// Nothing is visible under its real name until the whole run has succeeded, so
// a run that stops halfway leaves no file that looks complete.
func TestNothingAppearsUnderItsRealNameBeforeTheRunSucceeds(t *testing.T) {
	dir := t.TempDir()
	set := store.New(dir, false)

	file, err := set.Create("customer.csv")
	if err != nil {
		t.Fatalf("cannot create: %v", err)
	}
	if _, err := file.Write([]byte("a,b\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "customer.csv")); err == nil {
		t.Error("the file appeared under its real name before the run finished")
	}

	if err := set.Commit(); err != nil {
		t.Fatalf("cannot commit: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "customer.csv")); err != nil {
		t.Errorf("the file never arrived: %v", err)
	}
}

// A discarded run takes its temporary files with it, which is what a failure
// and a signal both need.
func TestADiscardedRunLeavesNothingBehind(t *testing.T) {
	dir := t.TempDir()
	set := store.New(dir, false)
	if _, err := set.Create("customer.csv"); err != nil {
		t.Fatalf("cannot create: %v", err)
	}
	set.Discard()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("a discarded run left %d files behind", len(entries))
	}
}

// TestADiscardedRunTakesBackTheFoldersItMade drops a run that had to make two
// folders to write in, and one whose folder somebody used meanwhile.
func TestADiscardedRunTakesBackTheFoldersItMade(t *testing.T) {
	root := t.TempDir()
	begin := func(dir string) *store.Set {
		t.Helper()
		set := store.New(filepath.Join(root, dir), false)
		for _, name := range []string{"a.csv", "b.csv"} {
			if _, err := set.Create(name); err != nil {
				t.Fatal(err)
			}
		}
		return set
	}
	begin("new/inner").Discard()
	// And one the system refuses the last folder of, after making the first.
	refused := store.New(filepath.Join(root, "new", strings.Repeat("x", 300)), false)
	if _, err := refused.Create("a.csv"); err == nil {
		t.Fatal("a folder with a name of 300 letters was made, so this measures nothing")
	}
	refused.Discard()
	if left, err := os.ReadDir(root); err != nil || len(left) != 0 {
		t.Errorf("the dropped run left %v (%v)", left, err)
	}

	used := begin("used/inner")
	theirs := filepath.Join(root, "used", "theirs.txt")
	if err := os.WriteFile(theirs, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	used.Discard()
	if _, err := os.Stat(theirs); err != nil {
		t.Errorf("a file of somebody else went with the dropped run: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "used", "inner")); err == nil {
		t.Error("the empty folder of the dropped run is still there")
	}

	// A folder that was there before the run stays, empty or not.
	if err := os.Mkdir(filepath.Join(root, "before"), 0o755); err != nil {
		t.Fatal(err)
	}
	begin("before").Discard()
	if _, err := os.Stat(filepath.Join(root, "before")); err != nil {
		t.Errorf("a folder the run did not make is gone: %v", err)
	}
	kept := begin("kept")
	if err := kept.Commit(); err != nil {
		t.Fatal(err)
	}
	kept.Discard()
	if left, err := os.ReadDir(filepath.Join(root, "kept")); err != nil || len(left) != 2 {
		t.Errorf("a finished run was taken back: %v (%v)", left, err)
	}
}

// A file that already exists stops the run, unless overwriting was asked for.
func TestAnExistingFileStopsTheRunUnlessOverwritingIsAllowed(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "customer.csv"), []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}

	refusing := store.New(dir, false)
	defer refusing.Discard()
	_, err := refusing.Create("customer.csv")
	if err == nil {
		t.Fatal("an existing file was about to be overwritten without a word")
	}
	if fault.KindOf(err) != fault.IO {
		t.Errorf("the refusal carries the kind %v and a write failure is %v", fault.KindOf(err), fault.IO)
	}
	if !strings.Contains(err.Error(), "nothing has been written") {
		t.Errorf("the refusal does not say the data is untouched: %v", err)
	}
	// What to do about it travels beside the message rather than inside it
	// since 2026-09-03, so that a surface reporting this does not add a
	// sentence of its own about checking permissions, which is the one thing
	// that is not the matter.
	if !strings.Contains(fault.InsteadOf(err), "allow replacing") {
		t.Errorf("the refusal leaves the next move to whoever reports it: %q",
			fault.InsteadOf(err))
	}

	allowing := store.New(dir, true)
	defer allowing.Discard()
	if _, err := allowing.Create("customer.csv"); err != nil {
		t.Errorf("overwriting was asked for and still refused: %v", err)
	}
}

// What a screen says before a run is in the way of it is what the run is then
// refused for: a file under a name, in the order the names were given, and not
// a directory, which the run refuses in other words (UX-GUI-014).
func TestTheFilesSaidToBeThereAreTheOnesTheRunIsRefusedFor(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"run-note.json", "customer.csv"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("old"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "order.csv"), 0o755); err != nil {
		t.Fatal(err)
	}
	names := []string{"customer.csv", "order.csv", "absent.csv", "run-note.json"}

	there := store.FilesThere(dir, names)
	if strings.Join(there, ",") != "customer.csv,run-note.json" {
		t.Errorf("found %q, want the two files in the order asked", there)
	}
	for _, name := range there {
		set := store.New(dir, false)
		_, err := set.Create(name)
		set.Discard()
		if !errors.Is(err, store.ErrTaken) {
			t.Errorf("%s was said to be there and the run was not refused for it: %v", name, err)
		}
	}
	if got := store.FilesThere(filepath.Join(dir, "absent"), names); got != nil {
		t.Errorf("a folder that is not there holds %q", got)
	}
}

// A name the file system would refuse, or would take and turn into something
// else, is reported rather than repaired.
//
// Repairing it is the tempting answer and the wrong one: two entities differing
// only in a forbidden character would become one file, and the second dataset
// would overwrite the first without anybody being told.
func TestANameTheFileSystemWouldNotKeepIsRefusedRatherThanRepaired(t *testing.T) {
	refused := []string{
		"", "a/b.csv", "..", ".", "a<b.csv", "a|b.csv", "CON.csv", "con.json",
		"NUL", "trailing.csv" + ".", "trailing.csv" + " ",
		// 🔴 Two dots, which is what the verb that damages somebody else's file
		// always produces. Windows reserves the name by the part before the
		// FIRST dot, so these are the console and the printer as surely as
		// CON.csv is. Measured on 2026-08-11: both were accepted until the cut
		// moved from the last dot to the first.
		"CON.corrupted.csv", "PRN.corrupted.csv", "lpt1.corrupted.csv",
		// The names fuzzing found missing, and a device with a space after it.
		"CONIN$.csv", "conout$.csv", "COM\xc2\xb9.csv", "lpt\xc2\xb3.csv", "CON .csv",
	}
	for _, name := range refused {
		set := store.New(t.TempDir(), false)
		if _, err := set.Create(name); err == nil {
			set.Discard()
			t.Errorf("%q was accepted as a file name", name)
		} else if fault.KindOf(err) != fault.Config {
			t.Errorf("%q was refused with the kind %v and a bad recipe is %v",
				name, fault.KindOf(err), fault.Config)
		}
	}

	// A space before the extension is deliberately absent from the list above.
	// Windows trims trailing dots and spaces from the end of a name, not from
	// the middle of one, so refusing it would be this build inventing a rule the
	// file system does not have.
	// The last two are the other side of moving the cut to the first dot, and
	// without them that move would be a refusal nobody measured the cost of.
	// The name the damaging verb always produces has to keep working, and a
	// device name that is not the first part is an ordinary name.
	for _, name := range []string{"customer.csv", "zamówienia.csv", "a.b.c.json", "name .csv",
		"customer.corrupted.csv", "data.CON.csv"} {
		set := store.New(t.TempDir(), false)
		if _, err := set.Create(name); err != nil {
			t.Errorf("%q is a usable name and was refused: %v", name, err)
		}
		set.Discard()
	}
}

// 🔴 Two names this system takes for one file never end as one table replacing
// the other. Either both files are there, or the run is refused and neither is.
//
// Which of the two happens is the system's to say, so both are right here: the
// letters of two cases are one name on Windows and macOS, and the accent written
// two ways is one name on macOS.
func TestTwoNamesOfOneFileNeverLoseATable(t *testing.T) {
	for _, names := range [][2]string{{"klient.csv", "Klient.csv"}, {"caf\xc3\xa9.csv", "cafe\xcc\x81.csv"}} {
		dir := t.TempDir()
		set := store.New(dir, true)
		for _, name := range names {
			file, err := set.Create(name)
			if err != nil {
				t.Fatalf("%q was refused before anything was written: %v", name, err)
			}
			if _, err := file.Write([]byte(name)); err != nil {
				t.Fatal(err)
			}
		}
		refused := set.Commit()
		set.Discard()
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if refused == nil && len(entries) != 2 {
			t.Errorf("%q were both written and the directory holds %v", names, entries)
		}
		if refused != nil && (fault.KindOf(refused) != fault.Config || len(entries) != 0) {
			t.Errorf("%q were refused with %v and the directory holds %v", names, refused, entries)
		}
	}
}

// Two runs writing into one directory cannot both take the same name.
//
// # What this is about, since it is not about an attacker
//
// The package promises at the top that a file which already exists stops the
// run. That promise used to hold only for a file sitting on the disk when the
// run started: asking whether a name is free and renaming onto it are two
// moments with a whole run in between, so two runs both found the name free,
// both worked, and the second replaced the first result without a word.
//
// Whoever can write to the output directory is outside the threat model. Two
// runs of this tool are not, and the promise was ours to keep.
func TestASecondRunCannotTakeANameTheFirstIsWriting(t *testing.T) {
	dir := t.TempDir()
	first := store.New(dir, false)
	second := store.New(dir, false)

	if _, err := first.Create("customer.csv"); err != nil {
		t.Fatalf("the first run could not start: %v", err)
	}

	_, err := second.Create("customer.csv")
	if err == nil {
		t.Fatal("the second run took a name the first one is writing, so one result would replace the other")
	}
	if kind := fault.KindOf(err); kind != fault.IO {
		t.Errorf("the refusal is of kind %v rather than an input output failure", kind)
	}
	// The refusal has to name the file to delete, or somebody meeting this
	// after a killed run has no way forward. It says so as the next move rather
	// than inside the message since 2026-09-03, and the reason is the same one:
	// the sentence a surface adds for a write failure is about permissions, and
	// this reader has all of them.
	if !strings.Contains(fault.InsteadOf(err), ".claim") {
		t.Errorf("the refusal does not say which file is holding the name: %s / %q",
			err, fault.InsteadOf(err))
	}

	// A different name is still free, because the claim is per file rather
	// than per directory.
	if _, err := second.Create("order.csv"); err != nil {
		t.Errorf("the second run cannot write a different file: %v", err)
	}
	first.Discard()
	second.Discard()
}

// The marker exists only while a run needs it. Left behind it would stop every
// later run against a directory that now legitimately holds a result.
func TestTheMarkerIsGoneOnceTheResultIsInPlace(t *testing.T) {
	dir := t.TempDir()
	set := store.New(dir, false)

	file, err := set.Create("customer.csv")
	if err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(dir, ".customer.csv.claim")
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("no marker was taken while the run was going: %v", err)
	}
	if _, err := file.Write([]byte("id\n1\n")); err != nil {
		t.Fatal(err)
	}
	if err := set.Commit(); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Error("the marker outlived the run and would block the next one")
	}
	// And a later run refuses for the ordinary reason instead.
	if _, err := store.New(dir, false).Create("customer.csv"); err == nil {
		t.Error("a run after a finished one overwrote the result")
	}
}

func TestADiscardedRunLeavesNoMarkerBehind(t *testing.T) {
	dir := t.TempDir()
	set := store.New(dir, false)
	if _, err := set.Create("customer.csv"); err != nil {
		t.Fatal(err)
	}
	set.Discard()

	if _, err := os.Stat(filepath.Join(dir, ".customer.csv.claim")); !os.IsNotExist(err) {
		t.Fatal("a discarded run left a marker that stops every later run")
	}
	// The whole point: the next run can proceed.
	next := store.New(dir, false)
	if _, err := next.Create("customer.csv"); err != nil {
		t.Errorf("the next run is blocked by leftovers of a discarded one: %v", err)
	}
	// And it has to be discarded rather than left open, or the temporary file
	// stays locked and the directory cannot be removed. Windows reports that
	// as a cleanup failure with no connection to what this test is about.
	next.Discard()
}

// Two things in one run may not share a destination, whether or not the run is
// allowed to overwrite.
//
// 🔴 Overwriting says a file already on the disk may be replaced. It never said
// a run may replace its own work, and it used to: both names reached Commit,
// one was renamed over the other, and the run reported success with the rows it
// had just thrown away still in its count. The run is asked for both orders,
// because the first name taken is the one that survives and the refusal has to
// reach the second whichever it is.
func TestTwoThingsInOneRunCannotShareAName(t *testing.T) {
	for _, overwrite := range []bool{false, true} {
		set := store.New(t.TempDir(), overwrite)
		if _, err := set.Create("run-note.json"); err != nil {
			t.Fatalf("overwrite=%v: the first file was refused: %v", overwrite, err)
		}
		_, err := set.Create("run-note.json")
		if err == nil {
			t.Fatalf("overwrite=%v: one run wrote two things under one name", overwrite)
		}
		if kind := fault.KindOf(err); kind != fault.Config {
			t.Errorf("overwrite=%v: a collision inside the recipe is %v rather than a "+
				"configuration failure", overwrite, kind)
		}
		if !strings.Contains(err.Error(), "run-note.json") {
			t.Errorf("overwrite=%v: the refusal does not name the file: %v", overwrite, err)
		}
		set.Discard()
	}
}

// A rename that fails takes back the ones that had already succeeded, so that
// the directory is left as it was found rather than holding half a dataset.
//
// 🔴 The trigger here is a directory standing where a file has to go, which is
// the cheapest way to make a rename fail on every supported system. The ones it
// stands in for are ordinary: a file held open by another program, a full disk,
// a permission.
func TestARenameThatFailsTakesTheEarlierOnesBack(t *testing.T) {
	dir := t.TempDir()
	set := store.New(dir, true)

	first, err := set.Create("a.csv")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.Write([]byte("first")); err != nil {
		t.Fatal(err)
	}
	if _, err := set.Create("b.csv"); err != nil {
		t.Fatal(err)
	}
	// The block goes on the second name, so that the first has already been
	// renamed by the time the failure happens. A directory with something in it
	// cannot be replaced by a rename.
	blocked := filepath.Join(dir, "b.csv")
	if err := os.Mkdir(blocked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(blocked, "in the way"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := set.Commit(); err == nil {
		t.Fatal("a rename onto a directory succeeded, so this test proves nothing")
	}
	if _, err := os.Stat(filepath.Join(dir, "a.csv")); !os.IsNotExist(err) {
		t.Error("a file renamed before the failure was left under its real name")
	}

	set.Discard()
	left := remaining(t, dir)
	if len(left) != 1 || left[0] != "b.csv" {
		t.Errorf("the directory holds %v rather than only what was put in the way", left)
	}
}

// A run that is undone while replacing gives the earlier result back, rather
// than leaving nothing where it stood.
//
// Reproduced by an outside review on 2026-10-22: with replacing allowed, the
// first rename destroyed the earlier a.csv, putting the new one back emptied
// the name, and a failure on the second file of the set deleted the first file
// of the previous result.
func TestAnUndoneReplacementGivesTheEarlierFileBack(t *testing.T) {
	dir := t.TempDir()
	earlier := filepath.Join(dir, "a.csv")
	if err := os.WriteFile(earlier, []byte("ORIGINAL DATA"), 0o600); err != nil {
		t.Fatal(err)
	}
	set := store.New(dir, true)
	first, err := set.Create("a.csv")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.Write([]byte("new")); err != nil {
		t.Fatal(err)
	}
	if _, err := set.Create("b.csv"); err != nil {
		t.Fatal(err)
	}
	blocked := filepath.Join(dir, "b.csv")
	if err := os.Mkdir(blocked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(blocked, "in the way"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := set.Commit(); err == nil {
		t.Fatal("a rename onto a directory succeeded, so this test proves nothing")
	}
	set.Discard()

	held, err := os.ReadFile(earlier)
	if err != nil {
		t.Fatalf("the file the run was replacing is gone after the run was undone: %v", err)
	}
	if string(held) != "ORIGINAL DATA" {
		t.Errorf("a.csv holds %q after the run was undone, and held %q before it",
			held, "ORIGINAL DATA")
	}
	if left := remaining(t, dir); len(left) != 2 || left[0] != "a.csv" || left[1] != "b.csv" {
		t.Errorf("the directory holds %v rather than what it held before the run", left)
	}
}

// A replacement that succeeds keeps no copy of what it replaced.
func TestAReplacementThatSucceedsLeavesNoCopyBehind(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.csv"), []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	set := store.New(dir, true)
	file, err := set.Create("a.csv")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte("new")); err != nil {
		t.Fatal(err)
	}
	if err := set.Commit(); err != nil {
		t.Fatal(err)
	}
	held, err := os.ReadFile(filepath.Join(dir, "a.csv"))
	if err != nil || string(held) != "new" {
		t.Errorf("a.csv holds %q (%v) after replacing it with %q", held, err, "new")
	}
	if left := remaining(t, dir); len(left) != 1 {
		t.Errorf("the directory holds %v, and the copy of what was replaced should be gone", left)
	}
}

// A directory standing where a file of the dataset is to go is refused before
// any work, rather than found at the end of the run.
func TestADirectoryUnderTheNameIsRefusedBeforeAnythingIsWritten(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "a.csv"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, overwrite := range []bool{false, true} {
		set := store.New(dir, overwrite)
		_, err := set.Create("a.csv")
		set.Discard()
		if err == nil {
			t.Errorf("overwrite=%v: a directory under the name was accepted", overwrite)
			continue
		}
		if fault.KindOf(err) != fault.IO || !strings.Contains(err.Error(), "nothing has been written") {
			t.Errorf("overwrite=%v: the refusal reads %q with the kind %v", overwrite, err,
				fault.KindOf(err))
		}
	}
	if left := remaining(t, dir); len(left) != 1 {
		t.Errorf("a refused run left %v behind", left)
	}
}

// remaining names what a directory holds.
func remaining(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var held []string
	for _, entry := range entries {
		held = append(held, entry.Name())
	}
	return held
}

// Overwriting is a deliberate act, and it takes no marker because it is not
// promising anybody that the name was free.
func TestOverwritingTakesNoMarker(t *testing.T) {
	dir := t.TempDir()
	set := store.New(dir, true)
	if _, err := set.Create("customer.csv"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".customer.csv.claim")); !os.IsNotExist(err) {
		t.Error("a run allowed to overwrite still took a marker")
	}
	set.Discard()
}
