package pick

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/kept"
)

// heard is what a chooser answered, kept for the test to read.
type heard struct {
	times int
	path  string
	err   error
}

func (h *heard) answer(path string, err error) { h.times, h.path, h.err = h.times+1, path, err }

// asked stands in for the chooser of the system: it keeps the question and the
// way to answer it, and answers when the test says so.
type asked struct {
	ask      Ask
	answered Answer
}

func standIn(text i18n.Catalogue) (*onWindow, *asked) {
	shown := &asked{}
	chooser := &onWindow{text: text}
	chooser.show = func(ask Ask, _ string, answered Answer) { shown.ask, shown.answered = ask, answered }
	return chooser, shown
}

// One question stands at a time, the next one starts where the last answer
// was, and a screen with no window asks nothing and says so.
func TestOneQuestionAtATimeStartingWhereTheLastEnded(t *testing.T) {
	test.NewTempApp(t)
	if On(i18n.English, nil).Pick(Ask{}, func(string, error) { t.Error("a chooser with no window answered") }) {
		t.Error("a chooser with no window said it asked")
	}

	chooser, shown := standIn(i18n.English)
	folder := t.TempDir()
	var first heard
	if !chooser.Pick(Ask{Kind: File}, first.answer) {
		t.Fatal("the first question was not asked")
	}
	if chooser.Pick(Ask{Kind: File}, func(string, error) { t.Error("a second question was answered") }) {
		t.Error("a second question was asked while the first was open")
	}
	shown.answered(filepath.Join(folder, "people.csv"), nil)
	if first.times != 1 || first.path != filepath.Join(folder, "people.csv") {
		t.Fatalf("the first question heard %d answer(s), the last %q", first.times, first.path)
	}

	var second heard
	if !chooser.Pick(Ask{Kind: Folder}, second.answer) {
		t.Fatal("a question after an answer was not asked")
	}
	if shown.ask.In != folder {
		t.Errorf("the next question starts in %q, want the folder of the last answer %q", shown.ask.In, folder)
	}
	// A folder chosen is the folder kept, not the one it stands in.
	shown.answered(folder, nil)
	if !chooser.Pick(Ask{Kind: File, In: "relative/out"}, second.answer) || shown.ask.In != folder {
		t.Errorf("a question naming a relative folder starts in %q, want %q", shown.ask.In, folder)
	}
	// A person who changed their mind leaves the kept folder as it was.
	shown.answered("", nil)
	if got := lastFolder(); got != folder {
		t.Errorf("a question nobody answered moved the kept folder to %q", got)
	}
}

// The folder kept is the one Forget on About removes.
func TestTheFolderKeptIsTheOneForgetRemoves(t *testing.T) {
	app := test.NewTempApp(t)
	folder := t.TempDir()
	remember(Folder, folder)
	if got := app.Preferences().String(kept.FolderKey); got != folder {
		t.Fatalf("kept %q, want %q", got, folder)
	}
	kept.New(app.Preferences(), "").Forget()
	if got := lastFolder(); got != "" {
		t.Errorf("after Forget the chooser would start in %q", got)
	}
}

// What is at a path a file would be written to.
func TestLookSaysWhatIsAtThePath(t *testing.T) {
	folder := t.TempDir()
	there := filepath.Join(folder, "there.yaml")
	if err := os.WriteFile(there, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		path string
		want found
	}{
		{filepath.Join(folder, "new.yaml"), free},
		{there, isThere},
		{folder, isFolder},
		{filepath.Join(folder, "missing", "new.yaml"), noFolder},
		{filepath.Join(there, "new.yaml"), noFolder},
	} {
		if got := look(c.path); got != c.want {
			t.Errorf("look(%q) = %d, want %d", c.path, got, c.want)
		}
	}
}

// The dialog a file to write is chosen in where the system has none: what it
// answers with for every kind of path, and that it never answers twice.
func TestTheSaveDialogOfTheFallbackAnswersWithAPathItMayWrite(t *testing.T) {
	text := i18n.English
	folder := t.TempDir()
	there := filepath.Join(folder, "there.yaml")
	if err := os.WriteFile(there, []byte("kept"), 0o600); err != nil {
		t.Fatal(err)
	}
	var answer heard
	s := &saver{text: text, ask: Ask{Kind: NewFile}, answered: answer.answer, read: background.ReadHere}

	press := func(typed string) {
		t.Helper()
		s.show(typed, "")
		s.where.SetText(typed)
		s.shown.Answer(1)
	}
	says := func(t *testing.T, want string) {
		t.Helper()
		if !strings.Contains(s.shown.Says(), want) {
			t.Errorf("the dialog says %q, want it to say %q", s.shown.Says(), want)
		}
		if answer.times != 0 {
			t.Errorf("the dialog answered %q while it should still be asking", answer.path)
		}
	}

	press("relative.yaml")
	says(t, text.T(i18n.PickSaveNotWhole))
	if !s.where.Invalid() || s.where.Text != "relative.yaml" {
		t.Errorf("the field is shown again holding %q, marked: %v", s.where.Text, s.where.Invalid())
	}
	press("   ")
	says(t, text.T(i18n.PickSaveNotWhole))
	press(folder)
	says(t, folder+" "+text.T(i18n.PickSaveIsFolder))
	press(filepath.Join(folder, "missing", "new.yaml"))
	says(t, filepath.Join(folder, "missing")+" "+text.T(i18n.PickSaveNoFolder))

	// A file that is there is asked about, Cancel goes back to the path, and
	// nothing on the disk changes on the way.
	press(there)
	says(t, "there.yaml "+text.T(i18n.PickReplaceSays))
	s.shown.Answer(0)
	if s.where == nil || s.where.Text != there || s.shown.Says() != text.T(i18n.PickSaveWhere) {
		t.Errorf("Cancel on the question went to %q holding %q", s.shown.Says(), s.where.Text)
	}
	if held, _ := os.ReadFile(there); string(held) != "kept" {
		t.Errorf("asking about the file changed it to %q", held)
	}
	press(there)
	s.shown.Answer(1)
	if answer.times != 1 || answer.path != there {
		t.Fatalf("Replace answered %d time(s) with %q, want once with %q", answer.times, answer.path, there)
	}

	answer = heard{}
	press(filepath.Join(folder, "new.yaml"))
	if answer.times != 1 || answer.path != filepath.Join(folder, "new.yaml") {
		t.Errorf("a free path answered %d time(s) with %q", answer.times, answer.path)
	}
	answer = heard{}
	s.show(there, "")
	s.shown.Answer(0)
	if answer.times != 1 || answer.path != "" || answer.err != nil {
		t.Errorf("Cancel answered %d time(s) with %q and %v, want nothing once", answer.times, answer.path, answer.err)
	}
}

// The path a file to write starts as.
func TestTheOfferedPathIsTheNameInTheFolderToStartIn(t *testing.T) {
	folder := t.TempDir()
	if got := offered(Ask{In: folder, Name: "a.yaml"}); got != filepath.Join(folder, "a.yaml") {
		t.Errorf("offered %q", got)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home folder on this machine")
	}
	if got := offered(Ask{Name: "a.yaml"}); got != filepath.Join(home, "a.yaml") {
		t.Errorf("with no folder to start in, offered %q, want it in %q", got, home)
	}
}
