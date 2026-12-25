package manifestview

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/gui/requestparts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// cardShows is the one thing the card under the table says at a time.
//
// 🔴 A failed read is one of them since 2026-12-01 (DEC-350). It used to take
// the card over whatever it was set to hold, under the heading of a chosen
// entry, and stayed there until the next read: clicking an entry went on
// showing the failure (UX-GUI-022). Now it has its own heading, and choosing
// anything else puts that in its place while the band keeps saying the file
// could not be read.
type cardShows int

const (
	cardEntry cardShows = iota
	cardRun
	cardLimits
	cardWhole
	cardFormat
	cardStatuses
	cardUnread
)

// aboutComparison are the things the card holds that come from a comparison, in
// the order their buttons stand in the heading, which is the order of the
// keyboard: what went wrong with the response first, then what the comparison
// could not see.
var aboutComparison = []cardShows{cardWhole, cardLimits}

// has is how many things there are behind each of them, and nought means its
// button is not in the heading.
func (s Screen) has(what cardShows) int {
	switch what {
	case cardWhole:
		return len(s.Whole)
	case cardLimits:
		return len(s.Limits)
	default:
		return 0
	}
}

// cardTitles is the heading over the card for each thing it holds.
var cardTitles = map[cardShows]i18n.Key{
	cardEntry:    i18n.ManifestHeadingEntry,
	cardRun:      i18n.ManifestHeadingRun,
	cardLimits:   i18n.ManifestHeadingLimits,
	cardWhole:    i18n.ManifestHeadingWhole,
	cardFormat:   i18n.ManifestHeadingFormat,
	cardStatuses: i18n.ManifestHeadingStatuses,
	cardUnread:   i18n.ManifestHeadingUnread,
}

// held is what the card holds as the screen stands. While a file is being read
// it says so under the heading of an entry, whatever it was set to hold.
//
// The statuses are the exception, because typing one is what has a response read
// again: a card that let go of the field for it would take the field from under
// the keyboard on every status. The band says that a file is being read.
func (v *View) held() cardShows {
	if v.Reading() && v.showing != cardStatuses || v.showing == cardUnread && v.reads.failed == nil {
		return cardEntry
	}
	return v.showing
}

// cardHead is the heading over the card: what the card holds, and the buttons that
// put the run or something a comparison has to say about the file in it, and take
// them out again.
type cardHead struct {
	text i18n.Catalogue
	box  *fyne.Container
	// about leads to the run and is always there. compared are the buttons of
	// aboutComparison, each in the heading only while there is something
	// behind it.
	about    *parts.Button
	compared map[cardShows]*parts.Button
	// title and shown are what the heading was last drawn with.
	title i18n.Key
	shown []cardShows
}

// newCardHead makes the buttons of the heading once. toggle is the press of the one
// that leads to that view of the card.
func newCardHead(text i18n.Catalogue, toggle func(cardShows)) *cardHead {
	leads := func(to cardShows) *parts.Button {
		button := parts.NewButton(text.T(cardTitles[to]), func() { toggle(to) })
		button.Plain = true
		return button
	}
	head := &cardHead{text: text, box: container.NewStack(), about: leads(cardRun),
		compared: map[cardShows]*parts.Button{}}
	for _, what := range aboutComparison {
		head.compared[what] = leads(what)
	}
	return head
}

