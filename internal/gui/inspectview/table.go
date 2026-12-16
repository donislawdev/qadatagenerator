package inspectview

import (
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
	"github.com/donislawdev/qadatagenerator/internal/inspect"
)

// columns are the headings of the answers table in column order, each with the
// sentence saying what it holds, which the screen shows before there is
// anything in the field. One list rather than two, for the reason the manifest
// browser gives for its own: a column added to one of two lists kept in order
// by hand is how the two come apart.
var columns = []struct{ Name, Holds i18n.Key }{
	{i18n.InspectColumnLine, i18n.InspectWaitLine},
	{i18n.InspectColumnValue, i18n.InspectWaitValue},
	{i18n.InspectColumnKind, i18n.InspectWaitKind},
	{i18n.InspectColumnAnswer, i18n.InspectWaitAnswer},
	{i18n.InspectColumnWhy, i18n.InspectWaitWhy},
}

// The place of each column in columns, so that a cell says which column it
// draws by name rather than by a number that moves when a column is added.
const (
	columnLine = iota
	columnValue
	columnKind
	columnAnswer
	columnWhy
)

// answerInks are the inks of every answer. The word says the answer and the ink
// repeats it, because the colours that carry meaning here differ in hue more
// than in lightness, and a person who does not tell hues apart reads the word.
// Not checked is quiet, since nothing was found wrong with it, and the two
// answers that ask a person to look again share the ink of a warning.
var answerInks = map[inspect.Outcome]string{
	inspect.Valid:        palette.StateSuccess,
	inspect.Invalid:      palette.StateDanger,
	inspect.Unchecked:    palette.TextSecondary,
	inspect.Unrecognised: palette.StateWarning,
	inspect.Ambiguous:    palette.StateWarning,
}

// answerInk is the ink of one answer, and the ink of a warning for an answer
// with none, for the reason AnswerWord gives.
func answerInk(outcome inspect.Outcome) string {
	if ink, found := answerInks[outcome]; found {
		return ink
	}
	return palette.StateWarning
}

// drawAnswers puts in the slot under the heading of the answers what the screen
// has to say about them: the table, or in its place what stands there before
// any value, during the first check, after a refusal and after a crash.
func (v *View) drawAnswers() {
	var shown fyne.CanvasObject
	switch {
	case v.crashed != nil:
		shown = v.told(paint.IconAlert, palette.StateDanger, v.text.T(i18n.InspectCrashed))
	case !v.answered && v.checking:
		shown = container.NewVBox(paint.Paragraph(v.text.T(i18n.InspectChecking)))
	case !v.answered || v.found.Empty():
		shown = v.guide()
	case v.found.Refused.Refused():
		shown = v.told(paint.IconAlert, palette.StateWarning, RefusalSentence(v.text, v.found.Refused))
	default:
		shown = v.tableShown()
	}
	if len(v.answersBox.Objects) == 1 && v.answersBox.Objects[0] == shown {
		return
	}
	v.answersBox.Objects = []fyne.CanvasObject{shown}
	v.answersBox.Refresh()
}

// told is a sentence in a card with a shape beside it, for what stands in place
// of the table: a refusal or a crash. A card hugging its sentence rather than a
// frame filling the slot, for the reason the take screen measured: an empty
// framed rectangle reads as a failure where free space reads as room.
func (v *View) told(icon, ink, words string) fyne.CanvasObject {
	return container.NewVBox(paint.Card(palette.NameStepGroup,
		paint.Marked(icon, ink, paint.Paragraph(words))))
}

// guide is what stands where the table will be before the field holds a value:
// a sentence saying what will appear, and each column with what it holds.
// Built once, because it says the same thing every time it is shown.
func (v *View) guide() fyne.CanvasObject {
	if v.guideShown != nil {
		return v.guideShown
	}
	cells := make([]fyne.CanvasObject, 0, len(columns)+len(columns))
	for _, column := range columns {
		cells = append(cells, paint.Strong(v.text.T(column.Name), palette.TypeBody, palette.TextPrimary))
		cells = append(cells, paint.Paragraph(v.text.T(column.Holds)))
	}
	v.guideShown = container.NewVBox(paint.Card(palette.NameStepGroup, paint.Column(palette.NameStepRelated,
		paint.Paragraph(v.text.T(i18n.InspectWait)),
		container.New(layout.NewFormLayout(), cells...))))
	return v.guideShown
}

