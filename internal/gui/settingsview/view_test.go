package settingsview

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/assistants"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/fynetheme"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/gui/pick"
)

// TestMain starts an application, because measuring a piece of text asks the
// running application how wide it is.
func TestMain(m *testing.M) {
	application := test.NewApp()
	application.Settings().SetTheme(fynetheme.Current())
	os.Exit(m.Run())
}

const program = "/opt/qa/qadg"

// chooser is a chooser that answers what a test put in it.
type chooser struct {
	path string
	err  error
}

func (c *chooser) Pick(_ pick.Ask, answered pick.Answer) bool {
	answered(c.path, c.err)
	return true
}

type heldClipboard struct{ content string }

func (h *heldClipboard) SetContent(text string) { h.content = text }

// room is a screen over a permission file of its own, never the one of whoever
// runs the tests.
type room struct {
	*View
	kept      assistants.Store
	choice    *chooser
	clipboard *heldClipboard
}

func open(t *testing.T, change func(*Computer)) *room {
	t.Helper()
	r := &room{kept: assistants.At(filepath.Join(t.TempDir(), "kept", "assistants.json")),
		choice: &chooser{}, clipboard: &heldClipboard{}}
	computer := Computer{
		Permission: func() (Permission, error) { return r.kept, nil },
		Program:    func() (string, error) { return program, nil },
	}
	if change != nil {
		change(&computer)
	}
	r.View = New(i18n.English, computer, background.ReadHere, r.choice, r.clipboard)
	r.Reload()
	return r
}

// allowed is what the file says, read apart from the screen.
func (r *room) allowed(t *testing.T) assistants.Settings {
	t.Helper()
	set, err := r.kept.Load()
	if err != nil {
		t.Fatal(err)
	}
	return set
}

// texts is every piece of text the screen shows. What is hidden is skipped,
// since nobody reads it.
func texts(object fyne.CanvasObject) []string {
	if object == nil || !object.Visible() {
		return nil
	}
	var inside []fyne.CanvasObject
	switch typed := object.(type) {
	case *widget.Label:
		return []string{typed.Text}
	case *canvas.Text:
		return []string{typed.Text}
	case *widget.RichText:
		return []string{typed.String()}
	case *parts.Button:
		return []string{typed.Text}
	case *parts.KeyScroll:
		inside = []fyne.CanvasObject{typed.Content}
	case *container.Scroll:
		inside = []fyne.CanvasObject{typed.Content}
	case *fyne.Container:
		inside = typed.Objects
	}
	var found []string
	for _, child := range inside {
		found = append(found, texts(child)...)
	}
	return found
}

func (r *room) says(words string) bool {
	return slices.ContainsFunc(texts(r.Content()), func(said string) bool { return strings.Contains(said, words) })
}

// removals are the buttons that close a folder, in the order of the list.
func removals(object fyne.CanvasObject) []*parts.Button {
	if button, ok := object.(*parts.Button); ok && button.Text == i18n.English.T(i18n.SettingsFolderRemove) {
		return []*parts.Button{button}
	}
	var found []*parts.Button
	if box, ok := object.(*fyne.Container); ok {
		for _, child := range box.Objects {
			found = append(found, removals(child)...)
		}
	}
	return found
}

// What a person ticks is what an assistant is held to, in the file both the
// server and the terminal read, and the boxes show what that file says.
func TestTheBoxesChangeWhatAssistantsMayDo(t *testing.T) {
	r := open(t, nil)
	steps := []struct {
		name  string
		press *parts.Check
		want  assistants.Settings
	}{
		{"reading allowed", r.reads, assistants.Settings{Read: true}},
		{"writing allowed as well", r.writes, assistants.Settings{Read: true, Act: true}},
		{"writing taken back", r.writes, assistants.Settings{Read: true}},
		{"everything taken back", r.reads, assistants.Settings{}},
		{"writing alone, which brings reading", r.writes, assistants.Settings{Read: true, Act: true}},
		{"reading taken back, which takes writing", r.reads, assistants.Settings{}},
	}
	for _, step := range steps {
		step.press.Tapped(nil)
		got := r.allowed(t)
		if got.Read != step.want.Read || got.Act != step.want.Act {
			t.Errorf("%s: the file says read %v and write %v", step.name, got.Read, got.Act)
		}
		if r.reads.Checked != step.want.Read || r.writes.Checked != step.want.Act {
			t.Errorf("%s: the boxes say read %v and write %v", step.name, r.reads.Checked, r.writes.Checked)
		}
	}
}

