package store

import (
	"os"
	"path/filepath"
)

// SameFile reports whether two paths name one place.
//
// The text is compared first, which answers a directory and a name that meet
// before anything exists. When both exist, the file system is asked as well,
// which answers what text cannot: one name in two cases on a system that does
// not tell them apart, and a link. Two mounts of one volume are still not
// answered, and saying so is cheaper than a reader assuming they are.
func SameFile(left, right string) bool {
	from, err := filepath.Abs(left)
	if err != nil {
		return false
	}
	to, err := filepath.Abs(right)
	if err != nil {
		return false
	}
	if from == to {
		return true
	}
	there, err := os.Stat(from)
	if err != nil {
		return false
	}
	other, err := os.Stat(to)
	return err == nil && os.SameFile(there, other)
}

// Vacant refuses a place one file cannot be written to, before the work that
// file is to hold.
//
// Asked first so that a report nobody can save does not cost the comparison it
// reports. It answers for the moment it is asked in, and Replace asks about the
// file again when it writes, so what appears in between is the one thing this
// does not see.
func Vacant(final string, overwrite bool) error {
	if !overwrite {
		return absent(final)
	}
	_, err := keptMode(final)
	return err
}

// PutWhole is Replace for a file whose folder may not be there yet, which is
// what a pipeline asking for reports/verify.xml has on its first run.
func PutWhole(final string, data []byte) error {
	dir := filepath.Dir(final)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return refusedHere(err, dir, "cannot make the folder "+dir)
	}
	return Replace(final, data)
}
