package store_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf8"

	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
)

// strayFiles are the ways a directory and the one inside it hold anything but
// one file of that name with that content.
func strayFiles(parent, inside, name string, content []byte) []string {
	var found []string
	for dir, want := range map[string]string{parent: inside, filepath.Join(parent, inside): name} {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) != 1 || entries[0].Name() != want {
			found = append(found, fmt.Sprintf("%s holds %v, %v, and only %q was written", dir, entries, err, want))
		}
	}
	held, err := os.ReadFile(filepath.Join(parent, inside, name))
	if err != nil || string(held) != string(content) {
		found = append(found, fmt.Sprintf("the file reads %q, %v", held, err))
	}
	return found
}

// 🔴 Whatever an entity is called, its file lands under that name in the
// directory of the run and nowhere else, or the name is refused.
//
// A name comes out of a recipe somebody else wrote. One that climbed out of
// the directory would overwrite a file of the person running it.
func FuzzAFileLandsUnderItsNameOrNotAtAll(f *testing.F) {
	for _, name := range []string{"customer.csv", "a", "..", ".", "../a", `..\a`, "/a", `C:\a`, "C:a", "a/b", "CON", "con.csv",
		"NUL.corrupted.csv", "COM1.csv", "COM\xc2\xb9.csv", "CONIN$", "a.", "a ", " a", "a\x00b", "a\nb", "a:b", "~", "-rf", "\xff",
		"Zam\xc3\xb3wienie.csv", ".hidden", "a\u2215b", "a.csv::$DATA"} {
		f.Add(name, []byte("id\n1\n"))
	}
	f.Fuzz(func(t *testing.T, name string, content []byte) {
		// A recipe that is not text is refused before it is read, so a name is
		// text. Windows keeps names as text too and would store another one.
		if !utf8.ValidString(name) {
			t.Skip("no recipe can hold this name")
		}
		parent := t.TempDir()
		set := store.New(filepath.Join(parent, "out"), false)
		defer set.Discard()
		file, err := set.Create(name)
		if err != nil {
			return
		}
		if !filepath.IsLocal(name) {
			t.Errorf("%q was taken, and it names a place outside the directory or a device", name)
		}
		if _, err := file.Write(content); err != nil {
			t.Fatal(err)
		}
		// A system may refuse a name nobody listed, such as one too long. A
		// refusal is an answer, and a file somewhere else is not.
		if err := set.Commit(); err != nil {
			return
		}
		for _, found := range strayFiles(parent, "out", name, content) {
			t.Errorf("%q: %s", name, found)
		}
	})
}

func TestTheCheckOfADirectorySeesAFileThatStrayed(t *testing.T) {
	parent := t.TempDir()
	put := func(content string, path ...string) {
		if err := os.WriteFile(filepath.Join(append([]string{parent}, path...)...), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(parent, "out"), 0o700); err != nil {
		t.Fatal(err)
	}
	put("x", "out", "a")
	if found := strayFiles(parent, "out", "a", []byte("x")); len(found) != 0 {
		t.Fatalf("a file where it belongs is called stray: %v", found)
	}
	if len(strayFiles(parent, "out", "a", []byte("y"))) == 0 || len(strayFiles(parent, "out", "b", []byte("x"))) == 0 {
		t.Error("another content or another name was not noticed")
	}
	put("x", "a")
	if len(strayFiles(parent, "out", "a", []byte("x"))) == 0 {
		t.Error("a second file, outside the directory, was not noticed")
	}
}
