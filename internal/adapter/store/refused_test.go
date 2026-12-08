package store_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// A folder asked for under a file is refused in words naming the file and
// saying what to do, with the system's own words kept after them (UX-GUI-013).
//
// The file itself, one level and two under it, because the file is found by
// walking up the path, and the one named has to be the one that stands in the
// way rather than the folder asked for.
func TestAFolderUnderAFileIsRefusedNamingTheFile(t *testing.T) {
	dir := t.TempDir()
	inTheWay := filepath.Join(dir, "export")
	if err := os.WriteFile(inTheWay, []byte("a file, not a folder\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, asked := range []string{
		inTheWay,
		filepath.Join(inTheWay, "copies"),
		filepath.Join(inTheWay, "copies", "today"),
	} {
		_, err := store.New(asked, false).Create("customer.csv")
		if err == nil {
			t.Fatalf("a folder under a file was made: %s", asked)
		}
		said := err.Error()
		ours := "cannot make the output directory " + asked + ", because " + inTheWay + " is a file rather than a folder: "
		if !strings.HasPrefix(said, ours) || len(said) == len(ours) {
			t.Errorf("the refusal for %s says %q, want our words naming the file, then the system's", asked, said)
		}
		if fault.InsteadOf(err) == "" || fault.KindOf(err) != fault.IO {
			t.Errorf("the refusal for %s says nothing to do, or is not a failure to write: %q, %v",
				asked, fault.InsteadOf(err), fault.KindOf(err))
		}
	}
}
