// Package recipeview builds the screen a person writes a recipe on and sees,
// as they type, what is wrong with it.
//
// # Why a text field rather than a form
//
// Decided in DEC-13 and not reopened here. A form built out of controls stops
// covering the whole of the format the moment the format grows, and then it
// quietly simplifies it, which breaks the promise that the window edits the
// same file the command line reads. What the window adds over a plain editor is
// not structure but an answer: the recipe is checked while it is written.
//
// # Why checking is the whole of the first step
//
// The screen was ordered because somebody who opens this window can generate
// nothing with it. The step that closes that ends in files on a disk, and this
// one deliberately does not: it reaches the point where a recipe can be written
// and judged, and stops there. That is the same order the take and corrupt
// screen was built in, where the preview came before the button that writes,
// and for the same reason. A control that writes before anybody has seen what
// it would write is a control nobody can check.
//
// # The shape, since 2026-09-15 (DEC-246)
//
// A band at the top holds where a run writes, whether it may replace what is
// there, and the one action of the screen. The body is two equal columns: the
// recipe on the left, and on the right the one card, saying what the recipe
// describes while somebody writes it, or what the last run did once they have
// pressed the button. A band at the foot holds the command that does the same
// in a terminal. It is the shape of the Quick and take screens, because the
// three are one program, and the columns are equal rather than a column and an
// aside because both halves want width: a recipe is written in lines and a
// preview is a table.
//
// 🔴 What the shape repairs is measured rather than felt. Until then the
// controls that write and the terminal line stood UNDER the answer in the
// right half of a divider, so at the size the owner keeps the window the button
// was below the fold (B-280), and this was the one screen of five with a
// divider, which the keyboard could not move.
package recipeview

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/recipeyaml"
	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/app/validate"
	"github.com/donislawdev/qadatagenerator/internal/damage"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/damageparts"
	"github.com/donislawdev/qadatagenerator/internal/gui/outward"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/gui/pick"
	"github.com/donislawdev/qadatagenerator/internal/gui/requestparts"
	"github.com/donislawdev/qadatagenerator/internal/gui/running"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
	"github.com/donislawdev/qadatagenerator/internal/produce"
)

// Check reads a recipe and says what is wrong with it.
//
// It is handed in rather than reached for, the way the take and corrupt screen
// takes its reader. What matters here is that the window and the command line
// ask the SAME question: this port is filled with the same use case, the same
// decoder, the same generator registry and the same catalog that qadg validate
// uses, so a recipe called clean here is a recipe called clean there. A screen
// that built its own answer would be a second implementation of the rule, and
// this project has paid for one of those already.
//
// wanted is the requests the records are to be written as, which decide what
// damage the data can carry. stale says that a newer keystroke has asked the
// question again. What it answers then is never shown, so a check may end
// wherever it asks.
type Check func(name string, data []byte, wanted requests.Wanted, stale generate.Halt) Answer

// Answer is everything this screen learned about one recipe.
//
// # Why one answer rather than two ports
//
// Judging a recipe and working out what it would produce both begin by reading
// the same bytes, and a recipe is allowed to be 256 KB. Two ports would mean two
// readings on every key press, and the note on the reader says a document inside
// that limit can cost hundreds of megabytes to parse. They also have to agree:
// an approval drawn beside rows from an earlier recipe is the worst of the
// outcomes, because it looks like an answer.
type Answer struct {
	// Report is what the recipe is, as validate sees it.
	Report validate.Report
	// Sample is the first rows of each table the recipe describes. It is empty
	// when the report has problems, because a recipe that cannot be used
	// produces nothing to show.
	Sample produce.Sample
	// Refused is the failure of a recipe that passed validation and still
	// cannot be run.
	//
	// 🔴 This is not a gap between the two, it is the gap this project measured
	// on 2026-09-02 and recorded as B-205: the plan and the writer know things
	// the validator did not ask. One of those was repaired, and treating the
	// rest as impossible is how the next one would arrive as an approval drawn
	// over a refusal.
	Refused error
	// Damaged says the recipe orders damage, so that a run writes a manifest
	// beside the data and the rows of the sample are the rows before it.
	Damaged bool
	// Planned is how much of that damage this build carries out, split by the
	// layers the policy names. It is empty when nothing is ordered.
	//
	// 🔴 The window said nothing about a policy before 2026-09-24, and wrote
	// nothing for one either (B-300). A dry run on the command line says how
	// much of the order this build can carry out, and this is the same answer,
	// worked out by the same walk over the catalog (DEC-252).
	Planned damage.Planned
	// Entities is the tables of a recipe that can be used, each with the one its
	// records belong to, so that every one of them gets a field for its address.
	Entities []requestparts.Entity
	// Sends is the requests a run would write, and Unsent why the ones asked for
	// cannot be written. The recipe itself is fine then, so this is no Refused.
	Sends  requests.Settings
	Unsent error
	// NotSent is the tables whose records would reach no request.
	NotSent []string
}

