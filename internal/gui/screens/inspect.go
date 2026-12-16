package screens

// The Check values screen in its states, apart from the other screens because
// the file holding their list passed the ceiling on the size of a file, and a
// list of states can only grow (states.go says so at its head).

import (
	"errors"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/inspectview"
)

// Values is the state of the Check values screen. A struct rather than fields
// of State, for the reason Quick is one: every field of it is meaningless on
// any other screen.
type Values struct {
	// Text is typed into the field, through the call typing makes.
	Text string
	// Kind is chosen under the field the way a pick from the list chooses it,
	// before the text, so that the values are checked once.
	Kind string
	// Chosen picks a row of the answers by its number counted from one, the way
	// a click on it does. Nought picks none.
	Chosen int
	// Checking leaves the check unanswered, which is the screen a person sees
	// while a long list is read, and Crashed answers it with a failure inside
	// this program, which no list a person pastes can reach on purpose.
	Checking, Crashed bool
}

// inspectScreen builds the Check values screen and takes it to its state
// through the calls a person makes. The clipboard is nothing at all, for the
// reason the other screens give: a picture that reached the clipboard of the
// machine taking it would change something outside itself.
func inspectScreen(text i18n.Catalogue, state Values) *inspectview.View {
	read := readingFor(state.Checking)
	if state.Crashed {
		read = crashingRead
	}
	screen := inspectview.New(text, background.Work{Read: read}, nil)
	if state.Kind != "" {
		screen.SetKind(state.Kind)
	}
	if state.Text != "" {
		screen.SetValues(state.Text)
	}
	if state.Chosen > 0 {
		screen.Choose(state.Chosen - 1)
	}
	return screen
}

// crashingRead is a place of work where every question fails, the way a check
// that panicked is answered.
func crashingRead(_ func() func(), crashed func(error) func()) {
	if act := crashed(errFromThePicture); act != nil {
		act()
	}
}

// errFromThePicture is the failure crashingRead answers with. The screen does
// not show it, so its words are for whoever reads a test.
var errFromThePicture = errors.New("a check that failed, for the picture")

// valuesSample are the values the states of the screen check: one of every
// answer the screen can give, a value the list sets apart, and a blank line and
// a fence that take no row, so the numbers in the column of lines skip them.
const valuesSample = "44051401458\n" +
	"44051401459\n" +
	"\n" +
	"PL61109010140000071219812874\n" +
	"```\n" +
	"EUR\n" +
	"hello\n" +
	"4111111111111111\n" +
	"036000291452\n"

// inspectStates are the states of the Check values screen.
func inspectStates() []State {
	return []State{
		{
			Name: "inspect-opens",
			Purpose: "what the screen says before anything is pasted: the field, the choice " +
				"under it, and what each column of the answers will hold",
			Screen: screenInspect,
		},
		{
			Name: "inspect-answers",
			Purpose: "a pasted list with one value of every answer, the count of each in the " +
				"heading and the lines that fail marked in the field",
			Screen: screenInspect,
			Values: Values{Text: valuesSample},
		},
		{
			Name: "inspect-chosen",
			Purpose: "a row chosen, and the card under the table saying what the value is " +
				"made of and which digit is wrong",
			Screen: screenInspect,
			Values: Values{Text: valuesSample, Chosen: 2},
		},
		{
			Name:    "inspect-one",
			Purpose: "one value, whose card needs no choosing, which is what the terminal prints",
			Screen:  screenInspect,
			Values:  Values{Text: "44051401459"},
		},
		{
			Name: "inspect-kind",
			Purpose: "the whole list read as one kind, where every value of another kind is " +
				"not valid and says why",
			Screen: screenInspect,
			Values: Values{Text: valuesSample, Kind: "pesel"},
		},
		{
			Name:    "inspect-checking",
			Purpose: "the first check of a list, still going on",
			Screen:  screenInspect,
			Values:  Values{Text: valuesSample, Checking: true},
		},
		{
			Name:    "inspect-crashed",
			Purpose: "a check that failed inside this program, and what the screen asks for then",
			Screen:  screenInspect,
			Values:  Values{Text: valuesSample, Crashed: true},
		},
	}
}
