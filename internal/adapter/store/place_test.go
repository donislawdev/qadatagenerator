package store_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
)

// This comparison is what stands between a file being written and the file it
// was made from, in corrupt and in the report of verify.
func TestTwoNamesForOnePlaceAreSeenAsOne(t *testing.T) {
	for _, given := range []struct {
		what        string
		left, right string
		same        bool
	}{
		{"the same path twice", "/data/contacts.csv", "/data/contacts.csv", true},
		{"a path that walks back on itself",
			filepath.Join("/data", "damaged") + "/../contacts.csv", "/data/contacts.csv", true},
		{"two files in one directory", "/data/contacts.csv", "/data/others.csv", false},
		{"one name in two directories", "/data/contacts.csv", "/other/contacts.csv", false},
	} {
		if got := store.SameFile(given.left, given.right); got != given.same {
			t.Errorf("%s: %q and %q were taken for %v", given.what, given.left, given.right, got)
		}
	}
}

// Two names for one file that text cannot tell apart are still seen as one,
// once the file exists.
func TestALinkToAFileIsSeenAsTheFile(t *testing.T) {
	dir := t.TempDir()
	source := kept(t, filepath.Join(dir, "contacts.csv"))
	linked := filepath.Join(dir, "other.csv")
	if err := os.Link(source, linked); err != nil {
		t.Skipf("this file system makes no hard links: %v", err)
	}
	if !store.SameFile(linked, source) {
		t.Error("a hard link to the source was taken for another file, so a run writing to it " +
			"would replace the records it was made from")
	}
}

// A place is refused before the work whose result was to go there: a name that
// is taken unless replacing was allowed, and a folder either way.
func TestAPlaceAFileCannotGoToIsRefusedBeforeTheWork(t *testing.T) {
	dir := t.TempDir()
	taken := kept(t, filepath.Join(dir, "taken.xml"))
	free := filepath.Join(dir, "new", "report.xml")

	if err := store.Vacant(taken, false); !errors.Is(err, store.ErrTaken) {
		t.Errorf("a name already taken answered %v, want the refusal a surface can name its flag in", err)
	}
	for _, given := range []struct {
		what, path string
		overwrite  bool
		refused    bool
	}{
		{"a name already taken with replacing allowed", taken, true, false},
		{"a free name in a folder not made yet", free, false, false},
		{"a folder", dir, false, true},
		{"a folder with replacing allowed", dir, true, true},
	} {
		if err := store.Vacant(given.path, given.overwrite); (err != nil) != given.refused {
			t.Errorf("%s answered %v", given.what, err)
		}
	}
}

// A report asked for in a folder that is not there makes the folder, and one
// asked for under a file says so and leaves the file as it was.
func TestAFileIsPutWholeInAFolderThatWasNotThere(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "reports", "today", "verify.xml")
	if err := store.PutWhole(path, []byte("<a/>")); err != nil {
		t.Fatal(err)
	}
	if held, err := os.ReadFile(path); err != nil || string(held) != "<a/>" {
		t.Errorf("the file holds %q, %v", held, err)
	}
	beside, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(beside) != 1 {
		t.Errorf("the folder holds %d files after one was put there, %v", len(beside), err)
	}

	inTheWay := kept(t, filepath.Join(dir, "plain"))
	if err := store.PutWhole(filepath.Join(inTheWay, "verify.xml"), []byte("<a/>")); err == nil {
		t.Error("a file was put inside another file")
	}
	if held, _ := os.ReadFile(inTheWay); string(held) != "name\nAlice\n" {
		t.Errorf("the file in the way now holds %q", held)
	}
}

// kept is a file with something in it that must still be there afterwards.
func kept(t *testing.T, path string) string {
	t.Helper()
	if err := os.WriteFile(path, []byte("name\nAlice\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
