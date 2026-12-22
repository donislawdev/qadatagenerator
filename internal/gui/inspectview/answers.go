package inspectview

// What the Check values screen works out, apart from how it is drawn: the check
// of the text in the field, and every word and line the screen says about it.
//
// # Why a file without the toolkit
//
// The screen builds controls, lays them out, checks what is typed and says what
// the check found, which are four reasons to change, and rule 15 of the handbook
// of the window gives the last two a type that does not know the toolkit and
// runs without a window. Nothing here imports fyne, so the test beside it asks
// the questions a person asks the screen with no window open.

import (
	"fmt"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/commandline"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
	"github.com/donislawdev/qadatagenerator/internal/inspect"
	"github.com/donislawdev/qadatagenerator/internal/inspect/words"
)

// Checked is what one check of the field found: every value with the line it
// stood on, the answer about each, and the refusal that stopped the check, if
// one did.
type Checked struct {
	Listed  []inspect.Listed
	Result  inspect.Result
	Refused inspect.Refusal
}

// Check reads the text of the field into values and answers each, as the kind
// named when one is.
//
// It runs on a place of work rather than where the screen is drawn, because a
// hundred thousand values take about two seconds (DEC-379, the measure there).
func Check(text, kind string) Checked {
	listed, refused := inspect.List(text)
	if refused.Refused() {
		return Checked{Refused: refused}
	}
	values := make([]string, len(listed))
	for i, one := range listed {
		values[i] = one.Value
	}
	result, refused := inspect.Inspect(inspect.Request{Values: values, Kind: kind})
	if refused.Refused() {
		return Checked{Refused: refused}
	}
	return Checked{Listed: listed, Result: result}
}

// Empty says the field holds no value, which is the state the screen opens in
// rather than a refusal: nobody asked anything yet.
func (c Checked) Empty() bool { return c.Refused.Kind == inspect.NoValues }

// Line is the line of the field one answer is about, counted from one.
func (c Checked) Line(answer int) int {
	if answer < 0 || answer >= len(c.Listed) {
		return 0
	}
	return c.Listed[answer].Line
}

// FailingLines are the lines of the field whose values make the check fail,
// which the field marks beside their numbers.
func (c Checked) FailingLines() []int {
	var lines []int
	for i, answer := range c.Result.Answers {
		if answer.Outcome.Fails() {
			lines = append(lines, c.Line(i))
		}
	}
	return lines
}

// answerWords are the words of every answer the mode gives. A map rather than a
// switch, so the test beside this file can hold it to every answer in both
// directions: an answer with no words would be drawn as a number.
var answerWords = map[inspect.Outcome]i18n.Key{
	inspect.Valid:        i18n.InspectAnswerValid,
	inspect.Invalid:      i18n.InspectAnswerInvalid,
	inspect.Unchecked:    i18n.InspectAnswerUnchecked,
	inspect.Unrecognised: i18n.InspectAnswerUnrecognised,
	inspect.Ambiguous:    i18n.InspectAnswerAmbiguous,
}

// AnswerWord is the word for one answer. An answer this file has no words for
// is called not recognised, the answer that asks most of a person, rather than
// nothing. The test keeps that branch unreachable.
func AnswerWord(text i18n.Catalogue, outcome inspect.Outcome) string {
	if key, found := answerWords[outcome]; found {
		return text.T(key)
	}
	return text.T(i18n.InspectAnswerUnrecognised)
}

// KindsOf is the kinds a value was read as, in the order the mode lists them,
// or nothing for a value no kind reads.
func KindsOf(answer inspect.Answer) string {
	kinds := make([]string, 0, len(answer.Readings))
	for _, reading := range answer.Readings {
		kinds = append(kinds, reading.Kind)
	}
	return strings.Join(kinds, kindsApart)
}

// kindsApart stands between two kinds in a list of them.
const kindsApart = ", "

// ReasonOf is why a value is what it is: the sentence of the scheme it was read
// as, with what this screen says around it.
//
// A value read as several kinds that agree gives each kind's reason after its
// name, as the command line does. A value read as several that disagree gets
// one sentence saying so, because three sentences side by side in a column of
// a table cannot be read, and the card under the table lists every reading.
func ReasonOf(text i18n.Catalogue, answer inspect.Answer) string {
	switch {
	case answer.Outcome == inspect.Unrecognised:
		return text.T(i18n.InspectWhyNothing)
	case answer.Outcome == inspect.Ambiguous:
		return fmt.Sprintf(text.T(i18n.InspectWhyDisagree), KindsOf(answer))
	case len(answer.Readings) == 1:
		said := words.Sentence(answer.Readings[0].Verdict.Reason)
		if answer.ApartFromList != "" {
			said = strings.TrimSpace(said + " " + fmt.Sprintf(text.T(i18n.InspectWhyApart), answer.ApartFromList))
		}
		return said
	}
	var said []string
	for _, reading := range answer.Readings {
		if why := words.Sentence(reading.Verdict.Reason); why != "" {
			said = append(said, reading.Kind+": "+why)
		}
	}
	return strings.Join(said, " ")
}

// refusalWords are the sentences of every refusal the mode can give, held to
// its list by the test beside this file for the reason answerWords is.
var refusalWords = map[inspect.RefusalKind]i18n.Key{
	inspect.UnknownKind:       i18n.InspectRefusedUnknownKind,
	inspect.KindWithoutScheme: i18n.InspectRefusedKindWithoutScheme,
	inspect.NoValues:          i18n.InspectRefusedNoValues,
	inspect.TooMany:           i18n.InspectRefusedTooMany,
	inspect.TooLong:           i18n.InspectRefusedTooLong,
}

// RefusalSentence is what the screen says about a check the mode refused: the
// sentence of the refusal with the kind or the limit put in. A limit of text is
// said in mebibytes, the unit the command line says it in.
func RefusalSentence(text i18n.Catalogue, refused inspect.Refusal) string {
	key, found := refusalWords[refused.Kind]
	if !found {
		key = i18n.InspectRefusedNoValues
	}
	switch refused.Kind {
	case inspect.UnknownKind, inspect.KindWithoutScheme:
		return fmt.Sprintf(text.T(key), refused.Value)
	case inspect.TooMany:
		return fmt.Sprintf(text.T(key), refused.Limit)
	case inspect.TooLong:
		return fmt.Sprintf(text.T(key), refused.LimitInMiB())
	case inspect.NotRefused, inspect.NoValues:
		return text.T(key)
	}
	return text.T(key)
}

// CommandValues is the most values the line for a terminal carries as
// arguments (theme.InspectCommandValues says why ten).
const CommandValues = palette.InspectCommandValues

// Command is the line that checks the same values in a terminal, and whether
// it reads them from standard input rather than carrying them.
//
// # Why a value beginning with a dash sends the line to standard input
//
// The command line reads -5 as a flag, and a value of a single dash as the
// request to read standard input. A "--" before the values would cure the
// first and not the second, and one rule is easier to read than two (DEC-379).
func Command(values []string, kind string) (line string, fromInput bool) {
	command := commandline.New(commandline.Inspect).Flag(commandline.Kind, kind)
	fromInput = len(values) > CommandValues
	for _, value := range values {
		if strings.HasPrefix(value, "-") {
			fromInput = true
		}
	}
	if fromInput {
		return command.Argument(commandline.StandardInput).String(), true
	}
	for _, value := range values {
		command.Argument(value)
	}
	return command.String(), false
}

// Values are the values of a check, in the order of the field.
func (c Checked) Values() []string {
	values := make([]string, len(c.Listed))
	for i, one := range c.Listed {
		values[i] = one.Value
	}
	return values
}
