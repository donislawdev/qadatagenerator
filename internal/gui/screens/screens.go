// Package screens says which screens this window has, in which states, and how
// each state is reached.
//
// # Why this exists rather than a list in each place that needs one
//
// Two things need to put a screen into a state without a person: the guard that
// checks the window still draws what it drew yesterday, and the probe in tools
// that renders every state to a picture. Written twice, those two lists drift,
// and the drift is silent because both keep passing. The neighbouring project
// measured exactly that on the day their second screen arrived: their probe
// asked every screen for a field that only one of them had, so two states were
// never photographed and nothing said so.
//
// So the list lives once, here, and both callers walk it.
//
// # Why the sample is built in code rather than read from a file
//
// A manifest on disk would have to be regenerated whenever the format moves,
// and the thing that notices a format move is precisely the guard reading it.
// A manifest built here moves with the model in the same commit, and the golden
// files below it are then a statement about the drawing rather than about the
// reader.
package screens

import (
	"maps"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"github.com/donislawdev/qadatagenerator/internal/adapter/catalogyaml"
	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/manifestjson"
	"github.com/donislawdev/qadatagenerator/internal/damage"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/about"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/catalogue"
	"github.com/donislawdev/qadatagenerator/internal/gui/inspectview"
	"github.com/donislawdev/qadatagenerator/internal/gui/manifestview"
	"github.com/donislawdev/qadatagenerator/internal/gui/outward"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/quickview"
	"github.com/donislawdev/qadatagenerator/internal/gui/recipeview"
	"github.com/donislawdev/qadatagenerator/internal/gui/shell"
	"github.com/donislawdev/qadatagenerator/internal/gui/takeview"
	"github.com/donislawdev/qadatagenerator/internal/take"
	"github.com/donislawdev/qadatagenerator/internal/version"
)

// Data is what the states are drawn from.
type Data struct {
	Promised  manifest.Manifest
	Actual    response.Record
	HasActual bool
	// SourcePath is a file this tool did not make, for the screen whose whole
	// subject is somebody else's file.
	//
	// It is a path rather than the contents, because that screen reads a file
	// the way a person hands it one. Building its state from a value in memory
	// would photograph a screen nobody can reach.
	SourcePath string
}

// Quick is the state of the screen that produces one value.
//
// The seed is here and is never empty in a state that shows a value, and that
// is the whole reason this type exists. Without a seed that screen draws a new
// one every time, which is what it is for, and a stored picture of it would
// differ from itself on every run.
type Quick struct {
	// Generator is what is chosen in the list.
	Generator string
	// Gender and Born are the two fields, as somebody typed or chose them.
	Gender string
	Born   string
	// Seed fixes the value, so a picture of this screen is the same picture
	// tomorrow.
	Seed string
	// HowMany is the count as it is chosen in the list, left empty for a state
	// that says nothing about it and therefore shows what the screen opens on.
	HowMany string
	// Locale is the data locale chosen, left empty for the one the screen
	// opens on. Chosen before the kind, so that the kind is drawn once.
	Locale string
	// Settings are typed into the fields of the settings the kind takes, by
	// the name of the setting, and applied in the order of those names.
	Settings map[string]string
	// Working presses Again once everything else is set and holds that
	// question unanswered, so the picture is the screen while values are
	// still coming. Stopped does the same and then presses Stop.
	Working bool
	Stopped bool
}

// Chosen reports whether this state asks for anything on that screen.
func (q Quick) Chosen() bool { return q.Generator != "" }

// Keyboard is a walk through the window, as a person would make it.
//
// Tabs are counted rather than named, because the toolkit moves focus by
// position and naming a control here would be a second register of what the
// window already holds.
type Keyboard struct {
	Tabs int
	Keys []fyne.KeyName
	// Typed is written after Keys, character by character, to whatever holds
	// the keyboard then - which is the search field of an open panel, since
	// opening it is one of Keys. Then is pressed after that, so a state can
	// type a filter and walk what it left.
	Typed string
	Then  []fyne.KeyName
}

// Pointer is where the mouse is while the picture is taken.
//
// # Why this exists at all, and it is measured rather than tidy
//
// Until 2026-09-09 no picture in this repository had a mouse in it, so no
// picture could show what a control looks like under one. The window had
// nothing to show either - the controls stopped answering the pointer the day
// they took their drawing off the toolkit - and the two absences hid each
// other. Measured on the real binary that day: a window with the pointer over a
// sidebar item was identical to one with the pointer in empty space, to the
// last of 1,965,600 pixels.
//
// # Why the control is named by a count of tabs
//
// Because that count already exists, is already walked by tools/klawiatura, and
// already goes stale in exactly one way that one tool already reports. A second
// way of naming a control - a position in pixels, a label to search the tree
// for - would be a second register of the window, with its own way of being
// wrong and nothing watching it.
//
// A state carries a Keyboard or a Pointer and not both. The walk starts from
// nothing in each case, so two walks in one state would be one walk of the sum,
// which is not what either number says.
type Pointer struct {
	// Tabs counts the walk that names the control, from the start of the
	// window. Nought means no pointer is on this screen at all, so the first
	// control is one rather than nought.
	Tabs int
	// Pressed holds the button down on that control, which is the state between
	// a person deciding and the window answering.
	Pressed bool
}

