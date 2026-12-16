package inspectview

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/inspect"
)

// missing are the members of all that register has no words for, and extra
// the keys of register that are not in all.
func missing[K comparable](register map[K]i18n.Key, all []K) (gone, extra []K) {
	for _, one := range all {
		if _, found := register[one]; !found {
			gone = append(gone, one)
		}
	}
	for one := range register {
		if !slices.Contains(all, one) {
			extra = append(extra, one)
		}
	}
	return gone, extra
}

// Every answer and every refusal the mode can give has words on this screen,
// and no words stand for one the mode no longer gives. An answer without words
// would be drawn as the fallback, which says something else.
//
// The canary first: the check is run on a register with one answer taken out,
// and has to find it, so a check that finds nothing because it reads nothing
// goes red here.
func TestEveryAnswerAndEveryRefusalHasWordsOnTheScreen(t *testing.T) {
	short := map[inspect.Outcome]i18n.Key{}
	for outcome, key := range answerWords {
		if outcome != inspect.Invalid {
			short[outcome] = key
		}
	}
	if gone, _ := missing(short, inspect.Outcomes()); !slices.Equal(gone, []inspect.Outcome{inspect.Invalid}) {
		t.Fatalf("the canary: a register without the invalid answer is missing %v, want just that one", gone)
	}

	if gone, extra := missing(answerWords, inspect.Outcomes()); len(gone)+len(extra) > 0 {
		t.Errorf("answers without words %v, words for no answer %v", gone, extra)
	}
	if gone, extra := missing(refusalWords, inspect.Kinds()); len(gone)+len(extra) > 0 {
		t.Errorf("refusals without words %v, words for no refusal %v", gone, extra)
	}
	for _, refusal := range inspect.Kinds() {
		said := RefusalSentence(i18n.English, inspect.Refusal{Kind: refusal, Value: "x", Limit: 1 << 20})
		if said == "" || strings.Contains(said, "%!") {
			t.Errorf("the refusal %v reads %q", refusal, said)
		}
	}
}

// The line for a terminal carries up to ten values and reads more from
// standard input, and so does a line with a value the command line would read
// as a flag or as the request for standard input. The kind is a flag ahead of
// the values.
func TestTheLineForATerminalCarriesTenValuesAndReadsMoreFromItsInput(t *testing.T) {
	ten := make([]string, CommandValues)
	for at := range ten {
		ten[at] = fmt.Sprint(at)
	}
	cases := []struct {
		name   string
		values []string
		kind   string
		line   string
		input  bool
	}{
		{"one", []string{"44051401458"}, "", "qadg inspect 44051401458", false},
		{"the kind", []string{"EUR"}, "pesel", "qadg inspect --kind pesel EUR", false},
		{"ten", ten, "", "qadg inspect " + strings.Join(ten, " "), false},
		{"eleven", append(slices.Clone(ten), "10"), "", "qadg inspect -", true},
		{"a dash", []string{"-5"}, "", "qadg inspect -", true},
		{"one dash", []string{"-"}, "iban", "qadg inspect --kind iban -", true},
	}
	for _, c := range cases {
		line, input := Command(c.values, c.kind)
		if line != c.line || input != c.input {
			t.Errorf("%s: the line is %q from input %v, want %q from input %v", c.name, line, input, c.line, c.input)
		}
	}
}

// The lines the field marks are the lines its failing values stand on, counted
// in the field, so a blank line and a fence before a value move the mark with
// it. A value not checked is not a failure.
func TestTheMarkedLinesAreTheLinesOfTheFailingValuesInTheField(t *testing.T) {
	found := Check("44051401458\n\n```\n44051401459\nhello\n036000291452\n```\n", "")
	if found.Refused.Refused() {
		t.Fatalf("refused: %+v", found.Refused)
	}
	if got := found.FailingLines(); !slices.Equal(got, []int{4, 5}) {
		t.Errorf("the failing lines are %v, want [4 5]", got)
	}
	if got := []int{found.Line(0), found.Line(3)}; !slices.Equal(got, []int{1, 6}) {
		t.Errorf("the lines of the first and the last value are %v, want [1 6]", got)
	}
	if found.Line(-1) != 0 || found.Line(4) != 0 {
		t.Error("a row the check does not have has a line")
	}
	if !Check(" \n```\n```\n", "").Empty() {
		t.Error("a field of a blank line and a fence is not empty")
	}
}

// What the column of reasons says for each kind of answer: nothing for a valid
// value, the rule broken for an invalid one, the advice to pick a kind for a
// value nothing reads and for one read several ways that disagree.
func TestTheReasonOfEachAnswerIsTheOneTheScreenGives(t *testing.T) {
	text := i18n.English
	found := Check("44051401458\n44051401459\nhello", "")
	reasons := make([]string, 0, len(found.Result.Answers))
	for _, answer := range found.Result.Answers {
		reasons = append(reasons, ReasonOf(text, answer))
	}
	if reasons[0] != "" {
		t.Errorf("a valid value is said to be %q", reasons[0])
	}
	if !strings.Contains(reasons[1], "should be 8") {
		t.Errorf("the invalid value is said to be %q, want the digit it should be", reasons[1])
	}
	if reasons[2] != text.T(i18n.InspectWhyNothing) {
		t.Errorf("a value nothing reads is said to be %q", reasons[2])
	}
	ambiguous := inspect.Answer{Outcome: inspect.Ambiguous,
		Readings: []inspect.Reading{{Kind: "ean"}, {Kind: "isbn"}}}
	if said := ReasonOf(text, ambiguous); said != fmt.Sprintf(text.T(i18n.InspectWhyDisagree), "ean, isbn") {
		t.Errorf("an ambiguous value is said to be %q", said)
	}
	if AnswerWord(text, inspect.Outcome(99)) != text.T(i18n.InspectAnswerUnrecognised) {
		t.Error("an answer without words is not called not recognised")
	}
}
