package manifestview

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/verifyreport"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/gui/pick"
)

// chooses is a chooser that answers with one path, or with one failure, and
// remembers what it was asked. before runs while it is open, which is what
// somebody does to a window its chooser does not hold still.
type chooses struct {
	path   string
	err    error
	before func()
	asked  []pick.Ask
}

func (c *chooses) Pick(ask pick.Ask, answered pick.Answer) bool {
	c.asked = append(c.asked, ask)
	if c.before != nil {
		c.before()
	}
	answered(c.path, c.err)
	return true
}

// saving is a view comparing three entries with a response that answers for
// some of them, whose chooser and disk are the test's.
func saving(t *testing.T, chooser *chooses, disk func(string, []byte) error) *View {
	t.Helper()
	view, window := threeEntries(t)
	t.Cleanup(window.Close)
	view.picker, view.files.Save = chooser, disk
	view.Compare(partlyAnswered(), "")
	return view
}

// The button beside the response writes what qadg verify writes, in the form
// the name asks for, and says that it did.
func TestTheResultOfAComparisonIsSavedInTheFormItsNameAsksFor(t *testing.T) {
	for path, form := range map[string]string{
		"verify.xml": "<testsuites", "verify.JSON": `"passed"`, "verify": "<testsuites",
	} {
		chooser := &chooses{path: path}
		var at string
		var held []byte
		view := saving(t, chooser, func(path string, contents []byte) error {
			at, held = path, contents
			return nil
		})
		if !standsIn(view.commandBar.OnScreen(), view.save) || !view.save.Visible() {
			t.Fatal("with a response compared the band at the foot offers no way to save the result")
		}
		view.save.Tapped(&fyne.PointEvent{})
		if at != path || !strings.Contains(string(held), form) {
			t.Errorf("%s was written as %q at %q", path, held, at)
		}
		if !view.save.Confirming() || view.asking.Open() != nil {
			t.Errorf("after saving %s the button says it did: %v", path, view.save.Confirming())
		}
		if len(chooser.asked) != 1 || chooser.asked[0].Kind != pick.NewFile || chooser.asked[0].Name != resultName {
			t.Errorf("the chooser was asked %+v", chooser.asked)
		}
	}
}

// A manifest on its own has no result, so the button is not there until a
// response is compared, and goes when another manifest is opened.
func TestThereIsNothingToSaveUntilAResponseIsCompared(t *testing.T) {
	view, window := threeEntries(t)
	defer window.Close()
	alone := view.save.Visible()
	view.Compare(partlyAnswered(), "")
	compared := view.save.Visible()
	view.Open(view.promised, "")
	if again := view.save.Visible(); alone || !compared || again {
		t.Errorf("the button stands with a manifest alone: %v, with a response: %v, with another manifest: %v",
			alone, compared, again)
	}
}

// 🔴 What is saved is the comparison that was on the screen when the button was
// pressed, whatever was opened while the chooser stood open.
func TestTheResultSavedIsTheOneThatWasOnTheScreen(t *testing.T) {
	chooser := &chooses{path: "verify.xml"}
	var held []byte
	view := saving(t, chooser, func(_ string, contents []byte) error {
		held = contents
		return nil
	})
	want, err := verifyreport.JUnit(view.promised, view.screen.report)
	if err != nil {
		t.Fatal(err)
	}
	chooser.before = func() {
		view.Compare(response.Record{Rows: []response.Row{{Number: 1, Verdict: response.Accepted}}}, "")
	}
	view.save.Tapped(&fyne.PointEvent{})
	if !bytes.Equal(held, want) {
		t.Errorf("the file holds the comparison opened behind the chooser:\n%s", held)
	}
	if other, _ := verifyreport.JUnit(view.promised, view.screen.report); bytes.Equal(other, want) {
		t.Error("the two comparisons write the same report, so this test cannot tell them apart")
	}
}

// 🔴 A save that did not happen is said, and neither of the files being compared
// is ever written over, though the chooser was told to replace it.
func TestAResultThatWasNotSavedSaysWhy(t *testing.T) {
	folder := t.TempDir()
	manifestAt, responseAt := filepath.Join(folder, "manifest.json"), filepath.Join(folder, "answers.json")
	for _, path := range []string{manifestAt, responseAt} {
		if err := os.WriteFile(path, []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	full := errors.New("there is no room on the disk")
	for _, given := range []struct {
		what    string
		chooser chooses
		writes  int
		says    string
	}{
		{"a full disk", chooses{path: "verify.xml"}, 1, "no room on the disk"},
		{"a chooser the system could not show", chooses{err: errors.New("no portal")}, 0, "no portal"},
		{"the manifest", chooses{path: manifestAt}, 0, i18n.English.T(i18n.ManifestSaveOver)},
		{"the response", chooses{path: filepath.Join(folder, ".", "answers.json")}, 0, i18n.English.T(i18n.ManifestSaveOver)},
		{"nothing chosen", chooses{}, 0, ""},
	} {
		wrote := 0
		view := saving(t, &given.chooser, func(string, []byte) error { wrote++; return full })
		view.manifestPath, view.responsePath = manifestAt, responseAt
		view.save.Tapped(&fyne.PointEvent{})

		question := view.asking.Open()
		if wrote != given.writes || view.save.Confirming() || (question == nil) != (given.says == "") {
			t.Errorf("%s: wrote %d times, says it saved: %v, says why not: %v", given.what, wrote, view.save.Confirming(), question != nil)
			continue
		}
		if question != nil && !strings.Contains(question.Says(), given.says) {
			t.Errorf("%s: says %q, want %q", given.what, question.Says(), given.says)
		}
	}
}
