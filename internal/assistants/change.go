package assistants

import (
	"encoding/json/v2"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

const (
	// heldFor is how long the same hold on the file has to be seen before it
	// counts as left behind by a program that was killed. A change takes a few
	// milliseconds.
	heldFor = 3 * time.Second
	// changesWithin is how long a change waits for its turn altogether.
	changesWithin = 10 * time.Second
	// looksEvery is how long a change waits before it looks again.
	looksEvery = 20 * time.Millisecond
)

// Change reads what is allowed, hands it to edit and writes what edit answers,
// while nobody else does the same.
//
// Two programs can change the permission at one moment, a terminal and the
// window, and the later one writes the whole file from what it read before the
// earlier one wrote. A folder closed or a permission taken back in between
// would quietly be there again. edit is also given why the file could not be
// used, when it could not, and a failure it answers with changes nothing.
func (s Store) Change(edit func(set Settings, unusable error) (Settings, error)) (Settings, error) {
	release, err := s.hold()
	if err != nil {
		return Settings{}, s.unwritten(err)
	}
	defer release()
	set, err := edit(s.Load())
	if err != nil {
		return Settings{}, err
	}
	set.Act = set.Act && set.Read
	content, err := written(set)
	if err != nil {
		return Settings{}, err
	}
	// Whole or not at all: whoever reads the file meanwhile finds the old answer
	// or the new one.
	if err := patiently(func() error { return store.Replace(s.path, content) }); err != nil {
		return Settings{}, s.unwritten(err)
	}
	return set, nil
}

// written is the settings as the file holds them.
func written(set Settings) ([]byte, error) {
	d := document{Schema: schemaVersion, Read: set.Read, Act: set.Act, Folders: set.Folders}
	if d.Folders == nil {
		d.Folders = []string{}
	}
	content, err := json.Marshal(d)
	if err != nil {
		return nil, fault.New(fault.Usage, "the permission was not changed, because the name of a folder is not text in UTF-8").
			DoInstead("open a folder with a name in ordinary letters")
	}
	if len(content) >= longestFile {
		// It would be written and then refused by every reading of it, which
		// turns everything off.
		return nil, fault.New(fault.Usage, "the permission was not changed, because the file that keeps it has no room for another folder").
			DoInstead("close a folder that is open first")
	}
	return append(content, '\n'), nil
}

// unwritten is a permission that could not be changed.
func (s Store) unwritten(why error) error {
	return fault.Wrap(fault.IO, why, "the permission was not changed, because "+s.path+" could not be written").
		DoInstead("check that you can write to that folder, then try again")
}

// hold takes the right to change the file, which is a file beside it that one
// program at a time can create.
//
// One that was killed leaves it there. It is told from one at work by watching:
// the same file, not touched for heldFor. The clock of the file is not compared
// with ours, since a home folder may sit on a server with a clock of its own.
func (s Store) hold() (release func(), err error) {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return nil, err
	}
	lock := s.path + ".lock"
	var seen os.FileInfo
	began := time.Now()
	for since := began; ; time.Sleep(looksEvery) {
		err := patiently(func() (err error) {
			release, err = take(lock)
			return err
		})
		if err == nil || !errors.Is(err, fs.ErrExist) || time.Since(began) > changesWithin {
			return release, err
		}
		now, err := os.Lstat(lock)
		if err != nil || seen == nil || !same(seen, now) {
			seen, since = now, time.Now()
		} else if time.Since(since) > heldFor {
			removeOnly(lock, seen)
		}
	}
}

// same reports whether two looks at a hold saw one hold.
func same(seen, now os.FileInfo) bool {
	return os.SameFile(seen, now) && seen.ModTime().Equal(now.ModTime())
}

// take creates the file that says somebody is changing the permission, and gives
// what removes it.
func take(lock string) (release func(), err error) {
	file, err := os.OpenFile(lock, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, err
	}
	own, err := file.Stat()
	if closed := file.Close(); err == nil {
		err = closed
	}
	if err != nil {
		_ = os.Remove(lock)
		return nil, err
	}
	return func() { removeOnly(lock, own) }, nil
}

// removeOnly removes the hold that was seen, and leaves one that somebody took
// since then.
func removeOnly(lock string, seen os.FileInfo) {
	_ = patiently(func() error {
		now, err := os.Lstat(lock)
		if err != nil || !same(seen, now) {
			return nil
		}
		return os.Remove(lock)
	})
}

// patiently does something again for about a second while the system refuses
// it. Windows answers "access is denied" for a file another program has open
// and for one that is being removed, and both are over in a moment. Measured in
// the sister project on 2026-12-22 with 8 programs changing one file.
func patiently(do func() error) error {
	for range 50 {
		if err := do(); !errors.Is(err, fs.ErrPermission) {
			return err
		}
		time.Sleep(looksEvery)
	}
	return do()
}
