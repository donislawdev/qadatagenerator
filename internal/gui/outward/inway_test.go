package outward

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
)

const box = "Replace files already there"

// What is already in the folder comes back from off the thread that draws and
// is drawn once, and a look at the same place asks again without drawing again
// when nothing changed, so asking at every look never loops (UX-GUI-014).
func TestWhatIsInTheWayIsAnsweredLaterAndDrawnOnce(t *testing.T) {
	var answers []func()
	later := func(read func() func(), _ func(error) func()) { answers = append(answers, read()) }
	manager := &shelf{holds: []string{"customer.csv"}}
	way := NewFolders(i18n.English, manager, later, nil).InTheWay()
	names := []string{"customer.csv", "run-note.json"}
	drawn := 0
	draw := func() { drawn++ }

	if found := way.Look("out", names, draw); found != nil {
		t.Fatalf("a place nobody has answered about yet holds %q", found)
	}
	answers[0]()
	if drawn != 1 {
		t.Fatalf("the answer was drawn %d times rather than once", drawn)
	}
	if found := way.Look("out", names, draw); !slices.Equal(found, []string{"customer.csv"}) {
		t.Errorf("the look after the answer found %q", found)
	}
	answers[1]()
	if drawn != 1 {
		t.Error("an answer the same as the last drew the screen again, which asks again for ever")
	}

	// The person deletes the file in a file manager: the next look finds out.
	manager.holds = nil
	way.Look("out", names, draw)
	answers[2]()
	if drawn != 2 || way.Look("out", names, draw) != nil {
		t.Errorf("a file deleted since the last look is still said to be there, drawn %d times", drawn)
	}
}

// An answer about a folder somebody has since typed past is dropped, and the
// new folder says nothing until its own answer arrives.
func TestAnAnswerAboutAnotherFolderIsDropped(t *testing.T) {
	var answers []func()
	later := func(read func() func(), _ func(error) func()) { answers = append(answers, read()) }
	way := NewFolders(i18n.English, &shelf{holds: []string{"customer.csv"}}, later, nil).InTheWay()
	names := []string{"customer.csv"}
	drawn := 0

	way.Look("ou", names, func() { drawn++ })
	way.Look("out", names, func() { drawn++ })
	// By index, because answering the question in flight asks the one that
	// waited, which adds an answer to the list.
	for at := 0; at < len(answers); at++ {
		answers[at]()
	}
	if found := way.Look("out", names, func() {}); !slices.Equal(found, names) || drawn != 1 {
		t.Errorf("the folder typed last found %q and was drawn %d times", found, drawn)
	}
	if found := way.Look("", names, func() {}); found != nil {
		t.Errorf("no folder at all holds %q", found)
	}
}

// The sentence names the box by the label the screen hands in, and says what
// a run does with it ticked and without.
func TestWhatIsInTheWayIsSaidWithTheBoxThatAllowsReplacing(t *testing.T) {
	way := NewFolders(i18n.English, Nowhere{}, background.ReadHere, nil).InTheWay()
	found := []string{"customer.csv", "expectation-manifest.json"}

	stops := way.Said(found, false, box)
	replaces := way.Said(found, true, box)
	for _, said := range []string{stops, replaces} {
		if !strings.Contains(said, "customer.csv and expectation-manifest.json") || !strings.Contains(said, box) {
			t.Errorf("the sentence does not name the files and the box: %q", said)
		}
	}
	if !strings.Contains(stops, i18n.English.T(i18n.FolderThereStops)) ||
		!strings.Contains(replaces, i18n.English.T(i18n.FolderThereReplaces)) {
		t.Errorf("the two settings are said the same way:\n%s\n%s", stops, replaces)
	}
}

// A run refused for a file already there ends with the box of the screen, not
// with words naming no control of the window, and any other failure is said
// the way every surface says it.
func TestARunRefusedForAFileThereNamesTheBox(t *testing.T) {
	way := NewFolders(i18n.English, Nowhere{}, background.ReadHere, nil).InTheWay()
	dir := t.TempDir()
	set := store.New(dir, false)
	first, err := set.Create("customer.csv")
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	if err := set.Commit(); err != nil {
		t.Fatal(err)
	}
	_, refused := store.New(dir, false).Create("customer.csv")
	if !errors.Is(refused, store.ErrTaken) {
		t.Fatalf("a second run into the same folder was not refused for the file there: %v", refused)
	}

	said := way.Failure(refused, box)
	if !strings.HasSuffix(said, box+".") || strings.Contains(said, "allow replacing") {
		t.Errorf("the refusal does not end with the box of the window: %q", said)
	}
	if !strings.HasPrefix(said, refused.Error()) {
		t.Errorf("the refusal lost what it said about the file: %q", said)
	}
	other := fault.New(fault.IO, "cannot make the output directory out").DoInstead("check the path")
	if got := way.Failure(other, box); got != fault.Says(other) {
		t.Errorf("another failure is said as %q rather than %q", got, fault.Says(other))
	}
}
