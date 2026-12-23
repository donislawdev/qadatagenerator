package paint_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	theme "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// Words cut to a width fit it, end on an ellipsis, keep every character they
// keep whole, and are left alone when they fit already (DEC-338).
func TestWordsCutToAWidthFitItAndStayWhole(t *testing.T) {
	test.NewTempApp(t)
	size := theme.TypeSize(theme.TypeBody)
	width := func(words string) float32 { return fyne.MeasureText(words, size, fyne.TextStyle{}).Width }
	words := "Zażółć gęślą jaźń, the kind of value such as a whole number"
	full := width(words)
	if got := paint.CutToWidth(words, theme.TypeBody, full); got != words {
		t.Errorf("words that fit were cut to %q", got)
	}
	for _, share := range []float32{0.25, 0.5, 0.9} {
		room := full * share
		got := paint.CutToWidth(words, theme.TypeBody, room)
		if !strings.HasSuffix(got, "…") || !utf8.ValidString(got) {
			t.Errorf("cut to %v of %v: %q does not end on an ellipsis or is not whole characters", room, full, got)
		}
		if width(got) > room {
			t.Errorf("cut to %v: %q is %v wide", room, got, width(got))
		}
		kept := strings.TrimSuffix(got, "…")
		if !strings.HasPrefix(words, kept) {
			t.Errorf("cut to %v: %q is not the start of the words", room, got)
		}
		if next := []rune(words)[utf8.RuneCountInString(kept)]; width(kept+string(next)+"…") <= room {
			t.Errorf("cut to %v: %q stops a character short of what fits", room, got)
		}
	}
	if got := paint.CutToWidth(words, theme.TypeBody, 0); got != "" {
		t.Errorf("no room at all left %q", got)
	}
}

// The note of an option stands apart from the words before it in the widest row
// of a panel too, which is the row the panel takes its width from. The list of
// formats ran a date into the note beside it until 2026-12-23.
func TestTheNoteOfAnOptionStandsApartInTheWidestRow(t *testing.T) {
	test.NewTempApp(t)
	const detail, note = "Thu, 31 Dec 2026 21:05:09 GMT", "date of an HTTP header"
	face := paint.OptionFace(paint.OptionLook{Name: "http", Detail: detail, Note: note})
	face.Resize(face.MinSize())
	ends := func(words string) (from, to float32) {
		for _, text := range laidOutTexts(face, fyne.NewPos(0, 0)) {
			if text.words == words {
				return text.at.X, text.at.X + text.width
			}
		}
		t.Fatalf("the row does not show %q", words)
		return 0, 0
	}
	_, detailEnds := ends(detail)
	noteStarts, _ := ends(note)
	if gap := noteStarts - detailEnds; gap < theme.StepOf(theme.NameStepSection) {
		t.Errorf("the note starts %v after the words before it, and a section step is %v",
			gap, theme.StepOf(theme.NameStepSection))
	}
}

// laidOutText is a text as it was drawn: its words, its corner and how wide it is.
type laidOutText struct {
	words string
	at    fyne.Position
	width float32
}

// laidOutTexts are the texts of a drawing with where each of them ended up.
func laidOutTexts(drawn fyne.CanvasObject, at fyne.Position) []laidOutText {
	at = at.Add(drawn.Position())
	switch held := drawn.(type) {
	case *canvas.Text:
		return []laidOutText{{words: held.Text, at: at, width: held.MinSize().Width}}
	case *fyne.Container:
		var found []laidOutText
		for _, inside := range held.Objects {
			found = append(found, laidOutTexts(inside, at)...)
		}
		return found
	}
	return nil
}

// A value in the face of values asks for its whole width, is cut with an
// ellipsis where it is given less, and shows all of itself again when the room
// comes back (DEC-368, a bcrypt hash longer than the column of values).
func TestAValueCutToItsRowShowsAllOfItselfWhenTheRoomComesBack(t *testing.T) {
	test.NewTempApp(t)
	value := "$2a$04$S7.TJGiTbI0OT65k/eQpyu/RpFk8v4fOp/FuKdN/Ihk/4HdmHB6n6"
	full := fyne.MeasureText(value, theme.TypeSize(theme.TypeValue), fyne.TextStyle{Monospace: true})
	// shown is the words the value draws at a width, from whatever was built.
	shown := func(built fyne.CanvasObject, width float32) string {
		built.Resize(fyne.NewSize(width, full.Height))
		if box, isBox := built.(*fyne.Container); isBox {
			box.Refresh()
			built = box.Objects[0]
		}
		if text, isText := built.(*canvas.Text); isText {
			return text.Text
		}
		return ""
	}
	// cuts says what the test asks of a value at half its width.
	cuts := func(built fyne.CanvasObject) bool {
		got := shown(built, full.Width/2)
		return strings.HasSuffix(got, "…") && strings.HasPrefix(value, strings.TrimSuffix(got, "…"))
	}

	held := paint.MonoCut(value, theme.TypeValue, theme.TextPrimary)
	if got := held.MinSize(); got != full {
		t.Errorf("the value asks for %v, and the whole of it is %v", got, full)
	}
	if !cuts(held) {
		t.Errorf("at half its width the value shows %q, which is not its start with an ellipsis",
			shown(held, full.Width/2))
	}
	if got := shown(held, full.Width); got != value {
		t.Errorf("given its whole width again the value shows %q", got)
	}
	// Canary: the same question of a value that is never cut has to be no, or
	// the question above would pass whatever MonoCut does.
	if cuts(paint.Mono(value, theme.TypeValue, theme.TextPrimary)) {
		t.Error("a value that is never cut was taken for one that is, so the check above checks nothing")
	}
}