// tableShown is the table, built the first time there are answers and
// refreshed in place after that.
func (v *View) tableShown() fyne.CanvasObject {
	if v.table == nil {
		v.table = v.buildTable()
		v.framedTable = paint.AtLeast(0, rowsAtLeast(), v.table.Framed())
		return v.framedTable
	}
	v.table.Refresh()
	return v.framedTable
}

// buildTable is the answers, as a table.
//
// The toolkit's table, through the extension that says when the keyboard
// arrives and leaves, for the reasons the manifest browser arrived at: columns
// that line up, a heading that belongs to it, and cells built only for the rows
// in sight, which is what lets a hundred thousand answers cost what twenty do.
// The card under it follows it the way that screen's card follows its table:
// the keyboard selects as it moves and the pointer selects by a click.
func (v *View) buildTable() *parts.KeyTable {
	answers := parts.NewKeyTable(
		func() (int, int) { return len(v.found.Result.Answers), len(columns) },
		func() fyne.CanvasObject { return paint.TableCell() },
		func(cell widget.TableCellID, object fyne.CanvasObject) {
			words, ink, style := v.cellOf(cell)
			paint.SetTableCellIn(object, words, ink, style)
		},
		func(has bool) { v.tableFocused = has },
	)
	answers.ShowHeaderColumn = false
	answers.CreateHeader = func() fyne.CanvasObject { return paint.TableCell() }
	answers.UpdateHeader = func(cell widget.TableCellID, object fyne.CanvasObject) {
		if cell.Col >= 0 && cell.Col < len(columns) {
			paint.SetTableCellIn(object, v.text.T(columns[cell.Col].Name), palette.TextSecondary,
				fyne.TextStyle{Bold: true})
		}
	}
	answers.OnHighlighted = func(cell widget.TableCellID) {
		answers.Select(cell)
		v.choose(answers, cell)
	}
	answers.OnSelected = func(cell widget.TableCellID) { v.choose(answers, cell) }
	answers.Widths(v.widths(), columnWhy)
	return answers
}

// cellOf is what one cell says, in which ink and which style.
func (v *View) cellOf(cell widget.TableCellID) (words, ink string, style fyne.TextStyle) {
	all := v.found.Result.Answers
	if cell.Row < 0 || cell.Row >= len(all) {
		return "", palette.TextPrimary, fyne.TextStyle{}
	}
	answer, style := all[cell.Row], v.cellStyle(cell)
	switch cell.Col {
	case columnLine:
		return strconv.Itoa(v.found.Line(cell.Row)), palette.TextSecondary, style
	case columnValue:
		// Monospaced, so that two values of one kind put their digits under
		// each other, which is how a person compares them.
		style.Monospace = true
		return answer.Value, palette.TextPrimary, style
	case columnKind:
		return KindsOf(answer), palette.TextSecondary, style
	case columnAnswer:
		return AnswerWord(v.text, answer.Outcome), answerInk(answer.Outcome), style
	}
	return ReasonOf(v.text, answer), palette.TextPrimary, style
}

// cellStyle marks the one cell the keyboard stands on, by weight and a line
// under the words, for the reason the manifest browser measured: a fill bright
// enough to be seen behind the words is a fill the words can no longer be read
// on.
func (v *View) cellStyle(cell widget.TableCellID) fyne.TextStyle {
	if v.tableFocused && v.hasHighlight && v.highlight == cell {
		return fyne.TextStyle{Bold: true, Underline: true}
	}
	return fyne.TextStyle{}
}

