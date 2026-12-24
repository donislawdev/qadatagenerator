package store

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// Folder is a folder of files that appears under its name at once, with
// everything in it, when the set commits.
//
// # Why a folder is one thing of the set and not many files
//
// One of the tools reads a folder with a file for every request. Given their
// names one by one, a run with replacing allowed would leave the files of the
// earlier run standing beside its own whenever it makes fewer of them, and the
// tool would send both.
type Folder struct {
	set *Set
	// at is where the files are written until the set commits.
	at string
}

// Ours reports whether a file, by its name, is one a run writes into the folder
// it is asked about.
type Ours func(name string) bool

// Folder opens a folder under a temporary name and records where it belongs.
//
// With replacing allowed it takes the place of a folder an earlier run left
// there, and of no other: a folder holding one file ours does not know is
// refused before any work. Replacing a folder deletes what is in it, and that
// may be something somebody added to it by hand.
func (s *Set) Folder(name string, ours Ours) (*Folder, error) {
	if err := usableName(name); err != nil {
		return nil, err
	}
	final := filepath.Join(s.dir, name)
	if err := s.ownName(name, final); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return nil, refusedHere(err, s.dir, "cannot make the output directory "+s.dir)
	}
	if err := s.claimFolder(name, final, ours); err != nil {
		return nil, err
	}
	temporary, err := os.MkdirTemp(s.dir, "."+name+".*.part")
	if err != nil {
		s.release(s.marker(name))
		return nil, refusedHere(err, s.dir, "cannot make a temporary folder in "+s.dir)
	}
	s.destined[final] = true
	s.pending[temporary] = final
	s.folders[final] = ours
	return &Folder{set: s, at: temporary}, nil
}

// claimFolder answers what claim answers for a file.
func (s *Set) claimFolder(name, final string, ours Ours) error {
	if s.overwrite {
		return replaceableFolder(final, ours)
	}
	return s.claim(name, final)
}

// replaceableFolder refuses, before any work, what replacing may not take away.
func replaceableFolder(final string, ours Ours) error {
	held, err := os.Lstat(final)
	if err != nil {
		return nil
	}
	if !held.IsDir() {
		return fault.New(fault.IO,
			final+" is a file, which a folder of requests cannot replace, and nothing has been written").
			DoInstead("move the file away, or choose another directory to write to")
	}
	stranger, err := strangerIn(final, ours)
	if err != nil {
		return refusedHere(err, final, "cannot look into the folder "+final)
	}
	if stranger != "" {
		return fault.New(fault.IO, final+" holds "+stranger+", which this program did not write there, and "+
			"replacing the folder would delete it, so nothing has been written").
			DoInstead("move that file out of the folder, or choose another directory to write to")
	}
	return nil
}

// strangerIn is the first thing in a folder that is not ours, or nothing.
func strangerIn(folder string, ours Ours) (string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !ours(entry.Name()) {
			return entry.Name(), nil
		}
	}
	return "", nil
}

// Create opens a file in the folder. It stands under its own name at once,
// because the folder around it does not until the set commits.
func (f *Folder) Create(name string) (*File, error) {
	if err := usableName(name); err != nil {
		return nil, err
	}
	at := filepath.Join(f.at, name)
	held, err := os.OpenFile(at, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, fault.Wrap(fault.IO, err, "cannot open a file in "+f.at)
	}
	file := &File{held: held}
	f.set.open = append(f.set.open, file)
	return file, nil
}

// setFolderAside moves the folder of an earlier run aside, and says where it
// went. Nothing under the name gives an empty answer and no error.
//
// It looks into the folder again, because the run between the two took time in
// which somebody could have put a file there.
func (s *Set) setFolderAside(final string, ours Ours) (string, error) {
	if _, err := os.Lstat(final); err != nil {
		return "", nil
	}
	if err := replaceableFolder(final, ours); err != nil {
		return "", err
	}
	// The name is made by creating a folder and removing it, because Windows
	// renames nothing onto a folder that is there, an empty one included.
	earlier, err := os.MkdirTemp(s.dir, "."+filepath.Base(final)+".*.old")
	if err != nil {
		return "", err
	}
	if err := os.Remove(earlier); err != nil {
		return "", err
	}
	if err := os.Rename(final, earlier); err != nil {
		return "", err
	}
	return earlier, nil
}

// removeEarlier deletes what a file or a folder of this run replaced.
//
// The files of a folder go one by one and only the ones that are ours, and then
// the folder, which stays when anything is left in it. Deleting a whole tree is
// the one call here that could take something of somebody else's with it.
func (s *Set) removeEarlier(done placed) {
	if ours, folder := s.folders[done.final]; folder {
		entries, _ := os.ReadDir(done.earlier)
		for _, entry := range entries {
			if entry.Type().IsRegular() && ours(entry.Name()) {
				_ = os.Remove(filepath.Join(done.earlier, entry.Name()))
			}
		}
	}
	_ = os.Remove(done.earlier)
}

// discardTemporary deletes what this run wrote under a temporary name. Nobody
// else writes there, so a folder goes with everything in it.
func discardTemporary(temporary string) {
	if held, err := os.Lstat(temporary); err == nil && held.Mode()&fs.ModeType == fs.ModeDir {
		_ = os.RemoveAll(temporary)
		return
	}
	_ = os.Remove(temporary)
}
