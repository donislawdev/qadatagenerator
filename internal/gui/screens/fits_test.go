package screens

import (
	"fmt"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// 🔴 Every state of every screen fits the window at the size it opens in.
//
// A screen asking for more height than the window has is laid out with a
// negative height for whatever takes the rest, and the render this project
// photographs the window with stops on it with a panic. The take screen did
// that on 2026-11-30: a plan card warning that no record is chosen asked for
// 798 points of a window of 780, the panel under it got less than nothing, and
// nothing but tools/podglad noticed, because the stored trees are drawn on a
// larger canvas and only the pages of the catalogue were held to this.
//
// A screen asking for more width makes the window itself grow, past the edge
// of the screen if need be. The preview of an SQL file did that on 2026-12-08,
// asking for the width of its longest line (recipe-written holds it).
//
// The canary asks the same question of a window shorter by a third and needs
// some state to be over, which is the proof that the comparison compares.
func TestEveryStateFitsTheWindowItOpensIn(t *testing.T) {
	data := sampleWithSource(t)
	opens := fyne.NewSize(palette.StartWidth, palette.StartHeight)
	for _, over := range statesOver(data, opens) {
		t.Errorf("%s at the size the window opens in, %v. Too tall, whatever takes the rest of "+
			"the height is given less than nothing. Too wide, the window grows past it. "+
			"Shorten or fold what grew, or let it scroll", over, opens)
	}
	if len(statesOver(data, fyne.NewSize(opens.Width, opens.Height*2/3))) == 0 {
		t.Error("no state is over even in a window a third shorter, so this would not notice one over the real one")
	}
}

// statesOver names every state whose screen asks for more than that size.
//
// The window is laid out at another size first, for the reason render gives: a
// window given the size it already has does nothing, and a wrapping sentence
// answers for the width it was last given.
func statesOver(data Data, size fyne.Size) []string {
	var over []string
	for _, state := range All() {
		content := Assemble(i18n.English, data, state)
		window := test.NewWindow(content)
		window.Resize(fyne.NewSize(size.Width-1, size.Height))
		window.Resize(size)
		if needs := content.MinSize(); needs.Height > size.Height || needs.Width > size.Width {
			over = append(over, fmt.Sprintf("%s needs %v", state.Name, needs))
		}
		window.Close()
	}
	return over
}
