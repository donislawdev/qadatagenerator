package takeview

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// atStartSize is the screen with a file open and two kinds ticked, in a window
// of the size the program opens at.
func atStartSize(t *testing.T) (*View, *held, string) {
	t.Helper()
	dir := t.TempDir()
	window := test.NewWindow(nil)
	t.Cleanup(window.Close)
	view, runs := opened(t, window, sourceFile(t, dir), dir)
	window.SetContent(view.Content())
	window.Resize(fyne.NewSize(palette.StartWidth, palette.StartHeight))
	return view, runs, dir
}

// column is where the card's area and the panel under it stand.
type column struct{ area, rest fyne.Position }

// sizes are the heights the two were handed.
type sizes struct{ area, rest float32 }

// standing reads the column of the card as it is laid out now.
func standing(view *View) (column, sizes) {
	hug := view.aside.Objects[1].(*fyne.Container)
	area, rest := hug.Objects[0], hug.Objects[1]
	return column{area.Position(), rest.Position()}, sizes{area.Size().Height, rest.Size().Height}
}

// laidOut reports what laying the column out again would move, or nothing when
// the screen left it laid out.
//
// 🔴 The toolkit's test driver never carries a change of a minimum up the tree
// (EnsureMinSize is called by the real drivers alone), so a drawing that left
// the column as the previous card had it stays that way here, and laying it out
// again moves it. The real window has the same gap with one frame of delay,
// and since the card stands in a scrolling area it is never closed by the
// toolkit at all (relay, DEC-346).
func laidOut(view *View) string {
	where, tall := standing(view)
	view.aside.Refresh()
	again, againTall := standing(view)
	if where != again || tall != againTall {
		return "the card's area stood " + describeColumn(where, tall) + " and laid out again it stands " +
			describeColumn(again, againTall)
	}
	return ""
}

func describeColumn(where column, tall sizes) string {
	return fmt.Sprintf("at %g for %g with the panel at %g for %g",
		where.area.Y, tall.area, where.rest.Y, tall.rest)
}

// Every drawing of the card leaves the column laid out: the plan, a setting that
// makes it taller and one that makes it shorter, a run that wrote and one that
// failed, a file being read and a file that could not be read (UX-GUI-003,
// DEC-346).
//
// The canary changes the card the way showUnreadable did until 2026-11-30,
// writing it after the drawing had ended, and asks that this check notices.
func TestEveryDrawingOfTheCardLeavesTheColumnLaidOut(t *testing.T) {
	view, runs, dir := atStartSize(t)
	step := func(name string, act func()) {
		t.Helper()
		act()
		if moved := laidOut(view); moved != "" {
			t.Errorf("after %s %s", name, moved)
		}
	}

	step("the plan", func() {})
	step("a share that chooses no record", func() { view.set.share.SetText("0%") })
	step("a share that chooses every record", func() { view.set.share.SetText("100%") })
	step("a run that wrote", func() { view.Start(); runs.carryOut(t) })
	step("a setting changed after it", func() { view.set.seed.SetText("7") })
	step("a run that failed on the files already there", func() { view.Start(); runs.carryOut(t) })
	step("the same file read again", func() { view.set.delimiter.SetText(",") })
	unreadable := filepath.Join(dir, "broken.csv")
	if err := os.WriteFile(unreadable, []byte("a\"b,c\n1,2\n"), 0o600); err != nil {
		t.Fatalf("cannot write the file that cannot be read: %v", err)
	}
	step("a file that cannot be read", func() { view.Open(unreadable) })
	if view.Unread() == nil {
		t.Fatal("the file meant to be unreadable was read, so the step above checked a plan")
	}

	t.Run("canary: a card written after the drawing ended", func(t *testing.T) {
		view.planBox.Objects = []fyne.CanvasObject{paint.Paragraph(strings.Repeat("a longer card ", 60))}
		view.planBox.Refresh()
		if laidOut(view) == "" {
			t.Error("a card changed after the drawing ended left nothing to lay out, so the check " +
				"above cannot see a drawing that skips relay")
		}
	})
}

// A long folder makes the card taller than its column leaves it, and then the
// card scrolls, the panel keeps its floor, the card becomes a stop of the
// keyboard, and the screen asks the window for the height it asked for with a
// short one (DEC-346: four kinds or a long folder grew the window to 1120 by
// 815, measured in the live window).
//
// The canary is the card itself: it has to be taller with the long folder, or
// the equal heights below would say nothing.
func TestALongFolderScrollsTheCardRatherThanGrowingTheWindow(t *testing.T) {
	view, _, _ := atStartSize(t)
	if _, tall := standing(view); view.cardScroll.Content.MinSize().Height > tall.area {
		t.Fatalf("the plan of two kinds does not fit the column at the size the window opens in "+
			"(%v for a card of %v), which no state of this screen did before",
			tall.area, view.cardScroll.Content.MinSize().Height)
	}
	if !view.cardScroll.Disabled() {
		t.Error("a card that fits its column is a stop of the keyboard, which is a press of Tab " +
			"that does nothing")
	}

	view.ChooseLayers([]string{orderedLayers, otherLayer, "L4", "REV"})
	view.set.share.SetText("0%")
	shortCard := view.cardScroll.Content.MinSize().Height
	shortAsked := view.Content().MinSize().Height

	view.set.out.SetText(strings.Repeat("a-folder-name-as-long-as-the-ones-people-keep-their-exports-in-", 3))
	longCard := view.cardScroll.Content.MinSize().Height
	if longCard <= shortCard {
		t.Fatalf("canary: the card is %v tall with a long folder and %v with a short one, so the "+
			"folder never reached it", longCard, shortCard)
	}
	if asked := view.Content().MinSize().Height; asked != shortAsked {
		t.Errorf("the screen asks the window for %v with a long folder and %v with a short one",
			asked, shortAsked)
	}
	_, tall := standing(view)
	if tall.area >= longCard {
		t.Errorf("the card's area is %v tall for a card of %v in a window of %v, so it does not "+
			"scroll and something else gave way", tall.area, longCard, palette.StartHeight)
	}
	if floor := float32(palette.AsideFloorLines) * paint.BodyLine(); tall.rest < floor {
		t.Errorf("the panel under the card was left %v, under its floor of %v", tall.rest, floor)
	}
	if view.cardScroll.Disabled() {
		t.Error("a card that scrolls is not a stop of the keyboard, so what it hides cannot be read " +
			"without a mouse")
	}
}
