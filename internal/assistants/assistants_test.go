package assistants_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/assistants"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

func write(t testing.TB, store assistants.Store, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(store.Path()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store.Path(), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// allowsAnything is a permission with something on in it.
func allowsAnything(set assistants.Settings) bool { return set.Read || set.Act || len(set.Folders) > 0 }

// TestEveryDoubtAboutThePermissionMeansNo writes the file in every way it can be
// wrong. None of them may leave anything on, and each has to say why, or a person
// who allowed something would look for the reason in the wrong place.
func TestEveryDoubtAboutThePermissionMeansNo(t *testing.T) {
	dir := t.TempDir()
	store := assistants.At(filepath.Join(dir, "settings", "assistants.json"))
	if set, err := store.Load(); err != nil || allowsAnything(set) {
		t.Errorf("no file at all: %+v, %v", set, err)
	}
	folder, _ := json.Marshal(dir)
	whole := `{"schema":1,"read":true,"act":true,"folders":[` + string(folder) + `]}`
	write(t, store, whole)
	if set, err := store.Load(); err != nil || !set.Read || !set.Act || !slices.Equal(set.Folders, []string{dir}) {
		t.Fatalf("the canary: a file as this program writes it gives %+v, %v", set, err)
	}
	for what, content := range map[string]string{
		"an empty file":           "",
		"cut in the middle":       whole[:len(whole)/2],
		"a newer version":         strings.Replace(whole, `"schema":1`, `"schema":2`, 1),
		"no version":              strings.Replace(whole, `"schema":1,`, ``, 1),
		"yes for true":            strings.Replace(whole, `"read":true`, `"read":"yes"`, 1),
		"one for true":            strings.Replace(whole, `"read":true`, `"read":1`, 1),
		"a key twice":             strings.Replace(whole, `"read":true`, `"read":false,"read":true`, 1),
		"a key in capitals":       strings.Replace(whole, `"read":true`, `"READ":true`, 1),
		"a key nobody knows":      strings.Replace(whole, `"read":true`, `"read":true,"everything":true`, 1),
		"a folder by half a path": strings.Replace(whole, string(folder), `"files"`, 1),
		"something after it":      whole + whole,
		"a list":                  "[" + whole + "]",
		"far too long":            whole + strings.Repeat(" ", 1<<20),
	} {
		write(t, store, content)
		if set, err := store.Load(); allowsAnything(set) || err == nil {
			t.Errorf("%s: %+v, and the reason given is %v", what, set, err)
		}
	}
	write(t, store, strings.Replace(whole, `"read":true`, `"read":false`, 1))
	if set, err := store.Load(); err != nil || set.Act || set.Read {
		t.Errorf("writing without reading: %+v, %v", set, err)
	}

	if err := os.Remove(store.Path()); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(store.Path(), 0o700); err != nil {
		t.Fatal(err)
	}
	if set, err := store.Load(); err == nil || allowsAnything(set) {
		t.Errorf("a folder where the file should be: %+v, %v", set, err)
	}
}

// FuzzTheFileOfThePermission hands the reader anything. What it takes as a
// permission has to be one this program could have written.
func FuzzTheFileOfThePermission(f *testing.F) {
	for _, content := range []string{"", "{}", `{"schema":1,"read":true,"act":true,"folders":["/x"]}`,
		`{"schema":1,"read":true,"act":true,"folders":["C:\\x"]}`, `{"schema":1,"act":true}`, `{"schema":1,"read":true,"folders":null}`,
		"\xef\xbb\xbf{}", `{"schema":1e0,"read":true}`, `{"schema":1,"read":true,"read":true}`} {
		f.Add([]byte(content))
	}
	store := assistants.At(filepath.Join(f.TempDir(), "assistants.json"))
	f.Fuzz(func(t *testing.T, content []byte) {
		write(t, store, string(content))
		set, err := store.Load()
		if err != nil {
			if allowsAnything(set) {
				t.Fatalf("a file that was refused allows %+v", set)
			}
			return
		}
		var plain struct {
			Schema    float64
			Read, Act bool
			Folders   []string
		}
		if json.Unmarshal(content, &plain) != nil || plain.Schema != 1 || set.Read != plain.Read || set.Act != (plain.Act && plain.Read) {
			t.Fatalf("%q was read as %+v", content, set)
		}
		if slices.ContainsFunc(set.Folders, func(folder string) bool { return !filepath.IsAbs(folder) }) {
			t.Fatalf("%q opens %q", content, set.Folders)
		}
	})
}

// linked makes a link to a folder, as a junction where the system gives an
// ordinary account no right to a link.
func linked(t *testing.T, link, target string) {
	t.Helper()
	if err := assistants.LinkForTest(link, target); err != nil {
		t.Fatal(err)
	}
}

// TestTheWallIsNeverAroundEverything asks for folders a person must not open by
// mistake, in several spellings of each.
func TestTheWallIsNeverAroundEverything(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	store, err := assistants.Open()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, ".qa-data-generator", "assistants.json"); store.Path() != want {
		t.Errorf("the file is %s and not %s", store.Path(), want)
	}
	project := filepath.Join(home, "project")
	for _, dir := range []string{project, filepath.Dir(store.Path())} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(home, "file.txt")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(project, "to-home")
	linked(t, link, home)
	// The same disk under another folder, the way macOS has it. A link stands in
	// for it here, and on a Mac the real one is asked for too.
	realHome, err := filepath.EvalSymlinks(home)
	if err != nil {
		t.Fatal(err)
	}
	disk := t.TempDir()
	again := filepath.Join(disk, strings.TrimPrefix(realHome, filepath.VolumeName(realHome)))
	if err := os.MkdirAll(filepath.Dir(again), 0o755); err != nil {
		t.Fatal(err)
	}
	linked(t, again, realHome)
	refused := map[string]string{
		"the disk under another name": disk,
		"the home folder":             home,
		"the home folder, by climb":   filepath.Join(project, ".."),
		"what holds the home folder":  filepath.Dir(home),
		"the whole disk":              filepath.VolumeName(home) + string(filepath.Separator),
		"a link to the home folder":   link,
		"the folder of the settings":  filepath.Dir(store.Path()),
		"another computer":            `\\server\share`,
		"another computer, slashes":   "//server/share",
		"a folder that is not there":  filepath.Join(home, "missing"),
		"a file":                      file,
		"a path with a prefix":        `\\?\` + project,
	}
	if runtime.GOOS == "windows" {
		refused["the home folder in capitals"] = strings.ToUpper(home)
	}
	if runtime.GOOS == "darwin" {
		refused["the disk with everybody's files"] = "/System/Volumes/Data"
	}
	for what, folder := range refused {
		if got, err := store.Folder(folder); err == nil || fault.InsteadOf(err) == "" {
			t.Errorf("%s: %s gave %q, %v", what, folder, got, err)
		}
	}
	if got, err := store.Folder(project); err != nil || got != project {
		t.Errorf("the canary: an ordinary folder gave %q, %v", got, err)
	}
}

// TestOpeningAndClosingAFolderIsByTheFolderAndNotByItsSpelling opens one folder
// twice, closes it by another spelling, and closes one that is gone.
func TestOpeningAndClosingAFolderIsByTheFolderAndNotByItsSpelling(t *testing.T) {
	folder, gone := t.TempDir(), filepath.Join(t.TempDir(), "gone")
	set := assistants.Settings{}.With(folder).With(folder + string(filepath.Separator)).With(gone)
	if len(set.Folders) != 2 {
		t.Fatalf("one folder is there twice: %q", set.Folders)
	}
	left, was := set.Without(filepath.Join(folder, "x", ".."))
	if !was || !slices.Equal(left.Folders, []string{gone}) || len(set.Folders) != 2 {
		t.Errorf("closing it by another spelling: %v, %q left, %q before", was, left.Folders, set.Folders)
	}
	if left, was = left.Without(gone); !was || len(left.Folders) != 0 {
		t.Errorf("a folder that is no longer there cannot be closed: %v %q", was, left.Folders)
	}
	if _, was = left.Without(folder); was {
		t.Error("a folder nobody opened counts as closed")
	}
}

// readsUntil reads the permission over and over, and no reading may meet a file
// that is half written.
func readsUntil(t *testing.T, store assistants.Store, enough <-chan struct{}) {
	for {
		select {
		case <-enough:
			return
		default:
			if _, err := store.Load(); err != nil && fault.KindOf(err) == fault.Config {
				t.Errorf("read in the middle of a change: %v", err)
			}
		}
	}
}

// openFolder opens one more folder. On a busy machine one program can wait its
// whole time for a turn. It is told so and asks again, which loses nothing.
func openFolder(store assistants.Store, folder string) (err error) {
	for range 5 {
		_, err = store.Change(func(set assistants.Settings, unusable error) (assistants.Settings, error) {
			set.Read = true
			return set.With(folder), unusable
		})
		if err == nil {
			return nil
		}
	}
	return err
}

// TestTwoProgramsChangingThePermissionLoseNothing opens folders from many places at
// once. Without a turn each would write the list it read before the others
// wrote theirs.
func TestTwoProgramsChangingThePermissionLoseNothing(t *testing.T) {
	store := assistants.At(filepath.Join(t.TempDir(), "settings", "assistants.json"))
	base := t.TempDir()
	const programs, each = 8, 4
	var all, reader sync.WaitGroup
	// The server of an app reads the file all the while, and may never find it
	// half written.
	enough := make(chan struct{})
	reader.Go(func() { readsUntil(t, store, enough) })
	for p := range programs {
		all.Go(func() {
			for i := range each {
				folder := filepath.Join(base, fmt.Sprintf("%d-%d", p, i))
				if err := openFolder(store, folder); err != nil {
					t.Errorf("%s: %v", folder, err)
				}
			}
		})
	}
	all.Wait()
	close(enough)
	reader.Wait()
	set, err := store.Load()
	if err != nil || len(set.Folders) != programs*each {
		t.Errorf("%d folders were opened and %d are there: %v", programs*each, len(set.Folders), err)
	}
	onlyTheFile(t, store)
}

func onlyTheFile(t *testing.T, store assistants.Store) {
	t.Helper()
	left, err := os.ReadDir(filepath.Dir(store.Path()))
	if err != nil || len(left) != 1 {
		t.Errorf("beside the settings are left: %v, %v", left, err)
	}
}

// TestAPermissionLeftHalfChangedCanStillBeChanged leaves behind what a program that
// was killed would, and asks for more folders than the file holds.
func TestAPermissionLeftHalfChangedCanStillBeChanged(t *testing.T) {
	store := assistants.At(filepath.Join(t.TempDir(), "assistants.json"))
	if err := os.WriteFile(store.Path()+".lock", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	allow := func(set assistants.Settings, _ error) (assistants.Settings, error) {
		set.Read = true
		return set, nil
	}
	if set, err := store.Change(allow); err != nil || !set.Read {
		t.Fatalf("a lock nobody holds any more: %+v, %v", set, err)
	}
	onlyTheFile(t, store)

	before, err := os.ReadFile(store.Path())
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(t.TempDir(), strings.Repeat("a", 100))
	_, err = store.Change(func(set assistants.Settings, _ error) (assistants.Settings, error) {
		for i := range 2000 {
			set.Folders = append(set.Folders, filepath.Join(base, fmt.Sprint(i)))
		}
		return set, nil
	})
	if err == nil || !strings.Contains(err.Error(), "no room") {
		t.Errorf("more folders than the file holds: %v", err)
	}
	refusal := errors.New("changed my mind")
	if _, err := store.Change(func(assistants.Settings, error) (assistants.Settings, error) {
		return assistants.Settings{Read: true, Act: true}, refusal
	}); !errors.Is(err, refusal) {
		t.Errorf("a change that was called off: %v", err)
	}
	if after, _ := os.ReadFile(store.Path()); string(after) != string(before) {
		t.Error("a refused change left another file")
	}
	onlyTheFile(t, store)
}

// TestAPlaceNobodyCanWriteToChangesNothing keeps the permission where a file
// stands in the way of its folder.
func TestAPlaceNobodyCanWriteToChangesNothing(t *testing.T) {
	inTheWay := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(inTheWay, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := assistants.At(filepath.Join(inTheWay, "assistants.json")).Change(
		func(set assistants.Settings, _ error) (assistants.Settings, error) { return set, nil })
	if fault.KindOf(err) != fault.IO || errors.Is(err, fs.ErrExist) {
		t.Errorf("the failure is %v", err)
	}
}

// TestTheTextForEveryAssistantAppStartsThisProgram reads what a person pastes the
// way the app would, with a path that has everything in it a path can have.
func TestTheTextForEveryAssistantAppStartsThisProgram(t *testing.T) {
	const onWindows, elsewhere = `C:\Program Files\it's "here"\qadg.exe`, "/opt/it's \"here\"/\x7f qadg"
	// Written by hand from the rules of the two shells, and not by the code
	// under test: PowerShell doubles a single quote, a POSIX shell closes the
	// quotes around an escaped one.
	lines := map[bool]string{
		true:  `claude mcp add --transport stdio --scope user qa-data-generator "--" 'C:\Program Files\it''s "here"\qadg.exe' mcp`,
		false: `claude mcp add --transport stdio --scope user qa-data-generator -- '/opt/it'\''s "here"/` + "\x7f qadg' mcp",
	}
	if len(assistants.Apps()) < 9 {
		t.Fatalf("only %d apps", len(assistants.Apps()))
	}
	for _, app := range assistants.Apps() {
		for windows, program := range map[bool]string{true: onWindows, false: elsewhere} {
			startsTheProgram(t, app, app.Setup(program, windows), program, lines[windows])
		}
		if at, known := assistants.AppByID(app.ID); !known || at.Name != app.Name {
			t.Errorf("%s is not found by its name", app.ID)
		}
	}
	if _, known := assistants.AppByID("notepad"); known {
		t.Error("an app nobody has a text for is known")
	}
}

// startsTheProgram holds the text of one app against the program it has to
// start. Claude Code takes a line for the shell, and that is the line given.
func startsTheProgram(t *testing.T, app assistants.App, text, program, line string) {
	t.Helper()
	switch app.ID {
	case "claude-code":
		if text != line {
			t.Errorf("a person pastes\n%s\nand it has to be\n%s", text, line)
		}
	case assistants.Other:
		if text != "command: "+program+"\narguments: mcp" {
			t.Errorf("the fields of a form are %q", text)
		}
	default:
		if command, args := startedBy(t, app, text); command != program || !slices.Equal(args, []string{"mcp"}) {
			t.Errorf("%s starts %q %q, want %q mcp", app.ID, command, args, program)
		}
	}
}

// startedBy is what the settings file of an app starts.
func startedBy(t *testing.T, app assistants.App, text string) (command string, args []string) {
	t.Helper()
	if strings.HasSuffix(app.File, ".toml") {
		m := regexp.MustCompile(`(?s)^\[mcp_servers\.qa-data-generator\]\ncommand = (".*")\nargs = (\[.*\])$`).FindStringSubmatch(text)
		if m == nil || strings.Contains(text, "\x7f") {
			t.Fatalf("%s: not the table Codex reads, or a character TOML forbids: %q", app.ID, text)
		}
		// A TOML basic string of these characters is a JSON string.
		if err := errors.Join(json.Unmarshal([]byte(m[1]), &command), json.Unmarshal([]byte(m[2]), &args)); err != nil {
			t.Fatal(err)
		}
		return command, args
	}
	var file struct {
		Servers map[string]struct {
			Command string
			Args    []string
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal([]byte(text), &file); err != nil {
		t.Fatalf("%s: %v: %s", app.ID, err, text)
	}
	return file.Servers["qa-data-generator"].Command, file.Servers["qa-data-generator"].Args
}

// TestWhatToDoWithTheTextNamesTheAppAndItsFile reads the sentence beside each text.
func TestWhatToDoWithTheTextNamesTheAppAndItsFile(t *testing.T) {
	for _, app := range assistants.Apps() {
		says := assistants.HowToForTest(app)
		if strings.Contains(says, "%!") || strings.Contains(says, "%[") || strings.Contains(says, "assistants.") {
			t.Errorf("%s: %s", app.ID, says)
		}
		if !strings.Contains(says, app.Name) || !strings.Contains(says, app.File) {
			t.Errorf("%s: the sentence leaves out the app or its file: %s", app.ID, says)
		}
	}
}
