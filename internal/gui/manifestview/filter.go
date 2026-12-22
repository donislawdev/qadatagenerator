package manifestview

import (
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// The chooser over the table says which entries the table lists (DEC-350,
// UX-GUI-008). Show and the listing it makes are in show.go and know nothing
// of the window. This file is the chooser and what a choice changes on screen.

// showsAlone are the choices beside a manifest on its own, and showsCompared
// those beside a comparison.
//
// The three about an answer are offered only with a response open, because
// before one there is no answer to disagree with, and a choice reading
// "Disagree (0)" there would say the application agreed with everything.
var (
	showsAlone    = []Show{ShowAll, ShowProblemsFirst, ShowNotApplied}
	showsCompared = []Show{ShowAll, ShowProblemsFirst, ShowDisagree, ShowNotSettled, ShowNotApplied}
)

// showWords are the words of each choice, and noneWords what the table says in
// place of rows when a choice that narrows lists none.
var (
	showWords = map[Show]i18n.Key{
		ShowAll:           i18n.ManifestFilterAll,
		ShowProblemsFirst: i18n.ManifestFilterProblemsFirst,
		ShowDisagree:      i18n.ManifestFilterDisagree,
		ShowNotSettled:    i18n.ManifestFilterNotSettled,
		ShowNotApplied:    i18n.ManifestFilterNotApplied,
	}
	noneWords = map[Show]i18n.Key{
		ShowDisagree:   i18n.ManifestFilterNoneDisagree,
		ShowNotSettled: i18n.ManifestFilterNoneNotSettled,
		ShowNotApplied: i18n.ManifestFilterNoneNotApplied,
	}
)

// filter is the chooser at the end of the table's heading, the word before it and
// the choice made.
type filter struct {
	list   *parts.Select
	row    fyne.CanvasObject
	chosen Show
	// writing is true while the screen writes the chooser itself, which the
	// toolkit reports as a choice made by a person.
	writing bool
}

// newFilter makes the chooser and the word before it, which stand at the end
// of the table's heading after the tally. picked is told the words of a choice a
// person made.
func newFilter(text i18n.Catalogue, picked func(words string)) *filter {
	made := &filter{}
	made.list = parts.NewSelect(nil, func(words string) {
		if !made.writing {
			picked(words)
		}
	})
	made.row = paint.Row(palette.NameStepTight,
		paint.Middle(paint.Text(text.T(i18n.ManifestFilterLabel), palette.TypeBody, palette.TextSecondary)),
		made.list.OnScreen())
	return made
}

// write puts the choices and the one made in the chooser.
func (f *filter) write(choices []string, chosen string) {
	f.writing = true
	if !slices.Equal(f.list.Options, choices) {
		f.list.Options = choices
	}
	f.list.SetSelected(chosen)
	f.writing = false
	f.list.Refresh()
}

// offered is the choices the chooser holds in the state the screen is in.
func (v *View) offered() []Show {
	if v.hasResponse {
		return showsCompared
	}
	return showsAlone
}

// showLabel is one choice as the chooser writes it, with the count of the
// entries it lists after a choice that narrows the table.
func (v *View) showLabel(show Show) string {
	words := v.text.T(showWords[show])
	if trouble, narrows := troubleShown[show]; narrows {
		return withCount(words, v.screen.Counted(trouble))
	}
	return words
}

// withCount is words with a count after them in brackets, which is how a
// button or a choice says how much is behind it without being pressed.
func withCount(words string, count int) string {
	return words + " (" + strconv.Itoa(count) + ")"
}

// relist works out the entries the table lists from the screen and the choice.
//
// A choice the screen no longer offers falls back to every entry: opening
// another manifest closes the response, and the choices about an answer go with
// it. One that is still offered stays, so a person who asked for problems first
// keeps that across files.
func (v *View) relist() {
	if !slices.Contains(v.offered(), v.filter.chosen) {
		v.filter.chosen = ShowAll
	}
	v.listing = listed(v.screen, v.filter.chosen)
}

// isListed reports whether one entry stands in the table under the choice
// made.
func (v *View) isListed(entry int) bool {
	_, listed := v.listing.position(entry)
	return listed
}

// ShowOnly makes the table list the entries of one choice, which is what
// picking it in the chooser does, and it is exported for a picture of that
// state. It does nothing for a choice the screen does not offer.
func (v *View) ShowOnly(show Show) {
	if !v.hasPromise || show == v.filter.chosen || !slices.Contains(v.offered(), show) {
		return
	}
	before := v.listing
	v.filter.chosen = show
	v.listing = listed(v.screen, show)
	v.refit(before)
	v.drawFilter()
	v.drawEntries()
	v.drawDetail()
}

// filterPicked is a choice made in the chooser.
//
// The chooser hands back the words, which carry a count, so the choice is found
// by writing each one as the chooser did rather than by reading the words.
func (v *View) filterPicked(picked string) {
	for _, show := range v.offered() {
		if v.showLabel(show) == picked {
			v.ShowOnly(show)
			return
		}
	}
}

// refit puts the marks of the table back on the entries they were on, after
// the list under them changed.
//
// # 🔴 Why the toolkit has to be told
//
// The table keeps its selection and the cell the keyboard stands on by row,
// and a row now holds another entry. Left alone, the selection would move to
// whichever entry took the row, and the card would go on reading out the one
// that left it. So the entry chosen keeps its mark if it is still listed, at
// its new row, and the table lets go of it otherwise, with the card asking
// for an entry rather than reading out one nobody can see.
//
// A comparison that moves nothing, which is every comparison while the table
// lists all entries, leaves the table as it was, scroll and all (B-288).
func (v *View) refit(before listing) {
	if v.entries == nil || v.listing.same(before) {
		return
	}
	v.entries.UnselectAll()
	position, shown := v.listing.position(v.selected)
	if !v.hasSelected || !shown {
		v.hasHighlight = false
		v.entries.Refresh()
		v.entries.ScrollToTop()
		return
	}
	column := 0
	if v.hasHighlight {
		column = v.highlight.Col
	}
	v.highlight, v.hasHighlight = widget.TableCellID{Row: position, Col: column}, true
	v.entries.Refresh()
	if v.showing == cardEntry {
		// The selection the toolkit reports lands in choose, which finds the
		// entry already read out and does nothing more.
		v.entries.Select(v.highlight)
		return
	}
	v.entries.ScrollTo(v.highlight)
}

// drawFilter writes the choices and the one made, or puts the chooser away
// while no manifest is open.
//
// The counts change with a comparison, so the words of the choices are written
// again on every draw and the choice made is found again among them.
func (v *View) drawFilter() {
	if !v.hasPromise {
		v.filter.row.Hide()
		return
	}
	offered := v.offered()
	labels := make([]string, 0, len(offered))
	for _, show := range offered {
		labels = append(labels, v.showLabel(show))
	}
	v.filter.write(labels, v.showLabel(v.filter.chosen))
	v.filter.row.Show()
}

// listedNone is what stands in place of the table when a choice lists no
// entry: what that means, and how to see the rest.
//
// As tall as the table asks to be, so that a choice listing nothing does not
// move the card under it.
func (v *View) listedNone() fyne.CanvasObject {
	return paint.AtLeast(0, v.rowsAtLeast(), container.NewVBox(paint.Card(palette.NameStepGroup,
		paint.Column(palette.NameStepRelated,
			paint.Paragraph(v.text.T(noneWords[v.filter.chosen])),
			paint.Paragraph(v.text.T(i18n.ManifestFilterNoneAfter))))))
}
