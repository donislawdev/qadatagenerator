package inspectview

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
	"github.com/donislawdev/qadatagenerator/internal/inspect"
	"github.com/donislawdev/qadatagenerator/internal/inspect/words"
)

// buildCard makes the card under the table, empty: a column inside an area that
// scrolls, at a height fixed in lines of body type (InspectDetailLines says
// why fixed), set apart from the table by the step between groups.
func (v *View) buildCard() fyne.CanvasObject {
	v.cardBox = paint.Column(palette.NameStepRelated)
	v.card = parts.NewKeyScroll(v.cardBox)
	line := paint.BodyLine() + palette.StepOf(palette.NameStepRelated)
	tall := line * float32(palette.InspectDetailLines)
	return paint.Pad(palette.NameStepGroup, palette.NameStepHairline,
		palette.NameStepHairline, palette.NameStepHairline,
		paint.AtLeast(0, tall, paint.Card(palette.NameStepGroup, v.card.Framed())))
}

// drawCard fills the card with the value of the chosen row, or with the sentence
// saying how to choose one. A list of one value needs no choosing, so its card
// is about that value at once, which is what the command line prints for one
// value. The card is not there at all while the table is not, so no empty frame
// stands under a sentence about something else.
func (v *View) drawCard() {
	if v.cardBox == nil {
		return
	}
	if !v.answered || v.found.Empty() || v.found.Refused.Refused() || v.crashed != nil {
		v.foot.Hide()
		return
	}
	v.foot.Show()
	said := []fyne.CanvasObject{paint.Paragraph(v.text.T(i18n.InspectDetailChoose))}
	if at, shown := v.shownAnswer(); shown {
		said = v.about(at)
	}
	v.cardBox.Objects = said
	v.cardBox.Refresh()
}

// shownAnswer is the answer the card is about: the chosen row, or the only one.
func (v *View) shownAnswer() (int, bool) {
	all := len(v.found.Result.Answers)
	switch {
	case v.hasChosen && v.chosen < all:
		return v.chosen, true
	case all == 1:
		return 0, true
	}
	return 0, false
}

// about is what the card says of one value: its line and the value whole, what
// each kind it was read as says of it, and what it is made of where it reads as
// one kind, with whether it could belong to somebody.
func (v *View) about(at int) []fyne.CanvasObject {
	answer := v.found.Result.Answers[at]
	said := []fyne.CanvasObject{
		paint.Lead(paint.Strong(fmt.Sprintf(v.text.T(i18n.InspectHeadingLine), v.found.Line(at)),
			palette.TypeBody, palette.TextSecondary),
			paint.PadLeft(palette.NameStepRelated, paint.MonoCut(answer.Value, palette.TypeBody, palette.TextPrimary))),
	}
	read := v.readings(answer)
	broken, parted := inspect.Break(answer)
	var rows []words.Row
	if parted {
		rows = words.Rows(v.text, answer.Value, broken)
	}
	pieces := make([]fyne.CanvasObject, 0, len(rows)+len(rows))
	for _, row := range rows {
		pieces = append(pieces, paint.Text(row.Name, palette.TypeBody, palette.TextSecondary),
			paint.Row(palette.NameStepRelated, paint.Mono(row.Written, palette.TypeBody, palette.TextPrimary),
				paint.Text(row.Says, palette.TypeBody, palette.TextSecondary)))
	}
	// One form for the reading and the parts, so that the answer and every part
	// start at one edge, with a row of a gap between them. Two forms each set
	// their own column of labels, and wrapping a label to widen it takes away
	// the room the form gives a bare text (measured on the render of
	// 2026-12-16). Only a value read as one kind has parts.
	if len(read) > 0 && len(pieces) > 0 {
		read = append(read, paint.Gap(palette.NameStepHairline), paint.Gap(palette.NameStepHairline))
	}
	if cells := append(read, pieces...); len(cells) > 0 {
		said = append(said, container.New(layout.NewFormLayout(), cells...))
	} else {
		said = append(said, paint.Paragraph(ReasonOf(v.text, answer)))
	}
	if answer.Outcome == inspect.Ambiguous {
		said = append(said, paint.Paragraph(v.text.T(i18n.InspectDetailSeveral)))
	}
	if parted && broken.HarbourAsked {
		said = append(said, paint.Paragraph(v.text.T(words.Harbour(broken.Harbour))))
	}
	return said
}

// readings are the cells of a form saying what each kind a value was read as
// says of it: the kind beside the answer in its ink, and why under the answer,
// a kind to a pair of rows. A value no kind reads has none.
//
// Two rows of the form rather than one row holding a column, because the form
// sets a label against the middle of its row, and a label beside two lines
// stood between them rather than beside the answer it names (measured on the
// render of 2026-12-16).
func (v *View) readings(answer inspect.Answer) []fyne.CanvasObject {
	var cells []fyne.CanvasObject
	for _, reading := range answer.Readings {
		why := words.Sentence(reading.Verdict.Reason)
		if len(answer.Readings) == 1 {
			why = ReasonOf(v.text, answer)
		}
		outcome := reading.Outcome()
		cells = append(cells, paint.Strong(reading.Kind, palette.TypeBody, palette.TextPrimary),
			paint.Text(AnswerWord(v.text, outcome), palette.TypeBody, answerInk(outcome)))
		if why != "" {
			cells = append(cells, paint.Text("", palette.TypeBody, palette.TextPrimary), paint.Paragraph(why))
		}
	}
	return cells
}
