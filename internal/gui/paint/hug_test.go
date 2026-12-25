package paint

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
)

// keepsFloor is a rest that always keeps the same room.
func keepsFloor() float32 { return hugFloor }

// asking is an object that asks for a height and nothing else.
func asking(height float32) *canvas.Rectangle {
	shape := canvas.NewRectangle(color.Transparent)
	shape.SetMinSize(fyne.NewSize(10, height))
	return shape
}

// hugged lays an area of the given minimum, holding something that wants the
// given height, over a rest that asks for its own minimum, in a column of the
// given height, and answers where each one stood.
func hugged(wanted, column float32) (area, rest *canvas.Rectangle) {
	area, rest = asking(areaLeast), asking(restLeast)
	laid := HugOver(area, asking(wanted), keepsFloor, rest)
	laid.Resize(fyne.NewSize(300, column))
	return area, rest
}

const (
	areaLeast float32 = 32
	restLeast float32 = 40
	hugFloor  float32 = 120
)

// The column is cut the way HugOver promises: the area as tall as what it holds
// while the rest keeps its floor, giving way past that, and nobody handed a
// negative height in a column shorter than the floor.
func TestHugOverGivesTheAreaWhatItWantsUpToTheFloor(t *testing.T) {
	for _, each := range []struct {
		name                   string
		wanted, column         float32
		areaHeight, restHeight float32
	}{
		{name: "fits", wanted: 100, column: 400, areaHeight: 100, restHeight: 300},
		{name: "exactly at the floor", wanted: 280, column: 400, areaHeight: 280, restHeight: 120},
		{name: "taller than the column leaves it", wanted: 500, column: 400, areaHeight: 280, restHeight: 120},
		{name: "a column shorter than the floor", wanted: 500, column: 50, areaHeight: areaLeast, restHeight: 18},
		{name: "a column shorter than the area's own minimum", wanted: 500, column: 10, areaHeight: 10, restHeight: 0},
	} {
		t.Run(each.name, func(t *testing.T) {
			area, rest := hugged(each.wanted, each.column)
			if got := area.Size().Height; got != each.areaHeight {
				t.Errorf("the area stood %v tall, where it should be %v", got, each.areaHeight)
			}
			if got := rest.Size().Height; got != each.restHeight {
				t.Errorf("the rest stood %v tall, where it should be %v", got, each.restHeight)
			}
			if got := rest.Position().Y; got != area.Size().Height {
				t.Errorf("the rest starts at %v and the area ends at %v, so one stands on the other",
					got, area.Size().Height)
			}
		})
	}
}

// What the column asks the window for does not grow with what the area holds,
// which is the whole of DEC-346: the card on the screen that damages a file
// made the window grow past the size it opens in.
//
// The canary is the toolkit's border with the same top, which grows with it:
// without it a measure that never moved would pass here for the wrong reason.
func TestWhatAHugOverColumnAsksForDoesNotGrowWithTheArea(t *testing.T) {
	asked := func(wanted float32) float32 {
		return HugOver(asking(areaLeast), asking(wanted), keepsFloor, asking(restLeast)).MinSize().Height
	}
	if short, tall := asked(100), asked(900); short != tall {
		t.Errorf("the column asks for %v under a short area and %v under a tall one", short, tall)
	}
	if want := areaLeast + hugFloor; asked(900) != want {
		t.Errorf("the column asks for %v, where the area's minimum over the floor is %v", asked(900), want)
	}

	bordered := func(wanted float32) float32 {
		top := asking(wanted)
		return container.New(layout.NewBorderLayout(top, nil, nil, nil), top, asking(restLeast)).MinSize().Height
	}
	if bordered(100) == bordered(900) {
		t.Error("canary: the toolkit's border did not grow with its top, so the comparison above " +
			"would pass whatever HugOver did")
	}
}
