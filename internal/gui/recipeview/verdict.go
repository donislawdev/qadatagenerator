package recipeview

import (
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// verdict is what the last check said about the recipe on the screen, and how the
// card says the part of it that is about what is written: what is wrong, what a
// run of it will not do, and what was not looked at.
//
// What a run would write is not here but with the settings it is written with
// (wouldWrite).
type verdict struct {
	text i18n.Catalogue
	// goTo takes the caret to a line of the recipe.
	goTo func(line int)

	answer Answer
	// crashed is set when reading the recipe came apart rather than finished.
	//
	// It is a field of its own rather than a fourth outcome inside Answer,
	// because Answer is what a check says about a recipe and this says nothing
	// about the recipe at all. It is cleared by the next check, like every
	// other thing on this screen that describes what is written beside it.
	crashed error
	// checked says whether anything has been judged yet, which is not the same
	// as a report with no problems in it. An empty screen has no report and a
	// valid recipe has one, and drawing them alike would tell somebody their
	// blank window had been approved.
	checked bool
	// checking is true while a check is in flight, so the screen can say so.
	checking bool
}

// takes keeps what a check that has just ended said, or that it came apart.
func (c *verdict) takes(answer Answer, crashed error) {
	c.answer, c.crashed = answer, crashed
	c.checked, c.checking = true, false
}

// forget lets go of all of it, which is what an empty screen means.
func (c *verdict) forget() {
	c.answer, c.crashed = Answer{}, nil
	c.checked, c.checking = false, false
}

// usable reports whether the recipe on the screen is one a run may be made from.
//
// A check in flight says no for a reason of its own: what stands on the screen
// describes the recipe as it was a keystroke ago, and a run started from it would
// write from bytes nobody has seen judged.
func (c *verdict) usable() bool {
	return !c.checking && c.checked && c.answer.Report.Usable() && c.answer.Refused == nil
}

// refusal says that the recipe reads correctly and cannot be run anyway.
//
// The failure carries the four parts a refusal has, already assembled by
// whoever raised it, so it is drawn as the sentence it is rather than taken
// apart here.
func (c *verdict) refusal() []fyne.CanvasObject {
	return []fyne.CanvasObject{
		paint.Headline(paint.IconAlert, palette.StateWarning, c.text.T(i18n.RecipeRefused)),
		paint.Paragraph(fault.Says(c.answer.Refused)),
	}
}

// crash says that this build came apart while reading the recipe.
//
// What happened comes first and what to do about it second, which is the order
// a refusal uses on the other surface. The first line names itself as a defect
// of ours, because that is how the failure was built, so the second line does
// not have to argue it and can be the one thing a person can actually do.
func (c *verdict) crash() []fyne.CanvasObject {
	return []fyne.CanvasObject{
		paint.Marked(paint.IconBug, palette.StateDanger, sentence(fault.Says(c.crashed))),
		paint.Paragraph(c.text.T(i18n.RecipeCrashed)),
	}
}

// willNotDo lists what the plan says the run will not do.
//
// # Why this is a second list beside what was not checked
//
// They answer different questions and this project has one rule about that: a
// list that answers two is a list somebody reads as answering the easier one.
// What was not checked is about the READING of the recipe, and this is about
// the RUN it describes: a column this build has no values for, a setting that
// changes nothing in the form asked for. Until now the window carried the first
// and dropped the second, so a column that will come out empty had nowhere to
// be said.
func (c *verdict) willNotDo() []fyne.CanvasObject {
	if len(c.answer.Sample.Notes) == 0 {
		return nil
	}
	lines := []fyne.CanvasObject{paint.Caption(c.text.T(i18n.RecipeWillNotDo) + " (" +
		strconv.Itoa(len(c.answer.Sample.Notes)) + ")")}
	for _, note := range c.answer.Sample.Notes {
		lines = append(lines, paint.Paragraph(note.Where+": "+note.What))
	}
	return []fyne.CanvasObject{paint.Column(palette.NameStepHairline, lines...)}
}

// problems lists what is wrong, each at the line it was written on.
func (c *verdict) problems() []fyne.CanvasObject {
	blocks := []fyne.CanvasObject{
		paint.Headline(paint.IconAlert, palette.StateDanger, c.text.T(i18n.RecipeHeadingProblems)+" ("+
			strconv.Itoa(len(c.answer.Report.Problems))+")"),
	}
	if len(c.problemLines()) > 0 {
		blocks = append(blocks, paint.Paragraph(c.text.T(i18n.RecipeProblemsGoTo)))
	}
	for _, found := range c.answer.Report.Problems {
		blocks = append(blocks, c.problem(found))
	}
	return blocks
}

// problem is one entry of the list. An entry that names a line is a row a
// click on takes the caret to that line, the way a list of problems in a code
// editor does (DEC-337), and it lights under the pointer to say so.
//
// It does not take the keyboard, for the reason the rows of values on the
// quick screen do not (TapRow): a recipe can have hundreds of problems, and a
// stop for each would put them all between the editor and the button. The
// keyboard reaches the same line with the arrow keys, the number in sight in
// the column beside the editor.
func (c *verdict) problem(found recipe.Problem) fyne.CanvasObject {
	lines := []fyne.CanvasObject{sentence(c.place(found.Where, found.Line) + found.What)}
	if found.Allowed != "" {
		lines = append(lines, paint.Paragraph(c.text.T(i18n.RecipeAllowed)+": "+found.Allowed))
	}
	if found.Hint != "" {
		lines = append(lines, paint.Paragraph(c.text.T(i18n.RecipeTry)+": "+found.Hint))
	}
	entry := paint.Column(palette.NameStepHairline, lines...)
	if found.Line <= 0 {
		return entry
	}
	line := found.Line
	return parts.NewTapRow(func(hovered bool) fyne.CanvasObject {
		if !hovered {
			return entry
		}
		return container.NewStack(paint.Fill(palette.BgHover, palette.RadiusControl), entry)
	}, func() { c.goTo(line) })
}

// problemLines is every line the answer on the card names a problem on, and
// nothing when the card says anything else.
func (c *verdict) problemLines() []int {
	var lines []int
	if c.checked && c.crashed == nil {
		for _, found := range c.answer.Report.Problems {
			if found.Line > 0 {
				lines = append(lines, found.Line)
			}
		}
	}
	return lines
}

// unchecked says what this build did not look at.
//
// It is drawn whether or not there were problems, for the reason the report
// type gives: a clean answer that hides its own blind spots invites trust it
// has not earned.
func (c *verdict) unchecked() []fyne.CanvasObject {
	if !c.checked || len(c.answer.Report.Unchecked) == 0 {
		return nil
	}
	lines := []fyne.CanvasObject{paint.Caption(c.text.T(i18n.RecipeUnchecked) + " (" +
		strconv.Itoa(len(c.answer.Report.Unchecked)) + ")")}
	for _, skipped := range c.answer.Report.Unchecked {
		lines = append(lines, paint.Paragraph(skipped.Where+": "+skipped.What+" - "+skipped.Reason))
	}
	return []fyne.CanvasObject{paint.Column(palette.NameStepHairline, lines...)}
}

// place names where a problem is, in the same words the command line uses.
//
// A problem about the file as a whole has no place inside it, and a place that
// cannot be resolved to exactly one line carries no line rather than a wrong
// one. Both of those are ordinary answers, so both are drawn as the absence of
// a word rather than as a zero.
func (c *verdict) place(where string, line int) string {
	if where == "" {
		return ""
	}
	if line <= 0 {
		return where + ": "
	}
	return where + " (" + c.text.T(i18n.RecipeLine) + " " + strconv.Itoa(line) + "): "
}

// judgedBefore reports whether the card holds an answer about some recipe,
// which is what a check going on may leave standing.
func (c *verdict) judgedBefore() bool { return c.checked || c.crashed != nil }