// Ran is what a run of the take and corrupt mode left, for the states that show
// one.
//
// # Why the outcome is declared rather than produced
//
// A real run writes files, and a list of states that wrote files would put them
// either in this repository or in a directory whose name then appears in every
// stored tree. Both make the guard comparing those trees answer about something
// other than the drawing.
//
// So these states photograph the DRAWING of an outcome, from an outcome handed
// to the screen the same way a real run hands it one. What holds the other half,
// that the button really damages a file and really says what it wrote, is a test
// in internal/gui/takeview which runs the whole thing into a directory of its
// own. Neither answers the other's question.
type Ran int

const (
	// RanNothing is a screen where nobody has pressed the button.
	RanNothing Ran = iota
	// RanInFlight is a run going on, which is the state that carries the way to
	// stop it.
	RanInFlight
	// RanWritten is a run that carried out everything it ordered.
	RanWritten
	// RanPartial is a run that wrote its files with some of the ordered damage
	// unapplied. docs/17 calls this the fifth state, and it is the one this
	// product exists to make visible.
	RanPartial
	// RanStopped is a run somebody ended.
	RanStopped
	// RanFailed is a run that ended on a failure.
	RanFailed
	// RanOversized is a run that succeeded and left a manifest this build will
	// not read back. It is a separate state because nothing about it looks
	// wrong: the files are written, the counts add up, and the only sign is a
	// sentence this screen did not say until 2026-09-03.
	RanOversized
	// RanNothingChosen is a run that succeeded and ordered nothing, because
	// its share chose no record. Two noughts under a mark of success is what it
	// showed until 2026-11-30 (UX-GUI-002).
	RanNothingChosen
)

// State is one screen in one condition, and how to get there.
type State struct {
	// Name is the file name a picture of this state gets, so it is a word
	// somebody reads in a directory listing rather than an index.
	Name string
	// Purpose says what this state is worth looking at for.
	Purpose string
	// Screen is which screen of the shell it lives on.
	Screen int
	// NeedsManifest and NeedsResponse say what the state cannot be built
	// without, so a caller with neither skips it loudly instead of drawing an
	// empty screen and calling it the state that was asked for.
	NeedsManifest bool
	NeedsResponse bool
	// NeedsSource says the state cannot be built without a file this tool did
	// not make.
	NeedsSource bool
	// Layers are the kinds of damage ticked before the picture is taken.
	//
	// They go through the control rather than into the settings behind it, so
	// this reaches the state a person reaches by clicking and not one only this
	// list can produce.
	Layers []string
	// Options unfolds the settings the take screen keeps folded until somebody
	// asks for them (DEC-261), through the same call pressing their heading
	// makes. A setting nobody can photograph is a setting nobody reviews.
	Options bool
	// Share is typed into the share of records before the picture is taken,
	// through the field a person types into. Empty leaves the share the screen
	// opens with.
	Share string
	// TakeOut is typed into the folder the damaged copy is written to, through
	// the field a person types into, for the same reason Into is a word rather
	// than a real path. Empty leaves the folder of the file.
	TakeOut string
	// Ran is what a run left behind, for the states that show one. A state with
	// anything but RanNothing presses the button, so it also needs the kinds of
	// damage above, or the screen would refuse the run it was asked for.
	Ran Ran
	// Recipe is what is written on the recipe editor before the picture is
	// taken. It goes in through the field a person types into, so the state is
	// one somebody reaches by typing rather than one only this list produces.
	Recipe string
	// RecipeFile is the file that recipe came from, for the states showing a
	// recipe held in a file, and RecipeEdited what was typed after it without
	// being saved. The file arrives the way a finished read hands it over.
	RecipeFile, RecipeEdited string
	// Into is the directory the recipe editor writes to, as somebody typed it.
	//
	// 🔴 A word rather than a real path, and never one this machine has. A
	// stored tree carries whatever is in the field, so a real directory would
	// put somebody's home in a file this repository keeps and would differ
	// between two machines running the same guard.
	Into string
	// Form is the extra form of the manifest picked on the recipe editor, the
	// way a person picks it from the list. Empty leaves the list at none.
	Form string
	// Taken is the names every folder of the picture already holds, so a state
	// shows what a person sees before a run into a folder that is not empty
	// (UX-GUI-014). Empty is a folder with nothing in the way.
	Taken []string
	// Wrote is what a run of the recipe editor left, for the states that show
	// one. It presses that screen's button, so it also needs a recipe and a
	// directory, or the screen would refuse the run it was asked for. It is a
	// field of its own rather than Ran, because Ran presses the button of the
	// take screen.
	Wrote RecipeRun
	// Quick is what is chosen on the screen that produces one value. It is a
	// struct rather than four fields of this one, because every field of it is
	// meaningless on any other screen and a state naming one of them by
	// accident would be drawing a screen nobody asked for.
	Quick Quick
	// Values is what the Check values screen is given (inspect.go).
	Values Values
	// Checking leaves the judging of the recipe unanswered, which is the screen
	// a person looks at while a large one is being read. It is the recipe
	// editor's twin of Reading below, and separate for the same reason: the two
	// screens are told to wait by different places of work.
	Checking bool
	// Generators opens the list of what this build can produce, which is closed
	// until somebody asks for it and is therefore invisible in every other
	// state. A list nobody can photograph is a list nobody reviews.
	Generators bool
	// Envelope puts the envelope of a run in the card of the manifest browser,
	// where an entry stands until somebody asks for the run, so it is
	// invisible in every other state for the same reason.
	Envelope bool
	// Limits puts what a comparison could not see in that same card, the third
	// thing it holds since DEC-251, and needs a response to be open.
	Limits bool
	// Problems puts what is wrong with the response as a whole in that card,
	// Format what a response file holds, and Refused hands the screen a
	// response whose rows do not fit the manifest, so that the card explains a
	// refusal under its own heading (DEC-350). Each goes through the call a
	// press of its button makes, or through the comparison a chosen file goes
	// through.
	Problems, Format, Refused bool
	// LockedOut hands the screen the response of an application that let
	// nobody in. Every other response here is about the damage itself, so none
	// of them shows what such a run looks like (DEC-397).
	LockedOut bool
	// Show is the choice made in the chooser over the table of the manifest
	// browser, through the call a pick makes (DEC-350). The zero value lists
	// every entry, which is what the table shows until somebody chooses.
	Show manifestview.Show
	// Reading leaves the read of the file unanswered, which is the screen a
	// person looks at while a large one is being walked.
	//
	// It is a place of work that never answers rather than a flag the screen
	// carries, so this reaches the state by the one road a person reaches it
	// by. A screen told to draw itself as reading would be a picture of a
	// drawing rather than of a state.
	Reading bool
	// Keyboard is applied after the window exists, because focus with no canvas
	// has nothing to land on.
	Keyboard Keyboard
	// Pointer is where the mouse is, applied after the window exists for the
	// same reason and carried instead of a Keyboard rather than beside one.
	Pointer Pointer
	// Catalogue opens the catalogue of controls instead of the window proper,
	// on the page Screen names (DEC-253). It is a flag rather than a screen of
	// the column above, because the catalogue is a frame of its own, the one
	// qadg-gui opens with -catalogue.
	Catalogue bool
}

