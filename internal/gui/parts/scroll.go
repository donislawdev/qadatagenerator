package parts

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// Scroll is the toolkit's scrolling container, with one notch of a mouse wheel
// moving it as far as the system says a notch moves.
//
// Every scrolling area of this window moves that way: KeyScroll and
// ScrolledRows by embedding this type, the panels of a chooser and of an
// editor's suggestions through rowScroll, which embeds it too and then stops on
// a row, and the table and the recipe editor, which keep their scrolling inside
// the toolkit, through wheelLayer.
//
// # Why the toolkit's own step is not kept
//
// The toolkit moves every area by a fixed step whatever the system is set to,
// palette.ToolkitWheelStep. On Windows and Linux that is 25 units, less
// than half of the three lines of text one notch moves in every other program
// out of the box. The owner reported the window as scrolling slowly on
// 2026-11-17 (B-420). Measured on 2026-11-23 on the trees tools/podglad draws at
// the size the window opens in: the About page holds 1659 units below its fold,
// which is 67 notches from the top to the bottom at the toolkit's step. The
// neighbouring project took the same report about the same toolkit the same
// week and measured a notch there at 4 to 7 ms on the real window, under a frame
// of 60 Hz, so what was slow was the length of a step rather than the drawing.
// That cost was not measured here, and B-420 says why.
//
// # Why an extension rather than a copy
//
// Everything a scroll does stays the toolkit's: the bars, the offset, the
// shadows, a drag on the bar, the clamping at both ends. Only the distance a
// wheel asks for is answered here, and one type answers it for every area, so
// how the wheel feels is changed in one place.
type Scroll struct {
	container.Scroll
}

// NewScroll makes content scrollable up and down.
//
// Vertical only, for the reason NewKeyScroll gives: every scrolling area in
// this window is a column.
func NewScroll(content fyne.CanvasObject) *Scroll {
	scroll := &Scroll{}
	scroll.setUp(content)
	// Before the toolkit's own constructor would, because the first call wins:
	// the area has to be drawn and refreshed as this type, or the wheel would
	// reach the toolkit's scroll underneath and never this one.
	scroll.ExtendBaseWidget(scroll)
	return scroll
}

// NewSideScroll makes content scrollable from side to side, for the one line in
// this window that is wider than any window: the command at the foot of a
// screen (CommandLine). The wheel moves it as it moves every other area, since
// the toolkit turns a wheel into a move to the side when the content is wider
// than the area and no taller.
func NewSideScroll(content fyne.CanvasObject) *Scroll {
	scroll := NewScroll(content)
	scroll.Direction = container.ScrollHorizontalOnly
	return scroll
}

// setUp is the area before the toolkit is told what object it is, so that a
// type built on this one is the same area and extends the base widget itself.
func (s *Scroll) setUp(content fyne.CanvasObject) {
	s.Direction = container.ScrollVerticalOnly
	s.Content = content
}

// MinSize is the toolkit's, asked after the offset is brought back inside
// content that grew shorter (B-451).
//
// # Why here
//
// The toolkit keeps the offset inside the content when the area itself is
// refreshed or resized, and when the wheel or the bar moves it. Content that
// shrinks on its own, such as a panel whose long preview gives way to a short
// message, is laid out again by its area without either: the area keeps an
// offset past the new end and shows the empty space under it, and the start of
// the message sits above the top edge until the wheel moves the area.
//
// After a frame finds that the content's minimum size changed, the toolkit
// lays the area out, which gives the content its new size, and then asks the
// area for its minimum size, before anything is drawn (EnsureMinSize in
// internal/driver/common/canvas.go of v2.8.4). That question is the one this
// type is asked at that moment, so the offset is put right in it, and the frame
// is drawn with the content where it belongs.
func (s *Scroll) MinSize() fyne.Size {
	s.keepInside()
	return s.Scroll.MinSize()
}

