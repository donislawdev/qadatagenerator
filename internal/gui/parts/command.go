package parts

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// CommandLine is the band at the foot of a screen: the mark of a terminal, the
// command a terminal would run for what the screen shows, the button that
// copies it, and on some screens a sentence under them.
//
// Four screens carry it. Until 2026-12-07 each built its own copy, so a change
// to how the line looks was four changes, and this type is the one place now.
//
// # Why the whole line, and why it moves sideways rather than wraps
//
// The line was cut with an ellipsis at the width of the window, so the end of a
// long command, the output folder of Damage a file for one, could not be read
// at all (UX-GUI-028). The copy button carried the whole of it, but a person
// deciding whether to paste a line wants to read it first.
//
// It stands whole now in an area that moves sideways, under the wheel or a
// drag, with a shadow at the edge where the line goes on. A wrapping line was
// turned down: the band would grow by a line for every eighty characters, and
// two of the screens above it fit the window they open in by little (DEC-346,
// DEC-352).
type CommandLine struct {
	// Line is the command. Screens read it, and write it through SetText.
	Line *widget.Label
	// Copy is the button that puts the line in the clipboard.
	Copy *Button
	// Note is the sentence under the line, or nil on a screen that has none.
	Note *canvas.Text
	// Clipboard is where the button puts the line, or nil for a band that is
	// drawn rather than used: a picture that reached the clipboard of the machine
	// taking it would change something outside itself.
	Clipboard Clipboard
	// Confirm is how the band says the line was copied: its button says so,
	// unless a screen with other buttons that copy has its own way.
	Confirm func()

	scroll *Scroll
	band   fyne.CanvasObject
}

// Clipboard is where text copied from the window goes. A port rather than the
// toolkit's own, because a screen built to be rendered has no application behind
// it, and the toolkit's clipboard asks for one.
type Clipboard interface{ SetContent(string) }

// commandPrompt is what a terminal shows before a line, so that the line reads
// as one and is not mistaken for a sentence about it.
const commandPrompt = "$"

// NewCommandLine is the band before it has a line, which is hidden. offer and
// copied are the words of the button before and after it copied, clipboard is
// where it puts the line, or nil, and note is the sentence under the line or
// nil. beside are buttons for what else a person takes away from the screen,
// standing before the one that copies: the line gives up the width they need,
// since it moves sideways.
func NewCommandLine(offer, copied string, clipboard Clipboard, note *canvas.Text, beside ...*Button) *CommandLine {
	c := &CommandLine{Clipboard: clipboard, Note: note}
	c.Line = widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	c.Line.Wrapping = fyne.TextWrapOff
	// Centred inside the area as well as the area in the band: the area is
	// taller than the line, and a line laid at its top stands off the middle of
	// the mark and the button beside it.
	c.scroll = NewSideScroll(paint.Middle(c.Line))
	c.Copy = NewButton(offer, c.PutInClipboard)
	c.Copy.ShowIcon(paint.IconCopy)
	c.Copy.Confirmed = copied
	c.Confirm = c.Copy.Confirm

	buttons := c.Copy.OnScreen()
	if len(beside) > 0 {
		row := make([]fyne.CanvasObject, 0, len(beside)+1)
		for _, button := range beside {
			row = append(row, button.OnScreen())
		}
		buttons = paint.Row(palette.NameStepRelated, append(row, buttons)...)
	}
	var line fyne.CanvasObject = container.NewBorder(nil, nil,
		paint.Middle(paint.Mono(commandPrompt, palette.TypeBody, palette.TextAccent)),
		paint.Middle(buttons),
		paint.Middle(c.scroll))
	if note != nil {
		line = paint.Column(palette.NameStepHairline, line, note)
	}
	c.band = paint.Band(paint.BandAbove, palette.NameStepRelated, palette.NameStepMajor, line)
	c.band.Hide()
	return c
}

// SetText writes the line, shown from its start: a new line read from the
// middle would hide the verb, which is what says whether it is the line wanted.
// The same line written again stays where it was moved to, because screens
// write their line on every draw, and a person reading its end would otherwise
// be thrown back to its start by anything else on the screen changing.
//
// The band stands only while there is a line. A command with nothing to be about,
// such as one naming no file, is a command that refuses, and a band offering it
// to copy would offer exactly that.
func (c *CommandLine) SetText(line string) {
	if line == c.Line.Text {
		return
	}
	c.Line.SetText(line)
	c.scroll.Offset = fyne.Position{}
	c.scroll.Refresh()
	if line == "" {
		c.band.Hide()
		return
	}
	c.band.Show()
}

// PutInClipboard copies the line and says that it did.
//
// Saying so is not decoration: a clipboard cannot be seen, so a button that
// silently succeeded and one that silently did nothing look the same. A line
// that is not there, or that stands with its button out of reach because it
// carries an example name, is not copied.
func (c *CommandLine) PutInClipboard() {
	if c.Clipboard == nil || c.Line.Text == "" || c.Copy.Disabled() {
		return
	}
	c.Clipboard.SetContent(c.Line.Text)
	c.Confirm()
}

// OnScreen is the band.
func (c *CommandLine) OnScreen() fyne.CanvasObject { return c.band }
