package manifestview

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/app/verify"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/gui/pick"
	"github.com/donislawdev/qadatagenerator/internal/gui/requestparts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// Files is how the two documents this screen shows are read and how the result
// of comparing them is written, as functions rather than as a dependency on any
// particular format or disk.
//
// # Why they are handed in
//
// The screen then has no opinion about files at all, so every state of it can
// be reached in a test by handing in a reader that answers whatever the test
// needs, including a failure. A screen that opened its own files could only
// ever be checked against files that exist on a disk somewhere, and the states
// worth checking are exactly the ones nobody wants to keep on a disk.
type Files struct {
	Manifest func(path string) (manifest.Manifest, error)
	// Response takes what an HTTP status in a table of results means.
	Response func(path string, statuses response.Reading) (response.Record, error)
	// Save puts a file in its place whole, or leaves what was there.
	Save func(path string, contents []byte) error
}

// View is the manifest browser and what it currently holds.
//
// Nothing is loaded until somebody asks. That is the window half of DEC-35: a
// surface that reads a file the moment it is opened is a surface that acts on
// its own, and this tool writes to other people's databases.
//
// # The shape, since 2026-09-15 (DEC-247) and 2026-09-23 (DEC-249)
//
// A band at the top holds the two files, one under the other: the manifest,
// which is the one action of the screen and the only filled button, and the
// response record, which cannot be opened before it. The body is the strip a
// comparison adds about the whole file, the table of entries taking every unit
// of height the rest leaves, and under it one card saying one thing at a time:
// the entry somebody clicked or moved the keyboard onto, or the envelope of the
// run, with a heading over it saying which. A band at the foot holds the line
// that does the same comparison in a terminal.
//
// 🔴 The envelope stood in a section over the table until 2026-09-23, and the
// real window refused it: opened beside a comparison it asked for 1423 pixels
// of height where the owner's screen has 1392 to give (B-286). In the card it
// takes the height an entry takes, which is fixed, so opening it cannot grow
// the window at all.
type View struct {
	text i18n.Catalogue
	// picker asks for the manifest and the response over the window, or with
	// no window does not ask at all.
	picker pick.Picker
	files  Files
	// asking holds what the screen says over the window when the result could
	// not be saved (save.go).
	asking parts.Asking
	// reads is the reading of either of them (reading.go).
	reads reads

	// The band: the two buttons, kept because a read puts them out of reach
	// and something has to hold them to do it, and the slot of facts beside
	// each, refilled with what is known about the file.
	open          *parts.Button
	respond       *parts.Button
	manifestFacts *fyne.Container
	responseFacts *fyne.Container

	// The body: the tally at the heading of the table, the slot the table or
	// the shape of one stands in, and the card under it with its heading
	// (card.go).
	//
	// There was a strip of notes over the table until 2026-09-24, and it made
	// the window taller than the one it opened in the moment a response was
	// opened (B-299). What it said went to the band and to the card (DEC-251).
	tally      *fyne.Container
	entriesBox *fyne.Container
	entries    *parts.KeyTable
	// framed is the table as it stands in its slot, kept while a choice that
	// lists nothing has a sentence in its place.
	framed fyne.CanvasObject
	head   *cardHead
	// format puts what a response file holds in the card. It stands in the band
	// beside the button that opens a response, because that is where the
	// question is asked.
	format    *parts.Button
	detailBox *fyne.Container
	detail    *parts.KeyScroll
	// statuses is what an HTTP status in a table of results means, made once, since
	// it stands for every response compared until somebody changes it, and means
	// is the button that puts its two fields, statusFields, in the card. again
	// reads the response once more for every change, one read at a time.
	statuses     *requestparts.Statuses
	statusFields fyne.CanvasObject
	means        *parts.Button
	again        *background.Latest
	// foot is the card under the table with its heading, put away while no
	// manifest is open (DEC-261): it had nothing to read out, and it stood as a
	// second card of sentences under the first, with a hole between them.
	foot    fyne.CanvasObject
	content fyne.CanvasObject

	// The band at the foot: the terminal line, the button that copies it and
	// says for a moment that it did, and the note saying which part of the line
	// is an example. save stands beside that button once a response is compared,
	// and puts the result in a file (save.go).
	commandBar *parts.CommandLine
	save       *parts.Button

	// What is on the screen: the manifest, the response beside it, and the
	// names of the files they came from, which are empty for a document that
	// arrived already parsed.
	screen       Screen
	promised     manifest.Manifest
	hasPromise   bool
	hasResponse  bool
	manifestPath string
	responsePath string
	answered     int
	// opened counts the manifests opened, so that a comparison worked out off
	// the thread that draws against a manifest that has since been replaced is
	// not drawn beside the one now open.
	opened int

	// Which entry the card reads out: the last one chosen, by a click or by the
	// keyboard moving onto it, and never one the pointer merely passed over
	// (DEC-249). The cell the keyboard stands on is kept beside it, because it
	// is worth marking only while the table is what the keyboard is talking to.
	selected     int
	hasSelected  bool
	highlight    widget.TableCellID
	hasHighlight bool
	tableFocused bool
	// showing is what the card holds: an entry, what the run was, or what the
	// comparison could not see. Choosing an entry puts the entry back, and so
	// does the button that took it away.
	showing cardShows

	// filter is the choice of entries over the table (filter.go) and listing the
	// entries it lists. selected above is an entry of the manifest and
	// highlight a cell of the table, and the listing is what turns one into the
	// other.
	filter  *filter
	listing listing
}

