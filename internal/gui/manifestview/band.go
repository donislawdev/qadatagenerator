package manifestview

import (
	"path/filepath"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// The band along the top: the two files, one under the other.
//
// # Why two rows rather than one
//
// One row was drawn first and the render at the size the owner keeps the
// window refused it: the two buttons with a name and a few facts beside each
// asked for 1244 units of 1113, and the second button was drawn over the facts
// of the first. Two rows cost 46 units of height and give the names room, and
// names of files are long (contacts.corrupted.manifest.json is one this tool
// writes itself). They also read as the two steps they are: a manifest first,
// then what an application did about the dataset it describes.
//
// Both buttons are as wide as the wider label, so that the facts beside them
// start in one column.

// buildBand makes the controls once.
//
// Once rather than on each draw, because a control rebuilt under somebody is a
// control that loses where their keyboard was standing.
func (v *View) buildBand() {
	// The filled button carries no icon, as no filled button in this window
	// does: its fill is what marks it out, and it stands 4.99 against the
	// ground of the window.
	v.open = parts.NewPrimaryButton(v.text.T(i18n.ManifestOpen), v.chooseManifest)
	v.respond = parts.NewButton(v.text.T(i18n.ManifestOpenResponse), v.chooseResponse)
	v.respond.ShowIcon(paint.IconChecklist)
	// Nothing to compare a response against until a manifest is open, and a
	// control that cannot do anything yet says so by being unavailable rather
	// than by failing after the fact. The words beside it say why.
	v.respond.Disable()
	// What goes in a response file, beside the button that opens one, while
	// there is a manifest and no response open or the response was refused:
	// the two moments somebody needs to know (UX-GUI-009). A press puts the
	// format in the card, a second one puts back what it held.
	v.format = parts.NewButton(v.text.T(i18n.ManifestHeadingFormat), func() { v.toggle(cardFormat) })
	v.format.Plain = true
	// What the statuses of a compared response mean stands in the same place, the
	// moment there is one read off statuses. In the heading of the card it left no
	// room between the title and the first button on the render of 2026-12-24.
	//
	// The keyboard goes into the first field with the press. The table stands
	// between this button and the card, and a keyboard walking into it puts an
	// entry in the card in place of the fields it was walking to.
	v.means = parts.NewButton(v.text.T(i18n.ManifestHeadingStatuses), func() {
		if v.toggle(cardStatuses); v.showing == cardStatuses {
			v.statuses.TakeKeyboard(v.means)
		}
	})
	v.means.Plain = true
}

// fileBand is the band: what the screen is for, then the two files.
func (v *View) fileBand() fyne.CanvasObject {
	// The two buttons measured rather than a width chosen for them, so that a
	// translation with a longer label widens both.
	width := v.open.MinSize().Width
	if wider := v.respond.OnScreen().MinSize().Width; wider > width {
		width = wider
	}
	// Each row leads with the number of its step (DEC-261), so that the order
	// is said before a word is read: a manifest first, then the answer.
	row := func(step int, button, facts fyne.CanvasObject) fyne.CanvasObject {
		return paint.Lead(paint.Middle(paint.StepMark(step)),
			paint.PadLeft(palette.NameStepTight,
				paint.Lead(paint.AtLeast(width, 0, button),
					paint.PadLeft(palette.NameStepRelated,
						paint.AtLeast(0, palette.ControlHeight, paint.Middle(facts))))))
	}
	// Numbered by their place in the list, for the reason paint.Steps gives.
	files := []struct{ button, facts fyne.CanvasObject }{
		{v.open, v.manifestFacts},
		{v.respond.OnScreen(), v.responseFacts},
	}
	rows := make([]fyne.CanvasObject, 0, len(files))
	for at, file := range files {
		rows = append(rows, row(at+1, file.button, file.facts))
	}
	// The sentence wraps, because it is the longest line on this screen and a
	// piece of canvas text would otherwise decide how narrow the window may be.
	return paint.Band(paint.BandBelow, palette.NameStepGroup, palette.NameStepMajor,
		paint.Column(palette.NameStepGroup,
			paint.Paragraph(v.text.T(i18n.PurposeManifest)),
			paint.Column(palette.NameStepTight, rows...)))
}

// drawBand fills the two slots of facts with what is known about each file:
// its name and figures, that it is being read, that it could not be, or that
// there is none yet.
//
// 🔴 The name and not the path, for two reasons that happen to agree. A person
// knows their file by its name, and the whole path is a line of noise around
// it. And the stored tree of a state would otherwise carry a directory of the
// machine it was rendered on.
func (v *View) drawBand() {
	v.manifestFacts.Objects = []fyne.CanvasObject{v.manifestFactsNow()}
	v.manifestFacts.Refresh()
	v.responseFacts.Objects = []fyne.CanvasObject{v.responseFactsNow()}
	v.responseFacts.Refresh()
}

func (v *View) manifestFactsNow() fyne.CanvasObject {
	switch {
	case v.reads.going(theManifest):
		return v.named(v.reads.path, v.text.T(i18n.ManifestFactsReading), palette.TextSecondary)
	case v.reads.lost(theManifest):
		return v.failed()
	case !v.hasPromise:
		return paint.Cut(v.text.T(i18n.ManifestEmpty))
	}
	run := v.promised.Run()
	words := v.text.Counted(len(v.screen.Rows), i18n.ManifestFactsEntry, i18n.ManifestFactsEntries)
	// Before the seed, because a narrow window cuts the end of this line, and
	// this is the one part of it the table does not show at all.
	if skipped := len(v.screen.Skipped); skipped > 0 {
		words += between + v.text.Counted(skipped, i18n.ManifestFactsSkippedKind, i18n.ManifestFactsSkippedKinds)
	}
	words += between + v.text.T(i18n.ManifestFactsSeed) + " " + run.Seed + between + run.Locale
	// Cut rather than drawn whole, because a seed is as long as somebody made
	// it, and words that ask for their whole width widen the window.
	if v.manifestPath == "" {
		return paint.Cut(words)
	}
	return paint.Lead(paint.Middle(nameOf(v.manifestPath)), paint.Cut(dot+" "+words))
}

func (v *View) responseFactsNow() fyne.CanvasObject {
	switch {
	case v.reads.going(theResponse):
		return v.named(v.reads.path, v.text.T(i18n.ManifestFactsReading), palette.TextSecondary)
	case v.reads.lost(theResponse):
		return leading(v.failed(), v.format)
	case !v.hasPromise:
		return paint.Cut(v.text.T(i18n.ManifestResponseWait))
	case !v.hasResponse:
		// What the file is, rather than that it is not open yet, which the
		// button beside it says by being there (UX-GUI-009).
		return leading(paint.Cut(v.text.T(i18n.ManifestFormatAbout)), v.format)
	}
	words := strconv.Itoa(v.answered) + " " + v.text.T(i18n.ManifestFactsOf) + " " +
		strconv.Itoa(v.promised.Run().RowsTotal) + " " + v.text.T(i18n.ManifestFactsAnswered)
	// The verdict before the count, because a narrow window cuts the end of this
	// line, and the count is what the tally over the table says again.
	known := []fyne.CanvasObject{}
	if v.responsePath != "" {
		known = append(known, paint.Middle(nameOf(v.responsePath)))
		words = dot + " " + words
	}
	if verdict := v.fileVerdict(); verdict != nil {
		known = append(known, verdict)
	}
	facts := paint.Lead(paint.Row(palette.NameStepTight, known...), paint.Cut(words))
	if v.screen.ByStatus {
		return leading(facts, v.means)
	}
	return facts
}

// fileVerdict is what the comparison says about the response as a whole, in
// the few words the slot beside the file has room for: the finding about it that
// matters most, or that it disagreed with nothing. Nothing when neither is
// true, because then the tally at the heading of the table says it. An entry the
// comparison could not settle is such a case: a check beside the file reads as
// everything having been compared.
//
// # Why here and not in a strip over the table (DEC-251)
//
// The strip stood between the band and the table and was as tall as what it
// said, so opening a response made the window taller than the one it opened
// in (B-299). This slot is one line of fixed height whether it holds a count or
// not. The shape goes with the words, since the two colours differ in hue far
// more than in lightness and a hue on its own reaches nobody who does not
// separate them (docs/17, 4.2).
func (v *View) fileVerdict() fyne.CanvasObject {
	switch {
	case len(v.screen.Whole) > 0:
		return wholeFact(v.text, v.screen.Whole)
	case v.screen.Agreed && len(v.screen.Unsettled) == 0:
		return verdictFact(paint.IconCheck, palette.StateSuccess, v.text.T(i18n.ManifestFactsAgreed))
	}
	return nil
}

// failed is the name of a file that could not be read and why, in the ink of a
// failure, cut where the slot ends (UX-GUI-022).
//
// # Why the reason is here and in the card both
//
// The reason stood only in the card under the table, under the heading of a
// chosen entry, so whoever pressed the button read "could not be read" beside
// it and had to find the why somewhere else. It begins here, beside the button
// that was pressed, and it is cut, because a reason can name rows and a band
// that grew with it would grow the window (B-299). The whole of it is in the
// card, under a heading saying what it is.
func (v *View) failed() fyne.CanvasObject {
	why := painted(Line{Text: v.text.T(i18n.ManifestFactsUnreadable) + ": " +
		strings.Join(strings.Fields(fault.Says(v.reads.failed)), " "), Color: palette.StateDanger})
	if v.reads.tried == "" {
		return why
	}
	return container.NewBorder(nil, nil, paint.Row(palette.NameStepTight,
		paint.Strong(filepath.Base(v.reads.tried), palette.TypeBody, palette.TextPrimary),
		paint.Text(dot, palette.TypeBody, palette.TextSecondary)), nil, why)
}

// leading is the facts beside the button that opens a response, with one at the
// end that puts something about such a file in the card.
//
// The facts are centred again inside it. The button is as tall as a control,
// so the middle of the row is stretched to that height, and a label given the
// whole of it draws its words at the top: four units over the label of the
// button beside it on the first render.
func leading(facts fyne.CanvasObject, to *parts.Button) fyne.CanvasObject {
	return container.NewBorder(nil, nil, nil, paint.Middle(to), paint.Middle(facts))
}

// verdictFact is one more fact after the dot, with the shape of its verdict
// in front of the words.
func verdictFact(icon, ink, words string) fyne.CanvasObject {
	return paint.Row(palette.NameStepHairline,
		paint.Middle(paint.Text(dot, palette.TypeBody, palette.TextSecondary)),
		paint.Middle(paint.Icon(icon, ink, palette.IconSmall)),
		paint.Middle(paint.Text(words, palette.TypeBody, ink)))
}

// named is the name of a file with a few words after it, or the words alone
// for a document that arrived without a file.
func (v *View) named(path, words, ink string) fyne.CanvasObject {
	if path == "" {
		return paint.Text(words, palette.TypeBody, ink)
	}
	return paint.Row(palette.NameStepTight, nameOf(path), paint.Text(dot+" "+words, palette.TypeBody, ink))
}

// nameOf is the name of a file without the folder it is in.
func nameOf(path string) fyne.CanvasObject {
	return paint.Strong(filepath.Base(path), palette.TypeBody, palette.TextPrimary)
}

// dot stands between two facts about a file (paint.Dot says where else), and
// between is the dot with the same room on both sides of it.
const (
	dot     = paint.Dot
	between = " " + dot + " "
)
