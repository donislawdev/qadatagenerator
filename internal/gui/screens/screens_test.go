package screens

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/catalogue"
	"github.com/donislawdev/qadatagenerator/internal/gui/fynetheme"
)

var update = flag.Bool("update", false, "rewrite the stored widget trees")

// The size every stored tree was taken at.
//
// It is pinned rather than taken from the palette's starting size, because a
// change to how big the window opens is a change somebody makes on purpose and
// should not silently rewrite what every screen is compared against.
var size = fyne.NewSize(1342, 900)

func TestMain(m *testing.M) {
	application := test.NewApp()
	// 🔴 The test driver ships a deliberately garish theme so colour changes
	// stand out. Storing trees drawn with it would make every colour in them a
	// statement about the toolkit's test theme rather than about this product.
	application.Settings().SetTheme(fynetheme.Current())
	os.Exit(m.Run())
}

// Every state of every screen still draws what it drew before.
//
// 🔴 The stored file is the widget tree rather than a picture, and that is the
// whole design. A picture says that something changed and leaves a person with
// two images to compare. A tree says WHAT changed, in words, in an ordinary
// diff: a size, a position, a colour name, a piece of text. It also separates
// two failures that look identical in a log, because a different tree means the
// screen was BUILT differently and the same tree with different pixels means the
// same screen was DRAWN differently.
//
// 🔴 The price, written down before anybody discovers it the hard way: this
// guard freezes the appearance that exists, including the parts nobody likes.
// Every deliberate change to a screen turns it red, and that is it working.
// Regenerating with -update is part of making the change, not a way around the
// guard - but the diff has to be read, because the diff is the review.
//
// What it cannot see, all three measured here on 2026-08-18 rather than assumed:
//
//   - Whether the screen looks good. Nothing answers that but a person.
//   - Whether two colour names in the tree stand for one colour on the screen.
//     The tree names a colour rather than carrying its value, so that question
//     goes to the theme, and there is a guard next door that asks it.
//   - 🔴 Whether text is underlined or struck through. The tree records bold,
//     italic and monospace and nothing else, so the mark this window puts on the
//     cell the keyboard stands on is HALF invisible to this guard. The other
//     half is held by the guard that renders and counts pixels, and that is why
//     that one exists rather than being replaced by this file.
//   - 🔴 On macOS, whether a panel has grown past what it can show. Measured
//     there on 2026-09-05, the first time these trees ran on that system:
//     twenty three states out of thirty nine differed and every one of them
//     differed in the same thing, a scroll bar the toolkit draws on Windows and
//     Linux and does not draw there. The bar is dropped from both sides of the
//     comparison on that system alone, so the other two keep the whole tree and
//     with it the size of the bar, which is the only thing here that says a
//     panel started overflowing.
func TestEveryScreenStillDrawsWhatItDrewBefore(t *testing.T) {
	trees, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatal(err)
	}
	data := sampleWithSource(t)
	for _, state := range All() {
		t.Run(state.Name, func(t *testing.T) {
			drawn := render(t, data, state)
			// Another system joins that path with another sign, and the tree would
			// match only where it was written.
			if strings.Contains(drawn, sampleFolder+string(filepath.Separator)) {
				t.Errorf("%s shows a path below %s, which no two systems write alike", state.Name, sampleFolder)
			}
			stored := filepath.Join(trees, state.Name+".xml")
			if *update {
				// 🔴 Refused rather than allowed to write a weaker tree. A file
				// written where no scroll bar is drawn has none in it, and it
				// would then match everywhere, quietly taking the overflow out
				// of every state for the two systems that can still see it.
				if runtime.GOOS == "darwin" {
					t.Fatal("stored trees cannot be written on macOS, because the toolkit draws no " +
						"scroll bar there and the file would lose one for every system. Write them on " +
						"Windows or Linux")
				}
				if err := os.MkdirAll(trees, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(stored, []byte(drawn), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(stored)
			if err != nil {
				t.Fatalf("no stored tree for this state: %v.\nRun the test with -update to write one, "+
					"then read what it wrote before committing it", err)
			}
			here, before := asComparedHere(drawn), asComparedHere(string(want))
			if here != before {
				t.Errorf("%s draws differently than it did.\n%s\nIf the change was meant, run this test "+
					"with -update and READ the diff, because the diff is the review.\nIf it was not, the "+
					"cause is in the screen rather than in this file",
					state.Name, firstDifference(here, before))
			}
		})
	}
}

// firstDifference names the line the two trees stop agreeing on.
//
// 🔴 Written on 2026-09-05, when this guard failed on twenty three states on
// the macOS runner and said nothing except that they differed. The instruction
// it gave, to run with -update and read the diff, is an instruction nobody here
// can carry out: the only machine that disagrees is the one this project does
// not have. A guard that fails where its own advice cannot be followed reports
// that something is wrong and withholds what.
//
// One line rather than a whole diff on purpose. These trees run to hundreds of
// lines and a failing matrix would print all of them for every state, which is
// the shape of output people stop reading.
func firstDifference(drawn, want string) string {
	got, stored := strings.Split(drawn, "\n"), strings.Split(want, "\n")
	for i := 0; i < len(got) || i < len(stored); i++ {
		if lineAt(got, i) == lineAt(stored, i) {
			continue
		}
		return fmt.Sprintf("first difference at line %d of %d stored lines:\n  stored: %s\n  drawn:  %s",
			i+1, len(stored), lineAt(stored, i), lineAt(got, i))
	}
	return "the trees differ in something the lines do not show, such as a final newline"
}

// lineAt says so when one tree has run out rather than reading past its end.
func lineAt(lines []string, i int) string {
	if i >= len(lines) {
		return "(this tree ends here)"
	}
	return lines[i]
}

// asComparedHere is the tree in the form this system is entitled to be judged on.
//
// 🔴 It is the identity everywhere except macOS, and that is the point. The
// toolkit draws no scroll bar there, so a stored tree written on Windows carries
// one that can never appear, and twenty three of thirty nine states were red for
// that single reason on 2026-09-05. Dropping the bar on every system would have
// been simpler and would have cost the only thing in these trees that says a
// panel has more in it than it can show, on the two systems that can still say
// it. So the loss is taken once, where it is forced, and written into the list
// above of what this guard cannot see.
//
// The area the bar sits in is kept. It is drawn on all three systems and its
// size is the panel, so removing it would take a real measurement along with a
// toolkit's decision.
func asComparedHere(tree string) string {
	if runtime.GOOS != "darwin" {
		return tree
	}
	return withoutScrollBars(tree)
}

// withoutScrollBars drops each scroll bar element together with what is inside it.
func withoutScrollBars(tree string) string {
	kept := make([]string, 0, strings.Count(tree, "\n")+1)
	closing := ""
	for _, line := range strings.Split(tree, "\n") {
		switch {
		case closing != "":
			if line == closing {
				closing = ""
			}
		case strings.Contains(line, `type="*widget.scrollBar">`):
			closing = indentationOf(line) + "</widget>"
		default:
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

// indentationOf is the tabs a line opens with, which is how its closing tag is
// recognised. The markup is written with one tab per level and nothing else.
func indentationOf(line string) string {
	return line[:len(line)-len(strings.TrimLeft(line, "\t"))]
}

const (
	barOpens     = `type="*widget.scrollBar">`
	barPaints    = `fillColor="scrollbar"`
	barSitsIn    = `type="*widget.scrollBarArea">`
	linesPerBar  = 3 // it opens, it paints one rectangle, it closes
	whatWentWith = "something other than a scroll bar came out of %s: %d lines for %d bars"
)

// Nothing but the scroll bars comes out of a tree, and every stored tree agrees.
//
// 🔴 This runs on every system although the removal only happens on one. A
// helper exercised on macOS alone is a helper nobody here has ever run, and that
// arrangement is exactly what hid the difference this was written for until the
// runners came back. It reads the real stored trees rather than a sample,
// because the shape being relied on is the toolkit's and not ours.
func TestNothingButTheScrollBarsComesOutOfAStoredTree(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "*.xml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no stored trees to read: %v", err)
	}
	found := 0
	for _, file := range files {
		before := readTree(t, file)
		bars := strings.Count(before, barOpens)
		found += bars
		after := withoutScrollBars(before)
		if bars == 0 {
			if after != before {
				t.Errorf("%s has no scroll bar and was changed anyway", file)
			}
			continue
		}
		checkBarsRemoved(t, file, before, after, bars)
	}
	if found == 0 {
		t.Error("not one stored tree carries a scroll bar, so this proves nothing about removing them")
	}
}

func checkBarsRemoved(t *testing.T, file, before, after string, bars int) {
	t.Helper()
	if strings.Contains(after, barOpens) || strings.Contains(after, barPaints) {
		t.Errorf("a scroll bar survived in %s", file)
	}
	if strings.Count(after, barSitsIn) != strings.Count(before, barSitsIn) {
		t.Errorf("the area a bar sits in went with the bar in %s, and it is drawn on every system", file)
	}
	removed := strings.Count(before, "\n") - strings.Count(after, "\n")
	if removed != bars*linesPerBar {
		t.Errorf(whatWentWith, file, removed, bars)
	}
}

func readTree(t *testing.T, file string) string {
	t.Helper()
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("cannot read %s: %v", file, err)
	}
	return string(content)
}

// Every state on the list can actually be built from the sample.
//
// 🔴 A state nobody can reach is a finding rather than a reason to skip it. The
// neighbouring project measured the cost of the other habit: two of their lists
// were never opened by any probe, and the screen they belonged to sat at two
// photographed states against nine on the screen beside it, with nothing saying
// so. Here the sample carries a manifest and a response record precisely so that
// no state has an excuse.
func TestEveryStateCanBeBuiltFromTheSample(t *testing.T) {
	data := sampleWithSource(t)
	for _, state := range All() {
		if buildable, missing := state.Buildable(data); !buildable {
			t.Errorf("state %q cannot be built from the sample: %s, so nothing ever renders it",
				state.Name, missing)
		}
	}
}

// sampleWithSource is the sample together with a file this tool did not make.
//
// The file is written into a directory of the test rather than kept in the
// repository, because the screen it feeds reads whatever it is pointed at and a
// committed file would be a second thing to keep in step with the readers.
//
// 🔴 The test moves into that directory and names the file without it. The
// screen writes the path into its command line, so until 2026-10-14 every stored
// tree of the take screen carried the temporary directory of the machine that
// wrote it: C:\WINDOWS\TEMP under one shell here, a directory with the name of
// the account under another, /tmp on the runners. The guard was red on every
// machine but one, and on all three runners the day they came back (B-295).
// Whoever reads files of the package after this call resolves them first.
func sampleWithSource(t *testing.T) Data {
	t.Helper()
	data := Sample()
	dir := t.TempDir()
	path, err := SampleFile(dir)
	if err != nil {
		t.Fatalf("cannot write the file the take and corrupt screen reads: %v", err)
	}
	t.Chdir(dir)
	data.SourcePath = filepath.Base(path)
	return data
}

// A state that needs a manifest says so rather than drawing an empty screen.
func TestAStateThatNeedsAManifestIsRefusedWithoutOne(t *testing.T) {
	empty := Data{}
	for _, state := range All() {
		buildable, missing := state.Buildable(empty)
		if state.NeedsManifest && buildable {
			t.Errorf("state %q claims it can be built with no manifest at all", state.Name)
		}
		if state.NeedsManifest && missing == "" {
			t.Errorf("state %q is refused without saying what is missing", state.Name)
		}
	}
}

func render(t *testing.T, data Data, state State) string {
	t.Helper()
	content := Assemble(i18n.English, data, state)
	window := test.NewWindow(content)
	defer window.Close()
	window.Resize(size)
	// 🔴 The keyboard is applied after the window exists, because focus without
	// a canvas has nothing to land on, and a state built before the window is a
	// state photographed before it happened.
	Walk(window.Canvas(), state)
	// 🔴 Laid out twice on purpose, and the second time at a DIFFERENT size. A
	// wrapping label reports a height for the width it knows about, and on the
	// first pass that is not the width it ends up with, so it reserves a line it
	// then does not use.
	//
	// 🔴 This was window.Resize(size) twice in a row, and the second call did
	// nothing at all. A window compares the size it is given against the size it
	// has and returns when they match, so the second pass never happened and
	// every stored tree since the first one has carried inflated heights for
	// every wrapping sentence in this window. Measured on 2026-09-08 on a
	// sentence that fits one line 19 pixels high: one resize leaves the label
	// 321 pixels tall, a second resize at the same size leaves it 321, and a
	// resize to another size followed by the target gives 35.
	//
	// The sentence this replaces cited a measurement from the neighbouring
	// project rather than one taken here, which is the whole of how it survived:
	// there was a number, so it read as checked.
	window.Resize(fyne.NewSize(size.Width-1, size.Height))
	window.Resize(size)
	return test.RenderToMarkup(window.Canvas())
}

// A state opens the screen its name says it opens.
//
// 🔴 WRITTEN AFTER THE FAILURE IT GUARDS, on 2026-09-08. The column was
// reordered that day, every state carried a bare number into it, and all
// forty-eight of them silently moved onto a different screen. Nothing went
// red. The stored trees regenerated without complaint, so the picture named
// for the recipe editor became a picture of the screen that produces one
// value, and it took reading the diff to notice that a hundred and fifty-three
// strings of recipe text had stopped appearing.
//
// # Why the name rather than a second list
//
// Every state is already named after the screen it belongs to, so the pairing
// exists and nobody has to keep a copy of it in step. A guard reading a second
// list would be a second thing to forget, which is the shape of the problem it
// is meant to solve.
func TestEveryStateOpensTheScreenItsNameSays(t *testing.T) {
	screenOfPrefix := map[string]int{
		"quick":    screenQuick,
		"take":     screenTake,
		"recipe":   screenRecipe,
		"inspect":  screenInspect,
		"browser":  screenManifest,
		"settings": screenSettings,
		"about":    screenAbout,
	}
	// The catalogue of controls is a frame of its own, so its pages are named
	// in full: the word before the dash names the frame, the word after it the
	// page.
	pageOfName := map[string]int{
		"catalogue-buttons":   catalogue.PageButtons,
		"catalogue-choosers":  catalogue.PageChoosers,
		"catalogue-checks":    catalogue.PageChecks,
		"catalogue-text":      catalogue.PageText,
		"catalogue-lines":     catalogue.PageLines,
		"catalogue-lists":     catalogue.PageLists,
		"catalogue-values":    catalogue.PageValues,
		"catalogue-areas":     catalogue.PageAreas,
		"catalogue-commands":  catalogue.PageCommands,
		"catalogue-questions": catalogue.PageQuestions,
		"catalogue-choices":   catalogue.PageChoices,
	}
	for _, state := range All() {
		prefix, _, split := strings.Cut(state.Name, "-")
		if !split {
			prefix = state.Name
		}
		if (prefix == "catalogue") != state.Catalogue {
			t.Errorf("state %q opens the catalogue of controls: %v, and its name says otherwise, "+
				"so the picture it stores is of a frame it was not written for", state.Name, state.Catalogue)
			continue
		}
		wanted, named := screenOfPrefix[prefix]
		if state.Catalogue {
			wanted, named = pageOfName[state.Name]
		}
		if !named {
			t.Errorf("state %q begins with %q, which names no screen, so nothing here can say "+
				"which screen it meant to open", state.Name, prefix)
			continue
		}
		if state.Screen != wanted {
			t.Errorf("state %q opens screen %d and its name says screen %d, so the picture it "+
				"stores is of a screen it was not written for", state.Name, state.Screen, wanted)
		}
	}
}
