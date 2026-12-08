package takeview

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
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

// countSays is the value of the line of the count, as the screen writes it.
func countSays(written, total int) string {
	return fmt.Sprintf(i18n.English.T(i18n.RunWrittenCount), written, total)
}

// 🔴 A run in flight says how many records of the file it has written so far
// (UX-GUI-005). Until 2026-12-07 nothing on the screen moved while a run went
// on, so a long run and a window that had stopped answering looked the same.
// The count ends at the number of records the file holds, and leaves with the
// run.
func TestARunInFlightCountsTheRecordsOfTheFileItWrote(t *testing.T) {
	dir := t.TempDir()
	view, runs := opened(t, nil, sourceFile(t, dir), filepath.Join(dir, "written"))
	clock := &lookedAt{}
	view.work.Every = clock.every
	records := view.opened.Table().Rows

	view.Start()
	if !saying(texts(view.runBox), i18n.English.T(i18n.RunWritten)) ||
		!saying(texts(view.runBox), countSays(0, records)) {
		t.Fatalf("a run that has just started does not say %q beside %q: %q",
			countSays(0, records), i18n.English.T(i18n.RunWritten), texts(view.runBox))
	}

	// The run is carried out on this goroutine and the look is made before
	// the screen hears that it ended, which is the moment a person sees.
	result, err := runs.work()
	clock.look()
	if !saying(texts(view.runBox), countSays(records, records)) {
		t.Errorf("a run that wrote every record of the file says %q", texts(view.runBox))
	}

	runs.done(result, err)
	if clock.stopped == 0 {
		t.Error("the screen kept looking at a run that had ended")
	}
	if saying(texts(view.runBox), i18n.English.T(i18n.RunWritten)) {
		t.Error("the count of a run stayed on the screen after the run ended")
	}
}
