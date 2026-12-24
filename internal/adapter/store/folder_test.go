package store_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

const folderName = "requests"

func ours(name string) bool { return strings.HasSuffix(name, ".yml") }

// folderOf starts a run that writes files into the folder, and leaves it to the
// test to commit it.
func folderOf(t *testing.T, dir string, overwrite bool, files ...string) *store.Set {
	t.Helper()
	set := store.New(dir, overwrite)
	folder, err := set.Folder(folderName, ours)
	if err != nil {
		t.Fatalf("the folder was refused: %v", err)
	}
	for _, name := range files {
		file, err := folder.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write([]byte("new " + name)); err != nil {
			t.Fatal(err)
		}
	}
	return set
}

// earlierFolder puts a folder of an earlier run in place.
func earlierFolder(t *testing.T, dir string, files ...string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, folderName), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if err := os.WriteFile(filepath.Join(dir, folderName, name), []byte("old "+name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func holds(t *testing.T, dir string, want ...string) {
	t.Helper()
	if got := remaining(t, dir); !slices.Equal(got, want) {
		t.Errorf("%s holds %v, want %v", filepath.Base(dir), got, want)
	}
}

// A folder of a run appears whole or not at all, like a file does. A tool that
// reads it halfway through would send half of the requests and say all went well.
func TestAFolderAppearsWithEverythingInItOrNotAtAll(t *testing.T) {
	dir := t.TempDir()
	set := folderOf(t, dir, false, "a.yml", "b.yml")
	if _, err := os.Stat(filepath.Join(dir, folderName)); err == nil {
		t.Error("the folder stands under its name before the run finished")
	}
	if err := set.Commit(); err != nil {
		t.Fatal(err)
	}
	holds(t, dir, folderName)
	holds(t, filepath.Join(dir, folderName), "a.yml", "b.yml")

	left := t.TempDir()
	folderOf(t, left, false, "a.yml").Discard()
	holds(t, left)
}

// 🔴 A folder that is already there stops the run. With replacing allowed the
// new one takes its place whole: a file of the earlier run that this one does not
// write is gone, or a tool would send both.
func TestAFolderOfAnEarlierRunIsReplacedWholeAndOnlyWhenAllowed(t *testing.T) {
	dir := t.TempDir()
	earlierFolder(t, dir, "a.yml", "z.yml")
	refused := store.New(dir, false)
	_, err := refused.Folder(folderName, ours)
	refused.Discard()
	if !errors.Is(err, store.ErrTaken) {
		t.Errorf("a folder already there was answered with %v", err)
	}
	holds(t, filepath.Join(dir, folderName), "a.yml", "z.yml")

	if err := folderOf(t, dir, true, "a.yml", "b.yml").Commit(); err != nil {
		t.Fatal(err)
	}
	holds(t, dir, folderName)
	holds(t, filepath.Join(dir, folderName), "a.yml", "b.yml")
	if held, err := os.ReadFile(filepath.Join(dir, folderName, "a.yml")); err != nil || string(held) != "new a.yml" {
		t.Errorf("a.yml holds %q, %v", held, err)
	}
}

// 🔴 Replacing a folder deletes what is in it, so one holding anything a run
// does not write there is left alone, whether that was there at the start or
// arrived while the run was working.
func TestAFolderHoldingSomethingOfSomebodysIsNeverReplaced(t *testing.T) {
	for name, put := range map[string]func(at string) error{
		"a file":           func(at string) error { return os.WriteFile(filepath.Join(at, "notes.txt"), []byte("mine"), 0o600) },
		"a folder":         func(at string) error { return os.Mkdir(filepath.Join(at, "notes.txt"), 0o755) },
		"a folder like it": func(at string) error { return os.MkdirAll(filepath.Join(at, "notes.yml", "notes.txt"), 0o755) },
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			at := filepath.Join(dir, folderName)
			earlierFolder(t, dir, "a.yml")
			late := folderOf(t, dir, true, "a.yml")
			if err := put(at); err != nil {
				t.Fatal(err)
			}
			before := remaining(t, at)

			early := store.New(dir, true)
			_, err := early.Folder(folderName, ours)
			early.Discard()
			if fault.KindOf(err) != fault.IO || !strings.Contains(err.Error(), "notes.") {
				t.Errorf("at the start the run was answered with %v", err)
			}
			if err := late.Commit(); err == nil {
				t.Error("what arrived during the run did not stop it")
			}
			late.Discard()
			holds(t, dir, folderName)
			holds(t, at, before...)
			if held, err := os.ReadFile(filepath.Join(at, "a.yml")); err != nil || string(held) != "old a.yml" {
				t.Errorf("the file of the earlier run holds %q, %v", held, err)
			}
		})
	}
}

// A run undone after its folder was put in place gives the earlier folder back.
func TestAnUndoneRunGivesTheEarlierFolderBack(t *testing.T) {
	dir := t.TempDir()
	earlierFolder(t, dir, "a.yml", "b.yml")
	set := folderOf(t, dir, true, "a.yml")
	// Its temporary name sorts after the one of the folder, so the folder is
	// already in place when this one fails.
	if _, err := set.Create("zz.csv"); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "zz.csv", "in the way"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := set.Commit(); err == nil {
		t.Fatal("a rename onto a directory succeeded, so this test proves nothing")
	}
	set.Discard()
	holds(t, dir, folderName, "zz.csv")
	holds(t, filepath.Join(dir, folderName), "a.yml", "b.yml")
	if held, err := os.ReadFile(filepath.Join(dir, folderName, "a.yml")); err != nil || string(held) != "old a.yml" {
		t.Errorf("a.yml holds %q, %v", held, err)
	}
}

// A file under the name of the folder is refused before any work, whether or not
// replacing is allowed, and so is a second run at the same time.
func TestAFolderIsRefusedBeforeAnyWorkWhereItCannotGo(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, folderName), []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, overwrite := range []bool{false, true} {
		set := store.New(dir, overwrite)
		_, err := set.Folder(folderName, ours)
		set.Discard()
		if fault.KindOf(err) != fault.IO || !strings.Contains(err.Error(), "nothing has been written") {
			t.Errorf("replacing %v: a file in the way was answered with %v", overwrite, err)
		}
	}
	holds(t, dir, folderName)

	shared := t.TempDir()
	first := folderOf(t, shared, false, "a.yml")
	defer first.Discard()
	second := store.New(shared, false)
	defer second.Discard()
	if _, err := second.Folder(folderName, ours); fault.KindOf(err) != fault.IO {
		t.Errorf("a second run writing the same folder was answered with %v", err)
	}
	if _, err := first.Create(folderName); fault.KindOf(err) != fault.Config {
		t.Errorf("a file named after the folder of its own run was answered with %v", err)
	}
}

// What stands in the way of a folder is said the way it is for a file: a folder
// is, and a file under its name is refused in other words.
func TestAFolderSaidToBeThereIsTheOneTheRunIsRefusedFor(t *testing.T) {
	dir := t.TempDir()
	earlierFolder(t, dir, "a.yml")
	if err := os.WriteFile(filepath.Join(dir, "other"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	asked := []string{folderName + "/", "other/", "absent/", "other", folderName}
	if got, want := store.FilesThere(dir, asked), []string{folderName + "/", "other"}; !slices.Equal(got, want) {
		t.Errorf("found %v, want %v", got, want)
	}
}
