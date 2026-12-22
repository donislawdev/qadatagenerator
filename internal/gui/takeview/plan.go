package takeview

import (
	"strconv"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/damageparts"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
	"github.com/donislawdev/qadatagenerator/internal/take"
)

// drawPlan answers what a run would do, or why it would not run at all.
//
// A refusal takes the place of the answer rather than standing beside it,
// because they answer the same question. Its first line names the setting that
// is wrong, so nothing is lost by not putting it against the control.
func (v *View) drawPlan() {
	v.planBox.Objects = []fyne.CanvasObject{v.planContent()}
	v.planBox.Refresh()
}

func (v *View) planContent() fyne.CanvasObject {
	asked := v.asked()
	if refused := take.Check(asked, v.described); refused.Refused() {
		return v.refusal(refused)
	}
	if refused := take.CheckOutput(v.path, asked); refused.Refused() {
		return v.refusal(refused)
	}
	planned, err := v.opened.Plan(asked, v.described)
	if err != nil {
		// Unreachable while Check above refuses every share the count cannot
		// read. A refusal with no words of its own says that it has none,
		// rather than the plan going blank.
		return v.refusal(take.Refusal{})
	}
	// The names stand in a column as wide as the longest kind this screen
	// offers rather than the longest ticked, so that ticking one does not move
	// the figures of the others.
	return paint.Column(palette.NameStepRelated,
		v.chosenRecords(planned),
		paint.Hairline(palette.LineQuiet),
		damageparts.PlanRows(v.text, planned.Planned, damageparts.NameWidth(v.text, v.set.layerCodes())),
		paint.Hairline(palette.LineQuiet),
		v.writes(planned),
		paint.Paragraph(v.text.T(i18n.TakePlanEveryOrder)))
}

// writes names the files a run would write and where, and under them the ones
// already there, the way the recipe screen does (UX-GUI-014).
//
// The answer about what is there may come later than the plan, from off the
// thread that draws, and then the whole screen is drawn again, because redraw
// is the one drawing that holds in every state the screen may be in by then.
func (v *View) writes(planned take.Plan) fyne.CanvasObject {
	writes := paint.Fact(v.text.T(i18n.TakePlanWrites),
		fault.Listed(planned.Writes)+" "+v.text.T(i18n.TakePlanWritesTo)+" "+planned.Out)
	there := v.inTheWay.Look(planned.Out, planned.Writes, v.redraw)
	if len(there) == 0 {
		return writes
	}
	return paint.Column(palette.NameStepTight, writes,
		paint.Marked(paint.IconWarn, palette.StateWarning, paint.Paragraph(
			v.inTheWay.Said(there, v.set.overwrite.Checked, v.text.T(i18n.TakeSettingOverwrite)))))
}

// chosenRecords says how many records of this file a run chooses and how many
// defects it orders in them, and why nothing would be damaged when that is
// none (UX-GUI-002).
//
// It stands first in the plan because it answers whether anything happens at
// all. The defects are labelled with the words the result uses for the same
// number, which the run then reports, since both are counted from the same
// draws (DEC-345).
//
// 🔴 With no record chosen the warning takes the place of the count of
// defects, which could only say nought. The card has to fit the column at the
// size the window opens in with the panel under it, measured on 2026-11-30 by
// TestEveryStateFitsTheWindowItOpensIn: with both and a warning of three
// sentences the screen asked for 798 points of a window of 780.
func (v *View) chosenRecords(planned take.Plan) fyne.CanvasObject {
	expected := planned.Expected
	lines := []fyne.CanvasObject{
		paint.Caption(v.text.T(i18n.TakePlanFile)),
		damageparts.Pair(v.text, i18n.TakePlanChosen, strconv.Itoa(expected.Chosen)+" "+
			v.text.T(i18n.TakePlanOf)+" "+strconv.Itoa(expected.Rows)),
	}
	switch {
	case expected.Rows == 0:
		return paint.Column(palette.NameStepTight,
			append(lines, damageparts.Warning(v.text, i18n.TakePlanNoRecords))...)
	case expected.Chosen == 0:
		return paint.Column(palette.NameStepTight,
			append(lines, damageparts.Warning(v.text, i18n.TakePlanNoneChosen, i18n.TakeNoneDo))...)
	}
	lines = append(lines, damageparts.Pair(v.text, i18n.TakeResultOrdered, strconv.Itoa(expected.Defects)))
	if expected.Unpartnered > 0 {
		lines = append(lines, damageparts.Unpartnered(v.text, expected.Unpartnered)...)
	}
	return paint.Column(palette.NameStepTight, lines...)
}