// View is the screen and what it currently says about what is written on it.
type View struct {
	text  i18n.Catalogue
	check Check
	write Write
	work  background.Work
	// picker asks for the folder to write into and the file of the recipe.
	picker pick.Picker

	editor *parts.Editor
	// verdict is what the last finished check said about the recipe.
	verdict verdict
	// checks is the queue every check goes through, so that the letters typed
	// during one check stop it and wait for it rather than each starting a
	// parse of their own beside it. The reasons stand on background.Latest,
	// which also drops the answer to a check asked again, and to every check
	// asked before the screen was emptied.
	//
	// 🔴 Superseding rather than refusing, for the reason the screen next door
	// records: a recipe is typed one character at a time and every character
	// asks the question again. Refusing the new question would leave the answer
	// on screen describing a recipe that is no longer in the field, which is
	// the worst of the three outcomes because it looks like an answer.
	checks *background.Latest

	// The one card and the heading over it, refilled with what is on screen.
	// The card is a column inside a scrolling area, so it hugs a sentence and
	// scrolls a preview, and the heading says whether it is about the recipe or
	// about the last run.
	cardHeading *fyne.Container
	cardBox     *fyne.Container
	// stepAndCard is the column of the settings over the card, laid out again by
	// draw, because what grows inside a scrolling area never reaches it.
	stepAndCard *fyne.Container
	content     fyne.CanvasObject

	// The controls that answer what can be written here rather than what is
	// written: the description of an API or the examples to start from, and the
	// list of generators. They
	// belong to the build and not to the recipe, so none is rebuilt when the
	// answer changes.
	examples   []example
	fromAPI    *parts.Button
	generators *parts.Disclosure
	// vocabulary is what the list under the caret offers from the build rather
	// than from the recipe (suggest.go).
	vocabulary recipeyaml.Vocabulary

	// goes is the second step, where a run writes, and generate the one action of
	// the screen, which action holds in turn with the button that stops.
	goes     *destination
	generate *parts.Button
	action   *fyne.Container
	// commandBar is the band at the foot: the line that would do this in a
	// terminal, the button beside it, which can be pressed once the recipe is in
	// a file, and the note under them (command.go).
	commandBar *parts.CommandLine

	// run is the run going on and what the last one left, which takes the place
	// of the answer in the card (running.Run).
	run *running.Run[produce.Written]
	// inTheWay is what already stands in the folder the next run would write
	// to, which the files a run would write are followed by (UX-GUI-014).
	inTheWay *outward.InTheWay

	// file is the file of the recipe on the screen (file.go).
	file *recipeFile
}

// New builds the screen.
//
// folders is the Open folder button of the window, handed in like the ways to
// read and write, so a test or a picture of this screen opens nothing.
func New(text i18n.Catalogue, check Check, write Write, work background.Work,
	folders outward.Folders, window fyne.Window) *View {
	view := &View{
		text: text, check: check, write: write, work: work,
		picker:      pick.On(text, window),
		cardHeading: container.NewStack(), action: container.NewStack(),
		checks: background.NewLatest(work.Read),
	}
	view.inTheWay = folders.InTheWay()
	view.goes = newDestination(text, view.picker, view.settingChanged, view.requestsChanged)
	view.buildRun(folders)
	view.editor = parts.NewEditor(view.Recheck)
	view.editor.SetPlaceHolder(text.T(i18n.RecipePlaceholder))
	view.vocabulary = buildVocabulary()
	view.editor.Suggest(view.suggest)
	view.verdict.text, view.verdict.goTo = text, view.editor.GoToLine
	view.buildFile(window)
	view.buildHints()
	view.buildCommand()
	view.lay()
	view.draw()
	return view
}

