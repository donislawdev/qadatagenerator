package takeview

import (
	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/damageparts"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/requestparts"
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
	if refused := v.unfit(asked); refused.Refused() {
		return refused.OnScreen(v.text)
	}
	if v.set.sends.Unfinished() {
		return v.set.sends.Missing()
	}
	planned, err := v.opened.Plan(asked, v.described)
	if err != nil {
		// Unreachable while everything above refuses first. Said in the words of
		// the mode rather than the plan going blank.
		return requestparts.Refused(err).OnScreen(v.text)
	}
	// The names stand in a column as wide as the longest kind this screen
	// offers rather than the longest ticked, so that ticking one does not move
	// the figures of the others.
	lines := []fyne.CanvasObject{
		damageparts.Choice(v.text, planned.Planned, choiceWords),
		paint.Hairline(palette.LineQuiet),
		damageparts.PlanRows(v.text, planned.Planned, damageparts.NameWidth(v.text, v.set.layerCodes())),
		paint.Hairline(palette.LineQuiet),
		v.writes(planned),
	}
	lines = append(lines, v.set.sends.Before(requestparts.Told{Sends: planned.Sends, Damages: true, Copies: true})...)
	return paint.Column(palette.NameStepRelated, append(lines, paint.Paragraph(v.text.T(i18n.TakePlanEveryOrder)))...)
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

// choiceWords is what this screen calls the file it damages.
var choiceWords = damageparts.ChoiceWords{
	Data: i18n.TakePlanFile, Chosen: i18n.TakePlanChosen,
	None: i18n.TakePlanNoRecords, NoneChosen: []i18n.Key{i18n.TakePlanNoneChosen, i18n.TakeNoneDo},
}
