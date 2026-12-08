package recipeview

import (
	"fmt"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/donislawdev/qadatagenerator/internal/adapter/catalogyaml"
	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
)

// lookedAt is a clock the test turns by hand: the screen hands it the look it
// wants made again and again, and the test makes it when it chooses.
type lookedAt struct {
	look    func()
	stopped int
}

func (c *lookedAt) every(look func()) func() {
	c.look = look
	return func() { c.stopped++ }
}

// wordsOn is every piece of text a person could read on the screen.
func wordsOn(t *testing.T, view *View) string {
	t.Helper()
	window := test.NewWindow(view.Content())
	t.Cleanup(window.Close)
	window.Resize(fyne.NewSize(1120, 780))
	var said []string
	for _, object := range test.LaidOutObjects(window.Canvas().Content()) {
		switch typed := object.(type) {
		case *canvas.Text:
			said = append(said, typed.Text)
		case *widget.Label:
			said = append(said, typed.Text)
		}
	}
	return strings.Join(said, "\n")
}

// 🔴 A run of a recipe says how many records it has written so far of how many
// the recipe makes (UX-GUI-005), and the count ends at the number the result
// then reports, because both come from the same plan.
func TestARunInFlightOfARecipeCountsTheRecordsItWrote(t *testing.T) {
	described, err := catalogyaml.Load()
	if err != nil {
		t.Fatalf("the catalog inside this binary could not be read: %v", err)
	}
	runs, clock := &heldRun{}, &lookedAt{}
	view := New(i18n.English, Checker(described), Writer(), background.Work{
		Read: background.ReadHere, Produce: runs.produce, Every: clock.every,
	}, folderless, nil)
	view.Content()
	view.SetRecipe(cleanEnough)
	view.SetOut(t.TempDir())
	label := i18n.English.T(i18n.RunWritten)
	says := func(written int) string {
		return fmt.Sprintf(i18n.English.T(i18n.RunWrittenCount), written, 3)
	}

	view.Start()
	if words := wordsOn(t, view); !strings.Contains(words, label) || !strings.Contains(words, says(0)) {
		t.Fatalf("a run that has just started does not say %q beside %q", says(0), label)
	}

	written, failed := runs.work()
	clock.look()
	if !strings.Contains(wordsOn(t, view), says(3)) {
		t.Errorf("a run that wrote the three records of the recipe does not say %q", says(3))
	}

	runs.done(written, failed)
	if failed != nil || written.Rows != 3 {
		t.Fatalf("the run of three records ended with %d rows and %v", written.Rows, failed)
	}
	if clock.stopped == 0 {
		t.Error("the screen kept looking at a run that had ended")
	}
	if strings.Contains(wordsOn(t, view), label) {
		t.Error("the count of a run stayed on the screen after the run ended")
	}
}