// Buildable reports whether this state can be drawn from the data given, and
// says what is missing when it cannot.
func (s State) Buildable(data Data) (bool, string) {
	if s.NeedsManifest && data.Promised.SpecVersion() == "" {
		return false, "no manifest"
	}
	if s.NeedsResponse && !data.HasActual {
		return false, "no response record"
	}
	if s.NeedsSource && data.SourcePath == "" {
		return false, "no source file"
	}
	return true, ""
}

// Assemble builds the whole window in one state, and hands back its content.
//
// The screen is put into its state through the same calls the file chooser
// makes, so nothing here can reach a state a person cannot.
func Assemble(text i18n.Catalogue, data Data, state State) fyne.CanvasObject {
	if state.Catalogue {
		return catalogue.Content(text, Brand(text), CatalogueSamples(), state.Screen)
	}
	// The clipboard is nothing at all, for the reason given at the other
	// screens: a state of this list is a picture, and a picture that reached
	// the clipboard of the machine taking it would change something outside
	// itself.
	view := manifestview.New(text, nil, manifestview.Files{}, background.ReadHere, nil)
	// The read happens where it is asked for, because this caller has no
	// drawing thread to hand anything back to and wants the screen finished by
	// the time the call returns. Nothing is watching for a signal either: these
	// screens belong to a test and to a probe rather than to a process somebody
	// can ask to stop.
	// The clipboard is nothing at all, for the same reason the way to write is:
	// a state of this list is a picture, and a picture that reached the
	// clipboard of the machine taking it would change something outside itself.
	// The Open folder button opens nothing, for the same reason: a picture that
	// opened a folder on the machine taking it would change something outside
	// itself. Nor is the disk asked what a folder holds, since the answer would
	// differ between two machines drawing the same state.
	folders := outward.NewFolders(text, pictureFolder{holds: state.Taken}, background.ReadHere, nil)
	takeScreen := takeview.New(text, nil, describedDamage(), take.Open, background.Work{
		Run:  outcomeOf(state.Ran),
		Read: readingFor(state.Reading),
	}, folders, nil)
	// 🔴 The way to write never writes. A state of this list is a picture, and a
	// picture that wrote a dataset would leave it either in this repository or
	// in a directory whose name then appears in every stored tree. For a state
	// that shows what a run left it answers with what a run of that shape
	// answers, and for every other state it is nothing at all. That the button
	// really writes is held by a test in the screen's own package against a
	// directory of its own.
	recipeScreen := recipeview.New(text, recipeview.Checker(describedDamage()), recipeRunFor(state.Wrote),
		background.Work{Read: readingFor(state.Checking), Produce: producedHere}, folders, nil)
	recipeScreen.OfferLayersOf(describedDamage())
	// The clipboard is nothing at all here, for the same reason the way to
	// write is: a state of this list is a picture, and a picture that reached
	// the clipboard of the machine taking it would change something outside
	// itself. That the button really copies is held by a test in the screen's
	// own package against a clipboard of its own.
	held := &heldQuestion{}
	quickScreen := quickview.New(text, nil, background.Work{Read: held.read, Every: lookOnce})
	// The two pages outside this program are there, so a picture has the
	// buttons the window has, and they open nothing, for the reason the
	// clipboard above is nothing. That they really reach the system is held by
	// the package that opens them.
	frame := shell.New(screenColumn(text, quickScreen, takeScreen, recipeScreen,
		inspectScreen(text, state.Values), view),
		WindowBrand(text, outward.Nowhere{}, background.ReadHere, func(string, string) {}))
	settleScreens(state, data, quickScreen, held, takeScreen, recipeScreen, view)
	frame.Open(state.Screen)
	return frame.Content()
}