// Content is the whole screen.
func (v *View) Content() fyne.CanvasObject { return v.content }

// lay puts the controls on the screen, apart from making them.
//
// 🔴 Every layout here is given its objects in reading order, which is the
// order the keyboard walks them. container.NewBorder appends its edges after
// its middle, and this project has three times paid for the walk that comes out
// of that, the last time one function after writing a paragraph about it.
func (v *View) lay() {
	// 🔴 The card stands in a COLUMN inside the scrolling area, not in it
	// directly. A scrolling area hands its content the larger of the content's
	// minimum and its own size, so a card put straight into it stretched to
	// the foot of the column and the state the screen opens in was an empty
	// framed rectangle over two thirds of it, seen on the first render of the
	// mock. A column gives its child exactly its minimum, so the card hugs a
	// sentence, and with a preview in it is taller than the window and
	// scrolls. No layout of our own was needed for that, which matters: two
	// of those already stand red in the register without an entry.
	v.cardBox = paint.Column(palette.NameStepGroup)
	card := parts.NewKeyScroll(container.NewVBox(paint.Card(palette.NameStepGroup, v.cardBox)))

	// The recipe is the first step and fills the left column. Where it goes is
	// the second, at the top of the right one beside the first and ending on
	// the button (DEC-261), and what the recipe describes, and later what the
	// run did, is the card under the button.
	//
	// # Why the second step left the editor's column
	//
	// Under the editor it took about a third of the column, and at the size
	// the window opens in the editor showed ten lines of a recipe that runs to
	// dozens, three at the smallest window (UX-GUI-011). The card it now
	// stands over scrolls anyway. The keyboard walks the screen in the order
	// it did before: the buttons of the file, the editor, the step, the card.
	//
	// # Why over the card and not under it
	//
	// The card holds tables in areas of their own, and the drawing the
	// pictures of the site are made with lets such an area stretch the
	// clipping of the card it stands in rather than narrow it, so a step
	// under the card was drawn over by the rows of the preview (internal/
	// driver/util.go, walkObjectTree, of v2.8.3). The window itself narrows
	// it and showed no such thing, but the site shows the picture.
	steps := paint.StepHeadings(v.text.T(i18n.RecipeHeadingRecipe), v.text.T(i18n.RecipeStepGenerate))
	recipeHeading := paint.Pad(palette.NameStepHairline, palette.NameStepRelated,
		palette.NameStepHairline, palette.NameStepHairline, v.file.heading(steps[0]))
	// The heading of the step is as tall as the buttons of the file beside
	// the first one, asked of the very button, so that the two headings stand
	// on one line whichever of them changes.
	level := paint.Pad(palette.NameStepHairline, palette.NameStepHairline,
		palette.NameStepHairline, palette.NameStepHairline,
		paint.AtLeast(0, v.file.saveButton.MinSize().Height, paint.Middle(steps[1])))
	// What Tab does in the field and how the keyboard leaves it, right under
	// the field, where the person typing looks (DEC-275). A column, because a
	// paragraph folds only inside one.
	keys := paint.Pad(palette.NameStepTight, palette.NameStepHairline,
		palette.NameStepHairline, palette.NameStepHairline, paint.Paragraph(v.text.T(i18n.RecipeEditorKeys)))
	left := container.New(layout.NewBorderLayout(recipeHeading, keys, nil, nil),
		recipeHeading, v.editor.Framed(), keys)
	right := container.New(layout.NewBorderLayout(level, nil, nil, nil), level,
		v.stepOverCard(card.Framed()))
	// Two equal columns: as many columns as halves, so the count is read from
	// the slice rather than written as a bare number the theme has no name for.
	// The gap between them is one step of the scale, taken half from each cell,
	// so that the halves stay equal.
	halves := []fyne.CanvasObject{
		paint.Pad(palette.NameStepHairline, palette.NameStepHairline,
			palette.NameStepHairline, palette.NameStepRelated, left),
		paint.Pad(palette.NameStepHairline, palette.NameStepHairline,
			palette.NameStepRelated, palette.NameStepHairline, right),
	}
	columns := container.NewGridWithColumns(len(halves), halves...)
	body := paint.Pad(palette.NameStepSection, palette.NameStepSection,
		palette.NameStepMajor, palette.NameStepMajor, columns)

	band := v.purposeBand()
	command := v.commandBar.OnScreen()
	v.content = container.New(layout.NewBorderLayout(band, command, nil, nil),
		band, body, command)
}