// New builds the screen.
//
// The window is what a file chooser has to appear over, the place of work is
// where a document is read, and the clipboard is where the terminal line goes,
// or nothing for a screen built to be rendered rather than shown.
func New(text i18n.Catalogue, window fyne.Window, files Files, load background.Read,
	clipboard parts.Clipboard) *View {
	view := &View{
		text: text, picker: pick.On(text, window), files: files, asking: parts.AskingOver(window),
		reads:         reads{load: load},
		manifestFacts: container.NewStack(), responseFacts: container.NewStack(),
		tally: container.NewStack(), entriesBox: container.NewStack(),
		detailBox: container.NewStack(),
	}
	view.head = newCardHead(text, view.toggle)
	view.filter = newFilter(text, view.filterPicked)
	view.statuses = requestparts.NewStatuses(text, view.statusesChanged)
	view.statusFields = paint.Row(palette.NameStepRelated, view.statuses.Fields()...)
	view.again = background.NewLatest(load)
	view.buildBand()
	view.buildCommand(clipboard)
	view.lay()
	view.draw()
	return view
}

// Content is the whole screen.
func (v *View) Content() fyne.CanvasObject { return v.content }

// lay puts the parts on the screen, apart from making them.
//
// 🔴 Every layout here is given its objects in reading order, which is the
// order the keyboard walks them. container.NewBorder appends its edges after
// its middle, and measured on 2026-08-18 that put the table in front of the
// button above it. Three screens have paid for the same walk since.
func (v *View) lay() {
	// The chooser stands after the tally, at the end of the heading, so that
	// the counts are read before the choice that narrows the table to one of
	// them, and the keyboard reaches it straight before the table.
	heading := headed(v.text.T(i18n.ManifestHeadingEntries),
		paint.Row(palette.NameStepGroup, paint.Middle(v.tally), v.filter.row))
	middle := container.New(layout.NewBorderLayout(heading, nil, nil, nil), heading, v.entriesBox)

	// The card under the table is a fixed height, so that reading out one
	// entry after another never moves the foot of the table, and scrolls
	// inside, because a value somebody damaged can be as long as they like.
	// The envelope of the run takes the same card and the same height, which
	// is what keeps the window from growing when it is opened (DEC-249).
	//
	// 🔴 The heading is refilled as the card changes what it says, and the
	// button in it is one object moved from one heading to the next, so that a
	// keyboard standing on it is still standing on it after the press.
	v.detail = parts.NewKeyScroll(v.detailBox)
	card := paint.AtLeast(0, palette.EntryDetailHeight,
		paint.Card(palette.NameStepGroup, v.detail.Framed()))
	v.foot = container.New(layout.NewBorderLayout(v.head.box, nil, nil, nil), v.head.box, card)

	body := paint.Pad(palette.NameStepSection, palette.NameStepSection,
		palette.NameStepMajor, palette.NameStepMajor,
		container.New(layout.NewBorderLayout(nil, v.foot, nil, nil), middle, v.foot))

	band := v.fileBand()
	command := v.commandBar.OnScreen()
	v.content = container.New(layout.NewBorderLayout(band, command, nil, nil),
		band, body, command)
}

// Open puts a manifest on the screen, with everything that goes with it.
//
// # Why this is exported, and why it is not merely a draw
//
// Something outside this package has to be able to reach the states of this
// screen without a file chooser, which is what the rendering probe in tools
// does. The readers were already injectable, so this was the one step that
// could not be reached from outside.
//
// It carries the whole state change rather than the drawing alone, and that is
// the correction of a real drift measured on 2026-08-18: an exported call that
// only drew left the button for a response record disabled, so the probe
// rendered a screen no person can reach by opening a manifest. Two paths into
// one state had come apart within the hour. The chooser calls this too.
//
// The path is where the manifest came from, for the band and the terminal
// line, and may be empty for a document that arrived already parsed.
func (v *View) Open(promised manifest.Manifest, path string) {
	v.showManifest(promised, Build(v.text, promised, nil), path)
}

