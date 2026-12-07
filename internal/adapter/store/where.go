package store

import (
	"os"
	"path/filepath"
)

// Under is dir counted from base: base itself where dir is empty, dir taken
// inside base where dir does not say where it starts, and dir as it was typed
// where it does.
//
// # Why a window needs this and the command line does not
//
// 🔴 A run counts a directory without a root from where the person typing
// stands. A window has no such place: started from a file manager or a menu
// its directory is wherever the system started it, which is the folder the
// program lives in on one system and the home folder on another, and nothing
// on the screen says which (B-302, UX-GUI-006). So a window counts from a
// folder the person knows, the folder of the file on the take screen and the
// home folder on the recipe screen, and shows the path that comes out.
//
// A path rooted without being whole, which on Windows is one starting at a
// separator or naming a drive and nothing after it, is left as it was typed.
// Taken inside base it would become a path nobody wrote, and as typed it still
// names the drive somebody meant.
func Under(base, dir string) string {
	switch {
	case dir == "":
		return base
	case Rooted(dir):
		return dir
	default:
		return filepath.Join(base, dir)
	}
}

// Rooted reports whether a path says where it starts, whole or not.
func Rooted(path string) bool {
	return path != "" &&
		(filepath.IsAbs(path) || filepath.VolumeName(path) != "" || os.IsPathSeparator(path[0]))
}
