package store_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
)

// A folder is counted from the base when it does not say where it starts, the
// base stands for an empty folder, and a folder that says where it starts is
// left as it was typed, whole or not (UX-GUI-006, B-302). The base is a whole
// path of this system, because a window hands in one.
func TestAFolderWithoutItsRootIsTakenInsideTheBase(t *testing.T) {
	base := t.TempDir()
	cases := []struct{ dir, want string }{
		{"", base},
		{"out", filepath.Join(base, "out")},
		{filepath.Join("data", "out"), filepath.Join(base, "data", "out")},
		{filepath.Join(base, "elsewhere"), filepath.Join(base, "elsewhere")},
		{string(filepath.Separator) + "data", string(filepath.Separator) + "data"},
	}
	if runtime.GOOS == "windows" {
		// A drive and nothing after it, which is rooted without being whole.
		cases = append(cases, struct{ dir, want string }{`D:data`, `D:data`})
	}
	for _, each := range cases {
		if got := store.Under(base, each.dir); got != each.want {
			t.Errorf("Under(%q, %q) = %q, want %q", base, each.dir, got, each.want)
		}
	}
}
