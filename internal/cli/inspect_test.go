package cli

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/inspect"
)

// The values below are the ones the mode's own tests read, so that a change of
// what a value is shows up there first.
const (
	cliPeselValid  = "44051401458"
	cliPeselBroken = "44051401459"
	cliPeselOther  = "02070803628"
)

// answerLines are the lines of the data channel that answer for a value,
// leaving out the lines that break one value into its parts, which start with
// two spaces.
func answerLines(data string) []string {
	var lines []string
	for line := range strings.SplitSeq(strings.TrimRight(data, "\n"), "\n") {
		if line != "" && !strings.HasPrefix(line, "  ") {
			lines = append(lines, line)
		}
	}
	return lines
}

func TestInspectEndsWithInvalidOnlyWhenAValueIsWrong(t *testing.T) {
	for _, c := range []struct {
		values []string
		code   exitCode
		answer string
	}{
		{[]string{cliPeselValid}, codeOK, "valid"},
		{[]string{cliPeselBroken}, codeInvalid, "invalid"},
		{[]string{"hello there"}, codeInvalid, "unrecognised"},
	} {
		got := run(append([]string{"inspect"}, c.values...)...)
		if got.code != int(c.code) {
			t.Errorf("%q ended with %d rather than %d: %s", c.values, got.code, c.code, got.log)
		}
		lines := answerLines(got.data)
		if len(lines) != 1 {
			t.Fatalf("%q gave %d answer lines rather than one: %q", c.values, len(lines), got.data)
		}
		if fields := strings.Split(lines[0], "\t"); len(fields) != 4 || fields[2] != c.answer {
			t.Errorf("%q was answered %q rather than %q in the third of four fields", c.values, lines[0], c.answer)
		}
		if !strings.Contains(got.log, "does not ask any register") {
			t.Errorf("%q did not say what inspect leaves unchecked: %q", c.values, got.log)
		}
	}
}

// TestEveryAnswerLineKeepsItsFourFields holds the line to its shape whatever
// the value holds, because a pipe splits it by the tab: a value with a tab in
// it, one read as no kind, and one read two ways.
func TestEveryAnswerLineKeepsItsFourFields(t *testing.T) {
	got := run("inspect", "a\tb", "hello there", cliPeselValid, "\x1b[31mred")
	lines := answerLines(got.data)
	if len(lines) != 4 {
		t.Fatalf("four values gave %d answer lines: %q", len(lines), got.data)
	}
	for _, line := range lines {
		if fields := strings.Split(line, "\t"); len(fields) != 4 {
			t.Errorf("the line %q has %d fields rather than four", line, len(fields))
		}
		if strings.ContainsRune(line, '\x1b') {
			t.Errorf("the line %q carries an escape character to the terminal", line)
		}
	}
	if !strings.HasPrefix(lines[0], `"a\tb"`) {
		t.Errorf("a value holding a tab was not quoted: %q", lines[0])
	}
	if fields := strings.Split(lines[1], "\t"); fields[1] != inspectNoKind {
		t.Errorf("a value read as no kind left the second field as %q", fields[1])
	}
}

func TestOneValueIsBrokenIntoItsParts(t *testing.T) {
	got := run("inspect", cliPeselBroken)
	// Written out rather than assembled from the constants the line is built
	// from, so that the line a person reads is what is held, whichever code
	// chooses its rows (words.Rows).
	for _, said := range []string{"Date of birth", "1944-05-14", "Check digit", "9   should be 8"} {
		if !strings.Contains(got.data, said) {
			t.Errorf("the parts of %s do not say %q: %q", cliPeselBroken, said, got.data)
		}
	}

	many := run("inspect", cliPeselValid, cliPeselOther)
	if strings.Contains(many.data, "Date of birth") {
		t.Errorf("two values were broken into parts, which only one is: %q", many.data)
	}
}

func TestInspectReadsAListFromStandardInput(t *testing.T) {
	list := "Here are three:\r\n\r\n1. " + cliPeselValid + "\r\n2) " + cliPeselOther + "\r\n- " + cliPeselBroken + "\r\n"
	got := invoke(Environment{Stdin: strings.NewReader("\xef\xbb\xbf" + list)}, "inspect", "-")

	lines := answerLines(got.data)
	if len(lines) != 4 {
		t.Fatalf("a list of three values and a line of words gave %d answers: %q", len(lines), got.data)
	}
	for i, value := range []string{cliPeselValid, cliPeselOther, cliPeselBroken} {
		if !strings.HasPrefix(lines[i+1], value+"\t") {
			t.Errorf("answer %d is %q, which does not begin with %s and its marker gone", i+2, lines[i+1], value)
		}
	}
	if got.code != int(codeInvalid) {
		t.Errorf("a list with a wrong value ended with %d", got.code)
	}
	if !strings.Contains(got.log, "4 values:") {
		t.Errorf("the log does not count the values: %q", got.log)
	}
}