// stepOverCard is the settings of the second step, the button that starts the run
// and the card, one under another.
//
// The settings scroll inside a part of the column of their own (paint.HugOver),
// because the ones about requests make them taller than the column, with a field
// for the address of every table. The button is not among them, so it stays in
// sight, and the card keeps enough room to say what is still missing.
func (v *View) stepOverCard(card fyne.CanvasObject) fyne.CanvasObject {
	// A little more on the right than on the left, for the bar of the area.
	settings := paint.Pad(palette.NameStepHairline, palette.NameStepHairline,
		palette.NameStepHairline, palette.NameStepTight, v.goes.controlsColumn())
	action := paint.Pad(palette.NameStepTight, palette.NameStepHairline,
		palette.NameStepHairline, palette.NameStepHairline, paint.Lead(v.action, paint.Spacer()))
	over := container.NewVBox(action, v.cardHeading)
	rest := container.New(layout.NewBorderLayout(over, nil, nil, nil), over, card)
	floor := func() float32 {
		lines := palette.CardFloorLines
		if v.run.Stage() != running.Ready {
			lines = palette.ResultFloorLines
		}
		return over.MinSize().Height + float32(lines)*paint.BodyLine()
	}
	v.stepAndCard = paint.HugOver(parts.NewKeyScroll(settings).StopOnlyWhenItScrolls().Framed(),
		settings, floor, rest)
	return v.stepAndCard
}

// heading is the title of the card, under the second step and set apart from
// it by the step of the scale between sections.
func (v *View) heading(key i18n.Key) fyne.CanvasObject {
	return paint.Pad(palette.NameStepSection, palette.NameStepRelated,
		palette.NameStepHairline, palette.NameStepHairline,
		paint.SectionHeading(v.text.T(key), paint.Spacer()))
}

// purposeBand is the header under the name of the screen: what the screen is
// for, and nothing else.
//
// # Why the directory and the button left it on 2026-10-21 (DEC-261)
//
// The band asked where to write before anybody had written a recipe, and the
// one action of the screen stood in its top right corner, where a person seeing
// the window for the first time read it as part of the header. The recipe is
// now the first step and where it goes the second, with the button after it.
func (v *View) purposeBand() fyne.CanvasObject {
	// The sentence wraps, because it is the longest line on this screen and a
	// piece of canvas text would otherwise decide how narrow the window may be.
	return paint.Band(paint.BandBelow, palette.NameStepGroup, palette.NameStepMajor,
		paint.Paragraph(v.text.T(i18n.PurposeRecipe)))
}

// SetRecipe puts a recipe on the screen and judges it, without anybody typing.
//
// # Why this is exported
//
// The same reason the screen next door exports the way it opens a file: the
// guard that holds what every screen draws, and the probe that renders each
// state to a picture, both have to reach a state without a keyboard. Reaching
// it through the field the person types into, rather than by writing the answer
// directly, is what keeps those pictures pictures of a state somebody can get
// to.
// 🔴 It puts the text in and stops. SetText reaches OnChanged through
// updateTextAndRefresh in widget/entry.go, so the check below starts on its
// own, and calling Recheck here as well would run it twice. That is not merely
// wasteful: a second call of the same line is how a mutation aimed at the first
// one stopped proving anything in this project a session ago. What holds the
// assumption is a guard rather than this paragraph, because the day the toolkit
// stops calling back is the day this screen would silently answer about nothing.
func (v *View) SetRecipe(recipe string) {
	v.editor.SetText(recipe)
}

// SetOut puts a directory in the field, without anybody typing it.
//
// Exported for the reason SetRecipe is: the guard holding what every screen
// draws and the probe that photographs each one both have to reach the state
// where the button can be pressed, and reaching it through the field a person
// types into is what keeps those pictures pictures of a state somebody can get
// to.
func (v *View) SetOut(into string) { v.goes.out.SetText(into) }