// screenColumn is the column of screens the frame shows, each with its name,
// its group and its icon.
//
// It and settleScreens are apart from Assemble because that function passed
// the limit on the length of a function. Assemble still makes every screen and
// opens the one asked for, so what a state reaches is decided in one place.
func screenColumn(text i18n.Catalogue, quickScreen *quickview.View, takeScreen *takeview.View,
	recipeScreen *recipeview.View, valuesScreen *inspectview.View, view *manifestview.View) []shell.Screen {
	// The order is the one the window itself uses, and it has to stay that way:
	// these pictures are of the window, so a list in a different order here
	// would record a window nobody opens. The reason for the order is at the
	// only place that decides it, which is cmd/qadg-gui. That the two agree is
	// held by TestEveryNamedScreenIsWhereItsNameSays below.
	// Placed BY THE NAME each state uses rather than written out in order, so
	// that the two cannot drift apart. Written as a list, a reorder here moves
	// every state onto a different screen and nothing goes red, which is
	// exactly what happened on 2026-09-08 and is written up at the constants.
	making, checking := text.T(i18n.SidebarGroupMake), text.T(i18n.SidebarGroupCheck)
	column := make([]shell.Screen, screenAbout+1)
	column[screenQuick] = shell.Screen{Name: text.T(i18n.ScreenQuick), Group: making, Icon: paint.IconBolt,
		Content: quickScreen.Content()}
	column[screenTake] = shell.Screen{Name: text.T(i18n.ScreenTake), Group: making, Icon: paint.IconBreak,
		Content: takeScreen.Content(), OnDropped: takeScreen.Dropped}
	column[screenRecipe] = shell.Screen{Name: text.T(i18n.ScreenRecipe), Group: making, Icon: paint.IconRecipe,
		Content: recipeScreen.Content(), OnDropped: recipeScreen.Dropped}
	column[screenInspect] = shell.Screen{Name: text.T(i18n.ScreenInspect), Group: checking, Icon: paint.IconSearch,
		Content: valuesScreen.Content()}
	column[screenManifest] = shell.Screen{Name: text.T(i18n.ScreenManifest), Group: checking, Icon: paint.IconChecklist,
		Content: view.Content()}
	// 🔴 A way to write that writes nowhere, and the notices this build carries,
	// so the picture has the controls the window has (B-283). Handed nothing,
	// both buttons were disabled, the keyboard walked past them, and every Tab
	// counted on a picture of this screen was two short of the window. Nothing
	// is written by pressing them here, which is why a picture may have them.
	// That they really write is held by the screen's own package.
	// The same holds for what the window keeps: a stand in that forgets nothing
	// and names the folder the window would show on Windows, so the picture
	// has the section and the button the window has.
	column[screenAbout] = shell.Screen{Name: text.T(i18n.ScreenAbout), Icon: paint.IconInfo,
		Content: about.Content(text, about.Report(), version.Current(), false, func([]byte) {}, pictureKept{})}
	return column
}

// pictureFolder is the file manager of a picture: it opens nothing, as
// outward.Nowhere does, and every folder holds the names a state says it holds.
type pictureFolder struct {
	outward.Nowhere
	holds []string
}

// FilesThere is the names asked about that the picture's folders hold, in the
// order asked.
func (p pictureFolder) FilesThere(_ string, names []string) []string {
	var there []string
	for _, name := range names {
		if slices.Contains(p.holds, name) {
			there = append(there, name)
		}
	}
	return there
}

// pictureKept is what the window keeps, for a picture of the About screen.
// Pressing Forget on a picture forgets nothing, because a picture keeps
// nothing. The folder is data rather than interface text, so it is not a key.
type pictureKept struct{}

func (pictureKept) Folder() string { return `C:\Users\you\AppData\Roaming\fyne\dev.donislaw.qadg` }
func (pictureKept) Forget()        {}

// settleScreens puts every screen into the state asked for, through the calls
// a person makes, before the frame opens the one the state names.
func settleScreens(state State, data Data, quickScreen *quickview.View, held *heldQuestion,
	takeScreen *takeview.View, recipeScreen *recipeview.View, view *manifestview.View) {
	settleQuick(quickScreen, state.Quick)
	if state.Quick.Working || state.Quick.Stopped {
		held.holding = true
		quickScreen.Again()
	}
	if state.Quick.Stopped {
		quickScreen.Stop()
	}
	settleRecipe(recipeScreen, state)
	settleManifest(view, state, data)
	if state.NeedsSource && data.SourcePath != "" {
		takeScreen.Open(data.SourcePath)
	}
	if !state.Reading {
		// A state whose read never answers stops here, because everything below
		// asks the screen for something only a finished read can give it.
		settle(takeScreen, state)
	}
}

