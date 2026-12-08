package parts

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

// shrinking is content whose height is set by one block, so a test can make it
// shorter the way a panel grows shorter when a long preview gives way to a
// message.
type shrinking struct {
	block *canvas.Rectangle
	box   *fyne.Container
}

func newShrinking(height float32) shrinking {
	block := canvas.NewRectangle(nil)
	block.SetMinSize(fyne.NewSize(100, height))
	return shrinking{block: block, box: container.NewVBox(block)}
}

func (c shrinking) to(height float32) {
	c.block.SetMinSize(fyne.NewSize(100, height))
	c.box.Refresh()
}

// aFrameAfterShrinking does to an area what the toolkit does in the frame after
// the minimum size of its content changed: it lays the area out, and then asks
// the area for its minimum size (EnsureMinSize in
// internal/driver/common/canvas.go of v2.8.4). The test driver runs no frames,
// so the two calls are made here, in that order.
func aFrameAfterShrinking(area fyne.Widget) {
	test.WidgetRenderer(area).Layout(area.Size())
	area.MinSize()
}

// toTheEnd turns the wheel over an area far enough to reach the end of what it
// shows.
func toTheEnd(area fyne.Scrollable) {
	area.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, -100000)})
}

// 🔴 B-451: a panel scrolled down kept its offset when its content grew shorter,
// so the start of the new content stood above the top edge and the panel showed
// empty space until the wheel moved it.
//
// The toolkit's own area is put through the same frame first and has to keep
// the offset that is no longer inside its content. That is the fault this type
// answers, shown here rather than taken from a reading of the toolkit, and the
// day a release of the toolkit keeps the offset inside by itself this line
// fails and says the answer here can go.
func TestContentThatGrowsShorterIsShownFromItsNewEnd(t *testing.T) {
	view := fyne.NewSize(200, 100)

	bare := newShrinking(1000)
	toolkit := container.NewVScroll(bare.box)
	toolkit.Resize(view)
	toTheEnd(toolkit)
	bare.to(150)
	aFrameAfterShrinking(toolkit)
	if toolkit.Offset.Y != 900 {
		t.Fatalf("the toolkit's own area stands at %v after its content grew shorter, and the fault this "+
			"test is about would keep it at 900. If the toolkit now keeps the offset inside, Scroll.MinSize "+
			"no longer needs to", toolkit.Offset.Y)
	}

	content := newShrinking(1000)
	area := NewScroll(content.box)
	area.Resize(view)
	var told []fyne.Position
	area.OnScrolled = func(at fyne.Position) { told = append(told, at) }
	toTheEnd(area)
	told = nil
	content.to(150)
	aFrameAfterShrinking(area)

	if area.Offset.Y != 50 {
		t.Errorf("after the content grew from 1000 to 150 units the area stands at %v, and the last offset "+
			"that 150 units allow in a view of 100 is 50", area.Offset.Y)
	}
	if at := content.box.Position().Y; at != -50 {
		t.Errorf("the content is drawn from %v, and at an offset of 50 it starts 50 above the top edge", at)
	}
	if len(told) != 1 || told[0].Y != 50 {
		t.Errorf("OnScrolled was told %v, and content that builds only the rows in view needs one word of the "+
			"new offset", told)
	}

	// Content shorter than the view leaves nothing to scroll.
	content.to(60)
	aFrameAfterShrinking(area)
	if area.Offset.Y != 0 {
		t.Errorf("content shorter than the view leaves the area at %v rather than at its top", area.Offset.Y)
	}
}

// An offset set before the area was ever laid out is not taken back, because
// the content has no size yet that could say where it ends, and asking the
// minimum size of an area is something every layout does.
func TestAnOffsetSetBeforeTheFirstLayoutIsLeftAlone(t *testing.T) {
	for _, c := range []struct {
		name          string
		offset        fyne.Position
		content, view fyne.Size
		want          fyne.Position
		laidOut       bool
	}{
		{"not laid out yet", fyne.NewPos(0, 300), fyne.Size{}, fyne.Size{}, fyne.NewPos(0, 300), false},
		{"content still smaller than its view", fyne.NewPos(0, 300), fyne.NewSize(200, 50), fyne.NewSize(200, 100),
			fyne.NewPos(0, 300), false},
		{"inside", fyne.NewPos(0, 40), fyne.NewSize(200, 150), fyne.NewSize(200, 100), fyne.NewPos(0, 40), true},
		{"past the end", fyne.NewPos(0, 900), fyne.NewSize(200, 150), fyne.NewSize(200, 100), fyne.NewPos(0, 50), true},
		{"past the end to the side", fyne.NewPos(700, 0), fyne.NewSize(500, 30), fyne.NewSize(200, 30),
			fyne.NewPos(300, 0), true},
	} {
		got, laidOut := offsetInside(c.offset, c.content, c.view)
		if got != c.want || laidOut != c.laidOut {
			t.Errorf("%s: gave %v and %v, and should give %v and %v", c.name, got, laidOut, c.want, c.laidOut)
		}
	}
}