// widths are the columns, each as wide as the widest thing it can hold, its
// heading among them, measured in the weight the keyboard's mark gives a cell.
// The column of reasons takes whatever the others leave, never less than its
// floor.
//
// Measured rather than written, because every column but two holds a closed
// set: the line numbers up to the most values one check takes, the kinds, and
// the answers. A width worked out from what the column holds stays right when
// a kind is added or the words are translated.
func (v *View) widths() []float32 {
	bold := fyne.TextStyle{Bold: true}
	widest := func(column int, style fyne.TextStyle, held ...string) float32 {
		width := paint.TableCellWidth(v.text.T(columns[column].Name), bold)
		for _, words := range held {
			width = max(width, paint.TableCellWidth(words, style))
		}
		return width
	}
	said := make([]string, 0, len(answerWords))
	for _, key := range answerWords {
		said = append(said, v.text.T(key))
	}
	return []float32{
		widest(columnLine, bold, strconv.Itoa(inspect.MaxValues)),
		widest(columnValue, fyne.TextStyle{Bold: true, Monospace: true},
			strings.Repeat("0", palette.InspectCellChars)),
		widest(columnKind, bold, inspect.Checkable()...),
		widest(columnAnswer, bold, said...),
		palette.InspectWhyFloor,
	}
}

// rowsAtLeast is the least height the table asks the window for: its heading
// and as many rows as the manifest browser's table asks for, for the reason
// given there (EntryRowsAtLeast). One cell is measured rather than assumed.
func rowsAtLeast() float32 {
	cell := paint.TableCell()
	paint.SetTableCell(cell, "0")
	height := cell.MinSize().Height
	between := palette.StepOf(palette.NameStepTight)
	rows := float32(palette.EntryRowsAtLeast)
	return height + rows*height + rows*between
}

// choose makes one cell the one the table is about: the keyboard's mark moves to
// it and the card says what its value is made of. The toolkit redraws the cell
// it leaves and the cell it arrives at before it says where it arrived, so the
// mark is moved by hand here, or it trails one key behind (the manifest
// browser's choose says the same).
func (v *View) choose(answers *parts.KeyTable, cell widget.TableCellID) {
	if cell.Row < 0 || cell.Row >= len(v.found.Result.Answers) {
		return
	}
	if v.hasHighlight && v.highlight == cell && v.hasChosen && v.chosen == cell.Row {
		return
	}
	previous, had := v.highlight, v.hasHighlight
	v.highlight, v.hasHighlight = cell, true
	if had && previous != cell {
		answers.RefreshItem(previous)
	}
	answers.RefreshItem(cell)
	if v.hasChosen && v.chosen == cell.Row {
		return
	}
	v.chosen, v.hasChosen = cell.Row, true
	v.card.ScrollToTop()
	v.drawCard()
}

// drawTally fills the end of the heading of the answers with how many values got
// each answer: the valid and the not valid always, the rest when there are any.
// A count that asks for attention is in its ink only when it is not nought.
func (v *View) drawTally() {
	var said fyne.CanvasObject = layout.NewSpacer()
	if v.answered && !v.found.Empty() && !v.found.Refused.Refused() {
		sum := v.found.Result.Summary()
		counts := []paint.Count{
			v.count(sum.Valid, inspect.Valid, palette.TextSecondary),
			v.count(sum.Invalid, inspect.Invalid, attention(sum.Invalid, palette.StateDanger)),
		}
		for _, other := range []struct {
			many    int
			outcome inspect.Outcome
		}{{sum.Unchecked, inspect.Unchecked}, {sum.Unrecognised, inspect.Unrecognised},
			{sum.Ambiguous, inspect.Ambiguous}} {
			if other.many > 0 {
				counts = append(counts, v.count(other.many, other.outcome, answerInk(other.outcome)))
			}
		}
		said = paint.Counts(counts...)
	}
	v.tally.Objects = []fyne.CanvasObject{said}
	v.tally.Refresh()
}

// count is one count of the tally: the number and the word of the answer.
func (v *View) count(many int, outcome inspect.Outcome, ink string) paint.Count {
	return paint.Count{Words: strconv.Itoa(many) + " " + AnswerWord(v.text, outcome), Ink: ink}
}

// attention is the ink of a count that matters when it is not nought, and the
// quiet ink when it is: "0 not valid" in red would be an alarm about nothing.
func attention(many int, ink string) string {
	if many == 0 {
		return palette.TextSecondary
	}
	return ink
}
