package mcp

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/donislawdev/qadatagenerator/internal/assistants"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/mcp/protocol"
)

// folders are the only places on the disk an assistant reads and writes in. The
// first is where a path that is not a full one starts.
type folders []string

// spot is a place inside an open folder.
type spot struct {
	// folder is the open folder and inside the path in it, the folder itself
	// being a dot. Written with slashes, so that what a run writes down about
	// itself reads the same on every computer and holds no name of an account.
	folder, inside string
}

func (s spot) full() string { return filepath.Join(s.folder, filepath.FromSlash(s.inside)) }

// errNoFolder is every request about the disk while no folder is open.
var errNoFolder = refuse("No folder is open to assistants, so nothing on the disk can be read or written. " +
	"Ask the person to open one: in a terminal with qadg mcp allow read --folder <dir>, or with " +
	"qadg mcp allow act --folder <dir> to have files made in it as well, or in the window on the Settings screen.")

// place is where a path from an assistant is on the disk, or why it may not go
// there.
//
// Three questions. The first is asked of the text alone, before anything touches
// the disk: opening a path of another computer on Windows already connects to
// it. Then whether it stays inside an open folder as written, and last whether it
// still does once the links on the way are followed.
func (f folders) place(asked string) (spot, error) {
	if len(f) == 0 {
		return spot{}, errNoFolder
	}
	if strings.ContainsRune(asked, 0) {
		return spot{}, f.outside(asked, "it holds a character no path has")
	}
	if assistants.IsNetworkPath(asked) {
		return spot{}, f.outside(asked, "it is on another computer or names a device")
	}
	folder, inside := f[0], fromHome(asked)
	if filepath.IsAbs(inside) {
		var held bool
		if folder, inside, held = f.holding(inside); !held {
			return spot{}, f.outside(asked, "it is somewhere else on the disk")
		}
	}
	if inside == "" {
		inside = "."
	}
	// Read with both separators on every system, so that a path climbing out by
	// the separator of another one is refused as that, and not looked for as a
	// file of a strange name.
	if !filepath.IsLocal(inside) || !filepath.IsLocal(filepath.FromSlash(strings.ReplaceAll(inside, `\`, "/"))) {
		return spot{}, f.outside(asked, "it leads out of the folder or names a device")
	}
	at := spot{folder: folder, inside: filepath.ToSlash(filepath.Clean(inside))}
	if _, err := at.look(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return spot{}, f.outside(asked, "a link on the way leads out of the folder, or the way cannot be followed to tell")
	}
	return at, nil
}

// look asks the system what is at this place, without leaving the folder.
//
// os.Root and not filepath.EvalSymlinks, which does not see a junction of
// Windows at all: measured in Testing Files Generator on 2026-12-22, a junction
// out of the folder came back as a path inside it with no failure.
func (s spot) look() (os.FileInfo, error) {
	root, err := os.OpenRoot(s.folder)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	return root.Stat(filepath.FromSlash(s.inside))
}

// text is what a file holds, up to a little over the most its reader takes, so
// that the reader is the one to refuse a longer one.
func (s spot) text(most int) (string, error) {
	root, err := os.OpenRoot(s.folder)
	if err != nil {
		return "", s.unread()
	}
	defer func() { _ = root.Close() }()
	file, err := root.Open(filepath.FromSlash(s.inside))
	if err != nil {
		return "", s.unread()
	}
	defer func() { _ = file.Close() }()
	text, err := io.ReadAll(io.LimitReader(file, int64(most)+1))
	if err != nil {
		return "", s.unread()
	}
	return string(text), nil
}

func (s spot) unread() error {
	return refuse("%s cannot be read. Another program may be holding it, or this account may not open it.", s.full())
}

// each goes over what a folder holds at its top, by name.
func (s spot) each(do func(entry fs.DirEntry)) error {
	root, err := os.OpenRoot(s.folder)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	entries, err := fs.ReadDir(root.FS(), s.inside)
	for _, entry := range entries {
		do(entry)
	}
	return err
}

// folder is a folder an assistant names to have files made in, there already or
// not. A file by that name is refused here, because a trial run writes nothing
// and would not notice.
func (f folders) folder(asked string) (spot, error) {
	at, err := f.place(asked)
	if err != nil {
		return spot{}, err
	}
	if info, err := at.look(); err == nil && !info.IsDir() {
		return spot{}, refuse("%s is a file, and folder takes a folder, one that is not there yet for example.", at.full())
	}
	return at, nil
}

// file is a file an assistant names to be read.
//
// Only an ordinary one. Opening a pipe waits for whoever writes to it, so a pipe
// named here would hold the call, and the turn of every other one, for as long
// as it may work.
func (f folders) file(asked string) (spot, os.FileInfo, error) {
	at, err := f.place(asked)
	if err != nil {
		return spot{}, nil, err
	}
	info, err := at.look()
	switch {
	case err != nil:
		return spot{}, nil, refuse("There is no file at %s. %s", at.full(), f.startsFrom())
	case info.IsDir():
		return spot{}, nil, refuse("%s is a folder, and this takes a file in it.", at.full())
	case !info.Mode().IsRegular():
		return spot{}, nil, refuse("%s is not an ordinary file, so it is not read.", at.full())
	}
	return at, info, nil
}

// startsFrom says where a short path starts.
func (f folders) startsFrom() string {
	return "A path that is not a full one starts in " + f[0] + "."
}

// fromHome is a path that starts at ~ written out. The home folder is shortened
// to that in every answer (withoutHome), so it comes back that way.
func fromHome(path string) string {
	rest, ok := strings.CutPrefix(path, "~")
	if !ok || rest != "" && !os.IsPathSeparator(rest[0]) && rest[0] != '/' {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return home + rest
}

// holding is the open folder a full path is written inside of, and the rest of
// the path.
func (f folders) holding(full string) (folder, inside string, held bool) {
	for _, folder := range f {
		inside, err := filepath.Rel(folder, full)
		if err == nil && inside != ".." && !strings.HasPrefix(inside, ".."+string(filepath.Separator)) {
			return folder, inside, true
		}
	}
	return "", "", false
}

func (f folders) outside(asked, why string) error {
	return refuse("The path %q cannot be used, because %s. Assistants work only inside: %s. Give a path in there, "+
		"or ask the person to open another folder with qadg mcp allow read --folder <dir>.",
		protocol.Clean(asked, 200), why, strings.Join(f, ", "))
}

// sentence is a failure as the model reads it.
func sentence(err error) string { return withoutHome(cut(fault.Says(err))) }

// withoutHome is text with the home folder of the person shortened to ~. The
// name of an account is in it, and what the model reads goes to the company
// that runs the model.
//
// Looked for in the three ways a path is written here: as it is, with slashes,
// and with the backslashes doubled, inside quotation marks or JSON.
func withoutHome(text string) string {
	home, err := os.UserHomeDir()
	if err != nil || len(filepath.Clean(home)) < 2 {
		return text
	}
	home = filepath.Clean(home)
	for _, written := range []string{home, filepath.ToSlash(home), strings.ReplaceAll(home, `\`, `\\`)} {
		text = shortened(text, written)
	}
	return text
}

// shortened is text with every path that starts at home starting at ~, however
// its letters are cased, since Windows takes a path in any. A longer name that
// only begins the same way, /home/anna beside /home/ann, stays.
func shortened(text, home string) string {
	var out strings.Builder
	home = lowered(home)
	for {
		at := strings.Index(lowered(text), home)
		if at < 0 {
			return out.String() + text
		}
		end := at + len(home)
		out.WriteString(text[:at])
		next, _ := utf8.DecodeRuneInString(text[end:])
		if unicode.IsLetter(next) || unicode.IsDigit(next) || next == '-' || next == '_' {
			out.WriteString(text[at:end])
		} else {
			out.WriteByte('~')
		}
		text = text[end:]
	}
}

// lowered is text with its ASCII letters small and every byte still in its
// place, which strings.ToLower does not promise.
func lowered(text string) string {
	small := []byte(text)
	for i, b := range small {
		if 'A' <= b && b <= 'Z' {
			small[i] = b + 'a' - 'A'
		}
	}
	return string(small)
}

// refusal is why a call was not done, as whole sentences the model reads.
type refusal string

func (r refusal) Error() string { return string(r) }

func refuse(format string, args ...any) error { return refusal(fmt.Sprintf(format, args...)) }