// keepInside moves the area back to the last offset the content allows, and
// tells OnScrolled, as a move by the keys does (KeyScroll.to), so content that
// builds only what is in view builds the rows now in view.
func (s *Scroll) keepInside() {
	if s.Content == nil {
		return
	}
	inside, laidOut := offsetInside(s.Offset, s.Content.Size(), s.Size())
	if !laidOut || inside == s.Offset {
		return
	}
	s.ScrollToOffset(inside)
	if s.OnScrolled != nil {
		s.OnScrolled(s.Offset)
	}
}

// offsetInside is the offset that keeps content of that size filling a view of
// that size, and whether the content was laid out for the view at all. The
// toolkit makes content at least as large as its view whenever it lays it out,
// so content smaller than the view has not been laid out yet and says nothing
// about where it ends, and an offset set before then is left alone.
func offsetInside(offset fyne.Position, content, view fyne.Size) (fyne.Position, bool) {
	if view.IsZero() || content.Width < view.Width || content.Height < view.Height {
		return offset, false
	}
	return fyne.NewPos(min(offset.X, content.Width-view.Width), min(offset.Y, content.Height-view.Height)), true
}

// Scrolled moves the area by the system's distance for the notches turned.
func (s *Scroll) Scrolled(event *fyne.ScrollEvent) {
	// A whole view at a time is a whole width for an area that moves sideways.
	view := s.Size().Height
	if s.Direction == container.ScrollHorizontalOnly {
		view = s.Size().Width
	}
	s.turn(wheelTurned(event, view))
}

// turn hands the toolkit a wheel already turned into the window's distance,
// and then draws the bars where the move left the area.
//
// # Why the bars are drawn again here
//
// Since v2.8.4 the toolkit moves an area on the wheel without refreshing it
// (offsetUpdated in internal/widget/scroller.go). It asks the cache of
// renderers for the renderer of the scroll this type embeds, and moves that
// renderer's bars. This type is drawn by a renderer cached under itself, and
// the cache does not get there from the embedded scroll: its isBaseWidget names
// an unexported method, and a name that is not exported is a different name in
// every other package. So the cache makes a second renderer that nothing draws.
// The content moved, and the bar on the screen stayed until something else
// refreshed the area. The owner reported the bar of the Recipe screen jumping a
// while after the wheel. Measured on 2026-12-08 under Xvfb over the card of
// that screen: forty notches left the thumb at the top, and with this method
// each of twenty notches moved it two or three pixels down, 50 in all, and
// twenty back up took it home. TestTheWheelMovesTheBarWithTheContent keeps the
// bar where a refresh would put it, and its canary fails the day the toolkit
// draws the bars of an extension itself.
//
// Moving the area again through ScrollToOffset refreshes it through this type,
// as every move of the wheel did before v2.8.4, and costs the same: the content
// is measured once more. Everything else the wheel does stays the toolkit's,
// which is why it moves first.
func (s *Scroll) turn(event *fyne.ScrollEvent) {
	before := s.Offset
	s.Scroll.Scrolled(event)
	if moved := s.Offset; moved != before {
		s.Offset = before
		s.ScrollToOffset(moved)
	}
}

// WheelLines is how many lines one notch of the wheel moves, as the system is
// set: a negative number is a whole view at a time and nought is not at all.
//
// The window answers it from the system where the system has the setting,
// which is Windows (cmd/qadg-gui/wheel_windows.go), and the default stands
// everywhere else and in every test.
var WheelLines = func() int { return palette.WheelLinesDefault }

// wheelTurned is the event a wheel turned by event asks of an area showing view
// units: the same event, with the distance up and down answered here. A turn to
// the side, which a touchpad or Shift with the wheel makes, keeps the
// toolkit's distance, because the system's setting is about lines.
func wheelTurned(event *fyne.ScrollEvent, view float32) *fyne.ScrollEvent {
	moved := *event
	moved.Scrolled.DY = wheelDistance(event.Scrolled.DY, view)
	return &moved
}

// wheelLine is one line of the window's text, measured rather than written, so
// a notch keeps its meaning when the text grows or the screen is scaled.
func wheelLine() float32 { return paint.BodyLine() }

// notchDistance is how far one notch moves an area showing view units.
func notchDistance(view float32) float32 {
	lines := WheelLines()
	if lines < 0 {
		return view
	}
	return float32(lines) * wheelLine()
}