// settleManifest puts the manifest browser into the state asked for.
//
// The manifest and the record arrive parsed, so they are named here by the
// name a run gives its manifest and by a name a response record could
// carry, which is what a picture of this screen should show rather than
// a directory of the machine it was rendered on: a bare name is a path a
// person can paste from the directory the files are in.
func settleManifest(view *manifestview.View, state State, data Data) {
	if state.NeedsManifest {
		view.Open(data.Promised, manifestjson.Name)
	}
	if state.NeedsResponse && data.HasActual {
		view.Compare(data.Actual, sampleResponseName)
	}
	if state.LockedOut {
		view.Compare(lockedOutResponse(), sampleResponseName)
	}
	for _, part := range []struct {
		asked bool
		show  func()
	}{
		{state.Envelope, view.ShowRun},
		{state.Limits, view.ShowLimits},
		{state.Problems, view.ShowWhole},
		{state.Format, view.ShowFormat},
	} {
		if part.asked {
			part.show()
		}
	}
	if state.Refused {
		view.Compare(refusedResponse(), sampleResponseName)
	}
	if state.Show != manifestview.ShowAll {
		view.ShowOnly(state.Show)
	}
}

// Brand is the name, the version and the promise of the column, which the
// catalogue of controls wears as it is and the window wears with its links.
//
// # Why the program takes it from here
//
// Until 2026-11-12 cmd/qadg-gui built the same three fields in a copy of its
// own, and a copy of the sidebar has been wrong once already: the list of
// screens carried icons here and not there, and every picture anybody looked
// at showed what the program did not (B-244). One function, which both the
// program and every picture call, cannot disagree with itself.
func Brand(text i18n.Catalogue) shell.Brand {
	return shell.Brand{
		// The same name the window carries in its title bar, from the same
		// key, so the two can never say different things.
		Name: text.T(i18n.WindowTitle),
		// The tool's own version and not the catalog's or the manifest's. The
		// window has four version numbers behind it and the About screen names
		// them all, which is the right place for that: here there is room for
		// one, and the one somebody means by "which version is this" is the
		// program's.
		Version: "v" + version.Current().Tool,
		Promise: text.T(i18n.SidebarOffline),
	}
}

// WindowBrand is Brand with the two pages outside this program at the foot of
// the column (DEC-276), opened through the desktop handed in.
//
// The window hands in the toolkit's application and its place of work for
// reading, and a picture hands in a desktop that opens nothing. Both get the
// same two buttons in the same place, which is what lets a picture count the
// stops of the keyboard the window has.
func WindowBrand(text i18n.Catalogue, desktop outward.Desktop, read background.Read,
	refused outward.Refused) shell.Brand {
	brand := Brand(text)
	brand.Links = outward.Links(text, desktop, read, refused)
	return brand
}

// settleQuick puts the screen that produces one value into the state asked for,
// through the same calls a person makes.
func settleQuick(screen *quickview.View, asked Quick) {
	// 🔴 The seed is set even when this state names no generator, and that is
	// not tidiness. From 2026-09-08 the screen chooses a kind while it is being
	// built, so it has produced values before this function is reached, and the
	// seed it used was drawn at random. A state photographing what the window
	// OPENS as would therefore carry ten different values every time it was
	// rendered, and the stored tree guarding it would be red at random.
	//
	// Caught by looking at the render: the seed field held a hex string that
	// changed between runs. The test that guards these trees confirmed it in one
	// run, and would otherwise have started failing on somebody else's change.
	if asked.Seed != "" {
		screen.UseSeed(asked.Seed)
	}
	if !asked.Chosen() {
		return
	}
	// The seed goes in before the kind, so that choosing produces the value this
	// state names rather than one value and then another.
	screen.UseSeed(asked.Seed)
	if asked.Locale != "" {
		screen.UseLocale(asked.Locale)
	}
	screen.Choose(asked.Generator)
	if asked.Gender != "" {
		screen.ChooseGender(asked.Gender)
	}
	if asked.Born != "" {
		screen.SetBorn(asked.Born)
	}
	for _, name := range slices.Sorted(maps.Keys(asked.Settings)) {
		screen.SetSetting(name, asked.Settings[name])
	}
	if asked.HowMany != "" {
		screen.ChooseCount(asked.HowMany)
	}
}

