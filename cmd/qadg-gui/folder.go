package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/gui/outward"
)

// fileManager shows the folder a run wrote into, for the Open folder button of
// both screens that write (DEC-336).
//
// Whether the folder is there is asked here, for every system alike, and how it
// is shown is asked of the system: folder_windows.go on Windows and
// folder_other.go elsewhere, each in its own file because each is an exception
// to a different guard.
type fileManager struct {
	// show hands a whole path that names a folder to the system.
	show func(path string) error
}

// newFileManager is the file manager of the system this window runs on.
func newFileManager(desktop outward.Desktop) fileManager {
	return fileManager{show: systemShowsFolder(desktop)}
}

// ShowFolder shows one folder, or says that there is none to show.
//
// A path that is not there, or that is a file, is answered with
// outward.ErrNoFolder and never handed to the system. Any other failure to ask,
// a permission on the way to it among them, is handed back as it is, because
// the folder may well be there and the reason is what a person can act on.
func (m fileManager) ShowFolder(path string) error {
	if err := folderAt(path); err != nil {
		return err
	}
	return m.show(path)
}

// HasFolder answers false only for a path that names no folder, which is the
// one answer ShowFolder would give in outward.ErrNoFolder. A path that cannot be
// asked about may still be a folder, so the button stays and says why if it
// does not open.
func (m fileManager) HasFolder(path string) bool {
	return !errors.Is(folderAt(path), outward.ErrNoFolder)
}

// FilesThere asks the writer of files, so the warning before a run and the
// refusal at it come from one rule (UX-GUI-014).
func (m fileManager) FilesThere(dir string, names []string) []string {
	return store.FilesThere(dir, names)
}

// folderAt is whether path names a folder: nothing when it does,
// outward.ErrNoFolder when it is not there or is a file, and the failure to ask
// as it is otherwise. One function, so the button that is shown and the press
// on it cannot disagree about what a folder is.
func folderAt(path string) error {
	held, err := os.Stat(path)
	switch {
	case err == nil && held.IsDir():
		return nil
	case err == nil, errors.Is(err, fs.ErrNotExist), underAFile(path):
		return outward.ErrNoFolder
	}
	return err
}

// underAFile reports whether path runs through a file, under which no folder
// can be.
//
// 🔴 Asked by walking up the path rather than by reading the failure. Linux and
// macOS answer such a path with ENOTDIR, which is not fs.ErrNotExist, so until
// 2026-12-01 a run refused for /etc/passwd/x kept its Open folder button, and
// a press showed the system's reason instead of saying there is no folder (seen
// on the live window under Xvfb, UX-GUI-015). Naming ENOTDIR would need package
// syscall, which the architecture guard keeps to one file, and the walk answers
// the same question: the nearest part of the path that is there is a file.
func underAFile(path string) bool {
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		if held, err := os.Stat(dir); err == nil {
			return !held.IsDir()
		}
		if filepath.Dir(dir) == dir {
			return false
		}
	}
}
