// Package assistants is what a person allows AI assistants to do with this
// program, and what they paste into an assistant app so it can start it
// (DEC-406).
//
// Two switches and a list of folders, in one small file of the person's own.
// The command line and the window write it. The server for assistants
// (internal/mcp) only reads it, at every call, and has nothing that could
// change it, so an assistant cannot allow itself anything.
//
// Off is the answer to every doubt: no file, a file of another shape, a version
// this build does not know. A switch that came on because a file was damaged
// would be the one failure this package exists to rule out.
//
// The package comes from Testing Files Generator, a sister project by the same
// author under the same license.
package assistants

import (
	"encoding/json/v2"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// The folder in the home of the person, and the file in it.
//
// The home folder rather than the settings folder of the system, on every
// system. Claude Desktop on Windows is installed as a package, and what a
// packaged app or anything it starts writes under AppData goes to a private
// copy that shadows the real one. Measured in the sister project on 2026-12-22:
// a file written there from inside the app was in LocalCache of its package and
// nowhere else. A permission given from in there and taken away from an ordinary
// terminal would then have stayed on for exactly the app it was about. The home
// folder has one copy.
const (
	folderName = ".qa-data-generator"
	fileName   = "assistants.json"
)

// schemaVersion is the shape of the file. A file of any other is not read.
const schemaVersion = 1

// longestFile is the most of the file that is read. Ours is a few hundred
// bytes, and the server reads it at every call.
const longestFile = 64 << 10

// Settings is what a person allows. The zero value allows nothing.
type Settings struct {
	// Read lets an assistant ask what this program can make, plan a run
	// without writing it, and read files inside Folders.
	Read bool
	// Act lets it write new files inside Folders as well. Never on without
	// Read.
	Act bool
	// Folders are the only places on the disk an assistant can read or write
	// in, as full paths. Empty means it can only ask and plan.
	Folders []string
}

// document is the file as it is written.
type document struct {
	Schema  int      `json:"schema"`
	Read    bool     `json:"read"`
	Act     bool     `json:"act"`
	Folders []string `json:"folders"`
}

// Store is the file of one account.
type Store struct {
	path string
}

// At is the store in a named file, for a test.
func At(path string) Store { return Store{path: path} }

// Open is the store of the person running this program. The failure is an
// account with no home folder, such as the user of a container.
func Open() (Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Store{}, fault.New(fault.IO, "this account has no home folder to keep the permission in").
			DoInstead("set HOME, or USERPROFILE on Windows, to a folder of yours and try again")
	}
	return Store{path: filepath.Join(home, folderName, fileName)}, nil
}

// Path is where the file is, whether it exists or not.
func (s Store) Path() string { return s.path }

// Load reads what is allowed. A file that is not there allows nothing and is no
// failure. With a failure, the settings are always the zero value.
func (s Store) Load() (Settings, error) {
	content, err := s.content()
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return Settings{}, nil
	case err != nil:
		return Settings{}, s.unusable(fault.IO, "it cannot be read")
	}
	set, why := parse(content)
	if why != "" {
		return Settings{}, s.unusable(fault.Config, why)
	}
	return set, nil
}

// content is the file, up to one byte past the longest one read. What stands at
// the path is asked about before it is opened, because opening a pipe waits for
// whoever writes to it.
func (s Store) content() ([]byte, error) {
	info, err := os.Stat(s.path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("not a file")
	}
	file, err := os.Open(s.path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	return io.ReadAll(io.LimitReader(file, longestFile+1))
}

// parse reads the content of the file, or says why it does not count.
//
// Strict in every direction - a key twice, a key this build does not know, a
// "yes" where true belongs - because each of them is somebody meaning something
// this program would have to guess.
func parse(content []byte) (Settings, string) {
	if len(content) > longestFile {
		return Settings{}, "it is far larger than anything this program writes there"
	}
	var d document
	if err := json.Unmarshal(content, &d, json.RejectUnknownMembers(true)); err != nil {
		return Settings{}, "it is not the file this program writes"
	}
	if d.Schema != schemaVersion {
		return Settings{}, "it is written in another version of these settings"
	}
	for _, folder := range d.Folders {
		if !filepath.IsAbs(folder) {
			return Settings{}, "it names a folder without its full path"
		}
	}
	return Settings{Read: d.Read, Act: d.Read && d.Act, Folders: d.Folders}, ""
}

// unusable is a file that is there and cannot be relied on. Everything is off
// while it stands.
func (s Store) unusable(kind fault.Kind, why string) error {
	return fault.New(kind, "the permission in "+s.path+" cannot be used, because "+why+
		", so assistants are allowed nothing").DoInstead("give the permission again")
}
