package parts

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// heldLine is a clipboard that keeps what it was handed.
type heldLine struct{ text string }

func (c *heldLine) SetContent(text string) { c.text = text }

// A command reaches the clipboard exactly while its button says it can be
// copied, and the band is there exactly while there is a command.
//
// Every screen with a command goes through this, so the three ways a line is not
// one to paste are asked here once: no line at all, a line carrying an example
// name, which the screens say by putting the button out of reach, and a band
// drawn with nowhere to copy to.
func TestACommandIsCopiedOnlyWhileItCanBePasted(t *testing.T) {
	clipboard := &heldLine{}
	command := NewCommandLine("Copy", "Copied", clipboard, nil)
	if command.OnScreen().Visible() {
		t.Error("the band stands before there is a command")
	}
	command.PutInClipboard()

	command.SetText("qadg verify manifest.json response.json")
	command.Copy.Disable()
	command.PutInClipboard()
	if clipboard.text != "" || command.Copy.Confirming() {
		t.Fatalf("a command nobody can paste was copied: %q", clipboard.text)
	}

	command.Copy.Enable()
	command.PutInClipboard()
	if clipboard.text != command.Line.Text || !command.Copy.Confirming() {
		t.Errorf("the clipboard holds %q after copying %q, and the button says so: %v",
			clipboard.text, command.Line.Text, command.Copy.Confirming())
	}

	command.SetText("")
	if command.OnScreen().Visible() {
		t.Error("the band stands with no command in it")
	}
	NewCommandLine("Copy", "Copied", nil, nil).PutInClipboard()
}

// commandOnScreen is a band holding line, in a window narrower than the line.
func commandOnScreen(t *testing.T, line string) *CommandLine {
	t.Helper()
	command := NewCommandLine("Copy", "Copied", nil, nil)
	command.SetText(line)
	window := test.NewWindow(command.OnScreen())
	t.Cleanup(window.Close)
	window.Resize(fyne.NewSize(400, 120))
	return command
}

// longCommand is a command far wider than the window of these tests, with the
// part a person most needs to read at its end, as Damage a file has it.
func longCommand(end string) string {
	return "qadg corrupt " + strings.Repeat("--layers L0,L1,L2 ", 12) + "--out " + end
}

// A command wider than the window stands whole, and the band holding it still
// fits the window (UX-GUI-028).
//
// The line ended in an ellipsis until 2026-12-07, so the folder a run of Damage
// a file writes to, at the end of its line, could not be read at all. The
// ellipsis was there because a label asks for the width of its whole text, and
// a line that asked for it would have made the window as wide as the command.
// Both halves are asked of what the toolkit lays out, not of a setting.
func TestACommandWiderThanTheWindowStandsWholeInABandThatFits(t *testing.T) {
	command := commandOnScreen(t, longCommand("C:/the/folder/at/the/end"))

	whole := command.Line.MinSize().Width
	if whole <= 400 {
		t.Fatalf("the line asks for %v, no wider than the window of 400, so it is cut rather than whole", whole)
	}
	if laid := command.scroll.Content.Size().Width; laid < whole {
		t.Errorf("the line is laid out %v wide, less than the %v it needs, so its end is cut", laid, whole)
	}
	if band := command.OnScreen().MinSize().Width; band >= whole {
		t.Errorf("the band asks for %v, as wide as the line %v, so a long command would widen the window",
			band, whole)
	}
}

// A second button takes its width from the line and stands before the one that
// copies, so the band asks for no more than its buttons and never for the line.
func TestAButtonBesideTheCopyTakesItsWidthFromTheLine(t *testing.T) {
	save := NewButton("Save the result...", nil)
	command := NewCommandLine("Copy", "Copied", nil, nil, save)
	command.SetText(longCommand("C:/one"))
	window := test.NewWindow(command.OnScreen())
	defer window.Close()
	window.Resize(fyne.NewSize(500, 120))

	placed := fyne.CurrentApp().Driver().AbsolutePositionForObject
	line, saveAt, copyAt := placed(command.scroll), placed(save), placed(command.Copy)
	if line.X+command.scroll.Size().Width > saveAt.X || saveAt.X+save.Size().Width > copyAt.X {
		t.Errorf("the line ends at %v, the button beside runs from %v to %v and the copy starts at %v",
			line.X+command.scroll.Size().Width, saveAt.X, saveAt.X+save.Size().Width, copyAt.X)
	}
	if asks := command.OnScreen().MinSize().Width; asks > 500 {
		t.Errorf("the band asks for %v of a window of 500", asks)
	}
	save.Hide()
	if alone := NewCommandLine("Copy", "Copied", nil, nil).band.MinSize().Width; command.band.MinSize().Width != alone {
		t.Errorf("with the button away the band asks for %v, and one without it for %v", command.band.MinSize().Width, alone)
	}
}

// A new command is shown from its start, and the same command written again
// stays where the person moved it to.
//
// The start, because a new line read from its middle would hide the verb. And
// not again for the same line, because a screen writes its line on every draw:
// a person reading the end of the line would be thrown back to its start by
// anything else on the screen changing.
func TestANewCommandIsShownFromItsStartAndTheSameOneStaysWhereItWasMoved(t *testing.T) {
	line := longCommand("C:/one")
	command := commandOnScreen(t, line)
	moved := fyne.NewPos(120, 0)
	command.scroll.Offset = moved
	command.scroll.Refresh()

	command.SetText(line)
	if command.scroll.Offset != moved {
		t.Errorf("the same line written again moved the line to %v, want it left at %v",
			command.scroll.Offset, moved)
	}

	command.SetText(longCommand("C:/two"))
	if command.scroll.Offset != (fyne.Position{}) {
		t.Errorf("a new line is shown from %v, want its start", command.scroll.Offset)
	}
}
