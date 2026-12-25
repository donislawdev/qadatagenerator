package recipeview_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/outward"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/gui/recipeview"
	"github.com/donislawdev/qadatagenerator/internal/gui/screens"
	"github.com/donislawdev/qadatagenerator/internal/produce"
)

// shelf is a file manager that remembers which folders it was asked to show.
type shelf struct{ shown []string }

func (s *shelf) ShowFolder(path string) error {
	s.shown = append(s.shown, path)
	return nil
}

// HasFolder asks the disk, the way the file manager of the window does.
func (s *shelf) HasFolder(path string) bool {
	held, err := os.Stat(path)
	return err == nil && held.IsDir()
}

// FilesThere asks the writer of files, the way the file manager of the window
// does.
func (s *shelf) FilesThere(dir string, names []string) []string { return store.FilesThere(dir, names) }

// folderButtonOn is the Open folder button a person can see on the screen, or
// nothing when there is none.
//
// It is looked for in the laid out window rather than taken from the screen,
// so that what is pressed is the button that is drawn.
func folderButtonOn(t *testing.T, view *recipeview.View) *parts.Button {
	t.Helper()
	window := test.NewWindow(view.Content())
	t.Cleanup(window.Close)
	window.Resize(fyne.NewSize(1120, 780))
	for _, object := range test.LaidOutObjects(window.Canvas().Content()) {
		if button, ok := object.(*parts.Button); ok && button.Visible() &&
			button.Text == i18n.English.T(i18n.FolderOpen) {
			return button
		}
	}
	return nil
}

// The folder of a run opens from the card once the run has written, and once
// it has failed at the disk, which is where every reason it gives sends a
// person (DEC-336).
//
// The second run is the one the owner named: the files of the first are
// already there and replacing is off, so the run is refused for a file that
// exists, and the button stands under the sentence saying so.
func TestTheFolderOfARunOpensFromTheCardAfterItWroteAndAfterItFailed(t *testing.T) {
	dir := t.TempDir()
	manager := &shelf{}
	view := recipeview.New(i18n.English, real(t), recipeview.Writer(),
		background.Work{Read: background.ReadHere, Produce: produceHere},
		outward.NewFolders(i18n.English, manager, background.ReadHere, nil), nil)
	view.SetRecipe(screens.RelatedRecipe)
	view.SetOut(dir)

	// The canary: before any run there is no button, so a finder that answers
	// a button whatever is drawn cannot pass the checks below.
	if folderButtonOn(t, view) != nil {
		t.Fatal("the screen offers to open a folder before anything was written")
	}

	view.Start()
	if _, failed, _ := view.Written(); failed != nil {
		t.Fatalf("the first run failed: %v", failed)
	}
	pressedFolder(t, view, manager, dir)

	view.Start()
	_, failed, _ := view.Written()
	if failed == nil || !strings.Contains(failed.Error(), "already exists") {
		t.Fatalf("a second run into the same folder ended with %v, want a refusal for a file that exists", failed)
	}
	pressedFolder(t, view, manager, dir)
	if len(manager.shown) != 2 {
		t.Errorf("two presses showed %d folders", len(manager.shown))
	}
}