func TestInspectRefusesWhatItCannotAnswer(t *testing.T) {
	for _, c := range []struct {
		name  string
		env   Environment
		args  []string
		code  exitCode
		names []string
	}{
		{"no values", Environment{}, []string{"inspect"}, codeUsage, []string{"nothing to inspect", "-"}},
		{"only blanks", Environment{}, []string{"inspect", " ", ""}, codeUsage, []string{"nothing to inspect"}},
		{"an empty input", Environment{Stdin: strings.NewReader("\n\n")}, []string{"inspect", "-"}, codeUsage, []string{"nothing to inspect"}},
		{"an input in UTF-16", Environment{Stdin: strings.NewReader("\xff\xfe4\x004\x00\n\x00")}, []string{"inspect", "-"}, codeData, []string{"standard input", "UTF-16 little endian"}},
		{"a dash among values", Environment{}, []string{"inspect", cliPeselValid, "-"}, codeUsage, []string{"- stands among values"}},
		{"a kind nobody has", Environment{}, []string{"inspect", "--kind", "nope", "x"}, codeUsage, []string{"no kind called nope", "pesel"}},
		{"a kind with nothing to check", Environment{}, []string{"inspect", "--kind", "first_name", "x"}, codeUsage, []string{"first_name", "pesel"}},
		{"too many values", Environment{Stdin: strings.NewReader(strings.Repeat("1\n", inspect.MaxValues+1))}, []string{"inspect", "-"}, codeData, []string{fmt.Sprint(inspect.MaxValues), "split the list"}},
		{"too much text", Environment{Stdin: strings.NewReader(strings.Repeat("x", inspect.MaxBytes+1))}, []string{"inspect", "-"}, codeData, []string{"MiB", "split the list"}},
	} {
		got := invoke(c.env, c.args...)
		if got.code != int(c.code) {
			t.Errorf("%s ended with %d rather than %d: %s", c.name, got.code, c.code, got.log)
		}
		if got.data != "" {
			t.Errorf("%s wrote data: %q", c.name, got.data)
		}
		for _, said := range c.names {
			if !strings.Contains(got.log, said) {
				t.Errorf("the refusal of %s does not say %q: %q", c.name, said, got.log)
			}
		}
	}
}

func TestEveryAnswerOfTheModeHasAWordOnTheLine(t *testing.T) {
	seen := map[string]bool{}
	for _, outcome := range inspect.Outcomes() {
		word, known := inspectAnswers[outcome]
		if !known || word == "" {
			t.Errorf("the answer %d has no word on the line", outcome)
		}
		if seen[word] {
			t.Errorf("two answers share the word %q", word)
		}
		seen[word] = true
	}
	for outcome := range inspectAnswers {
		if !slices.Contains(inspect.Outcomes(), outcome) {
			t.Errorf("the line has a word for answer %d, which the mode does not give", outcome)
		}
	}
}

// TestEveryRefusalOfInspectHasWordsOfItsOwn holds the register against the
// refusals the mode can produce, in both directions.
func TestEveryRefusalOfInspectHasWordsOfItsOwn(t *testing.T) {
	for _, gap := range inspectRegisterGaps(inspectRefusalSays) {
		t.Error(gap)
	}
}

// TestTheGuardOfTheInspectRegisterSeesAGapInEitherDirection is the canary of
// the guard above.
func TestTheGuardOfTheInspectRegisterSeesAGapInEitherDirection(t *testing.T) {
	planted := maps.Clone(inspectRefusalSays)
	delete(planted, inspect.TooLong)
	planted[inspect.RefusalKind(9999)] = refusalWords{what: "x", why: "x", instead: "x"}
	if gaps := inspectRegisterGaps(planted); len(gaps) != 2 {
		t.Errorf("the guard found %d gaps in a register with two planted: %q", len(gaps), gaps)
	}
}

func inspectRegisterGaps(register map[inspect.RefusalKind]refusalWords) []string {
	kinds := inspect.Kinds()
	if len(kinds) == 0 {
		return []string{"the mode reports no refusals at all, so this guard would check nothing"}
	}
	var gaps []string
	for _, kind := range kinds {
		words, known := register[kind]
		if !known {
			gaps = append(gaps, fmt.Sprintf("the mode refuses as kind %d and this surface has no words for it", kind))
			continue
		}
		if words.what == "" || words.why == "" || words.instead == "" {
			gaps = append(gaps, fmt.Sprintf("the refusal of kind %d lacks one of what, why and instead", kind))
		}
	}
	for kind := range register {
		if !slices.Contains(kinds, kind) {
			gaps = append(gaps, fmt.Sprintf("this surface carries words for kind %d, which the mode does not refuse", kind))
		}
	}
	return gaps
}
