// Package quickview is the screen that answers the shortest question this tool
// takes: one value, now.
//
// # Who this screen is for, and why it is a screen of its own
//
// The persona it serves is the manual tester of docs/01, who wants a valid
// identifier of a particular kind and wants it in seconds, and who is not
// writing a recipe. Putting the same thing inside the recipe editor would have
// been less work and would have hidden the first thing this product promises
// inside a panel that persona has no reason to open.
//
// # Why choosing produces and typing does not
//
// The promise is under five seconds, so a screen that asks somebody to choose a
// generator and then press a button has one step too many: choosing is what
// produces. A field somebody TYPES into is the other half, and it waits for
// Generate (DEC-235) - because a field that produced on every keystroke made a
// thirty two character seed regenerate the set thirty two times, and would make
// a typed count of five hundred do it at 5, at 50 and at 500.
package quickview

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// View is the screen.
type View struct {
	text i18n.Catalogue
	// locale is which locale the values are drawn from. It is a field rather
	// than a constant because which roles a value reads depends on it, and the
	// screen that offers a field has to ask the same question the mode does.
	locale string
	// generators is the register this build carries, asked once and kept, so
	// that the list on screen and the list the mode knows are one list.
	generators []string
	// copied is the clipboard and the control saying that it filled it
	// (copied.go).
	copied copied

	chooser *parts.Select
	locales *parts.Select
	gender  *parts.Select
	// howMany is how many values to produce, typed rather than chosen.
	//
	// 🔴 It was a list of four until 2026-09-09, on the argument that a box
	// somebody can type any number into invites one that fills the window with
	// a wall nobody reads. The owner overruled it in one sentence: a list
	// LIMITS the number, and the limit was four arbitrary points rather than a
	// measurement. What replaces the argument is a measured ceiling and a
	// refusal that names the command line, which has none - so the wall is
	// still refused and the number is no longer somebody's guess.
	howMany *parts.FieldEntry
	born    *parts.FieldEntry
	seedBox *parts.FieldEntry
	// own is the settings only some kinds take (settings.go). Each is on screen
	// only beside a kind that takes it, under its name in showing.
	own *kindSettings

	copy  *parts.Button
	again *parts.Button
	// generate is the one action this screen is for, and the only filled
	// button on it (DEC-235).
	//
	// It took that role from copy, which held it from 2026-09-08 only because
	// it was then the sole thing here anybody presses on purpose. Copying is
	// what a person does AFTER they have what they came for.
	generate *parts.Button
	// stop takes the place of generate while values are still being worked
	// out, and action is the one object holding the two (working.go).
	stop   *parts.Button
	action *fyne.Container

	// work is where values are worked out, queue keeps the newest question to
	// it, and looking stops the look that turns the screen to working, or is
	// nil while nothing is looked at (working.go says why all three).
	work    background.Work
	queue   *background.Latest
	looking func()
	// working is whether the screen says that values are still coming, and
	// waitingFor is how many values the newest question asked for.
	working    bool
	waitingFor int
	// keys moves the keyboard between generate and stop when one takes the
	// place of the other.
	keys parts.Handover

	// settings holds whichever fields the chosen kind actually reads, and it is
	// refilled rather than hidden.
	//
	// 🔴 A row rather than the form of the toolkit, changed on 2026-09-09. A
	// form draws a column of labels beside a column of controls, which is the
	// right shape for a page of settings and the wrong one for a strip of
	// chrome four fields wide: it spent a third of the window on a column of
	// right aligned words. The label now stands ABOVE its control, which is
	// what the accepted drawing asks for and what paint.FieldLabel draws.
	settings *fyne.Container
	// showing is which optional settings have a field on screen: the roles the
	// chosen kind reads, and the locale where it changes the kind (under
	// settingLocale). A test asks the screen this rather than counting pixels,
	// and the request and the line at the foot carry only what it holds.
	showing map[string]bool

	// values are what the mode produced, kept as a list rather than as one
	// joined string.
	//
	// The screen draws them as numbered rows now, and a row is a thing the
	// layout can space, band and measure. Joined into a label they were one
	// object as tall as ten lines, which is why the count of them could not
	// change anything about how they looked.
	values []string
	told   *widget.Label
	// list is the card of values, built once and handed each new set, and
	// listShown is it with the ring the keyboard lights (valuesCard says why).
	list      *parts.ScrolledRows
	listShown fyne.CanvasObject

	// result is the card and its heading, or the sentence saying why there is
	// no card. Refilled by settle, for the reason settings is.
	result *fyne.Container
	// about is the panel describing the chosen kind, refilled whenever the kind
	// or the locale changes, which are the only two things it depends on, and
	// described is which kind and locale it holds now.
	about     *fyne.Container
	described describedFor

	// commandBar is the band at the foot: the line that would do this in a
	// terminal, and the button that puts it in the clipboard.
	//
	// The line is shown rather than run. A window able to run the command line
	// would be a second way to do everything on this screen, and the two would
	// answer differently the first time one of them changed.
	commandBar *parts.CommandLine

	// shown is the request the values on screen came from, and shownLine is
	// the line that reproduces them. Both are empty while no values are shown.
	// They are what a refusal keeps (refuse) and what a press asking for the
	// same thing is compared with (apply).
	shown     quick.Request
	shownLine string
	content   fyne.CanvasObject
}

