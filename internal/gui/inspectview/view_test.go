package inspectview

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/fynetheme"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/inspect"
)

// TestMain starts an application, because measuring a piece of text asks the
// running application how wide it is, and uses the theme of this product,
// because the toolkit's own answers "color not defined" for every name of it.
func TestMain(m *testing.M) {
	application := test.NewApp()
	application.Settings().SetTheme(fynetheme.Current())
	os.Exit(m.Run())
}

// here checks where it is asked, so a value typed has its answer on the screen
// by the time the call typing it returns.
var here = background.Work{Read: background.ReadHere}

type heldClipboard struct{ content string }

func (h *heldClipboard) SetContent(text string) { h.content = text }

// texts is every piece of text the tree under object shows, walked rather than
// rendered, because these tests are about what the screen says. An object
// hidden is skipped, since nobody reads it.
func texts(object fyne.CanvasObject) []string {
	if object == nil || !object.Visible() {
		return nil
	}
	switch typed := object.(type) {
	case *widget.Label:
		return []string{typed.Text}
	case *canvas.Text:
		return []string{typed.Text}
	case *widget.RichText:
		return []string{typed.String()}
	case *parts.KeyScroll:
		return texts(typed.Content)
	case *container.Scroll:
		return texts(typed.Content)
	case *fyne.Container:
		var found []string
		for _, child := range typed.Objects {
			found = append(found, texts(child)...)
		}
		return found
	}
	return nil
}

// saying reports whether the tree under object shows words somewhere.
func saying(object fyne.CanvasObject, words string) bool {
	return slices.ContainsFunc(texts(object), func(said string) bool { return strings.Contains(said, words) })
}

// cell is what one cell of the answers table says.
func cell(view *View, row, column int) string {
	words, _, _ := view.cellOf(widget.TableCellID{Row: row, Col: column})
	return words
}

// TestTheScreenChecksTheValuesPastedIntoIt is the claim the register of parity
// makes about this screen: that the window answers what the verb answers. The
// values are typed into the field, the table says what qadg inspect says about
// each, the field marks the line that fails, and the line at the foot is the
// command that prints the same answers, which Copy puts in the clipboard.
func TestTheScreenChecksTheValuesPastedIntoIt(t *testing.T) {
	clipboard := &heldClipboard{}
	view := New(i18n.English, here, clipboard)
	view.SetValues("44051401458\n\n44051401459\n")

	want, _ := inspect.Inspect(inspect.Request{Values: []string{"44051401458", "44051401459"}})
	if got := len(view.found.Result.Answers); got != len(want.Answers) {
		t.Fatalf("the table has %d rows, want %d", got, len(want.Answers))
	}
	for row, answer := range want.Answers {
		if got := cell(view, row, columnAnswer); got != AnswerWord(i18n.English, answer.Outcome) {
			t.Errorf("row %d answers %q, want the word for %v", row, got, answer.Outcome)
		}
		if got := cell(view, row, columnKind); got != KindsOf(answer) {
			t.Errorf("row %d is of the kind %q, want %q", row, got, KindsOf(answer))
		}
	}
	if got := []string{cell(view, 0, columnLine), cell(view, 1, columnLine)}; !slices.Equal(got, []string{"1", "3"}) {
		t.Errorf("the lines of the rows are %v, want the lines of the field [1 3]", got)
	}
	if !saying(view.Content(), "1 valid") || !saying(view.Content(), "1 not valid") {
		t.Errorf("the heading does not count the answers, it says %v", texts(view.tally))
	}

	line := "qadg inspect 44051401458 44051401459"
	if view.commandBar.Line.Text != line || !view.commandBar.OnScreen().Visible() {
		t.Errorf("the line at the foot is %q shown %v, want %q", view.commandBar.Line.Text, view.commandBar.OnScreen().Visible(), line)
	}
	view.commandBar.PutInClipboard()
	if clipboard.content != line {
		t.Errorf("Copy put %q in the clipboard, want %q", clipboard.content, line)
	}
}

// TestAKindChosenUnderTheFieldReadsEveryValueAsIt: with a kind chosen, a value
// of another kind is not valid and says why in the words of that kind, and the
// line at the foot names the kind, as qadg inspect --kind does.
func TestAKindChosenUnderTheFieldReadsEveryValueAsIt(t *testing.T) {
	view := New(i18n.English, here, nil)
	view.SetValues("EUR")
	if got := cell(view, 0, columnAnswer); got != i18n.English.T(i18n.InspectAnswerValid) {
		t.Fatalf("EUR read as its own kind answers %q, want valid", got)
	}
	view.SetKind("pesel")
	if got := cell(view, 0, columnAnswer); got != i18n.English.T(i18n.InspectAnswerInvalid) {
		t.Errorf("EUR read as a PESEL answers %q, want not valid", got)
	}
	if got := cell(view, 0, columnKind); got != "pesel" {
		t.Errorf("EUR read as a PESEL is of the kind %q", got)
	}
	if got := view.commandBar.Line.Text; got != "qadg inspect --kind pesel EUR" {
		t.Errorf("the line at the foot is %q", got)
	}
	if !slices.Equal(view.field.Marked(), []int{1}) {
		t.Errorf("the field marks %v, want the line of EUR", view.field.Marked())
	}
	view.SetKind("")
	if got := cell(view, 0, columnAnswer); got != i18n.English.T(i18n.InspectAnswerValid) {
		t.Errorf("back on its own kind EUR answers %q", got)
	}
}

