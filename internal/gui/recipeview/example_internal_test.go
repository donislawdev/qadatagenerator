package recipeview

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/donislawdev/qadatagenerator/internal/adapter/catalogyaml"
	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
)

// These are inside the package because they press the buttons rather than
// calling what a button calls. What a person does is tap one, and a guard that
// reaches past the control would go on passing the day the control stopped
// being wired to anything.

// exampleScreen is the empty screen in a window, with the check the window is
// really given.
func exampleScreen(t *testing.T) (*View, fyne.Window) {
	t.Helper()
	described, err := catalogyaml.Load()
	if err != nil {
		t.Fatalf("this build cannot read its own catalog of damage: %v", err)
	}
	view := New(i18n.English, Checker(described), nil,
		background.Work{Read: background.ReadHere}, folderless, nil)
	window := test.NewWindow(view.Content())
	t.Cleanup(window.Close)
	window.Resize(fyne.NewSize(900, 700))
	return view, window
}

// 🔴 Every example this screen offers has to leave a recipe that runs. An
// example drawing a list of problems in text nobody wrote is worse than no
// example at all, and nothing else would notice: a recipe is text, and text
// compiles whatever is in it.
//
// The check is the one the window is really given, so this asks the same
// question the screen asks while a person types.
func TestEveryExampleThisScreenOffersIsARecipeThatRuns(t *testing.T) {
	offered, _ := exampleScreen(t)
	if len(offered.examples) == 0 {
		t.Fatal("the empty screen offers no example to start from")
	}
	for at, each := range offered.examples {
		t.Run(each.name, func(t *testing.T) {
			view, window := exampleScreen(t)
			test.Tap(view.examples[at].button)

			if !view.verdict.checked {
				t.Fatal("pressing the button judged nothing, so the example never reached the field")
			}
			if view.editor.Text != each.recipe {
				t.Fatalf("the button named %s put another recipe in the field", each.name)
			}
			if problems := view.verdict.answer.Report.Problems; len(problems) > 0 {
				t.Fatalf("the example has %d problems in it: %v", len(problems), problems)
			}
			if view.verdict.answer.Refused != nil {
				t.Fatalf("the example reads correctly and cannot be run: %v", view.verdict.answer.Refused)
			}
			// The count of a real run rather than the tables, because the tables
			// are the readable view of the comma separated form only, and an
			// example writing JSON has none however many rows it makes.
			if view.verdict.answer.Sample.Total == 0 {
				t.Fatal("the example produces no rows, so the screen under it is an empty preview")
			}
			if each.summary == "" {
				t.Error("the example opens with no sentence saying what it makes, so its row says nothing")
			}
			// 🔴 The keyboard goes into the field, because the button it was on
			// has left the screen. Without this a person who got here by keyboard
			// is standing on nothing, and the next Tab starts the walk again from
			// the top.
			if focused := window.Canvas().Focused(); focused != view.editor {
				t.Errorf("after the example arrived the keyboard is on %T rather than in the field",
					focused)
			}
		})
	}
}

// The screen offers every recipe at the top of the examples folder and nothing
// else, so an example added to the folder is offered without anybody
// remembering to add it here.
func TestTheExamplesOfferedAreTheRecipesOfTheExamplesFolder(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join("..", "..", "..", "examples"))
	if err != nil {
		t.Fatalf("the examples folder could not be read: %v", err)
	}
	var inFolder []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".yaml") {
			inFolder = append(inFolder, entry.Name())
		}
	}
	view, _ := exampleScreen(t)
	var offered []string
	for _, each := range view.examples {
		offered = append(offered, each.name)
	}
	if !slices.Equal(offered, inFolder) {
		t.Errorf("the screen offers %v, and the folder holds %v", offered, inFolder)
	}
}

// The sentence beside an example is the first paragraph of the comment it
// opens with, joined into one line, and nothing for a recipe with no comment.
func TestTheSentenceOfAnExampleIsTheFirstParagraphOfItsComment(t *testing.T) {
	for _, each := range []struct{ recipe, want string }{
		{"# One line.\n#\n# More.\nversion: \"0.1\"\n", "One line."},
		{"# Two\r\n# lines.\r\nversion: \"0.1\"\r\n", "Two lines."},
		{"version: \"0.1\"\n# late\n", ""},
		{"", ""},
	} {
		if got := summaryOf(each.recipe); got != each.want {
			t.Errorf("%q reads as %q, want %q", each.recipe, got, each.want)
		}
	}
}
