package takeview

import (
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/infer"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/gui/prose"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
	"github.com/donislawdev/qadatagenerator/internal/take"
)

// drawFile fills the panel with what the file holds and how that was arrived
// at, or with the shape of that when there is no file yet.
//
// # Why the basis of every conclusion is on screen rather than in the manifest
//
// The manifest is where it lives for good, and this is the same information for
// the person deciding whether to go ahead. They are the only reader able to say
// that a conclusion about their own file is wrong, and they can only say it if
// they can see what it rests on.
//
// Nothing here is shortened. A column nothing was recognised in is exactly the
// one worth knowing about, because that is where ordered damage will have had
// nothing to work with.
//
// # Why the panel has a shape before there is a file
//
// Measured on 2026-09-08 with tools/pustka.py at the size the window is kept:
// this screen stood 64.0 per cent empty in the state it OPENS in, and the state
// a program opens in is the one no drawing shows and the first a person meets.
// A sentence saying what will stand here is not content invented to fill
// space, it is the name of what the panel is for, which is the question
// somebody opening the screen actually has (DEC-230).
func (v *View) drawFile() {
	title := paint.Row(palette.NameStepTight,
		paint.Middle(paint.Icon(paint.IconDoc, palette.TextAccent, palette.IconMedium)),
		paint.Middle(paint.Strong(v.text.T(i18n.TakeHeadingFile), palette.TypeSection, palette.TextPrimary)))
	blocks := []fyne.CanvasObject{title}
	switch {
	case v.readingNow():
		blocks = append(blocks, paint.Paragraph(v.text.T(i18n.TakeReading)))
	case v.opened == nil:
		blocks = append(blocks, paint.Paragraph(v.text.T(i18n.TakeFileWait)))
	default:
		blocks = append(blocks, v.account()...)
	}
	content := paint.Column(palette.NameStepGroup, blocks...)

	// 🔴 A panel with a description fills the column and scrolls. A panel
	// with a sentence hugs the sentence: stretched to the foot of the window
	// it was an empty framed rectangle over two thirds of the column, seen on
	// the first render of the state the screen opens in, and an empty frame
	// with an edge reads as a failure where free space on the ground reads as
	// room. The scrolling area is the keyboard's stop, and it is only there
	// when there is something to scroll. One object stands in one tree: the
	// content goes into the scrolling area OR into the hugging card.
	var shown fyne.CanvasObject
	if v.opened == nil && !v.readingNow() {
		v.fileBox.Objects = nil
		shown = container.NewVBox(paint.Card(palette.NameStepGroup, content))
	} else {
		v.fileBox.Objects = []fyne.CanvasObject{content}
		shown = paint.Card(palette.NameStepGroup, v.fileScroll.Framed())
	}
	v.fileBox.Refresh()
	v.panel.Objects = []fyne.CanvasObject{shown}
	v.panel.Refresh()
}

// account is everything the panel says about a file that was read.
func (v *View) account() []fyne.CanvasObject {
	table := v.opened.Table()
	blocks := []fyne.CanvasObject{
		paint.Column(palette.NameStepHairline,
			paint.Strong(table.Entity, palette.TypeBody, palette.TextPrimary),
			paint.Paragraph(v.shape())),
	}
	blocks = append(blocks, v.warnings(len(table.Columns))...)
	blocks = append(blocks,
		paint.Column(palette.NameStepTight,
			paint.Caption(v.text.T(i18n.TakeFileColumns)),
			paint.Column(palette.NameStepTight, v.conclusions()...)),
		// The sentence about how the columns were worked out stands after
		// them rather than before, since it explains what was just read.
		paint.Paragraph(v.text.T(i18n.TakeFileNothingDeclared)),
		paint.Hairline(palette.LineQuiet),
		v.notTold())
	return blocks
}

// notTold is the section that opens on what the values alone cannot tell, said
// in full. Every item is a kind of damage the manifest will carry the reason
// for.
//
// # Why a section that opens, and a list
//
// It was one sentence of about a hundred and fifty words under the columns,
// which a person reading the card for the first time does not get through
// (UX-GUI-021). One item a line reads one item at a time, and the section is
// closed until asked for, because what the card is for is the columns above it.
//
// Made once and kept, so that a section somebody opened is still open when the
// panel is drawn again. The list is the same for every file.
func (v *View) notTold() fyne.CanvasObject {
	if v.notWorkedOut == nil {
		items := v.opened.NotInferred()
		points := make([]fyne.CanvasObject, 0, len(items))
		for _, item := range items {
			points = append(points, paint.Paragraph(prose.Standalone(item)))
		}
		v.notWorkedOut = parts.NewDisclosure(v.text.T(i18n.TakeFileNotWorkedOut),
			paint.Column(palette.NameStepTight,
				paint.Paragraph(v.text.T(i18n.TakeFileNotInferred)),
				paint.Points(v.text.T(i18n.TakeFilePoint), points...)))
	}
	return v.notWorkedOut.OnScreen()
}

// warnings are the things worth saying before somebody damages this file.
//
// # Why a single column is called out rather than reported as a number
//
// A file written by a European spreadsheet separates its fields with a
// semicolon, which is the whole reason the separator is a setting at all. Read
// with the wrong one, such a file is one column holding entire lines, and every
// count on this screen is then true and useless. Saying "1 column" and stopping
// there sends somebody off to damage a file this tool never read.
func (v *View) warnings(columns int) []fyne.CanvasObject {
	var said []fyne.CanvasObject
	if columns == 1 {
		said = append(said, v.notice(i18n.TakeFileOneColumn))
	}
	if v.opened.HadByteOrderMark() {
		said = append(said, v.notice(i18n.TakeFileByteOrderMark))
	}
	return said
}