// settle takes the screen that damages a file the rest of the way, once its
// file has been read.
//
// 🔴 It is a call of its own rather than a branch inside Assemble, and the
// reason is a mutation that went uncaught on 2026-09-01. Written as an early
// return, this left Assemble with TWO calls asking the frame for a screen, and
// the mutation aimed at the one that says every state renders on the first
// screen then landed on a branch whose state is on the first screen anyway. A
// guard that had been green for a fortnight was quietly answering about
// nothing.
func settle(takeScreen *takeview.View, state State) {
	// The failure is deliberately not swallowed into an empty screen: a state
	// that says it needs a file and then draws one that has none is a picture
	// of something nobody asked for.
	//
	// It is asked for after the fact rather than handed back, because the read
	// no longer happens where it is asked for. The place of work this screen
	// was given reads where it stands, so by here it has finished.
	if err := takeScreen.Unread(); err != nil {
		panic("the sample source file could not be read: " + err.Error())
	}
	if len(state.Layers) > 0 {
		takeScreen.ChooseLayers(state.Layers)
	}
	if state.Options {
		takeScreen.OpenOptions()
	}
	if state.Share != "" {
		takeScreen.UseShare(state.Share)
	}
	if state.TakeOut != "" {
		takeScreen.UseOut(state.TakeOut)
	}
	if state.Ran != RanNothing {
		// The same call the button makes, so the state is one a person reaches
		// by pressing it rather than one only this list can produce.
		takeScreen.Start()
	}
}

// heldQuestion is where the screen that produces one value works out a
// question, for a state: where it is asked, until it is told to hold, and then
// nowhere. A question never answered is the only way to photograph that screen
// while values are still coming, for the reason readingFor gives about a read.
type heldQuestion struct{ holding bool }

func (h *heldQuestion) read(work func() func(), crashed func(error) func()) {
	if h.holding {
		return
	}
	background.ReadHere(work, crashed)
}

// lookOnce looks at a screen at once rather than a quarter of a second later,
// since a picture cannot wait, and never again.
func lookOnce(look func()) (stop func()) {
	look()
	return func() {}
}

// readingFor is the place a read happens, which for one state is nowhere.
//
// A read that never answers is what a person is looking at while a large file
// is walked, and it is the only way to photograph that state: a read that
// answers has finished by the time anything could take the picture.
func readingFor(waiting bool) background.Read {
	if waiting {
		return func(func() func(), func(error) func()) {}
	}
	return background.ReadHere
}

// outcomeOf is the place a run happens, for a state that wants a particular
// outcome of one.
//
// It never carries the work out. What it hands back is what a real run of that
// shape hands back, by the same road, so the screen cannot tell the difference
// and the drawing is the drawing of a real outcome.
func outcomeOf(ran Ran) background.Run {
	return func(_ func() (take.Result, error), done func(take.Result, error)) {
		switch ran {
		case RanNothing, RanInFlight:
			// Nothing is answered, so the run is still going when the picture
			// is taken.
		case RanWritten:
			done(sampleRun(sampleOrdered), nil)
		case RanPartial:
			done(sampleRun(samplePartial), nil)
		case RanStopped:
			done(take.Result{}, background.ErrStopped)
		case RanFailed:
			done(take.Result{}, fault.New(fault.IO, sampleFailure).DoInstead(sampleFailureInstead))
		case RanOversized:
			result := sampleRun(sampleOrdered)
			result.Oversized = []damage.Oversize{
				{Name: manifestjson.Name, Bytes: sampleOversizedBytes},
			}
			done(result, nil)
		case RanNothingChosen:
			result := sampleRun(0)
			result.Counts.Requested = 0
			done(result, nil)
		}
	}
}

// What a sample run of this mode did, as numbers.
//
// They are numbers rather than a run because of what the states above are for.
// The share of records is a draw, so a real run of this file would produce a
// count that moves whenever the sample file or the seed moves, and every stored
// tree would then be a statement about the draw rather than about the screen.
const (
	sampleOrdered = 14
	samplePartial = 9
	sampleKinds   = 24
	sampleSkipped = 17
	// sampleFailure is a failure of the kind the writer of files reports, in
	// its own words, so that the state shows the length of message a person
	// really gets rather than a short one chosen to fit.
	//
	// 🔴 It is built the way the writer builds it, with what went wrong and
	// what to do about it apart, because that is what this state is a picture
	// of. Until 2026-09-03 the two were one sentence, and the half of it that
	// this window showed told the reader to pass a flag, which is a thing this
	// window does not have.
	// sampleOversizedBytes is a manifest past what this build reads back. It is
	// a real size from a measured run rather than a round number: a file of
	// 260 000 columns produced this on 2026-09-03.
	sampleOversizedBytes = 52_670_177
	sampleFailure        = "out/contacts.corrupted.csv already exists, and nothing has been written"
	sampleFailureInstead = "delete it, choose another directory, or allow replacing"
)

// sampleRun is what a finished run left, with as many of the ordered defects
// applied as the caller asks for.
func sampleRun(applied int) take.Result {
	return take.Result{
		Written: []string{"contacts" + take.Suffix, manifestjson.Name},
		Out:     "out",
		Counts: damage.Counts{
			Requested: sampleOrdered, Applied: applied,
			Kinds: sampleKinds, Skipped: make([]manifest.Skipped, sampleSkipped),
		},
	}
}

// describedDamage is the catalog this build carries.
//
// A failure here means the binary is not what it was built as, and every state
// below it would then be a picture of a screen that cannot exist, so it stops
// rather than drawing one.
func describedDamage() catalog.Catalog {
	described, err := catalogyaml.Load()
	if err != nil {
		panic("this build cannot read its own catalog of damage: " + err.Error())
	}
	return described
}