// New builds the screen. work says where values are worked out: off the thread
// that draws in a window, and where they are asked for in a stored state or a
// test (working.go).
func New(text i18n.Catalogue, clipboard parts.Clipboard, work background.Work) *View {
	view := &View{text: text, copied: copied{clipboard: clipboard}, work: work}
	if view.work.Read == nil {
		view.work.Read = background.ReadHere
	}
	view.queue = background.NewLatest(view.work.Read)
	view.generators = quick.Generators(view.locale)
	view.build()
	return view
}

// Content is what the frame is given.
func (v *View) Content() fyne.CanvasObject { return v.content }

// buildActions makes the buttons of the screen, the line a terminal would take
// and the two marks saying that the clipboard was filled.
func (v *View) buildActions() {
	// "Copy all" rather than "Copy" since 2026-10-21, at the owner's word: a
	// row copies ONE value when clicked, so the button over the rows has to
	// say that it takes every one of them.
	v.copy = parts.NewButton(v.text.T(i18n.QuickCopyAll), v.putInClipboard)
	v.copy.ShowIcon(paint.IconCopy)
	v.generate = parts.NewPrimaryButton(v.text.T(i18n.QuickGenerate), v.apply)
	v.stop = parts.NewButton(v.text.T(i18n.QuickStop), v.Stop)
	v.action = actionOf(v.generate, v.stop)
	v.keys = parts.Handover{Anchor: v.howMany}
	v.again = parts.NewButton(v.text.T(i18n.QuickAgain), v.drawAgain)
	v.again.ShowIcon(paint.IconAgain)

	// The band every screen with a command carries, with the line whole in it
	// rather than cut (UX-GUI-028). parts.CommandLine says why it is neither
	// cut nor wrapped.
	v.commandBar = parts.NewCommandLine(v.text.T(i18n.CommandCopy), v.text.T(i18n.CommandCopied),
		v.copied.clipboard, nil)
	v.commandBar.Confirm = func() { v.copied.saysSo(v.commandBar.Copy) }

	// 🔴 The button that filled the clipboard says so itself, for a moment
	// (parts.Button.Confirm). A clipboard cannot be seen, so a person who finds
	// no confirmation cannot tell a button that worked from one that did
	// nothing - which is the owner's report of 2026-09-09 that put a sentence
	// beside each button. That sentence then stayed until the next copy, still
	// claiming the clipboard held what it held an hour ago, and the owner asked
	// on 2026-10-21 for the button to say it instead. Before 2026-09-09 the
	// message went into the sentence above the card, seven hundred pixels from
	// the button, and replaced the warning that values may repeat.
	v.copy.Confirmed = v.text.T(i18n.QuickCopied)
}

