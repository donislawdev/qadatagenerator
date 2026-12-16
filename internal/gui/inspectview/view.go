// Package inspectview is the Check values screen (DEC-379): a field a person
// pastes values into, one to a line, and beside it the answer about each one,
// worked out while they type.
//
// # What the screen is made of
//
// The field is the first step and stands on the left, at the width of the
// longest value a person is likely to paste, with the choice of the kind every
// value is read as under it. The answers are the second step and take the rest
// of the width: a count in their heading, a table of a row a value, and under
// it a card saying what the value of the chosen row is made of. The line for a
// terminal stands at the foot, as on every screen that has one.
//
// Nothing here works anything out. What a check finds and every word said about
// it live in answers.go, which does not know the toolkit.
package inspectview

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
	"github.com/donislawdev/qadatagenerator/internal/inspect"
)

// Clipboard is where the line for a terminal goes.
type Clipboard interface{ SetContent(string) }

// View is the screen.
type View struct {
	text      i18n.Catalogue
	clipboard Clipboard

	// The field and the choice of the kind under it. anyKind is the words of
	// the first choice, which names no kind.
	field   *parts.Editor
	kinds   *parts.Select
	anyKind string

	// checks is the queue every check goes through, for the reasons the recipe
	// editor gives for its own: a value is typed one character at a time, and
	// the check of the text before the last character is a check nobody will
	// look at. checking is true while one is in flight.
	checks   *background.Latest
	checking bool
	// found is the last answer drawn, and answered says there is one: an empty
	// screen has none, which is not the same as a check that found nothing
	// wrong. crashed is a check that failed inside this program.
	found    Checked
	answered bool
	crashed  error
	// foundKind is the kind found was checked as, which the line for a
	// terminal names, since the choice under the field may have moved on.
	foundKind string

	// The table and what it is about. The table is built once and refreshed in
	// place on every answer, so that the row chosen in it and how far it is
	// scrolled outlive a keystroke in the field (rule 3 of the window).
	answersBox   *fyne.Container
	guideShown   fyne.CanvasObject
	table        *parts.KeyTable
	framedTable  fyne.CanvasObject
	tableFocused bool
	highlight    widget.TableCellID
	hasHighlight bool
	chosen       int
	hasChosen    bool
	tally        *fyne.Container
	foot         fyne.CanvasObject
	cardBox      *fyne.Container
	card         *parts.KeyScroll

	// The band at the foot. stdinNote is the line under the command that says
	// it reads the values from standard input, shown only when it does.
	commandBar *parts.CommandLine
	stdinNote  *canvas.Text
	command    fyne.CanvasObject

	content fyne.CanvasObject
}

// New builds the screen. work is where a check runs: a check reads nothing
// and writes nothing, and a long list still takes long enough to be kept off
// the thread that draws. clipboard is where the line for a terminal goes, or
// nothing for a screen drawn as a picture.
func New(text i18n.Catalogue, work background.Work, clipboard Clipboard) *View {
	view := &View{
		text: text, clipboard: clipboard,
		checks:     background.NewLatest(work.Read),
		answersBox: container.NewStack(), tally: container.NewStack(),
	}
	view.buildField()
	view.buildCommand()
	view.lay()
	view.draw()
	return view
}

// Content is the whole screen.
func (v *View) Content() fyne.CanvasObject { return v.content }

// buildField makes the field and the choice under it.
//
// The choice lists every kind a value can be checked as, in the panel the Quick
// value screen picks a kind from, with the name each kind has there beside it,
// so a kind is found by what a person calls it as well as by its code.
func (v *View) buildField() {
	v.field = parts.NewListEditor(func(string) { v.Recheck() })
	v.field.SetPlaceHolder(v.text.T(i18n.InspectPlaceholder))
	v.anyKind = v.text.T(i18n.InspectKindAny)
	checkable := inspect.Checkable()
	options := append([]string{v.anyKind}, checkable...)
	choices := make([]parts.Choice, 0, len(options))
	choices = append(choices, parts.Choice{Value: v.anyKind})
	for _, kind := range checkable {
		choices = append(choices, parts.Choice{Value: kind, Detail: v.text.T(i18n.KindKey(kind))})
	}
	v.kinds = parts.NewSelect(options, func(string) { v.Recheck() })
	v.kinds.SetChoices(choices, parts.PanelWords{
		Prompt:  v.text.T(i18n.QuickPickPrompt),
		Counted: v.text.T(i18n.QuickPickKinds),
		Matches: v.text.T(i18n.QuickPickMatches),
		Enter:   v.text.T(i18n.QuickPickEnter),
		Nothing: v.text.T(i18n.QuickPickNothing),
	})
	v.kinds.SetSelected(v.anyKind)
}

// kind is the kind chosen under the field, or nothing for the first choice.
func (v *View) kind() string {
	if v.kinds == nil || v.kinds.Selected == v.anyKind {
		return ""
	}
	return v.kinds.Selected
}