// CountFrom names the folder a folder typed without its root goes inside: the
// home folder of the person at the window, handed in by the window. Until it
// is called such a folder is taken as typed, which is what a test and a
// picture of this screen want, since a real home folder in a stored tree
// would differ between two machines and put somebody's name in the
// repository.
func (v *View) CountFrom(home string) {
	v.goes.home = home
	v.settingChanged()
}

// ChooseForm picks an extra form of the manifest, the way a person picking it
// from the list would, for the same callers and the same reason as SetOut.
func (v *View) ChooseForm(form string) { v.goes.manifest.SetSelected(form) }

// Report is what the last finished check said, and whether there has been one.
func (v *View) Report() (validate.Report, bool) { return v.verdict.answer.Report, v.verdict.checked }

// Marked is the lines marked beside their numbers, and LineOfCaret the line
// the caret is on, both for a caller with nobody looking at the screen, as
// Report is.
func (v *View) Marked() []int { return v.editor.Marked() }

// LineOfCaret: see Marked.
func (v *View) LineOfCaret() int { return v.editor.LineOfCaret() }

// settingChanged redraws what depends on the directory and on whether files
// may be replaced: the card, the button and the terminal line.
//
// 🔴 What the last run did is let go of the moment a setting changes, the way
// the take screen lets go of it (DEC-245, DEC-246). The card says one thing:
// what pressing the button now would do, or what the last press did, whichever
// is newer, and a result kept beside settings it was not made with would
// belong to neither.
func (v *View) settingChanged() {
	if v.cardBox == nil {
		// Asked while the controls are still being built, before there is a
		// card to draw into.
		return
	}
	v.run.Forget()
	v.draw()
}

// requestsChanged follows a change to what is asked for as requests. It judges
// the recipe again, because the requests decide what damage the data can carry
// and whether every table can be sent.
//
// Drawn first with the answer there is, so that a field that cannot be read is
// marked and said at once, and the button does not go grey for the length of a
// check on every letter of an address. Start refuses while a check goes on.
//
// The first check of a recipe is asked again as well, or its answer would say
// nothing about requests the run then writes.
func (v *View) requestsChanged() {
	v.settingChanged()
	if (v.verdict.checked || v.verdict.checking) && v.editor.Text != "" {
		v.verdict.checking = true
		v.judge(v.editor.Text)
	}
}

// Sends is the controls that ask for requests, for the same callers as SetOut.
func (v *View) Sends() *requestparts.Sending { return v.goes.sends }

// Recheck judges what is on the screen, off the thread that draws.
//
// # Why this cannot happen where it is asked for
//
// A recipe is allowed to be 256 KB, and the note on the reader says a document
// inside that limit can cost hundreds of megabytes to parse. Doing that on the
// drawing thread on every keystroke is the fault the window closed once already
// when reading somebody else's file, and it looks the same from outside: the
// window stops answering and nothing says why.
func (v *View) Recheck(recipe string) {
	// 🔴 What the last run did is let go of on the first keystroke after it
	// (DEC-246). The card says one thing: what the recipe describes, or what
	// the last press did, whichever is newer, and a result kept beside a
	// recipe it was not made from would belong to neither. The files of that
	// run are still on the disk, and the manifest browser is where their
	// detail lives. A run going on is not let go of, because it is the newer
	// thing for as long as it goes on.
	ranBefore := v.run.Stage() != running.Ready
	v.run.Forget()
	// Whether the recipe is saved changes with the letter just typed, and the
	// answer of the check below may arrive later, so the line beside the
	// heading and the note under the command are said now.
	v.file.draw()
	v.drawCommand()

	// An empty screen is not a recipe with no problems. It gets a sentence
	// saying what to do, which is point eight of the GUI checklist, and no
	// check is started for it. A check still going on is about a recipe that is
	// no longer in the field, so the queue is told to forget it, or its answer
	// would arrive later and be drawn over the empty screen.
	if recipe == "" {
		v.checks.Forget()
		v.verdict.forget()
		v.draw()
		return
	}

	v.verdict.checking = true
	// 🔴 An answer already on the screen STAYS there until the next one
	// arrives, changed on 2026-10-21. Until then every keystroke put the
	// sentence saying a check is going on in place of the answer, and the
	// answer came back a moment later, so the whole card blinked once a
	// letter while somebody typed. The owner called it the most distracting
	// thing on the screen. The sentence is for the first check, when there is
	// nothing yet to keep. The button is left as it stands as well, for the
	// same blink: Start refuses while a check is going on, so a press in
	// those milliseconds does nothing rather than run what nobody has seen
	// judged. A last run let go of above is the one thing redrawn at once,
	// because what it said is no longer true.
	if !v.verdict.judgedBefore() || ranBefore {
		v.draw()
	}
	v.judge(recipe)
}

