package takeview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/test"

	"github.com/donislawdev/qadatagenerator/internal/gui/running"
)

// droppedOn is what the window hands the screen when path is let go of over it.
func droppedOn(path string) []fyne.URI { return []fyne.URI{storage.NewFileURI(path)} }

// 🔴 A folder dropped while a file is open leaves the file and what its last run
// did, and says over the window why it was not opened.
//
// Reported by the owner on 2026-12-08: the whole window takes a drop, and a
// folder let go of over it took away the file and the result of the run, and
// left the screen saying only that the folder could not be read.
func TestADroppedFolderLeavesTheOpenFileAndItsRun(t *testing.T) {
	dir := t.TempDir()
	source := sourceFile(t, dir)
	view, runs := opened(t, nil, source, filepath.Join(dir, "out"))
	view.Start()
	runs.carryOut(t)
	if view.run.Stage() != running.Wrote {
		t.Fatalf("the run ended in stage %d rather than written", view.run.Stage())
	}

	view.Dropped(droppedOn(t.TempDir()))
	if view.path != source || view.opened == nil || view.run.Stage() != running.Wrote || view.Unread() != nil {
		t.Fatalf("after a folder was dropped the screen holds %q in stage %d, and says the read ended in %v",
			view.path, view.run.Stage(), view.Unread())
	}
	asked := view.Asked()
	if asked == nil {
		t.Fatal("nothing says why the dropped folder was not opened")
	}
	says := asked.Says()
	if !strings.HasPrefix(says, "contacts.csv stays open. ") || !strings.Contains(says, "rather than a file") {
		t.Errorf("the screen says %q, which does not name the file that stays and why the folder was not opened", says)
	}
	asked.Answer(0)
	if view.Asked() != nil {
		t.Error("OK did not let the message go")
	}
}

// A folder dropped on a screen with nothing on it is said where a file that
// cannot be read always is, in the band and the card, with nothing over the
// window, because there is nothing to keep.
func TestADroppedFolderOnAnEmptyScreenIsSaidOnTheScreen(t *testing.T) {
	view, _ := screenOn(t, nil)
	view.Dropped(droppedOn(t.TempDir()))
	if view.Unread() == nil {
		t.Fatal("the screen does not say the folder could not be read")
	}
	if view.Asked() != nil {
		t.Errorf("an empty screen asked over the window: %q", view.Asked().Says())
	}
}

// A folder dropped while a chosen file is still being read stops that read,
// so the screen reads the chosen file again rather than going back to the one
// before it.
func TestADroppedFolderGoesBackToTheFileBeingRead(t *testing.T) {
	window := test.NewWindow(nil)
	defer window.Close()
	view, reads, _ := screenWaitingOnAFile(t, window)
	view.Open(sourceFile(t, t.TempDir()))
	reads.answer(t, 0)

	chosen := sourceFile(t, t.TempDir())
	view.Open(chosen)
	view.Dropped(droppedOn(t.TempDir()))
	// Each answer lets the queue ask the question waiting behind it, so the
	// list grows while it is answered.
	for answered := 1; answered < len(reads.waiting); answered++ {
		reads.answer(t, answered)
	}
	if view.path != chosen || view.opened == nil {
		t.Fatalf("the screen holds %q, and the file chosen before the drop was %q", view.path, chosen)
	}
	if view.Asked() == nil {
		t.Error("nothing says why the dropped folder was not opened")
	}
}

// The open file dropped again is read again, and a file that can no longer be
// read is said as any other, because what the screen showed of it is no longer
// true.
func TestTheOpenFileDroppedAgainAndUnreadableIsLetGo(t *testing.T) {
	source := sourceFile(t, t.TempDir())
	view, _ := ready(t, nil, source)
	if err := os.WriteFile(source, []byte{0, 1, 2, 3, 0xff, 0xfe}, 0o600); err != nil {
		t.Fatal(err)
	}

	view.Dropped(droppedOn(source))
	if view.Unread() == nil || view.opened != nil {
		t.Fatalf("the file no longer readable is still on the screen, and the read ended in %v", view.Unread())
	}
	if view.Asked() != nil {
		t.Errorf("the screen asked over the window: %q", view.Asked().Says())
	}
}
