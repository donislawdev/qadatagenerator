// Package damageparts is what a screen says about damage it orders: what each
// kind of damage is called, which extra form of the manifest a run exports, how
// much of an order this build carries out, how far a run in flight has got, and
// what a finished run did with it.
//
// # Why a package of its own rather than a part of either screen
//
// Two screens order damage since 2026-09-24: the one that damages somebody
// else's file and the one that generates from a recipe with a policy (DEC-252).
// Everything here was written once, on the first of them, and the second needed
// every piece of it. A copy would be the drift the rule about changing a look in
// one place exists to prevent: the day the counts gained a line, one screen
// would say it and the other would not, and both would look finished.
//
// # What is deliberately not here
//
// Anything a screen owns: its settings, its card, its sentences about itself.
// This package says the same facts the same way on every screen that shows them
// and nothing else, the way internal/damage works them out the same way for
// every mode.
package damageparts

import (
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/manifestexport"
	"github.com/donislawdev/qadatagenerator/internal/damage"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// nameOfLayer is what each kind of damage is called on screen.
//
// # Why this exists at all
//
// Until 2026-09-08 the tick boxes were labelled L0, L1, L2 and so on, which is
// how the catalogue files them and tells a person opening this window nothing.
// The handbook says outright that an internal term never reaches a label, and
// docs/08 describes the take screen as a person choosing "field format" and
// "value meaning". The code and the document disagreed, and the code was the
// one that was wrong.
//
// # Why the code stays beside the name
//
// It is what --layers takes in a terminal, what a policy in a recipe names and
// what the manifest reports back, so dropping it would cut the window off from
// all three. A person who reads the manifest afterwards has to be able to match
// what they ordered to what it says.
//
// 🔴 This map is CLOSED against the catalogue by a test. A kind of damage with
// no name here would otherwise fall back to its bare code and look, on screen,
// exactly like the thing this map was written to remove.
var nameOfLayer = map[string]i18n.Key{
	"L0":  i18n.TakeLayerBytes,
	"L1":  i18n.TakeLayerStructure,
	"L2":  i18n.TakeLayerFormat,
	"L3":  i18n.TakeLayerMeaning,
	"L4":  i18n.TakeLayerBetween,
	"L5":  i18n.TakeLayerAcross,
	"UNI": i18n.TakeLayerUnicode,
	"REV": i18n.TakeLayerUnusual,
}

// LayerLabel is one kind of damage named, with its code beside it.
//
// A code with no name falls back to the bare code rather than to an empty
// label. It is the wrong label and it is still a label, which is the better of
// the two failures a person can be handed.
func LayerLabel(text i18n.Catalogue, code string) string {
	key, named := nameOfLayer[code]
	if !named {
		return code
	}
	return fmt.Sprintf(text.T(i18n.TakeLayerCode), text.T(key), code)
}

// LayerName is one kind of damage named without its code, for a place that
// shows the code already, such as the list of what can be written in a
// recipe's policy. A code with no name falls back to itself, as above.
func LayerName(text i18n.Catalogue, code string) string {
	key, named := nameOfLayer[code]
	if !named {
		return code
	}
	return text.T(key)
}

// nameOfPerRow is how many defects one record may carry, said in words.
//
// Same reason as the map of layers and the same closing test: the engine takes
// exactly_one and any, and a list offering those two spellings asks somebody
// to read a settings file in order to use a window. It moved here from the
// take screen on 2026-11-24, when the recipe editor began to offer the same
// two values.
var nameOfPerRow = map[string]i18n.Key{
	"exactly_one": i18n.TakePerRowExactlyOne,
	"any":         i18n.TakePerRowAny,
}

// PerRowLabel is one such setting named, or the bare value if nothing names it,
// for the reason given at LayerLabel.
func PerRowLabel(text i18n.Catalogue, value string) string {
	key, named := nameOfPerRow[value]
	if !named {
		return value
	}
	return text.T(key)
}

// FormChoices is every extra form of the manifest, with the absence of one named
// rather than left blank.
//
// A list whose first entry is empty asks a person to work out what empty means,
// and the answer here is a real option with a name of its own.
func FormChoices(text i18n.Catalogue) []string {
	return append([]string{text.T(i18n.TakeSettingNone)}, manifestexport.Forms()...)
}

// FormNamed turns what was picked back into what a run takes, where the name
// for no export is a word on screen and an empty setting underneath.
func FormNamed(text i18n.Catalogue, picked string) string {
	if picked == text.T(i18n.TakeSettingNone) {
		return ""
	}
	return picked
}

// NameWidth is the width of a column holding these kinds of damage by name, so
// that the figures beside them line up and can be compared down a card.
//
// A screen whose list of kinds changes under a person passes every kind it
// offers rather than the ones ordered, so that ticking one does not move the
// figures of the others.
//
// 🔴 Measured on the name as PlanRows draws it, in the heavier weight. It was
// measured by paint.OptionNameWidth, which measures the regular weight a picker
// draws its options in, so the column came out narrower than any heavy name in
// it. Nothing showed on the take screen, where the widest of all eight kinds
// hid the difference, and the figures of the recipe screen, which measures only
// the two kinds a policy names, stood three pixels apart on the first render.
func NameWidth(text i18n.Catalogue, codes []string) float32 {
	widest := float32(0)
	for _, code := range codes {
		widest = max(widest, planName(text, code).MinSize().Width)
	}
	return widest
}

// planName is one kind of damage as a row of the plan names it.
func planName(text i18n.Catalogue, code string) *canvas.Text {
	return paint.Strong(LayerLabel(text, code), palette.TypeBody, palette.TextPrimary)
}

// ChoiceWords is what one screen calls the data it is about to damage: a file of
// records on one, a dataset of rows a recipe makes on the other.
type ChoiceWords struct {
	// Data heads the block, and Chosen labels how many of its rows are picked.
	Data   i18n.Key
	Chosen i18n.Key
	// None is why nothing would be damaged when there is no row at all, and
	// NoneChosen when the share picks none, with what to do about it.
	None       i18n.Key
	NoneChosen []i18n.Key
}

// Choice says how many rows of the data a run chooses and how many defects it
// orders in them, or why nothing would be damaged when that is none
// (UX-GUI-002).
//
// It stands first in a plan because it answers whether anything happens at all.
// The defects are labelled with the words the result uses for the same number,
// which the run then reports, since both are counted from the same draws
// (DEC-345).
//
// 🔴 The warning takes the place of the count of defects, which could only say
// nought. The card of the take screen has to fit the column at the size the
// window opens in with the panel under it, measured on 2026-11-30 by
// TestEveryStateFitsTheWindowItOpensIn: with both and a warning of three
// sentences the screen asked for 798 points of a window of 780.
//
// Damage that is not possible on this data is asked about before the share,
// because raising the share would not help and that warning says to raise it.
func Choice(text i18n.Catalogue, planned damage.Planned, words ChoiceWords) fyne.CanvasObject {
	expected := planned.Expected
	lines := []fyne.CanvasObject{
		paint.Caption(text.T(words.Data)),
		Pair(text, words.Chosen, strconv.Itoa(expected.Chosen)+" "+
			text.T(i18n.TakePlanOf)+" "+strconv.Itoa(expected.Rows)),
	}
	switch {
	case expected.Rows == 0:
		lines = append(lines, Warning(text, words.None))
	case planned.NoneCanHappen():
		lines = append(lines, Warning(text, i18n.TakePlanNonePossible))
	case expected.Chosen == 0:
		lines = append(lines, Warning(text, words.NoneChosen...))
	default:
		lines = append(lines, Pair(text, i18n.TakeResultOrdered, strconv.Itoa(expected.Defects)))
	}
	return paint.Column(palette.NameStepTight, lines...)
}

// PlanRows says, for each layer named, how many of its kinds of damage this data
// can carry: the name, and "3 of 9" in figures, because a figure is what
// somebody compares across rows.
//
// It is the same answer a dry run gives in a terminal, worked out by the same
// walk over the catalog, so the screens say it in the words of the window and
// with the same numbers.
func PlanRows(text i18n.Catalogue, planned damage.Planned, names float32) fyne.CanvasObject {
	rows := []fyne.CanvasObject{paint.Caption(text.T(i18n.TakePlanCarried))}
	for _, layer := range planned.ByLayer {
		rows = append(rows, paint.Row(palette.NameStepRelated,
			paint.AtLeast(names, 0, planName(text, layer.Layer)),
			paint.Mono(strconv.Itoa(layer.Possible)+" "+text.T(i18n.TakePlanOf)+" "+
				strconv.Itoa(layer.Ordered), palette.TypeBody, palette.TextPrimary)))
	}
	return paint.Column(palette.NameStepTight, rows...)
}

// Counts says what a finished run did with the damage it was ordered.
//
// # Why every count and not the applied one
//
// A run where most of what was ordered went nowhere looks, from the applied
// count alone, like a run that barely did anything. That is the state docs/17
// calls a partial run, and it is the one this product exists to make visible,
// so it is marked rather than left to whoever compares two numbers.
//
// 🔴 A manifest this build will not read back is said FIRST, because it changes
// what the counts are worth: a manifest nobody can open on the next screen is a
// manifest that has to be read some other way.
//
// The counts are bare numbers beside their labels rather than phrases of their
// own, because the label already names what is being counted and the number is
// data rather than a sentence.
//
// 🔴 A run that ordered nothing, with nothing else explaining it, says why in
// the sentences none names, which are the calling screen's own because each
// names its own place where the share is set. Until 2026-11-30 such a run
// showed two noughts under a mark of success (UX-GUI-002), and the first try on
// a small sample file is exactly that run. When none of the damage asked for was
// possible, that is the reason and it is said instead, because the sentences of
// the screen say to raise the share.
//
// The kinds of damage the run skipped are a plain fact rather than a warning:
// they took no record, so nothing ordered is missing, and nearly every run skips
// some.
func Counts(text i18n.Catalogue, counts damage.Counts, oversized []damage.Oversize,
	none ...i18n.Key) []fyne.CanvasObject {
	var lines []fyne.CanvasObject
	if len(oversized) > 0 {
		names := make([]string, 0, len(oversized))
		for _, one := range oversized {
			names = append(names, one.Name)
		}
		lines = append(lines,
			Pair(text, i18n.TakeResultOversized, fault.Listed(names)),
			Warning(text, i18n.TakeResultOversizedWhy))
	}
	lines = append(lines,
		Pair(text, i18n.TakeResultOrdered, strconv.Itoa(counts.Requested)),
		Pair(text, i18n.TakeResultApplied, strconv.Itoa(counts.Applied)))
	if missing := counts.Missing(); missing > 0 {
		lines = append(lines,
			Pair(text, i18n.TakeResultMissing, strconv.Itoa(missing)),
			Warning(text, i18n.TakeResultMissingWhy))
	}
	switch {
	case counts.NoneCanHappen():
		return append(lines, Warning(text, i18n.TakeResultNonePossible))
	case counts.Requested == 0 && len(none) > 0:
		lines = append(lines, Warning(text, none...))
	}
	if skipped := len(counts.Skipped); skipped > 0 {
		lines = append(lines,
			Pair(text, i18n.TakeResultSkipped, strconv.Itoa(skipped)+" "+
				text.T(i18n.TakePlanOf)+" "+strconv.Itoa(counts.Kinds)),
			paint.Paragraph(text.T(i18n.TakeResultSkippedWhy)))
	}
	return lines
}

// Pair is a label and the value beside it. Values are data rather than
// interface text, so they are not keys. Exported so that a count shown before a
// run looks the way the same count looks after one.
func Pair(text i18n.Catalogue, label i18n.Key, value string) fyne.CanvasObject {
	pair, _ := pairKeeping(text, label, value)
	return pair
}

// pairKeeping is Pair with the text of its value handed back, for a pair whose
// value changes in place.
func pairKeeping(text i18n.Catalogue, label i18n.Key, value string) (fyne.CanvasObject, *canvas.Text) {
	shown := paint.Text(value, palette.TypeBody, palette.TextSecondary)
	return paint.Row(palette.NameStepTight,
		paint.Strong(text.T(label), palette.TypeBody, palette.TextPrimary), shown), shown
}

// Progress says how many records a run in flight has written so far, of how
// many it writes (UX-GUI-005). Both screens that run show it under the
// sentence saying the run is going on.
//
// # Why a count rather than a bar that moves
//
// The toolkit's endless indicators move on a clock of their own from the moment
// they are shown, so a stored picture of a run would differ from one moment to
// the next and the guard comparing stored trees would fail at random (DEC-184).
// A count moves only when records are written, and a run that a stored state
// never carries out stays at nought in every picture.
//
// It is kept by the screen and changed in place by Show, so a count four times a
// second changes one line rather than drawing the screen anew.
type Progress struct {
	text  i18n.Catalogue
	total int
	line  fyne.CanvasObject
	value *canvas.Text
}

// NewProgress is the count of a run that writes total records, at nought.
func NewProgress(text i18n.Catalogue, total int) *Progress {
	p := &Progress{text: text, total: total}
	p.line, p.value = pairKeeping(text, i18n.RunWritten, p.says(0))
	return p
}

// OnScreen is the line of the count.
func (p *Progress) OnScreen() fyne.CanvasObject { return p.line }

// Show sets the count to written records, and draws the line again only when
// the number changed.
func (p *Progress) Show(written int) {
	if says := p.says(written); says != p.value.Text {
		p.value.Text = says
		p.value.Refresh()
	}
}

// Follow shows the count of the run behind halt on every look that every
// makes, and gives back the way to stop looking, which the screen calls when the
// run answers. A screen assembled with no way to look, as every stored state
// is, keeps the count at nought.
func (p *Progress) Follow(every background.Every, halt *background.Stopper) (stop func()) {
	if every == nil {
		return func() {}
	}
	return every(func() { p.Show(halt.Written()) })
}

// says is the value of the line for written records.
func (p *Progress) says(written int) string {
	return fmt.Sprintf(p.text.T(i18n.RunWrittenCount), written, p.total)
}

// Warning is sentences with the mark of a warning before them, as one
// paragraph, each sentence a key of its own so that one reason can be followed
// by what to do on whichever screen says it.
func Warning(text i18n.Catalogue, keys ...i18n.Key) fyne.CanvasObject {
	said := make([]string, 0, len(keys))
	for _, key := range keys {
		said = append(said, text.T(key))
	}
	return paint.Marked(paint.IconWarn, palette.StateWarning, paint.Paragraph(strings.Join(said, " ")))
}