// judge starts the check of one recipe on a place of work and puts its answer
// on the screen, unless a later keystroke has asked the question again.
//
// Apart from Recheck because that function passed the limit on the length of
// a function. An answer about an older recipe never arrives here: the queue
// drops it, because asking again or emptying the screen told it to.
func (v *View) judge(recipe string) {
	name := v.text.T(i18n.RecipeName)
	data := []byte(recipe)
	check, wanted := v.check, v.goes.sends.Wanted()
	v.checks.Ask(func(stale *background.Stopper) func() {
		report := check(name, data, wanted, stale)
		return func() {
			v.verdict.takes(report, nil)
			if v.goes.sends.List(report.Entities) {
				// A table was renamed, so what was asked for named one that is
				// gone. Asked once more, with the tables there are now.
				v.requestsChanged()
				return
			}
			v.draw()
		}
	}, func(err error) func() {
		// 🔴 A crash is NOT drawn as a refusal, though the screen has one and
		// it would have fitted. A refusal here says that the recipe reads
		// correctly and still cannot be run, which is a sentence about what
		// somebody wrote. This is a sentence about us, and putting our defect
		// under their heading is the dishonesty this whole tool argues against.
		return func() {
			v.verdict.takes(Answer{}, err)
			v.draw()
		}
	})
}

// Checking reports whether a check is going on, for a caller with nobody
// looking at the screen.
func (v *View) Checking() bool { return v.verdict.checking }

// draw puts on the screen everything that depends on its state: the card and
// its heading, the marks beside the lines it names, the one action in the
// band, and the terminal line.
func (v *View) draw() {
	v.drawCard()
	v.editor.MarkLines(v.verdict.problemLines())
	v.drawAction()
	v.drawCommand()
	v.file.draw()
	if v.stepAndCard != nil {
		v.stepAndCard.Refresh()
	}
}

// drawCard fills the card with the one thing it says, and the heading over it
// with which thing that is.
//
// A run, going on or finished, takes the place of the answer rather than
// standing beside it, because both answer the question of what pressing the
// button means and a screen that shows both at once makes a person work out
// which one is current. Among the answers, the problems TAKE THE PLACE of the
// verdict for the same reason. It is the same shape the take screen uses.
func (v *View) drawCard() {
	heading := i18n.RecipeHeadingDescribes
	var blocks []fyne.CanvasObject
	switch {
	case v.run.Stage() != running.Ready:
		heading = i18n.RecipeHeadingResult
		blocks = v.runContent()
	default:
		blocks = v.answerContent()
	}
	v.cardBox.Objects = blocks
	v.cardBox.Refresh()
	v.cardHeading.Objects = []fyne.CanvasObject{v.heading(heading)}
	v.cardHeading.Refresh()
}

// answerContent is what the card says about the recipe on the screen, and
// under it in every case the list of what this build can generate.
//
// The list is last and in every answer, because it answers what can be written
// rather than anything about what is written. Closed until somebody opens it,
// and it stays open through the next answer because it is the same widget put
// back rather than a new one built. It stays in THIS card because this one
// scrolls, which is what an open list of seventeen names needs: a border gives
// its bottom edge the height that edge asks for, and rendering the open list
// as one ended the process on 2026-09-08 with a field laid out at minus 171.
func (v *View) answerContent() []fyne.CanvasObject {
	var blocks []fyne.CanvasObject
	said := &v.verdict
	switch {
	case said.checking && !said.judgedBefore():
		blocks = append(blocks, paint.Paragraph(v.text.T(i18n.RecipeChecking)))
	case said.crashed != nil:
		blocks = append(blocks, said.crash()...)
	case !said.checked:
		blocks = append(blocks, v.empty()...)
	case len(said.answer.Report.Problems) > 0:
		blocks = append(blocks, said.problems()...)
	case said.answer.Refused != nil:
		// 🔴 A recipe the validator approved and the plan will not run. It takes
		// the place of the approval rather than standing under it, for the same
		// reason the problems do: two answers to one question make a person work
		// out which is current, and here one of them would be wrong.
		blocks = append(blocks, said.refusal()...)
	default:
		blocks = append(blocks, v.clean()...)
		blocks = append(blocks, sampleOnScreen{v.text}.blocks(said.answer.Sample)...)
	}
	blocks = append(blocks, said.willNotDo()...)
	blocks = append(blocks, said.unchecked()...)
	return append(blocks, paint.Hairline(palette.LineQuiet), v.generators.OnScreen())
}