// build makes the controls, lays them out and opens the screen on a value. The
// order of those steps matters, and the comments inside say why.
func (v *View) build() {
	v.buildChoosers()
	v.buildFields()
	v.buildActions()

	// 🔴 The values are no longer ONE label, changed on 2026-09-09.
	//
	// They were a single label holding every value joined by newlines, at the
	// heading size, and the comment here explained at length why that label was
	// the largest thing on the screen. The trouble is what a label cannot be: a
	// row. Nothing could band every second value, nothing could give a value the
	// room to grow with the window, and the number beside a value had nowhere to
	// go, so a person comparing the fourth value against their own data had to
	// count lines with a finger.
	//
	// They are drawn as rows now, out of the primitives, and the list itself is
	// the state. What is left here is the sentence the screen says about them,
	// which is a paragraph and therefore still a label.
	v.told = widget.NewLabel("")
	v.told.Importance = widget.LowImportance
	v.told.Wrapping = fyne.TextWrapWord
	v.showing = map[string]bool{}
	v.list = NewValueList()
	v.listShown = v.list.Framed()

	// 🔴 In reading order, because the toolkit walks the objects in the order
	// they were given and not in the order they are drawn. The screen next door
	// paid for that once: the button at the top of it was the last stop of the
	// keyboard.
	v.lay()

	// 🔴 Last, and the order is the whole reason this line is here rather than
	// beside the control it sets. Choosing runs the callback, the callback
	// draws, and drawing writes into two labels and rebuilds a form. Setting it
	// where the chooser is built reached all of them before any existed, and
	// the window died on a nil pointer with every test green up to that point,
	// because nothing else on this screen calls its own callback while being
	// built.
	v.gender.SetSelected(v.text.T(i18n.QuickGenderAny))
	// Before the locale, because choosing a locale draws, and a draw before
	// the count has a choice would ask the mode for nought values and be
	// refused for something nobody touched.
	v.howMany.SetText(opensOn)
	v.locales.SetSelected(quick.DefaultLocale)
	// Last, because choosing a kind is what draws, and everything the drawing
	// reads has to be in place before it runs. This is the call that makes the
	// window open on a value rather than on an empty form.
	v.chooser.SetSelected(opensWith)
}

// lay puts the controls on the screen, apart from making them.
//
// Two functions rather than one, because building this screen passed the limit
// on the length of a function, and the limit is bent for nothing. The seam is
// the one that costs least: what the controls ARE does not change when the
// arrangement of them does.
//
// The arrangement itself lives next door in shape.go, which holds the drawing
// and nothing else. This function is where the three parts are made and handed
// to it, and where the two that get refilled are created empty.
func (v *View) lay() {
	// Both are containers this screen refills rather than rebuilds, because a
	// screen built once cannot reach into itself any other way, and because
	// the alternative is hiding things that are drawn but empty, which is the
	// fault this screen was corrected for twice already.
	v.settings = container.NewStack()
	v.result = container.NewStack()
	v.about = container.NewStack()

	// 🔴 The panel is wrapped so that it takes the height of what is IN it
	// rather than the height of the window. Given the edge of a border it would
	// be stretched to the full height, and a card with three paragraphs in it
	// and six hundred pixels of empty interior reads as a thing that failed to
	// load. The same rule the card of values follows, for the same reason: the
	// surplus stays on the bare window, where it reads as room.
	hugging := container.NewVBox(v.about)

	// The values take what is left and the panel keeps its width, which is the
	// way round that follows the content: a value is short and a paragraph has
	// a readable line length, so the one that must not stretch is the panel.
	//
	// The values come first in the container for the reason the whole screen
	// does: that is the order the keyboard walks, and they are what a person
	// came for.
	body := paint.Pad(palette.NameStepSection, palette.NameStepSection,
		palette.NameStepMajor, palette.NameStepMajor,
		container.New(layout.NewBorderLayout(nil, nil, nil, hugging),
			v.result, hugging))

	v.content = v.shape(v.settingsBand(v.settings), body, v.commandBar.OnScreen())
}

// settle puts into the screen whatever this screen currently has to say.
//
// # Why the parts are REBUILT rather than shown and hidden
//
// Hiding was the old answer and it produced two defects in two days, both found
// on the pixels rather than by a test. A bordered box with nothing in it reads
// as a thing that failed to load, and the sentence explaining a refusal lived
// INSIDE the block that was hidden whenever there was no value, which is
// exactly when a refusal has something to say. Building the block that belongs
// to the current state cannot leave an empty frame behind and cannot hide a
// sentence inside one, because the state decides what exists rather than what
// is visible.
//
// # The three states, and why a refusal is not the absence of a value
//
// Values, a refusal, or values with something said above them, which since
// 2026-12-07 includes a refusal that kept the values of the request before it
// (refuse). Asking only whether there is a value cannot tell a screen that
// produced nothing yet from one that answered no.
func (v *View) settle() {
	v.result.Objects = []fyne.CanvasObject{v.answer()}
	v.result.Refresh()
}

// UseLocale picks a locale, the way a person clicking the list would.
func (v *View) UseLocale(locale string) { v.locales.SetSelected(locale) }

// Choose picks a generator, the way a person clicking the list would.
//
// Exported for the reason the other screens export theirs: the guard holding
// what every screen draws and the probe rendering each state have to reach a
// state where a value is on screen, and setting the fields directly would reach
// one the controls cannot produce.
func (v *View) Choose(generator string) { v.chooser.SetSelected(generator) }

// Generate presses the button, the way a person with a typed seed would.
//
// It goes through the control rather than calling draw, so a button wired to
// nothing fails the guard that uses this instead of passing it.
func (v *View) Generate() { v.generate.Tapped(nil) }