// showManifest puts a manifest on the screen, with the screen already built
// from it.
//
// Apart from Open because the chooser builds the screen where it read the
// file, off the thread that draws, and a manifest of a hundred thousand entries
// is a hundred thousand rows of sentences to build. Open is the same state for
// a caller that hands a manifest over already parsed.
func (v *View) showManifest(promised manifest.Manifest, screen Screen, path string) {
	v.opened++
	v.promised, v.hasPromise, v.manifestPath = promised, true, path
	v.hasResponse, v.responsePath, v.answered = false, "", 0
	v.screen = screen
	v.leaveNothing()
	v.respond.Enable()
	v.forgetSelection()
	v.entries = nil
	v.relist()
	v.draw()
}

// Compare puts the answer of an application beside the manifest already open.
//
// A record without a manifest to judge it against is refused rather than drawn,
// because the comparison has nothing to say and a screen showing it would be
// saying it anyway.
//
// 🔴 # Why the chosen entry survives
//
// The entries are the same entries: the manifest did not change, and a
// comparison adds what the application did to each of them. Until 2026-09-23
// this let go of the entry the card was reading out and built the table
// again, so a person who had chosen an entry to see what their application did
// about it found the card back at the sentence asking them to choose one, and
// the table back at its top (B-288, rule 3 of the window: nothing resets on a
// refresh). The table is refreshed in place instead, so the selection, the cell
// the keyboard stands on and how far it was scrolled all stay where they were.
func (v *View) Compare(actual response.Record, path string) bool {
	if !v.hasPromise {
		return false
	}
	screen, err := comparedWith(v.text, v.promised, actual)
	return v.showCompared(actual, screen, err, path)
}

// comparedWith is the comparison of a record with a manifest and the screen built
// from it, which is all of the work a comparison costs.
//
// # Why it is a function of its arguments and nothing else
//
// The chooser calls it where the record was read, off the thread that draws.
// Until 2026-10-27 it ran where the read answered, which is on that thread:
// measured that day at 6.3 seconds for a manifest of fifty thousand entries
// every one of which disagreed, with the window repainting nothing and
// answering no key for all of it. So it reads only what it is handed, the
// manifest is handed as a copy taken where it is open, and what comes back is
// a value the screen takes over whole.
func comparedWith(text i18n.Catalogue, promised manifest.Manifest,
	actual response.Record) (Screen, error) {
	report, err := verify.Compare(promised, actual)
	if err != nil {
		return Screen{}, err
	}
	comparison := Comparison{Record: actual, Report: report}
	return Build(text, promised, &comparison), nil
}

// showCompared puts a comparison worked out beforehand on the screen.
func (v *View) showCompared(actual response.Record, screen Screen, err error, path string) bool {
	// A record whose rows do not fit the dataset is refused here as it is by
	// verify, and said where a record that could not be read is said, with the
	// file named in the band. The comparison already on screen stays, because
	// nothing about it changed.
	if err != nil {
		v.unreadable(path, theResponse, err)
		return false
	}
	v.screen = screen
	v.hasResponse, v.responsePath, v.answered = true, path, len(actual.Rows)
	v.leaveNothing()
	// A comparison changes what needs attention, so a choice other than
	// every entry can list other entries, in another order, after it.
	before := v.listing
	v.relist()
	v.refit(before)
	v.draw()
	return true
}

// leaveNothing takes the card back to the entry when it holds something of a
// comparison that the screen now has none of: a new manifest has no comparison
// at all, and a response that carries everything leaves nothing the comparison
// could not see. The button that led there is gone with it.
func (v *View) leaveNothing() {
	gone := slices.Contains(aboutComparison, v.showing) && v.screen.has(v.showing) == 0
	if gone || v.showing == cardStatuses && !v.screen.ByStatus {
		v.showing = cardEntry
	}
}

// draw puts on the screen everything that depends on its state.
//
// The parts are refilled rather than rebuilt, so that a control keeps where the
// keyboard was standing. The table is the exception: it is built from the rows
// of a manifest, so it is built again when a manifest is opened and at no other
// time. A comparison refreshes it in place.
func (v *View) draw() {
	v.drawBand()
	v.drawTally()
	v.drawFilter()
	v.drawEntries()
	v.drawDetail()
	v.drawCommand()
	if v.hasPromise {
		v.foot.Show()
	} else {
		v.foot.Hide()
	}
}

// forgetSelection lets go of the entry the card was reading out, because the
// rows it belonged to are being replaced.
func (v *View) forgetSelection() {
	v.selected, v.hasSelected = 0, false
	v.hasHighlight, v.tableFocused = false, false
}