// Walk applies the keyboard of a state to a canvas that already exists.
//
// It presses rather than calls: Tab goes through the focus manager and an arrow
// goes to whatever holds focus, which is the road a key travels in a real
// window. Calling a method on the control directly reaches places a key cannot,
// and would answer a question nobody asked.
func Walk(canvas fyne.Canvas, state State) {
	for i := 0; i < state.Keyboard.Tabs; i++ {
		canvas.FocusNext()
	}
	press(canvas, state.Keyboard.Keys)
	for _, r := range state.Keyboard.Typed {
		if focused := canvas.Focused(); focused != nil {
			focused.TypedRune(r)
		}
	}
	press(canvas, state.Keyboard.Then)
	touch(canvas, state.Pointer)
}

// press sends each key to whatever holds the keyboard at that moment, which
// is asked again for every key because a key can move it: Enter on a chooser
// opens a panel and the next key goes into that.
func press(canvas fyne.Canvas, keys []fyne.KeyName) {
	for _, key := range keys {
		if focused := canvas.Focused(); focused != nil {
			focused.TypedKey(&fyne.KeyEvent{Name: key})
		}
	}
}

// touch puts the pointer where the state says, and presses if it says so.
//
// # 🔴 Why the control is reached through the focus manager and not through
// test.MoveMouse, which is the obvious answer and is barred
//
// The obvious answer is the toolkit's own helper: it asks the driver what lies
// at a position and hands the events to that, which is the road a real mouse
// travels and would also catch a control something else is covering.
//
// It cannot be used here. fyne.io/fyne/v2/test carries an init that calls
// NewApp - test/app.go:20 - so IMPORTING it replaces the running application
// with a test one. This file is not a test file. It is compiled into anything
// that ever imports this package, and the day something with a real window did,
// that window would not open and the cause would be an import three files away.
//
// So the walk that already names controls is used for this one too, and the
// price is stated rather than discovered: this reaches a control the KEYBOARD
// can reach, which is not the same set as the one a pointer can. A control
// covered by something else, or one no walk lands on, is not reached here. What
// covers that gap is a guard rather than this probe - a picture is for looking
// at, and looking at it is what found the fault that started this.
//
// The keyboard is put down before the pointer is picked up. A control drawn
// with both would be a picture of two states at once, and the state a person
// sees ten times a minute is the one with only the pointer on it.
func touch(canvas fyne.Canvas, pointer Pointer) {
	if pointer.Tabs <= 0 {
		return
	}
	canvas.Focus(nil)
	for i := 0; i < pointer.Tabs; i++ {
		canvas.FocusNext()
	}
	landed, isDrawn := canvas.Focused().(fyne.CanvasObject)
	canvas.Focus(nil)
	if !isDrawn {
		return
	}
	hoverable, answersPointer := landed.(desktop.Hoverable)
	if !answersPointer {
		// 🔴 Silence here would be a picture of a resting control filed under
		// the name of a touched one, which is worse than no picture: it would
		// pass every comparison for ever. A control that does not answer a
		// pointer is the fault this was written to find.
		panic("the control " + pointer.name() + " does not answer a pointer, so no picture of it under one can be taken")
	}
	hoverable.MouseIn(&desktop.MouseEvent{})
	if !pointer.Pressed {
		return
	}
	pressable, answersPress := landed.(desktop.Mouseable)
	if !answersPress {
		panic("the control " + pointer.name() + " cannot be pressed, so no picture of it pressed can be taken")
	}
	pressable.MouseDown(&desktop.MouseEvent{})
}

// name is how this pointer says which control it meant, for a message somebody
// reads when it cannot be reached.
func (p Pointer) name() string {
	return strconv.Itoa(p.Tabs) + " tabs in"
}

// sampleResponseName is what the response record of the sample is called in
// the pictures of the manifest browser. The format names no file of its own,
// since the record is written by somebody else's test harness, so this is a
// name a picture shows rather than one this tool reads or writes.
const sampleResponseName = "application-response.json"

// Sample is a manifest and a response record small enough to read and wide
// enough to carry every kind of entry the screen draws differently.
//
// Every colour of the palette that means something appears at least once, and
// so does damage that was ordered and could not be applied and damage no record
// could take, because those are what this product exists to make visible. The
// reasons are the ones a run gives, copied from a manifest of 2026-12-23.
func Sample() Data {
	promised, problems := manifest.New("0.3", manifest.Run{
		GeneratedAt:    "2026-08-18T09:19:59Z",
		Seed:           "policy-walkthrough",
		Locale:         "pl-PL",
		CatalogVersion: "0.1",
		Recipe:         "policy walkthrough",
		RowsTotal:      6,
		RowsMutated:    4,
		Entities:       []manifest.Entity{{Name: "customer", Rows: 6}},
		Skipped: []manifest.Skipped{{
			Mutator: "L2.date.wrong_format", Layer: catalog.FieldShape,
			FailureKind:   manifest.RunLacksCapability,
			FailureReason: "this damage needs a column known to hold dates or times, which this run does not have",
		}, {
			Mutator: "L3.sentinel.placeholder_value", Layer: catalog.Domain,
			FailureKind:   manifest.Unimplemented,
			FailureReason: "this build carries no implementation of this damage, only its description",
		}},
	}, sampleDefects())
	if len(problems) > 0 {
		// A sample that is not a valid manifest would make every golden file
		// below it a statement about a document this tool would refuse.
		panic("the sample manifest is not valid: " + problems[0])
	}
	return Data{Promised: promised, Actual: sampleResponse(), HasActual: true}
}