// lay puts the controls on the screen, apart from making them.
//
// 🔴 Every layout is given its objects in reading order, which is the order the
// keyboard walks them: the field, the choice under it, the table, the card, the
// button of the line at the foot. container.NewBorder appends its edges after
// its middle, which is the walk four screens of this window have paid for.
func (v *View) lay() {
	steps := paint.StepHeadings(v.text.T(i18n.InspectHeadingValues), v.text.T(i18n.InspectHeadingAnswers))
	valuesHeading := paint.Pad(palette.NameStepHairline, palette.NameStepRelated,
		palette.NameStepHairline, palette.NameStepHairline, steps[0])
	choice := paint.Pad(palette.NameStepGroup, palette.NameStepHairline,
		palette.NameStepHairline, palette.NameStepHairline,
		parts.WithNote(paint.FieldLabel(v.text.T(i18n.InspectLabelKind), v.kinds.OnScreen()),
			v.text.T(i18n.InspectNoteKind)))
	left := container.New(layout.NewBorderLayout(valuesHeading, choice, nil, nil),
		valuesHeading, v.field.Framed(), choice)
	// The field is as wide as the longest value it is meant to show on one
	// line, measured on its own face, beside its column of line numbers.
	shown := strings.Repeat("0", palette.InspectValueChars)
	wide := fyne.MeasureText(shown, palette.TypeSize(palette.TypeBody), fyne.TextStyle{Monospace: true}).Width
	values := paint.AtLeast(wide+v.field.Framed().MinSize().Width, 0, left)

	answersHeading := paint.Pad(palette.NameStepHairline, palette.NameStepRelated,
		palette.NameStepHairline, palette.NameStepHairline,
		paint.Trail(steps[1], paint.Middle(v.tally)))
	v.foot = v.buildCard()
	answers := container.New(layout.NewBorderLayout(answersHeading, v.foot, nil, nil),
		answersHeading, v.answersBox, v.foot)
	// Set apart from the field by the step between sections and by nothing
	// else, so that the heading of the second step stands on the line of the
	// first.
	right := paint.PadLeft(palette.NameStepSection, answers)

	columns := container.New(layout.NewBorderLayout(nil, nil, values, nil), values, right)
	body := paint.Pad(palette.NameStepSection, palette.NameStepSection,
		palette.NameStepMajor, palette.NameStepMajor, columns)
	band := paint.Band(paint.BandBelow, palette.NameStepGroup, palette.NameStepMajor,
		paint.Paragraph(v.text.T(i18n.PurposeInspect)+" "+v.text.T(i18n.InspectBoundary)))
	v.content = container.New(layout.NewBorderLayout(band, v.command, nil, nil), band, body, v.command)
}

// SetValues puts text in the field the way typing or pasting it does, which
// checks it. A picture of the screen reaches its states through this.
func (v *View) SetValues(text string) { v.field.SetText(text) }

// SetKind chooses the kind every value is read as, the way a pick from the
// list does, or the first choice for nothing.
func (v *View) SetKind(kind string) {
	if kind == "" {
		kind = v.anyKind
	}
	v.kinds.SetSelected(kind)
}

// Choose picks a row of the answers the way a click on it does, counted from
// nought. A row the answers do not have picks nothing.
func (v *View) Choose(row int) {
	if v.table == nil || row < 0 || row >= len(v.found.Result.Answers) {
		return
	}
	// The first column, so that a table wider than its place scrolls to its
	// left edge rather than to the middle of the row.
	v.table.Select(widget.TableCellID{Row: row, Col: columnLine})
}

// Recheck checks what the field holds now, as the kind chosen under it.
//
// An empty field is not a list with nothing wrong in it, so it gets no check:
// the screen goes back to what it says before anything is pasted, and a check
// still going on is forgotten, or its answer would arrive later and be drawn
// over the empty screen.
//
// 🔴 An answer already on the screen STAYS there until the next one arrives, for
// the reason the recipe editor found on 2026-10-21: replacing it with a
// sentence saying a check is going on, on every keystroke, made the whole
// screen blink once a letter. The sentence is for the first check, when there
// is nothing yet to keep.
func (v *View) Recheck() {
	if v.content == nil {
		// Asked while the controls are still being built: choosing the first
		// kind calls this before there is a card or a line to draw into.
		return
	}
	text, kind := v.field.Text, v.kind()
	if strings.TrimSpace(text) == "" {
		v.checks.Forget()
		v.checking, v.answered, v.found, v.crashed = false, false, Checked{}, nil
		v.draw()
		return
	}
	v.checking = true
	if !v.answered && v.crashed == nil {
		v.draw()
	}
	v.checks.Ask(func(*background.Stopper) func() {
		found := Check(text, kind)
		return func() {
			v.checking, v.answered, v.found, v.crashed = false, true, found, nil
			v.foundKind = kind
			v.keepChoice()
			v.draw()
		}
	}, func(err error) func() {
		return func() {
			v.checking, v.answered, v.found, v.crashed = false, false, Checked{}, err
			v.draw()
		}
	})
}

// keepChoice lets go of the row chosen in the table when the new answer has no
// such row, and keeps it otherwise, so that typing at the end of a long list
// leaves the card about the row somebody was reading.
func (v *View) keepChoice() {
	if v.hasChosen && v.chosen >= len(v.found.Result.Answers) {
		v.hasChosen = false
	}
	if v.hasHighlight && v.highlight.Row >= len(v.found.Result.Answers) {
		v.hasHighlight = false
	}
}

// draw puts on the screen whatever it has to say now.
func (v *View) draw() {
	v.drawAnswers()
	v.drawTally()
	v.drawCard()
	v.drawCommand()
	if v.answered {
		v.field.MarkLines(v.found.FailingLines())
		return
	}
	v.field.MarkLines(nil)
}
