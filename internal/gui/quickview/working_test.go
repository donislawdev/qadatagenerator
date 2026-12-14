package quickview

import (
	"fmt"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
)

// heldWork is a place of work that answers a question and looks at the screen
// only when a test says so, so the test can stand in the moment between a
// press and its answer, which a real place of work passes through too fast to
// stand in.
type heldWork struct {
	waiting []func() func()
	look    func()
}

func (h *heldWork) read(work func() func(), _ func(error) func()) {
	h.waiting = append(h.waiting, work)
}

func (h *heldWork) every(look func()) (stop func()) {
	h.look = look
	return func() { h.look = nil }
}

// answerAll answers every question handed over so far, oldest first, the way
// answers come back to the thread that draws.
func (h *heldWork) answerAll() {
	for len(h.waiting) > 0 {
		work := h.waiting[0]
		h.waiting = h.waiting[1:]
		work()()
	}
}

func (h *heldWork) work() background.Work {
	return background.Work{Read: h.read, Every: h.every}
}

// screenOnTen is the screen with ten values of pesel on it, from a fixed seed,
// and every question asked so far answered.
func screenOnTen(t *testing.T, held *heldWork) *View {
	t.Helper()
	view := New(i18n.English, &heldClipboard{}, held.work())
	held.answerAll()
	view.UseSeed("for-the-test")
	view.Choose("pesel")
	held.answerAll()
	if view.Value() == "" || view.Working() {
		t.Fatalf("the screen did not settle on values before the test: %q, working %v", view.Value(), view.Working())
	}
	return view
}

// 🔴 DEC-368: values of some kinds take long enough to wait for, so the screen
// works them out away from the thread that draws. Until the first look a
// quarter of a second in it changes nothing, so a kind that answers at once
// never flashes Stop. From the first look it says how far it has got and
// offers Stop, and the values from before stay until the new ones arrive.
func TestValuesStillComingLeaveTheScreenAsItWasUntilItIsLookedAt(t *testing.T) {
	held := &heldWork{}
	view := screenOnTen(t, held)
	before := view.Value()

	view.Again()
	if view.Working() || !view.generate.Visible() || view.stop.Visible() {
		t.Error("the screen turned to working before anything looked at it, so a quick answer would flash Stop")
	}
	if view.Value() != before {
		t.Error("the values left the screen the moment new ones were asked for")
	}
	if held.look == nil {
		t.Fatal("nothing looks at the screen while values are coming, so it can never say it is working")
	}

	held.look()
	if !view.Working() || view.generate.Visible() || !view.stop.Visible() {
		t.Error("looked at while values are coming, the screen does not offer Stop in place of Generate")
	}
	if want := fmt.Sprintf(i18n.English.T(i18n.QuickWorking), 0, 10); view.Told() != want {
		t.Errorf("the screen says %q while values are coming, not %q", view.Told(), want)
	}
	if view.Value() != before {
		t.Error("the values from before left the screen while new ones were coming")
	}

	held.answerAll()
	if view.Working() || !view.generate.Visible() || view.stop.Visible() {
		t.Error("the answer came and the screen still says it is working")
	}
	if view.Value() == before || view.Value() == "" {
		t.Error("the answer came and the screen does not show it")
	}
	if held.look != nil {
		t.Error("the screen goes on being looked at after the answer came")
	}
}

// Stop drops what is still coming. The values on screen stay and are said to be
// from before, and an answer that arrives afterwards is not put over them.
func TestStopKeepsTheValuesFromBeforeAndDropsWhatWasComing(t *testing.T) {
	held := &heldWork{}
	view := screenOnTen(t, held)
	before := view.Value()

	view.Again()
	held.look()
	view.Stop()

	if view.Working() || !view.generate.Visible() || view.stop.Visible() {
		t.Error("Stop left the screen saying it is working")
	}
	if want := i18n.English.T(i18n.QuickStopped) + " " + i18n.English.T(i18n.QuickRefusedKept); view.Told() != want {
		t.Errorf("after Stop the screen says %q, not %q", view.Told(), want)
	}
	held.answerAll()
	if view.Value() != before {
		t.Error("the answer that was stopped still reached the screen")
	}
}

// A press that ends in a refusal while values are still coming lets them go.
// Their answer would otherwise arrive after the refusal and put values over the
// sentence saying why there are none.
func TestARefusalWhileValuesAreComingIsNotOverwrittenByThem(t *testing.T) {
	held := &heldWork{}
	view := screenOnTen(t, held)

	view.Again()
	view.SetBorn("05-05-1980")
	view.Generate()
	refused := view.Told()
	if refused == "" {
		t.Fatal("a date nobody can read was not refused, so this test asks nothing")
	}
	held.answerAll()
	if view.Told() != refused {
		t.Errorf("values asked for before a refusal arrived after it: the screen says %q, not %q", view.Told(), refused)
	}
}

// A place of work that answers where it is asked never has the screen looked
// at, so every stored state and every test that does not hold an answer back
// draws the screen it drew before values were worked out anywhere else.
func TestAnAnswerAtOnceIsNeverLookedAt(t *testing.T) {
	view := New(i18n.English, &heldClipboard{}, background.Work{Every: func(func()) func() {
		t.Error("the screen was looked at though its answer came at once")
		return func() {}
	}})
	view.UseSeed("for-the-test")
	view.Choose("pesel")
	view.Generate()
	if view.Value() == "" || view.Working() {
		t.Errorf("an answer at once left the screen with %q, working %v", view.Value(), view.Working())
	}
}
