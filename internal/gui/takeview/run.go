package takeview

import (
	"cmp"
	"time"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/damageparts"
	"github.com/donislawdev/qadatagenerator/internal/gui/outward"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/gui/requestparts"
	"github.com/donislawdev/qadatagenerator/internal/gui/running"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
	"github.com/donislawdev/qadatagenerator/internal/take"
)

// Start damages the file, which is what the button does.
//
// # Why this is exported
//
// The same reason Open and ChooseLayers are. Something outside this package has
// to reach the states of a run without anybody clicking: the guard holding what
// every screen draws, and the probe rendering them to pictures. It carries the
// whole state change rather than the drawing alone, so nothing outside can reach
// a state a person cannot.
//
// # Why a refused run is refused here as well as at the button
//
// The button is disabled while the settings would be refused, so this cannot be
// reached by a person. It is checked anyway, because the check is what makes the
// sentence "this screen never starts a run it said it would refuse" true of the
// screen rather than of one control on it.
func (v *View) Start() {
	if v.run.Busy() || v.refusedNow() {
		return
	}
	if v.readingNow() {
		// The file is being read again under a setting somebody has just
		// changed, so what this screen holds describes a file that is about to
		// be replaced. A run started from it would damage the file it was told
		// about a moment ago and write a manifest saying so. The button is
		// disabled for the length of a read, and this is the half that does not
		// depend on a control staying disabled.
		return
	}
	// Everything the run touches is taken now and by value, so that nothing it
	// reads can be changed while it is going on. The controls are frozen for
	// the same reason one level up, and this is the half that does not depend
	// on a control staying disabled.
	opened, settings, described := v.opened, v.asked(), v.described
	v.run.Begin(settings.Out, opened.Table().Rows,
		func(halt *background.Stopper, done func(take.Result, error)) {
			v.work.Run(func() (take.Result, error) {
				return opened.Corrupt(settings, described, halt, time.Now())
			}, done)
		})
}

// Stop asks a run in flight to end, which is what the other button does.
func (v *View) Stop() { v.run.Stop() }

// buildRun makes the run of this screen, once its buttons and its settings are
// there.
//
// Every setting is put out of reach for the length of one, and the button that
// chooses the file with them, for a reason of its own: the file is being read
// from, and choosing another one halfway would damage one file and describe
// another. Settings are otherwise alive from the moment the screen opens
// (DEC-245).
func (v *View) buildRun(folders outward.Folders) {
	v.damage = parts.NewPrimaryButton(v.text.T(i18n.TakeRun), v.Start)
	v.stop = parts.NewButton(v.text.T(i18n.TakeStop), v.Stop)
	v.run = running.Over[take.Result](running.Setup{
		Text: v.text, Work: v.work, Folders: folders,
		Start: v.damage, Stop: v.stop,
		// The button that chooses a file is the one control always in the tree.
		Anchor:   v.chooseFile,
		Settings: append(v.set.controls(), v.chooseFile),
		Going:    i18n.TakeRunning, Stopping: i18n.TakeRunStopping,
		Draw: v.drawRun,
	})
}

// drawRun draws the one action of the screen in the band, and whatever the
// last run left in the card.
//
// A read in flight keeps the button out of reach for a reason of its own: what
// stands on the screen describes the file as it was read a moment ago, and a run
// started from it would damage the file and then say, in a manifest, that it had
// been told something else.
func (v *View) drawRun() {
	v.action.Objects = []fyne.CanvasObject{v.run.Action(!v.refusedNow() && !v.readingNow())}
	v.action.Refresh()
	v.runBox.Objects = v.runContent()
	v.runBox.Refresh()
	// The plan stands in the card only while there is nothing newer to say:
	// a run going on, or what the last one did, takes its place, and the
	// heading over the card says which it is.
	heading := i18n.TakeHeadingPlan
	if len(v.runBox.Objects) > 0 {
		v.planBox.Hide()
		if !v.run.Busy() {
			heading = i18n.TakeHeadingResult
		}
	} else {
		v.planBox.Show()
	}
	v.cardHeading.Objects = []fyne.CanvasObject{v.heading(heading)}
	v.cardHeading.Refresh()
	// Last, and here rather than at each caller: every drawing of the card
	// ends in this one, so the column is laid out again after the plan, the
	// run, the reading and a file that could not be read alike (relay says
	// why the toolkit does not do it).
	v.relay()
}

// runContent is what the card says about a run: that one is going on, or what
// the last one left, or nothing while there has been none.
func (v *View) runContent() []fyne.CanvasObject {
	if v.run.Busy() {
		return []fyne.CanvasObject{v.run.Says()}
	}
	if said := v.outcome(); said != nil {
		return []fyne.CanvasObject{said}
	}
	return nil
}

// refusedNow reports whether the settings as they stand would be refused.
func (v *View) refusedNow() bool {
	if v.opened == nil {
		return true
	}
	asked := v.asked()
	return take.Check(asked, v.described).Refused() ||
		take.CheckOutput(v.path, asked).Refused() ||
		v.set.sends.Unfinished() || v.unfit(asked).Refused()
}

// unfit is what was typed that no run of this file could follow: what its columns
// hold, or where its records are sent.
func (v *View) unfit(asked take.Settings) requestparts.Refusal {
	return cmp.Or(v.set.typesRefused, v.set.sends.Refusal(), requestparts.Refused(v.opened.Accepts(asked)))
}

// outcome is what the last run left behind, or nothing when there has not been
// one.
func (v *View) outcome() fyne.CanvasObject {
	switch v.run.Stage() {
	case running.Wrote:
		return v.written()
	case running.Stopped:
		return paint.Column(palette.NameStepTight,
			paint.Headline(paint.IconInfo, palette.TextAccent, v.text.T(i18n.TakeResultStopped)),
			paint.Paragraph(v.text.T(i18n.TakeResultStoppedWhy)))
	case running.Failed:
		return paint.Column(palette.NameStepTight, v.run.WithFolder(
			paint.Headline(paint.IconWarn, palette.StateWarning, v.text.T(i18n.TakeResultFailed)),
			paint.Paragraph(v.inTheWay.Failure(v.run.Failure(), v.text.T(i18n.TakeSettingOverwrite))),
			paint.Paragraph(v.text.T(i18n.TakeResultFailedWhy)))...)
	default:
		return nil
	}
}

// written says what a finished run produced: the files and where, then what
// the damage did, every count and not only the applied one. The counts are the
// same block the recipe screen shows after a run with a policy (DEC-252), and
// their facts come from the run while the words are this window's.
func (v *View) written() fyne.CanvasObject {
	result := v.run.Result()
	lines := []fyne.CanvasObject{
		paint.Fact(v.text.T(i18n.TakeResultWritten),
			fault.Listed(result.Written)+" "+v.text.T(i18n.TakeResultIn)+" "+result.Out),
		// Under the sentence naming the folder, which is what it opens, and
		// above the counts.
		v.run.Folder(),
	}
	lines = append(lines, damageparts.Counts(v.text, result.Counts, result.Oversized,
		i18n.TakeResultNone, i18n.TakeNoneDo)...)
	lines = append(lines, v.set.sends.After(requestparts.Made{Sends: result.Sends, Dir: result.Out,
		All: result.Sent, Originals: result.SentAsItWas, Damaged: true})...)
	return paint.Column(palette.NameStepTight, lines...)
}