// 🔴 A run that failed because its folder could not be made offers no folder
// to open, since a press could only say that the folder is not there, which the
// run has just said (UX-GUI-015). The folder is asked for under a file, which
// no system can make. The test above is the other half: a failure whose folder
// is there keeps the button.
func TestARunWhoseFolderCouldNotBeMadeOffersNoFolder(t *testing.T) {
	file := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(file, []byte("not a folder\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	view := recipeview.New(i18n.English, real(t), recipeview.Writer(),
		background.Work{Read: background.ReadHere, Produce: produceHere},
		outward.NewFolders(i18n.English, &shelf{}, background.ReadHere, nil), nil)
	view.SetRecipe(screens.RelatedRecipe)
	view.SetOut(filepath.Join(file, "data"))

	view.Start()
	if _, failed, _ := view.Written(); failed == nil {
		t.Fatal("a run into a folder under a file did not fail, so the rest proves nothing")
	}
	if folderButtonOn(t, view) != nil {
		t.Error("a run whose folder could not be made offers to open it")
	}
}

// 🔴 Before a run the screen says which of its files are already in the folder
// and names the box that allows replacing them, and a run refused for one names
// the same box rather than "allow replacing" (UX-GUI-014). The files are put
// there by a first run, which is how a person meets them.
func TestTheFilesAlreadyInTheFolderAreSaidBeforeTheRun(t *testing.T) {
	dir := t.TempDir()
	view := recipeview.New(i18n.English, real(t), recipeview.Writer(),
		background.Work{Read: background.ReadHere, Produce: produceHere},
		outward.NewFolders(i18n.English, &shelf{}, background.ReadHere, nil), nil)
	view.SetRecipe(screens.RelatedRecipe)
	view.SetOut(dir)
	box := i18n.English.T(i18n.RecipeReplace)
	stops := i18n.English.T(i18n.FolderThereStops) + " " + box + "."
	replaces := i18n.English.T(i18n.FolderThereReplaces) + " " + box + "."

	// The canary: an empty folder has nothing in the way, so a screen saying
	// the sentence whatever is there cannot pass what follows.
	if said := sentencesOn(t, view); strings.Contains(said, i18n.English.T(i18n.FolderThere)) {
		t.Fatalf("an empty folder is said to hold files already:\n%s", said)
	}
	view.Start()
	if _, failed, _ := view.Written(); failed != nil {
		t.Fatalf("the first run failed: %v", failed)
	}

	tick := replaceBoxOn(t, view)
	tick.SetChecked(true)
	if said := sentencesOn(t, view); !strings.Contains(said, replaces) {
		t.Errorf("with the box ticked the files there are not said to be replaced:\n%s", said)
	}
	tick.SetChecked(false)
	if said := sentencesOn(t, view); !strings.Contains(said, stops) {
		t.Errorf("without the box the files there are not said to stop the run:\n%s", said)
	}

	view.Start()
	said := sentencesOn(t, view)
	if strings.Contains(said, "allow replacing") || !strings.Contains(said, "or tick "+box+".") {
		t.Errorf("the run refused for a file there does not name the box:\n%s", said)
	}
}

// 🔴 A folder typed without its whole path goes inside the home folder the
// window hands in: the card names the whole path and says why, and the run
// writes there rather than into whatever directory the program was started in
// (UX-GUI-006). The canary is the same screen before the home folder is handed
// in, which takes the folder as typed, as a picture of the screen does, so a
// card that showed some whole path whatever it was told fails it.
func TestAFolderWithoutItsWholePathIsWrittenInsideTheHomeFolder(t *testing.T) {
	home := t.TempDir()
	whole := filepath.Join(home, "out")
	atHome := i18n.English.T(i18n.RecipeOutAtHome)
	view := recipeview.New(i18n.English, real(t), recipeview.Writer(),
		background.Work{Read: background.ReadHere, Produce: produceHere}, nowhere, nil)
	view.SetRecipe(screens.RelatedRecipe)
	view.SetOut("out")
	if said := sentencesOn(t, view); strings.Contains(said, whole) || strings.Contains(said, atHome) {
		t.Fatalf("with no home folder handed in the card already names one:\n%s", said)
	}

	view.CountFrom(home)
	said := sentencesOn(t, view)
	if !strings.Contains(said, " "+i18n.English.T(i18n.RecipeIn)+" "+whole) || !strings.Contains(said, atHome) {
		t.Errorf("the card does not name %s and say why:\n%s", whole, said)
	}
	view.Start()
	if _, failed, _ := view.Written(); failed != nil {
		t.Fatalf("the run failed: %v", failed)
	}
	noteIn(t, whole)
}

// sentencesOn is every sentence on the screen whole, however it wraps.
func sentencesOn(t *testing.T, view *recipeview.View) string {
	t.Helper()
	window := test.NewWindow(view.Content())
	t.Cleanup(window.Close)
	window.Resize(fyne.NewSize(1120, 780))
	var said []string
	for _, object := range test.LaidOutObjects(window.Canvas().Content()) {
		if label, ok := object.(*widget.Label); ok && label.Visible() {
			said = append(said, label.Text)
		}
	}
	return strings.Join(said, "\n")
}

// replaceBoxOn is the box that allows replacing, as a person finds it.
func replaceBoxOn(t *testing.T, view *recipeview.View) *parts.Check {
	t.Helper()
	for _, object := range test.LaidOutObjects(view.Content()) {
		if box, ok := object.(*parts.Check); ok && box.Text == i18n.English.T(i18n.RecipeReplace) {
			return box
		}
	}
	t.Fatal("the screen has no box that allows replacing")
	return nil
}

// pressedFolder presses the button on the screen and asks that the folder the
// run wrote into is the one the file manager was handed last.
func pressedFolder(t *testing.T, view *recipeview.View, manager *shelf, dir string) {
	t.Helper()
	button := folderButtonOn(t, view)
	if button == nil {
		t.Fatal("the card offers no way to open the folder of the run")
	}
	test.Tap(button)
	if len(manager.shown) == 0 || manager.shown[len(manager.shown)-1] != dir {
		t.Errorf("the file manager was handed %q, want %q last", manager.shown, dir)
	}
}

// A run somebody stopped wrote nothing, and the card says so without offering
// a folder to look in.
func TestARunSomebodyStoppedOffersNoFolder(t *testing.T) {
	stopped := func([]byte, produce.Settings, requests.Wanted, generate.Halt) (produce.Written, error) {
		return produce.Written{}, background.ErrStopped
	}
	view := recipeview.New(i18n.English, real(t), stopped,
		background.Work{Read: background.ReadHere, Produce: produceHere}, nowhere, nil)
	view.SetRecipe(screens.RelatedRecipe)
	view.SetOut(t.TempDir())
	view.Start()
	if _, failed, ran := view.Written(); !ran || !errors.Is(failed, background.ErrStopped) {
		t.Fatalf("the run did not end as stopped: ran %v, %v", ran, failed)
	}
	if folderButtonOn(t, view) != nil {
		t.Error("a run that wrote nothing offers a folder to look in")
	}
}