// TypeSeed puts characters in the seed field WITHOUT applying them, which is
// what a person typing does. Generate is the second half.
//
// It exists so that a guard can tell the two halves apart. Everything else in
// this file that sets a field also produces, and a test using those could not
// see the difference DEC-235 makes.
func (v *View) TypeSeed(seed string) { v.seedBox.SetText(seed) }

// ChooseGender picks a gender, for the same reason.
func (v *View) ChooseGender(gender string) { v.gender.SetSelected(gender) }

// ChooseCount picks how many values to produce, for the same reason.
func (v *View) ChooseCount(howMany string) {
	v.howMany.SetText(howMany)
	v.draw()
}

// SetSetting types a value into the field of that setting and applies it, the
// field plus the button, as SetBorn does for the date. For a setting offered as
// a list it chooses that value, as the command line writes it, and choosing
// draws on its own.
func (v *View) SetSetting(name, value string) {
	if !v.own.set(name, value) {
		v.draw()
	}
}

// Told is what this screen currently says beside the values, or instead of
// them. A guard reads it rather than looking for a sentence in the tree.
func (v *View) Told() string { return v.told.Text }

// SetBorn types a date of birth and applies it, which is two acts since
// DEC-235: a typed field no longer produces on its own, so this is the field
// plus the button rather than the field alone.
func (v *View) SetBorn(date string) {
	v.born.SetText(date)
	v.draw()
}

// UseSeed fixes the seed, so that a picture of this screen is the same picture
// tomorrow. Without it every render would draw a different value and the stored
// screens would never match.
// 🔴 It puts the seed in the FIELD and then produces, rather than setting the
// value behind it. Since DEC-235 the field is the request and produce reads it
// there, so setting only the field behind would be overwritten by the empty box
// on the next line - every render would have drawn a random seed and the stored
// screens would have stopped matching, which is exactly what this method exists
// to prevent.
func (v *View) UseSeed(seed string) {
	v.seedBox.SetText(seed)
	v.draw()
}

// Value is what is on screen, for a test that asks rather than reads pixels.
//
// Joined by newlines, which is the shape the command line writes and the shape
// every caller of this already expects. The screen draws them as rows, and this
// is the one place the two forms meet.
func (v *View) Value() string { return strings.Join(v.values, "\n") }

// 🔴 opensOn and commandDefault are both "how many by default" and they are
// NOT the same number. Holding them under one name is the mistake this pair is
// written out to avoid.
//
// opensOn is what this SCREEN starts with. It is ten rather than one because
// of what a person sees when the window opens, which is the state no drawing
// ever shows: with one value the screen stood 57.5% empty at the size the
// window is actually kept, measured with tools/pustka.py, and ten brings that
// to 36.8%. A tester filling the same form over and over wants a handful, and
// the one who wants exactly one takes the top of the list.
//
// commandDefault is what the COMMAND LINE does when the flag is left out, and
// that stays one: it is the older behaviour, the verb is the one whose answer
// is meant to be piped, and changing it would alter what an existing script
// produces. The command shown on this screen therefore carries --count
// whenever the screen differs from it, which with the setting above is from
// the moment the window opens.
const (
	opensOn        = "10"
	commandDefault = "1"
)

// opensWith is the kind of value this SCREEN starts on, and it belongs to the
// pair above rather than beside it: it is a third answer to "what does the
// window do before anybody has said anything", and the command line has no
// counterpart at all, since naming a generator there is required.
//
// 🔴 Until 2026-09-08 this screen opened on nothing chosen, and it is the
// screen the window itself opens on, so that was the first thing anybody saw of
// this product: an empty form and, at the size the window is kept, 76.9 per
// cent black. Measured with tools/pustka.py. Opening on a value fills that with
// the product rather than with anything written to fill it.
//
// # Why this one
//
// It belongs to the country of the locale this screen opens on, which is en-US
// and puts the kinds of that country under the first heading of the list, so the
// kind on screen stands where a person opening the list looks first. The choice
// of locale itself is not beside it, because an SSN is the same in every
// locale (B-367). It has a reserved range, so the values shown before anybody
// has chosen anything cannot belong to a real person, which is rule nine and
// matters most exactly here, where the values appear without being asked for.
// And it is recognisable, which the first screen of a tool has to be.
//
// Nothing is read from a disk and nothing is written, so DEC-35 does not reach
// this: what it forbids is a surface that ACTS on opening, and producing a
// value in memory is what this screen is.
const opensWith = "ssn"