func sampleDefects() []manifest.Defect {
	return []manifest.Defect{{
		ID:       "one",
		Location: manifest.Location{Entity: "customer", Row: 1, Field: "pesel"},
		Mutator:  "L3.checksum.off_by_one", Layer: catalog.Domain, Applied: true,
		ValueBefore: "44051401359", HasValueBefore: true,
		ValueAfter: "44051401358", HasValueAfter: true,
		Expectation: catalog.Rejection, Confidence: catalog.Hard,
		Rationale: "the check digit no longer agrees with the digits before it",
	}, {
		ID:       "two",
		Location: manifest.Location{Entity: "customer", Row: 2, Field: "last_name"},
		Mutator:  "L2.string.empty", Layer: catalog.FieldShape, Applied: true,
		ValueBefore: "Fronczek", HasValueBefore: true,
		ValueAfter: "", HasValueAfter: true,
		Expectation: catalog.Rejection, Confidence: catalog.Soft,
		Rationale: "a required column arrived empty",
	}, {
		ID:       "three",
		Location: manifest.Location{Entity: "customer", Row: 3, Field: "gender"},
		Mutator:  "L2.coercion.text_to_number", Layer: catalog.FieldShape, Applied: true,
		ValueBefore: "F", HasValueBefore: true,
		ValueAfter: "6", HasValueAfter: true,
		Expectation: catalog.Acceptance, Confidence: catalog.Soft,
		Rationale: "a value outside the set the column is documented to carry",
	}, {
		ID:       "four",
		Location: manifest.Location{Entity: "customer", Row: 4, Field: "quantity"},
		Mutator:  "L2.type.string_in_numeric", Layer: catalog.FieldShape, Applied: true,
		ValueBefore: "3492", HasValueBefore: true,
		ValueAfter: "n/a", HasValueAfter: true,
		Expectation: catalog.Warning, Confidence: catalog.Soft,
		Rationale: "text where the column is documented to carry a number",
	}, {
		ID:       "five",
		Location: manifest.Location{Entity: "customer", Row: 5, Field: "last_name"},
		Mutator:  "UNI.normalization.nfc_vs_nfd", Layer: "UNI", Applied: false,
		FailureKind: manifest.DeclinedByMutator,
		FailureReason: "no character of the value has a decomposed form, so it is written the same in " +
			"NFC and NFD, as plain Latin letters, digits and punctuation always are",
		Expectation: catalog.Acceptance, Confidence: catalog.Hard,
		Rationale: "the same text written with different characters",
	}, {
		ID:       "six",
		Location: manifest.Location{Entity: "customer", Row: 6, Field: "last_name"},
		Mutator:  "UNI.case.turkish_dotless_i", Layer: "UNI", Applied: false,
		FailureKind: manifest.DeclinedByMutator,
		FailureReason: "the value has no letter i or I without an accent, so there is nothing to swap " +
			"for the Turkish dotless i or dotted capital I",
		Expectation: catalog.Acceptance, Confidence: catalog.Soft,
		Rationale: "a letter that changes when its case does",
	}}
}

// refusedResponse answers for a row past the end of the six of the sample,
// which is the record a producer counting the header as a row writes, and
// which the comparison refuses rather than judge the wrong records.
func refusedResponse() response.Record {
	return response.Record{SpecVersion: "0.1", Rows: []response.Row{
		{Number: 7, Verdict: response.Accepted},
	}}
}

// lockedOutResponse is what an application answers when it lets nobody in: some
// of the records come back with a status that judges nothing, and an undamaged
// one is refused like the damaged ones. The last row is left out, so that the
// card holds three findings at once and has to scroll for the last.
func lockedOutResponse() response.Record {
	return response.Record{SpecVersion: "0.3", Rows: []response.Row{
		{Number: 1, Verdict: response.Errored, Code: "401"},
		{Number: 2, Verdict: response.Errored, Code: "401"},
		{Number: 3, Verdict: response.Errored, Code: "401"},
		{Number: 4, Verdict: response.Rejected, Code: "400"},
		{Number: 5, Verdict: response.Rejected, Code: "400"},
	}}
}

// sampleResponse answers about four of the six rows, and that is the point.
//
// One row disagrees with a hard expectation, one disagrees with a soft one, and
// two rows are absent, which is what makes the screen say what the comparison
// could not settle rather than pretending it settled everything.
func sampleResponse() response.Record {
	return response.Record{
		SpecVersion: "0.1",
		Rows: []response.Row{
			{Number: 1, Verdict: response.Rejected, Code: "ERR_CHECKSUM"},
			{Number: 2, Verdict: response.Accepted},
			{Number: 3, Verdict: response.Accepted},
			{Number: 4, Verdict: response.Rejected, Code: "ERR_TYPE"},
		},
	}
}
