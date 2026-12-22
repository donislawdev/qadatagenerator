package recipeview

import (
	"io/fs"
	"path"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/donislawdev/qadatagenerator/examples"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// example is one recipe the empty screen offers: its file name, what it makes
// in a sentence, the recipe itself and the button that puts it in the field.
//
// # Why every recipe of the examples folder rather than one written here
//
// The screen offered one recipe of its own, a table of Polish customers in CSV,
// while the examples folder held eight, among them related tables, damage and
// a form to validate, and nothing in the window led to them (UX-GUI-025). They
// are offered from the folder itself now, so the folder is the one place an
// example is written, and the command line runs the same file under the same
// name.
type example struct {
	name, summary, recipe string
	button                *parts.Button
}

// examplesIn reads the recipes at the top of files, in the order of their names.
// A file that cannot be read is left out rather than offered empty.
func examplesIn(files fs.FS) []example {
	names, err := fs.Glob(files, "*.yaml")
	if err != nil {
		return nil
	}
	found := make([]example, 0, len(names))
	for _, name := range names {
		recipe, err := fs.ReadFile(files, name)
		if err != nil {
			continue
		}
		found = append(found, example{name: path.Base(name), summary: summaryOf(string(recipe)),
			recipe: string(recipe)})
	}
	return found
}

// summaryOf is the first paragraph of the comment a recipe opens with, which
// every example in the folder begins with a sentence of what it makes, or
// nothing for a recipe that opens with no comment.
func summaryOf(recipe string) string {
	var said []string
	for _, line := range strings.Split(recipe, "\n") {
		words, comment := strings.CutPrefix(strings.TrimRight(line, "\r"), "#")
		words = strings.TrimSpace(words)
		if !comment || words == "" {
			break
		}
		said = append(said, words)
	}
	return strings.Join(said, " ")
}

// buildExamples makes a button for every example, once, like the other
// controls of the hints and for the same reason.
func (v *View) buildExamples() {
	v.examples = examplesIn(examples.Recipes)
	for at := range v.examples {
		offered := v.examples[at].recipe
		v.examples[at].button = parts.NewButton(v.examples[at].name, func() { v.startFrom(offered) })
		v.examples[at].button.ShowIcon(paint.IconRecipe)
	}
}

// startFrom fills an empty field with an example.
//
// The keyboard is put in the field afterwards, because the button it was on is
// no longer on the screen and because editing what just arrived is the only
// thing anybody wants to do next.
func (v *View) startFrom(recipe string) {
	v.SetRecipe(recipe)
	focusOn(v.editor)
}

// exampleRows is the examples one to a row: the button naming the file, and
// what it makes beside it.
//
// The buttons share the width of the widest, so the sentences beside them start
// on one line down the list rather than wherever each name ends. A button
// stands at its own height at the top of its row, level with the first line of
// a sentence that wraps.
func (v *View) exampleRows() fyne.CanvasObject {
	widest := float32(0)
	for _, offered := range v.examples {
		widest = max(widest, offered.button.MinSize().Width)
	}
	rows := make([]fyne.CanvasObject, 0, len(v.examples))
	for _, offered := range v.examples {
		rows = append(rows, paint.Lead(
			container.NewVBox(paint.AtLeast(widest, 0, offered.button.OnScreen())),
			paint.PadLeft(palette.NameStepTight, paint.Paragraph(offered.summary))))
	}
	return paint.Column(palette.NameStepTight, rows...)
}