// empty is what the card says to somebody who has written nothing yet: what to
// do, and the examples that do it for them.
//
// 🔴 The offer of the examples belongs to the empty screen and to no other
// state. A control offering to replace what somebody has written is a control
// that has to ask first, and one sitting there disabled in every other state is
// a line of furniture. They stand under the sentence that explains them rather
// than in the heading of the column (DEC-246), and pressing one is one of the
// ways the screen stops being empty, which is why it puts the keyboard in the
// field afterwards.
func (v *View) empty() []fyne.CanvasObject {
	return []fyne.CanvasObject{
		paint.Paragraph(v.text.T(i18n.RecipeEmpty)),
		v.apiOffer(),
		paint.Column(palette.NameStepTight,
			paint.Caption(v.text.T(i18n.RecipeExample)),
			v.exampleRows()),
	}
}

// clean says the recipe can be used, what was read to say so, and what a run
// would write.
//
// The counts are there for the same reason the command line prints them: they
// are how somebody sees that the recipe was READ rather than skimmed, and a
// bare approval of a file the tool misunderstood is the one answer this product
// must never give.
func (v *View) clean() []fyne.CanvasObject {
	verdict := paint.Column(palette.NameStepTight,
		paint.Headline(paint.IconCheck, palette.StateSuccess, v.text.T(i18n.RecipeNoObjections)),
		paint.Paragraph(v.text.Counted(v.verdict.answer.Report.Entities, i18n.RecipeEntity, i18n.RecipeEntities)+
			", "+v.text.Counted(v.verdict.answer.Report.Fields, i18n.RecipeField, i18n.RecipeFields)))
	blocks := []fyne.CanvasObject{verdict}
	unsent := v.unsent()
	if unsent != nil {
		// Before the verdict, because the button waits for it, and the controls it
		// is about leave the card a few lines.
		blocks = []fyne.CanvasObject{unsent, verdict}
	}
	if would := v.wouldWrite(); would != nil {
		blocks = append(blocks, would)
	}
	if answer := v.verdict.answer; unsent == nil {
		blocks = append(blocks, v.goes.sends.Before(requestparts.Told{Sends: answer.Sends,
			NotSent: answer.NotSent, Damages: answer.Damaged})...)
	}
	blocks = append(blocks, v.damageOrdered()...)
	return append(blocks, paint.Hairline(palette.LineQuiet))
}

// unsent is what stands in the way of the requests asked for, or nothing.
func (v *View) unsent() fyne.CanvasObject {
	sends, answer := v.goes.sends, v.verdict.answer
	switch {
	case sends.Refusal().Refused():
		return sends.Refusal().OnScreen(v.text)
	case sends.Unfinished():
		return sends.Missing()
	case sends.Asked() && answer.Unsent != nil:
		return requestparts.Refused(answer.Unsent).OnScreen(v.text)
	}
	return nil
}

// choiceWords is what this screen calls the dataset its recipe makes.
var choiceWords = damageparts.ChoiceWords{
	Data: i18n.RecipePlanDataset, Chosen: i18n.RecipePlanChosen,
	None: i18n.RecipePlanNoRows, NoneChosen: []i18n.Key{i18n.RecipePlanNoneChosen},
}

