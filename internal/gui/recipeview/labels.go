package recipeview

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// The shapes of text this screen writes. They are here rather than inline so
// that the drawing reads as what it says and not as how it is styled.

// sentence is a paragraph in the ink of the recipe's own words: a problem, a
// crash. It follows the width of the card rather than running off the edge of
// it.
//
// 🔴 Wrapping set on a label is not wrapping done. A row of the toolkit gives
// each child the width it asks for, and a wrapping label asks for the width of
// its whole sentence, so one placed in a row does not wrap at all. Every use of
// this goes into a column, where the width is the column's, which is what
// wrapping needs.
func sentence(words string) fyne.CanvasObject {
	label := widget.NewLabel(words)
	label.Wrapping = fyne.TextWrapWord
	label.SizeName = fyne.ThemeSizeName(palette.TypeBody)
	return container.NewStack(label)
}