// A folder added on the screen is one the file lists, and one removed is gone
// from both.
func TestTheFoldersOnTheScreenAreTheOnesAssistantsMayUse(t *testing.T) {
	r := open(t, nil)
	if !r.says(i18n.English.T(i18n.SettingsFoldersNone)) {
		t.Error("with no folder the screen does not say what that means")
	}
	first, second := t.TempDir(), t.TempDir()
	for _, folder := range []string{first, second} {
		r.choice.path = folder
		r.add.OnTapped()
	}
	if got := r.allowed(t).Folders; !slices.Equal(got, []string{first, second}) {
		t.Fatalf("the file lists %v", got)
	}
	if !r.says(first) || !r.says(second) || r.says(i18n.English.T(i18n.SettingsFoldersNone)) {
		t.Errorf("the screen does not list the folders that are open: %q", texts(r.Content()))
	}

	remove := removals(r.folders)
	if len(remove) != 2 {
		t.Fatalf("two folders and %d buttons to remove them", len(remove))
	}
	remove[0].OnTapped()
	if got := r.allowed(t).Folders; !slices.Equal(got, []string{second}) || r.says(first) {
		t.Errorf("after the first was removed the file lists %v", got)
	}
}

// Changing one's mind in the chooser changes nothing, and a chooser that did not
// open says so.
func TestAChooserThatAnswersNothingOpensNothing(t *testing.T) {
	r := open(t, nil)
	r.add.OnTapped()
	if got := r.allowed(t).Folders; len(got) != 0 {
		t.Errorf("no folder was chosen and %v is open", got)
	}
	r.choice.err = errors.New("the chooser did not open")
	r.add.OnTapped()
	if !r.says("The chooser did not open.") {
		t.Errorf("a chooser that failed is silent: %q", texts(r.Content()))
	}
}

// A folder that may not be opened is refused where it was asked for, with what
// to do instead, and nothing is opened.
func TestAFolderThatMayNotBeOpenedSaysWhy(t *testing.T) {
	r := open(t, nil)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("this account has no home folder")
	}
	r.choice.path = home
	r.add.OnTapped()
	if got := r.allowed(t).Folders; len(got) != 0 {
		t.Fatalf("the whole home folder was opened to assistants: %v", got)
	}
	if !slices.ContainsFunc(texts(r.refusal), func(said string) bool { return strings.Contains(said, "whole home folder") }) {
		t.Errorf("the refusal does not say why: %q", texts(r.refusal))
	}
	r.choice.path = t.TempDir()
	r.add.OnTapped()
	if r.refusal.Visible() {
		t.Errorf("a folder was opened and the last refusal is still there: %q", texts(r.refusal))
	}
}