// damageOrdered says what the policy of the recipe will do before anything is
// written, or that an extra form of the manifest has nothing to export.
//
// # Why this is said before the button rather than only after it
//
// 🔴 Until 2026-09-24 this screen said nothing about a policy and wrote nothing
// for one (B-300), so the one thing this product is for was missing from the
// screen that describes a run before it happens. The command line answers the
// same question on a dry run, and parity asks the window to answer it here,
// with the same numbers from the same walk over the catalog (DEC-252).
//
// The rows under this stay clean on purpose, and the sentence says so. They
// are the first rows the run generates, and the damage is drawn over the whole
// run, so rows damaged here would be a promise about which rows get damaged
// that nothing has checked.
func (v *View) damageOrdered() []fyne.CanvasObject {
	if !v.verdict.answer.Damaged {
		if v.goes.form == "" {
			return nil
		}
		return []fyne.CanvasObject{v.formUnused()}
	}
	planned := v.verdict.answer.Planned
	layers := make([]string, 0, len(planned.ByLayer))
	for _, layer := range planned.ByLayer {
		layers = append(layers, layer.Layer)
	}
	// The two sentences stand together under the plan, because they are one
	// answer about what the run writes: which damage it orders, into files that
	// carry the damage the rows below do not show.
	return []fyne.CanvasObject{paint.Column(palette.NameStepRelated,
		damageparts.Choice(v.text, planned, choiceWords),
		damageparts.PlanRows(v.text, planned, damageparts.NameWidth(v.text, layers)),
		paint.Column(palette.NameStepTight,
			paint.Paragraph(v.text.T(i18n.TakePlanEveryOrder)),
			paint.Paragraph(v.text.T(i18n.RecipeSampleBeforeDamage))))}
}

// formUnused is the sentence saying that the extra form of the manifest has
// nothing to export, with the mark of a warning: it is a setting somebody chose
// that will do nothing, and the command line says the same about --manifest.
func (v *View) formUnused() fyne.CanvasObject {
	return paint.Marked(paint.IconWarn, palette.StateWarning, paint.Paragraph(v.text.T(i18n.RecipeFormUnused)))
}

// wouldWrite names the files a run would make and where, which is the answer a
// dry run gives at the other surface, or says that there is nowhere yet.
//
// The names come from the sample rather than from the recipe, because the
// sample got them by watching the writer ask for them. A screen working them
// out from the entities would be right about the comma separated form and
// wrong about the one that writes a single file.
//
// 🔴 The one reason the button can be disabled while the recipe is clean is
// said HERE, under the files, rather than beside the button (DEC-246): it is
// the first thing in the card after the verdict, so it stands above the fold,
// and it is about exactly the thing it stands under.
func (v *View) wouldWrite() fyne.CanvasObject {
	if len(v.verdict.answer.Sample.Files) == 0 {
		return nil
	}
	data := make([]string, 0, len(v.verdict.answer.Sample.Files))
	for _, file := range v.verdict.answer.Sample.Files {
		data = append(data, file.Name)
	}
	// The manifest and the note beside the data are named by the function the
	// run names them with, so that this list and the one after the run are one
	// sentence rather than two that agree today.
	names := produce.Writes(append(data, v.verdict.answer.Sends.Tool.Files...), v.verdict.answer.Damaged, v.goes.form)
	into := v.goes.into()
	if into == "" {
		return paint.Column(palette.NameStepHairline,
			paint.Caption(v.text.T(i18n.RecipePlanWrites)),
			paint.Paragraph(fault.Listed(names)),
			paint.Paragraph(v.text.T(i18n.RecipeNeedDirectory)))
	}
	writes := paint.Fact(v.text.T(i18n.RecipePlanWrites), fault.Listed(names)+" "+v.text.T(i18n.RecipeIn)+" "+into)
	if v.goes.countedAtHome() {
		writes = paint.Column(palette.NameStepTight, writes, paint.Paragraph(v.text.T(i18n.RecipeOutAtHome)))
	}
	there := v.inTheWay.Look(into, names, v.draw)
	if len(there) == 0 {
		return writes
	}
	// Under the files, because it is about them, and marked as a warning in
	// both cases: one run would stop, the other would replace somebody's files.
	return paint.Column(palette.NameStepTight, writes,
		paint.Marked(paint.IconWarn, palette.StateWarning, paint.Paragraph(
			v.inTheWay.Said(there, v.goes.replace.Checked, v.text.T(i18n.RecipeReplace)))))
}
