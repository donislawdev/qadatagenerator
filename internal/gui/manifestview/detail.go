package manifestview

import (
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/responsejson"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// The card under the table reads out one entry in full.
//
// # Why a card rather than a column of the table
//
// The sentences an entry carries - why it could not be applied, the value
// before and after, what the application did and how that compares - are as
// long as somebody's data, and a column for them is a judgement about how much
// to show. The column that held them had 720 units in a table the window hands
// 828, so it was never on the screen (DEC-247). Here they have the width of the
// window to wrap in, one entry at a time, and the table keeps to what fits in a
// cell.
//
// # What it says when there is no entry to read out
//
// What to do. Point eight of the GUI checklist: an empty card reads as a fault
// in the program, and this one is the first thing under the table a person
// meets on opening the screen.
//
// # One thing at a time, and a heading saying which (DEC-249)
//
// The card reads out an entry OR the envelope of the run, never both, and the
// heading over it names the one it holds. It is the card of the take screen
// again, which holds the plan of a run or what the last one did (DEC-245):
// both together were taller than the room there was, and there as here the
// heading is what keeps a person from reading one as the other. Choosing an
// entry, by a click or by the keyboard, puts the entry back.

// drawDetail fills the card with the one thing it says, and its heading with
// what that is.
func (v *View) drawDetail() {
	v.head.draw(v.held(), len(v.screen.Limits), v.screen.NeverAnswered)
	var blocks []fyne.CanvasObject
	switch {
	case v.Reading():
		blocks = []fyne.CanvasObject{paint.Paragraph(v.text.T(i18n.ManifestReading))}
	case v.held() == cardUnread:
		// The sentence names the failure and the failure names itself, so the
		// two together say whose fault it is without this screen deciding.
		// Which of the two files it was decides the first half: a response
		// refused for rows that do not fit was read, and "could not be read
		// as a manifest" said of it was wrong about which file it was.
		said := i18n.ManifestUnreadable
		if v.reads.lost(theResponse) {
			said = i18n.ManifestUnreadableResponse
		}
		// Joined by a colon and closed with a full stop, because the reason
		// is written to follow other words and begins in lower case: after a
		// full stop of its own it read as a sentence without its capital, and
		// raising its first letter could change a path it begins with.
		blocks = []fyne.CanvasObject{told(Line{
			Text: sentence(v.text.T(said) + ": " + fault.Says(v.reads.failed)), Color: palette.StateDanger})}
	case v.showing == cardRun:
		blocks = v.runBlocks()
	case v.showing == cardLimits:
		blocks = v.limitBlocks()
	case v.showing == cardUnanswered:
		blocks = v.unansweredBlocks()
	case v.showing == cardFormat:
		blocks = v.formatBlocks()
	case !v.hasPromise:
		blocks = []fyne.CanvasObject{paint.Paragraph(v.text.T(i18n.ManifestDetailWait))}
	case !v.hasSelected || v.selected >= len(v.screen.Rows) || !v.isListed(v.selected):
		// An entry the chooser over the table leaves out is not read out: the
		// card would be about a row nobody can see. It stays chosen, and comes
		// back with its mark when a choice lists it again.
		blocks = []fyne.CanvasObject{paint.Paragraph(v.text.T(i18n.ManifestDetailSelect))}
	default:
		blocks = v.entry(v.selected, v.screen.Rows[v.selected])
	}
	v.detailBox.Objects = []fyne.CanvasObject{paint.Column(palette.NameStepHairline, blocks...)}
	v.detailBox.Refresh()
}

// unansweredBlocks is the records the response never answered for: what that
// means, then one line per table naming the rows.
//
// A manifest of 0.1 over several tables can count them and not name them, and
// the card says so rather than standing empty under a heading that promised
// rows.
func (v *View) unansweredBlocks() []fyne.CanvasObject {
	blocks := []fyne.CanvasObject{paint.Paragraph(v.text.T(i18n.ManifestUnansweredSaid))}
	if len(v.screen.Unanswered) == 0 {
		return append(blocks, paint.Paragraph(v.text.T(i18n.ManifestUnansweredUncounted)))
	}
	for _, line := range v.screen.Unanswered {
		blocks = append(blocks, told(line))
	}
	return blocks
}

// formatBlocks is what a response file holds: what it is, a record of two rows
// as somebody would write one, and what else it can say.
//
// The record is the one the help of verify shows, and it names the table of
// each row when the manifest open has several, since that file needs it and a
// file for one table does not.
func (v *View) formatBlocks() []fyne.CanvasObject {
	entity := ""
	if tables := v.promised.Run().Entities; len(tables) > 1 {
		entity = tables[0].Name
	}
	return []fyne.CanvasObject{
		paint.Paragraph(v.text.T(i18n.ManifestFormatIntro)),
		code(responsejson.Example(entity)),
		paint.Paragraph(v.text.T(i18n.ManifestFormatAfter)),
		paint.Paragraph(v.text.T(i18n.ManifestFormatTables)),
		paint.Paragraph(v.text.T(i18n.ManifestFormatSpec)),
	}
}

// code is lines of a file as somebody would type them, in the type the
// terminal line is set in.
//
// One rich text with a segment a line, broken anywhere rather than at a space.
// A line of a record can be longer than the card is wide, a table name being
// whatever a recipe called it, and a piece of canvas text would then ask the
// window to grow by the width of the line.
func code(lines []string) fyne.CanvasObject {
	segments := make([]widget.RichTextSegment, 0, len(lines))
	for _, line := range lines {
		segments = append(segments, &widget.TextSegment{Text: line, Style: widget.RichTextStyle{
			ColorName: fyne.ThemeColorName(palette.TextAccent),
			SizeName:  fyne.ThemeSizeName(palette.TypeBody),
			TextStyle: fyne.TextStyle{Monospace: true},
		}})
	}
	text := widget.NewRichText(segments...)
	text.Wrapping = fyne.TextWrapBreak
	return text
}

// entry is one entry read out: the damage and where it landed with its number,
// then every sentence the entry carries beyond its four cells.
func (v *View) entry(at int, row Row) []fyne.CanvasObject {
	place := between + row.Place + between +
		v.text.T(i18n.ManifestDetailEntry) + " " + strconv.Itoa(at+1) + " " +
		v.text.T(i18n.ManifestFactsOf) + " " + strconv.Itoa(len(v.screen.Rows))
	blocks := []fyne.CanvasObject{paint.Row(palette.NameStepTight,
		paint.Strong(row.Mutator, palette.TypeBody, palette.TextPrimary),
		paint.Text(place, palette.TypeBody, palette.TextSecondary))}
	for _, line := range row.Detail() {
		blocks = append(blocks, told(line))
	}
	return blocks
}

// told is a sentence with the shape its ink asks for beside it: a warning
// sign for what needs attention, a check for what agreed, and nothing for a
// plain fact.
//
// The shape rather than the colour on its own, for the reason measured for
// this palette: the colours that carry meaning differ in hue while barely
// differing in lightness, so somebody who does not separate hues sees one
// shade of grey.
func told(line Line) fyne.CanvasObject {
	var words fyne.CanvasObject
	if len(line.Marked) > 0 {
		words = markedParagraph(line)
	} else {
		words = inked(line.Text, line.Color)
	}
	switch line.Color {
	case palette.StateDanger:
		return paint.Marked(paint.IconAlert, palette.StateDanger, words)
	case palette.StateWarning:
		return paint.Marked(paint.IconWarn, palette.StateWarning, words)
	case palette.StateSuccess:
		return paint.Marked(paint.IconCheck, palette.StateSuccess, words)
	}
	return words
}

// inked is a sentence that wraps to the width it is given, in the ink the model
// asked for.
//
// 🔴 The ink is a colour name the theme answers for, given to the label by
// way of a rich text segment rather than a label's importance, because a label
// knows five importances and this screen needs the warning and danger tokens
// on a wrapping sentence. A rich text wraps like a label does.
func inked(words, ink string) fyne.CanvasObject {
	switch ink {
	case palette.TextSecondary:
		return paint.Paragraph(words)
	case "", palette.TextPrimary:
		label := widget.NewLabel(words)
		label.Wrapping = fyne.TextWrapWord
		label.SizeName = fyne.ThemeSizeName(palette.TypeBody)
		return container.NewStack(label)
	}
	text := widget.NewRichText(segmentOf(Line{Text: words, Color: ink}))
	text.Wrapping = fyne.TextWrapWord
	return container.NewStack(text)
}