// draw names what the card holds, and labels each button beside the
// name with where a press takes it.
//
// The heading is built again only when its title changes or a button comes or
// goes, because this runs on every arrow key and both change only when the card
// switches what it holds or a comparison is opened.
// It stands a group's step under the table, which is the room the card had
// above it before it had a heading, and that step is above it only: padded on
// the sides as well, its words stood four pixels in from the heading of the
// table on the first render.
//
// # Why some buttons are there only beside a comparison
//
// What a comparison could not see is a third thing the card can hold (DEC-251),
// and what it found about the whole response another. Each button exists only
// while there is something behind it, since a button that leads to nothing is a
// stop for the keyboard and a promise the screen breaks. Its label carries the
// count, so how much is there is known without pressing.
func (h *cardHead) draw(holds cardShows, screen Screen) {
	h.label(h.about, cardRun, holds, 0)
	var shown []cardShows
	for _, what := range aboutComparison {
		h.label(h.compared[what], what, holds, screen.has(what))
		if screen.has(what) > 0 {
			shown = append(shown, what)
		}
	}
	title := cardTitles[holds]
	if title == h.title && slices.Equal(shown, h.shown) {
		return
	}
	h.title, h.shown = title, shown
	standing := make([]fyne.CanvasObject, 0, len(shown)+1)
	for _, what := range shown {
		standing = append(standing, h.compared[what])
	}
	buttons := paint.Row(palette.NameStepTight, append(standing, h.about)...)
	above := paint.Gap(palette.NameStepGroup)
	h.box.Objects = []fyne.CanvasObject{container.New(layout.NewBorderLayout(above, nil, nil, nil),
		above, headed(h.text.T(title), buttons))}
	h.box.Refresh()
}

// label writes the words of one button of the heading: where a press takes the
// card, with the count of what is there after it, so that how much there is is
// known without pressing. While the card holds that already, a press takes it
// back to the entry.
func (h *cardHead) label(button *parts.Button, to, holds cardShows, count int) {
	words := h.text.T(cardTitles[to])
	switch {
	case to == holds:
		words = h.text.T(i18n.ManifestShowEntry)
	case count > 0:
		words = withCount(words, count)
	}
	if button.Text != words {
		button.SetText(words)
	}
}

// ShowRun puts the envelope of the run in the card, which is what the button in
// the card's heading does, and it is exported for a picture of that state.
//
// The table lets go of its selection while the card is about the run. The
// entry stays chosen here, which is what the button that brings it back reads
// out, but a click on the very entry that was selected would otherwise be
// ignored by the toolkit - it selects nothing that is already selected - and
// the card would go on saying what the run was under a person clicking an
// entry to read it.
func (v *View) ShowRun() { v.show(cardRun) }

// ShowLimits puts what the comparison could not see in the card, which is what
// the second button in the card's heading does, and it is exported for a
// picture of that state. It does nothing without a comparison that has limits,
// because the button that leads there does not exist then either.
func (v *View) ShowLimits() {
	if len(v.screen.Limits) == 0 {
		return
	}
	v.show(cardLimits)
}

// ShowStatuses puts what the HTTP statuses of the response mean in the card,
// which is what the button beside the response does, and it is exported for a
// picture of that state. It does nothing with a response that carries verdicts,
// because the button is not there then either.
func (v *View) ShowStatuses() {
	if !v.screen.ByStatus {
		return
	}
	v.show(cardStatuses)
}

// Statuses is the two fields in that card, for a caller with no keyboard.
func (v *View) Statuses() *requestparts.Statuses { return v.statuses }

// ShowFormat puts what a response file holds in the card, which is what the
// button beside the one opening a response does, and it is exported for a
// picture of that state. It does nothing before a manifest is open, when the
// card is put away.
func (v *View) ShowFormat() {
	if !v.hasPromise {
		return
	}
	v.show(cardFormat)
}

// show puts the run or the limits in the card in place of an entry.
func (v *View) show(what cardShows) {
	v.showing = what
	if v.entries != nil {
		v.entries.UnselectAll()
	}
	v.detail.ScrollToTop()
	v.drawDetail()
}

// showEntry takes the run or the limits out of the card and puts back the
// entry chosen before, selected again in the table so that the selection and
// the card agree.
func (v *View) showEntry() {
	v.showing = cardEntry
	if position, listed := v.listing.position(v.selected); v.entries != nil && v.hasSelected && listed {
		column := 0
		if v.hasHighlight && v.highlight.Row == position {
			column = v.highlight.Col
		}
		v.entries.Select(widget.TableCellID{Row: position, Col: column})
	}
	v.detail.ScrollToTop()
	v.drawDetail()
}

// toggle is the press of one of the two buttons in the card's heading: it puts
// its own view in the card, or the entry back when its view is already there.
func (v *View) toggle(what cardShows) {
	if v.showing == what {
		v.showEntry()
		return
	}
	v.show(what)
}
