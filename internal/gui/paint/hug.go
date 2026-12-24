package paint

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

// HugOver stands an area over the rest of a column: the area as tall as what
// it holds asks for, the rest taking what is left, and the area giving way
// once the rest would be left less than floor.
//
// area is what stands on top, a scrolling area around wanted, and wanted is
// what it holds. The area is told its height from wanted rather than from its
// own minimum, because a scrolling area asks for almost nothing whatever it
// holds, and that is the whole point: what the column asks the window for does
// not grow with what the area says. Past the floor the area is shorter than
// wanted, and scrolls. The floor is asked for on every layout, so that a rest
// which has more to say for a while can keep more room for it.
//
// # Why the toolkit's layouts do not do this
//
// A border hands its top edge exactly its minimum, so a card put there makes
// the column, and the window, as tall as the card (the screen that damages a
// file grew the window to 1120 by 815 that way, DEC-346). A box does the same.
// A split divides by a fraction somebody drags. A grid divides evenly. None of
// them hugs one child up to a limit set by the other, and a scrolling area with
// a minimum size set from outside would be a size measured once and wrong after
// the next resize of the window.
//
// # What the caller has to do
//
// Lay the column out again whenever wanted changes. The toolkit carries a change
// of a minimum up the tree only while each parent's minimum changes too, and a
// scrolling area's minimum never does, so a card growing inside one reaches its
// area and stops there.
func HugOver(area, wanted fyne.CanvasObject, floor func() float32, rest fyne.CanvasObject) *fyne.Container {
	return container.New(hugOver{wanted: wanted, floor: floor}, area, rest)
}

// hugOver is the layout of HugOver, with the area first and the rest second,
// which is also the order the keyboard walks them.
type hugOver struct {
	wanted fyne.CanvasObject
	floor  func() float32
}

// Layout gives the area what wanted asks for, short of the rest's floor, and
// the rest everything under it. Nothing is ever handed a negative height: a
// column shorter than the floor gives the area its own minimum and the rest
// whatever is left.
func (h hugOver) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	area, rest := objects[0], objects[1]
	tall := h.areaHeight(area, rest, size.Height)
	area.Move(fyne.NewPos(0, 0))
	area.Resize(fyne.NewSize(size.Width, tall))
	rest.Move(fyne.NewPos(0, tall))
	rest.Resize(fyne.NewSize(size.Width, max(size.Height-tall, 0)))
}

// areaHeight is how tall the area stands in a column of the given height.
func (h hugOver) areaHeight(area, rest fyne.CanvasObject, column float32) float32 {
	room := column - h.kept(rest)
	tall := min(h.wanted.MinSize().Height, max(room, area.MinSize().Height))
	return max(min(tall, column), 0)
}

// kept is how much of the column the rest keeps however tall the area wants
// to be: the floor, or the rest's own minimum where that is more.
func (h hugOver) kept(rest fyne.CanvasObject) float32 {
	return max(h.floor(), rest.MinSize().Height)
}

// MinSize is the area's own minimum over what the rest keeps, so the column
// asks the window for the same height whatever the area holds.
func (h hugOver) MinSize(objects []fyne.CanvasObject) fyne.Size {
	area, rest := objects[0].MinSize(), objects[1].MinSize()
	return fyne.NewSize(max(area.Width, rest.Width), area.Height+h.kept(objects[1]))
}