// conclusions are what each column was taken to hold, with what that rests on,
// for as many columns as this surface accounts for.
//
// # Why it stops, and what it costs when it does not
//
// One column here is a handful of objects carrying text, and the panel they
// sit in lays out every one of them whether it is on screen or not. Measured
// on 2026-09-03: 1088 bytes per column, so a file of 5000 columns is 5.4 MB of
// widgets before anything is drawn and a file of 260 000 would be about 283
// MB. The log describing the same file stops at fifty for the reason recorded
// as DEC-200, and this stops at the same number because it is the same
// conclusions read by the same person. A different number would mean the two
// surfaces disagreed about how much of a file they account for.
//
// 🔴 What is not described is counted rather than left out, which is the whole
// of the difference between a bound and a cut. The scheme count still walks
// every column, because a file where nothing was recognised is a file where
// ordered damage had nothing to work with, and that is true of the columns
// nobody is shown as much as of the ones they are.
func (v *View) conclusions() []fyne.CanvasObject {
	shape := v.shapeNow()
	findings := shape.Findings()
	schemes := 0
	for _, finding := range findings {
		if finding.Scheme != "" {
			schemes++
		}
	}
	described := findings
	if len(described) > take.ColumnsListed {
		described = described[:take.ColumnsListed]
	}
	drawn := v.grouped(described)
	if left := len(findings) - len(described); left > 0 {
		drawn = append(drawn, paint.Paragraph(v.text.T(i18n.TakeFileMoreColumns)+": "+
			strconv.Itoa(left)))
	}
	if schemes == 0 {
		drawn = append(drawn, v.notice(i18n.TakeFileNothingRecognised))
	}
	drawn = append(drawn, v.unlike(described)...)
	for _, relation := range shape.Relations() {
		drawn = append(drawn, paint.Paragraph(relation.Field+" "+
			v.text.T(i18n.TakeFileAgreesWith)+" "+relation.With+" "+string(relation.Kind)+
			", "+v.text.T(i18n.TakeFileBecause)+" "+relation.Basis))
	}
	return drawn
}

// shapeNow is what the columns hold, with what a person declared about them, and
// marks the field they declared it in when the file has no such column.
func (v *View) shapeNow() infer.Schema {
	shape, err := v.opened.ShapeFor(v.asked())
	v.set.types.SetInvalid(err != nil || v.set.typesRefused.Refused())
	if err != nil {
		return v.opened.Shape()
	}
	return shape
}

// unlike warns about every column holding a value that is not of the type it was
// declared to be.
func (v *View) unlike(findings []infer.Finding) []fyne.CanvasObject {
	var said []fyne.CanvasObject
	for _, finding := range findings {
		if finding.Unlike != "" {
			said = append(said, paint.Marked(paint.IconWarn, palette.StateWarning,
				paint.Paragraph(fmt.Sprintf(v.text.T(i18n.TakeFileUnlike),
					finding.Field, finding.Declared, fault.Quoted(finding.Unlike)))))
		}
	}
	return said
}

// grouped draws the columns, saying each reason once however many columns
// share it.
//
// # Why this is not one drawing per column
//
// Seen on a real window on 2026-09-08, and named in the accepted drawing as one
// of the three things wrong with this screen: every column carried its own copy
// of why it was taken for what it was taken for, and for a column with no
// numbering scheme behind it that sentence is the SAME sentence. On the owner's
// file it stood three times in five columns. On a file of twenty three columns
// it stood twenty three times, and a reader scrolling past the same line
// twenty three times stops reading any of them.
//
// # Why grouped by reason rather than the reason simply dropped
//
// Because the reason is the point. This screen exists to say that nothing
// declared what these columns hold and that it worked them out by looking, and
// dropping the sentence would leave a bare claim about somebody's data. Said
// once over the columns it covers, it is the same information and one line.
//
// The order the columns arrived in is kept, by the group's first appearance.
// They are the columns of somebody's file and shuffling them into an order of
// ours would make the list harder to check against the file it describes.
func (v *View) grouped(findings []infer.Finding) []fyne.CanvasObject {
	var order []string
	together := map[string][]infer.Finding{}
	for _, finding := range findings {
		if _, seen := together[finding.Basis]; !seen {
			order = append(order, finding.Basis)
		}
		together[finding.Basis] = append(together[finding.Basis], finding)
	}
	var drawn []fyne.CanvasObject
	for _, basis := range order {
		for _, finding := range together[basis] {
			drawn = append(drawn, v.column(finding))
		}
		if first := together[basis][0]; first.Declared != "" && first.Scheme == "" {
			drawn = append(drawn, paint.Paragraph(v.text.T(i18n.TakeFileDeclared)))
		} else if basis != "" {
			drawn = append(drawn, paint.Paragraph(v.text.T(i18n.TakeFileBecause)+" "+basis))
		}
	}
	return drawn
}

// column is one column and what it was taken to hold.
//
// The name of the column and the name of a numbering scheme are data rather
// than interface text, so neither is a key. They are what somebody pastes into
// a report and they read the same in every language. A column with no scheme
// is said to hold plain text, in words, rather than by the name of the type a
// recipe would give it, which told a person seeing the screen for the first
// time nothing (UX-GUI-021).
func (v *View) column(finding infer.Finding) fyne.CanvasObject {
	held := finding.Type
	switch {
	case finding.Scheme != "":
		held = finding.Scheme
	case finding.Text():
		held = v.text.T(i18n.TakeFilePlainText)
	}
	return paint.Row(palette.NameStepTight,
		paint.Strong(finding.Field, palette.TypeBody, palette.TextPrimary),
		paint.Text(v.text.T(i18n.TakeFileTakenFor)+" "+held, palette.TypeBody, palette.TextSecondary))
}