// The terminal changes the same file, so the screen shows what it finds each time
// it is opened. A screen that said off while an assistant can write would be
// worse than none.
func TestAPermissionChangedElsewhereIsShownWhenTheScreenIsOpened(t *testing.T) {
	r := open(t, nil)
	folder := t.TempDir()
	if _, err := r.kept.Change(func(assistants.Settings, error) (assistants.Settings, error) {
		return assistants.Settings{Read: true, Act: true, Folders: []string{folder}}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if r.writes.Checked {
		t.Fatal("the screen knew before it looked, so this measures nothing")
	}
	r.Reload()
	if !r.reads.Checked || !r.writes.Checked || !r.says(folder) {
		t.Errorf("the screen shows read %v, write %v and %q", r.reads.Checked, r.writes.Checked, texts(r.folders))
	}
}

// A file that cannot be used allows nothing, and the screen says so and lets the
// person give the permission again.
func TestAPermissionFileThatCannotBeUsedIsSaidAndCanBeGivenAgain(t *testing.T) {
	r := open(t, nil)
	r.writes.Tapped(nil)
	if err := os.WriteFile(r.kept.Path(), []byte(`{"schema":1,"read":"yes"`), 0o600); err != nil {
		t.Fatal(err)
	}
	r.Reload()
	if r.reads.Checked || r.writes.Checked || !r.says("so assistants are allowed nothing") {
		t.Errorf("the screen shows read %v, write %v and %q", r.reads.Checked, r.writes.Checked, texts(r.trouble))
	}
	r.reads.Tapped(nil)
	if got := r.allowed(t); !got.Read || got.Act || r.trouble.Visible() {
		t.Errorf("given again, the file says %+v and the screen still says %q", got, texts(r.trouble))
	}
}

// refusing is a permission that cannot be written, such as one on a full disk.
type refusing struct{ Permission }

func (refusing) Change(func(assistants.Settings, error) (assistants.Settings, error)) (assistants.Settings, error) {
	return assistants.Settings{}, errors.New("the permission was not changed")
}

// A press that did not take puts the box back. The box shows the file and not
// the finger.
func TestABoxGoesBackWhenThePermissionCouldNotBeWritten(t *testing.T) {
	r := open(t, func(c *Computer) {
		kept := c.Permission
		c.Permission = func() (Permission, error) {
			file, err := kept()
			return refusing{file}, err
		}
	})
	r.reads.Tapped(nil)
	if r.reads.Checked || !r.says("The permission was not changed.") {
		t.Errorf("the box says %v and the screen says %q", r.reads.Checked, texts(r.trouble))
	}
}

// Presses faster than the disk are carried out one at a time and in their order,
// so the file ends at the last one.
func TestFastPressesEndWithTheLastOne(t *testing.T) {
	var going []func()
	r := &room{kept: assistants.At(filepath.Join(t.TempDir(), "kept", "assistants.json")), choice: &chooser{}}
	r.View = New(i18n.English, Computer{
		Permission: func() (Permission, error) { return r.kept, nil },
		Program:    func() (string, error) { return program, nil },
	}, func(read func() func(), _ func(error) func()) {
		going = append(going, func() { read()() })
	}, r.choice, nil)
	answer := func() {
		one := going[0]
		going = going[1:]
		one()
	}
	r.Reload()
	if !r.reads.Disabled() || !r.says(i18n.English.T(i18n.SettingsReading)) {
		t.Error("before the first answer the screen lets a person press what it does not know")
	}
	answer()

	r.reads.Tapped(nil)
	r.writes.Tapped(nil)
	r.writes.Tapped(nil)
	if len(going) != 1 {
		t.Fatalf("%d changes are on the way at once", len(going))
	}
	answer()
	if !r.reads.Checked || r.writes.Checked {
		t.Errorf("the boxes moved while presses were waiting: read %v, write %v", r.reads.Checked, r.writes.Checked)
	}
	for len(going) > 0 {
		answer()
	}
	if got := r.allowed(t); !got.Read || got.Act || !r.reads.Checked || r.writes.Checked {
		t.Errorf("the last press took writing back, and the file says %+v", got)
	}
}

// A look that failed inside this program says so, and claims nothing about what
// is allowed.
func TestALookThatFailedClaimsNothing(t *testing.T) {
	view := New(i18n.English, Computer{}, func(_ func() func(), crashed func(error) func()) {
		crashed(errors.New("it came apart"))()
	}, &chooser{}, nil)
	view.Reload()
	said := texts(view.Content())
	if !slices.Contains(said, "It came apart.") || !slices.Contains(said, i18n.English.T(i18n.SettingsReading)) ||
		!view.reads.Disabled() {
		t.Errorf("the screen says %q", said)
	}
}

// Every app of the list shows the text the terminal prints for it, and the button
// copies exactly that text.
func TestEveryAppIsGivenTheTextOfTheCommandLine(t *testing.T) {
	windows := runtime.GOOS == "windows"
	r := open(t, func(c *Computer) { c.Windows = windows })
	if len(r.apps.Options) != len(assistants.Apps()) {
		t.Fatalf("the list has %d apps of %d", len(r.apps.Options), len(assistants.Apps()))
	}
	for _, app := range assistants.Apps() {
		r.Choose(app.ID)
		if !r.says(app.HowTo(i18n.English)) {
			t.Errorf("%s: the screen does not say what to do with the text", app.ID)
		}
		r.copied.OnTapped()
		if want := app.Setup(program, windows); r.clipboard.content != want {
			t.Errorf("%s: copied %q, want %q", app.ID, r.clipboard.content, want)
		}
		for _, line := range strings.Split(app.Setup(program, windows), "\n") {
			if !r.says(line) {
				t.Errorf("%s: the screen does not show %q", app.ID, line)
			}
		}
	}
}

// With no command line to start there is no text, only the reason.
func TestAWindowWithoutTheCommandLineGivesNoText(t *testing.T) {
	r := open(t, func(c *Computer) {
		c.Program = func() (string, error) { return assistants.Beside(filepath.Join(t.TempDir(), "qadg-gui"), false) }
	})
	if !r.says("The program an assistant app starts, qadg, is not in") || r.says(i18n.English.T(i18n.SettingsCopy)) || r.says("mcpServers") {
		t.Errorf("the screen says %q", texts(r.setup))
	}
}

// An account with no home folder has nowhere to keep the permission. The screen
// says so rather than showing boxes that do nothing.
func TestAnAccountWithNoHomeIsSaid(t *testing.T) {
	r := open(t, func(c *Computer) {
		c.Permission = func() (Permission, error) { return nil, errors.New("this account has no home folder") }
	})
	r.reads.Tapped(nil)
	if r.reads.Checked || !r.says("This account has no home folder.") || r.kept.Path() != "" && r.says(r.kept.Path()) {
		t.Errorf("the box says %v and the screen says %q", r.reads.Checked, texts(r.Content()))
	}
}
