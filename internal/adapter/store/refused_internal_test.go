package store

import (
	"os"
	"path/filepath"
	"testing"
)

// The walk names a file only where one stands in the path, so a failure in a
// path made of folders, or of folders and parts not made yet, is never blamed on
// a file that is not there.
func TestTheFileInTheWayIsTheOneThatIsThere(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "export")
	if err := os.WriteFile(file, []byte("a file, not a folder\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, each := range []struct{ asked, want string }{
		{dir, ""},
		{filepath.Join(dir, "new", "deeper"), ""},
		{file, file},
		{filepath.Join(file, "copies", "today"), file},
	} {
		if got := fileInTheWay(each.asked); got != each.want {
			t.Errorf("%s names %q as the file in the way, want %q", each.asked, got, each.want)
		}
	}
}
