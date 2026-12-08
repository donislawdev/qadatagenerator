package store

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// refusedHere is a failure to make the output directory dir or to open a file
// in it, with the cause said in words where it is one a person can act on, and
// the system's own words kept after it.
//
// # Why these two causes
//
// They are the two a person meets by typing a path. A folder this account may
// not write to, and a path running through a file, such as a folder named
// under a file of the same name. Left to the system, the window says "cannot
// make the output directory /etc/passwd/x: mkdir /etc/passwd: not a directory",
// with nothing saying what to do (UX-GUI-013).
//
// The system's words stay after ours, because a cause this does not name is
// still described by them, and they are the words to search for. Every other
// cause keeps its message and no move of its own, so a surface answers it by
// its kind.
func refusedHere(err error, dir, message string) *fault.Error {
	if errors.Is(err, fs.ErrPermission) {
		return fault.Wrap(fault.IO, err, message+", because this account may not write there").
			DoInstead("choose a folder this account can write to")
	}
	if file := fileInTheWay(dir); file != "" {
		return fault.Wrap(fault.IO, err, message+", because "+file+" is a file rather than a folder").
			DoInstead("choose another folder, or move that file out of the way")
	}
	return fault.Wrap(fault.IO, err, message)
}

// fileInTheWay is the nearest part of dir that exists and is a file, or nothing
// when every part of it that exists is a folder.
//
// # Why the path is walked rather than the error read
//
// The error says it in different words on each system. The code that names the
// cause the same way everywhere lives in syscall, which this product names only
// where guard.SyscallAllowed says, because that list is the promise that nothing
// here reaches outside this machine. Asking the disk which part of the path is a
// file answers the same question with os alone, on every system.
//
// The walk ends at the root, so a path of any length takes as many questions as
// it has parts, and it runs only after a failure.
func fileInTheWay(dir string) string {
	for at := dir; ; {
		if info, err := os.Stat(at); err == nil {
			if info.IsDir() {
				return ""
			}
			return at
		}
		up := filepath.Dir(at)
		if up == at {
			return ""
		}
		at = up
	}
}