// 🔴 The row chosen in the table and the table itself outlive a keystroke in
// the field (rule 3 of the window: nothing resets on a refresh). A value typed
// at the end of a long list must not throw away the card somebody was reading,
// nor the place the table was scrolled to, so the table is refreshed in place
// rather than built again. A row the new answer no longer has lets go.
func TestTheChosenRowOutlivesAKeystrokeInTheField(t *testing.T) {
	view := New(i18n.English, here, nil)
	view.SetValues("44051401458\n44051401459")
	table := view.table
	view.Choose(1)
	if !saying(view.cardBox, "Line 2") || !saying(view.cardBox, "should be 8") {
		t.Fatalf("the card of the chosen row says %v", texts(view.cardBox))
	}

	view.SetValues("44051401458\n44051401459\nEUR")
	if view.table != table {
		t.Error("the table was built again, which throws away how far it was scrolled")
	}
	if !view.hasChosen || view.chosen != 1 || !saying(view.cardBox, "Line 2") {
		t.Errorf("after a keystroke the card says %v, want the row chosen before it", texts(view.cardBox))
	}

	view.SetValues("44051401458")
	if view.hasChosen {
		t.Error("a row the answer no longer has is still chosen")
	}
	if !saying(view.cardBox, "Line 1") {
		t.Errorf("a list of one value does not show that value in the card, it says %v", texts(view.cardBox))
	}
}

// An empty field is the screen before anything is pasted, not a list with
// nothing wrong in it: the guide stands where the table was, nothing is
// counted, no line is marked and there is no line for a terminal.
func TestEmptyingTheFieldTakesTheScreenBackToWhereItOpens(t *testing.T) {
	view := New(i18n.English, here, nil)
	if !saying(view.answersBox, i18n.English.T(i18n.InspectWait)) {
		t.Fatalf("the screen opens saying %v, want the guide to the columns", texts(view.answersBox))
	}
	view.SetValues("44051401459")
	view.SetValues(" \n")
	if !saying(view.answersBox, i18n.English.T(i18n.InspectWait)) {
		t.Errorf("an emptied field shows %v, want the guide", texts(view.answersBox))
	}
	if view.commandBar.OnScreen().Visible() || view.foot.Visible() || len(view.field.Marked()) > 0 || len(texts(view.tally)) > 0 {
		t.Errorf("an emptied field left the line %v, the card %v, the marks %v and the counts %v",
			view.commandBar.OnScreen().Visible(), view.foot.Visible(), view.field.Marked(), texts(view.tally))
	}
}

// A check the mode refuses says why with its limit in place of the table, and
// a check that failed inside this program says so and asks for a report. The
// refusal is drawn from a check that has already been made, because a field
// holding a hundred thousand and one values is a test of the field rather than
// of what the screen says (the check itself is TestAListPastTheLimitIsRefused).
func TestARefusalAndACrashAreSaidInPlaceOfTheTable(t *testing.T) {
	view := New(i18n.English, here, nil)
	view.found = Checked{Refused: inspect.Refusal{Kind: inspect.TooMany, Limit: inspect.MaxValues}}
	view.answered = true
	view.draw()
	if !saying(view.answersBox, "100000") || view.commandBar.OnScreen().Visible() || view.foot.Visible() {
		t.Errorf("a refusal shows %v, the line %v, the card %v", texts(view.answersBox),
			view.commandBar.OnScreen().Visible(), view.foot.Visible())
	}

	failing := background.Work{Read: func(_ func() func(), crashed func(error) func()) {
		crashed(errors.New("for the test"))()
	}}
	view = New(i18n.English, failing, nil)
	view.SetValues("44051401459")
	if !saying(view.answersBox, i18n.English.T(i18n.InspectCrashed)) || view.commandBar.OnScreen().Visible() {
		t.Errorf("a crash shows %v and the line %v", texts(view.answersBox), view.commandBar.OnScreen().Visible())
	}
}

// TestAListPastTheLimitIsRefused is the check behind the refusal above: one
// value more than the mode takes is refused with the limit, before any value is
// answered.
func TestAListPastTheLimitIsRefused(t *testing.T) {
	found := Check(strings.Repeat("1\n", inspect.MaxValues+1), "")
	if found.Refused.Kind != inspect.TooMany || len(found.Result.Answers) > 0 {
		t.Errorf("a list past the limit is refused as %v with %d answers", found.Refused.Kind, len(found.Result.Answers))
	}
}

// While the first check of a list is going on the screen says so, and once
// there is an answer a check going on leaves it on the screen rather than
// blinking to the sentence on every keystroke.
func TestACheckGoingOnKeepsTheAnswerAlreadyShown(t *testing.T) {
	var held []func() func()
	holding := background.Work{Read: func(read func() func(), _ func(error) func()) { held = append(held, read) }}
	view := New(i18n.English, holding, nil)
	view.SetValues("44051401459")
	if !saying(view.answersBox, i18n.English.T(i18n.InspectChecking)) {
		t.Fatalf("the first check shows %v, want the sentence saying it is going on", texts(view.answersBox))
	}
	held[len(held)-1]()()
	shown := view.answersBox.Objects[0]
	view.SetValues("44051401459\nEUR")
	if view.answersBox.Objects[0] != shown || saying(view.answersBox, i18n.English.T(i18n.InspectChecking)) {
		t.Error("a second check took the table off the screen while it was going on")
	}
}
