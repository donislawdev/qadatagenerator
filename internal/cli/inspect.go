package cli

import (
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/inspect"
	"github.com/donislawdev/qadatagenerator/internal/inspect/words"
)

// inspectWith says of every value it is given whether it is correct, once its
// arguments have been read (DEC-379).
//
// # What goes where
//
// One line per value on the data channel, its four fields apart by a tab: the
// value, the kind it was read as, the answer and why. A single value is also
// broken into its parts there, because the parts are the answer to the
// question somebody asking about one value has. The count, the kind of the
// list and what this does not check go to the log channel, so that a pipe
// reading the answers never has to skip them.
//
// # Why its own code
//
// The verb succeeds in what it was asked to do even when it finds every value
// wrong, so the failure code of the tool would be a lie, and a pipeline needs
// one bit to branch on without reading the text. So a value found invalid,
// unrecognised or read two ways ends the run with INVALID, which only this verb
// returns, and the text of the lines is not a contract.
func inspectWith(out *streams, given parsed[*inspectFlags]) int {
	values, code, stop := inspectValues(out, given.rest)
	if stop {
		return code
	}
	req := inspect.Request{Values: values, Kind: *given.own.kind}
	if refusal := inspect.Check(req); refusal.Refused() {
		return inspectRefused(out, refusal)
	}
	result, _ := inspect.Inspect(req)
	for _, answer := range result.Answers {
		out.emitBatched(inspectLine(answer))
	}
	if len(result.Answers) == 1 {
		if broken, ok := inspect.Break(result.Answers[0]); ok {
			for _, line := range breakdownLines(result.Answers[0].Value, broken) {
				out.emitBatched(line)
			}
		}
	}
	out.flushBatch()
	sayInspected(out, result)
	if result.Fails() {
		return finish(out, codeInvalid)
	}
	return finish(out, codeOK)
}

// inspectFlags are the flags inspect takes beside the flags of the tool.
type inspectFlags struct {
	kind *string
}

func declareInspect(set *flag.FlagSet) *inspectFlags {
	return &inspectFlags{kind: set.String("kind", "", "")}
}

// standardInput is the argument that reads the values from standard input.
const standardInput = "-"

// inspectValues are the values the command line gave, or the ones standard
// input holds when the only argument is -. stop says the run already ended,
// with the code beside it.
//
// # Why - and not reading standard input whenever there are no arguments
//
// Because a person typing the verb alone at a terminal would see nothing
// happen while it waited for input nobody meant to send. The verb with no
// values is refused instead, and the refusal names -.
func inspectValues(out *streams, rest []string) ([]string, int, bool) {
	if len(rest) == 1 && rest[0] == standardInput {
		return valuesFromInput(out)
	}
	var values []string
	for _, arg := range rest {
		if arg == standardInput {
			return nil, usage(out, problem{
				what: problemInspectDashAmong, why: problemInspectDashAmongWhy,
				instead: problemInspectDashAmongDo,
			}), true
		}
		if value := strings.Trim(arg, " \t\r\n"); value != "" {
			values = append(values, value)
		}
	}
	return values, 0, false
}

// valuesFromInput reads standard input up to the most text one request takes,
// and one byte past it, so that text over the limit is refused rather than cut.
func valuesFromInput(out *streams) ([]string, int, bool) {
	if out.in == nil {
		return nil, 0, false
	}
	text, err := io.ReadAll(io.LimitReader(out.in, inspect.MaxBytes+1))
	if err != nil {
		return nil, fail(out, fault.Wrap(fault.IO, err, problemInspectInput).DoInstead(problemInspectInputDo)), true
	}
	values, refusal := inspect.Lines(string(text))
	if refusal.Refused() {
		return nil, inspectRefused(out, refusal), true
	}
	return values, 0, false
}

// inspectRefusalSays is every refusal the mode can produce, in the words this
// surface uses for it. A register rather than a switch for the reason the one
// of corrupt gives: a kind added to the mode and forgotten here would reach the
// last branch of a switch and be told about a different refusal entirely. The
// test beside it holds the register to the mode in both directions.
var inspectRefusalSays = map[inspect.RefusalKind]refusalWords{
	inspect.UnknownKind: {
		what: problemInspectUnknownKind, why: problemInspectKindWhy, instead: problemInspectKindDo,
	},
	inspect.KindWithoutScheme: {
		what: problemInspectNoScheme, why: problemInspectKindWhy, instead: problemInspectKindDo,
	},
	inspect.NoValues: {
		what: problemInspectNoValues, why: problemInspectNoValuesWhy,
		allowed: problemInspectNoValuesAllowed, instead: problemInspectNoValuesDo,
	},
	inspect.TooMany: {
		what: problemInspectTooMuch, why: problemInspectTooMuchWhy, instead: problemInspectTooMuchDo,
	},
	inspect.TooLong: {
		what: problemInspectTooMuch, why: problemInspectTooMuchWhy, instead: problemInspectTooMuchDo,
	},
}

// inspectRefused says why a request was not answered at all. Too much to read
// ends with DATA, as a source file past its limits does, because the values
// are the payload being checked. The rest are wrong invocations.
func inspectRefused(out *streams, refusal inspect.Refusal) int {
	words, known := inspectRefusalSays[refusal.Kind]
	if !known {
		// Loud rather than a message about the wrong thing. The guard beside
		// the register exists so that this branch stays unreachable.
		return usage(out, problem{
			what: problemQuickUnknownRefusal, why: problemQuickUnknownRefusalWhy, instead: doAboutRuntime,
		})
	}
	if refusal.Kind == inspect.TooLong || refusal.Kind == inspect.TooMany {
		return fail(out, inspectTooMuch(refusal, words))
	}
	allowed := words.allowed
	if allowed == "" {
		allowed = strings.Join(refusal.Allowed, ", ")
	}
	return usage(out, problem{what: words.what + refusal.Value, why: words.why, allowed: allowed, instead: words.instead})
}

// inspectTooMuch is the refusal of more text or more values than one request
// reads, with the limit it went past and why there is one.
func inspectTooMuch(refusal inspect.Refusal, words refusalWords) error {
	limit := strconv.Itoa(refusal.Limit) + problemInspectValuesUnit
	if refusal.Kind == inspect.TooLong {
		limit = strconv.Itoa(refusal.Limit>>20) + problemInspectBytesUnit
	}
	return fault.New(fault.Data, words.what+limit+problemInspectBecause+words.why).DoInstead(words.instead)
}

// inspectAnswers are the words of every answer in the third field of a line.
// A register rather than a switch, held to every outcome by the test beside it.
var inspectAnswers = map[inspect.Outcome]string{
	inspect.Valid:        "valid",
	inspect.Invalid:      "invalid",
	inspect.Unchecked:    "not-checked",
	inspect.Unrecognised: "unrecognised",
	inspect.Ambiguous:    "ambiguous",
}

// inspectLine is the line of one value: the value, the kinds it was read as,
// the answer and why.
func inspectLine(answer inspect.Answer) string {
	kinds := make([]string, 0, len(answer.Readings))
	for _, reading := range answer.Readings {
		kinds = append(kinds, reading.Kind)
	}
	kind := strings.Join(kinds, ",")
	if kind == "" {
		kind = inspectNoKind
	}
	return strings.Join([]string{inspectedValue(answer.Value), kind, inspectAnswers[answer.Outcome],
		inspectReason(answer)}, "\t")
}

// inspectedValue is the value as the line shows it: as it came, unless it holds a
// control character, a tab included, or begins with a quote. Then it is
// quoted, so that it can neither split the line into more fields nor send a
// terminal an instruction, and a reader can tell it was quoted.
func inspectedValue(value string) string {
	if strings.ContainsFunc(value, isControl) || strings.HasPrefix(value, `"`) {
		return strconv.Quote(value)
	}
	return value
}

// inspectReason is the last field of a line: why the value is what it is.
func inspectReason(answer inspect.Answer) string {
	switch {
	case answer.Outcome == inspect.Unrecognised:
		return inspectNothingFits
	case len(answer.Readings) == 1:
		said := sentence(answer.Readings[0].Verdict.Reason)
		if answer.ApartFromList != "" {
			said = strings.TrimSpace(said + " " + fmt.Sprintf(inspectApart, answer.ApartFromList))
		}
		return said
	}
	// What to do about a value read two ways goes to the log once rather than
	// into every line, because the lines are read by a pipe and the advice by a
	// person.
	parts := make([]string, 0, len(answer.Readings))
	for _, reading := range answer.Readings {
		why := reading.Verdict.Reason
		if reading.Verdict.Valid {
			why = inspectAnswers[inspect.Valid]
		}
		parts = append(parts, sentence(reading.Kind+": "+why))
	}
	return strings.Join(parts, " ")
}

// sentence ends a reason with one full stop, whether the scheme wrote one or
// not, so that reasons placed side by side read as sentences.
func sentence(reason string) string {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return ""
	}
	return strings.TrimRight(reason, ".") + "."
}

// breakdownLines are the parts of one value, a line each, then the check
// digits where no part shows them, then whether the value could be somebody's.
func breakdownLines(value string, broken inspect.Breakdown) []string {
	var rows [][2]string
	digitsShown := false
	for _, part := range broken.Parts {
		text := value[part.Start:part.End]
		switch part.Role {
		case provider.PartBirthDate:
			if broken.HasBirthDate {
				text += "   " + fmt.Sprintf("%04d-%02d-%02d", broken.BirthDate.Year, broken.BirthDate.Month, broken.BirthDate.Day)
			}
		case provider.PartGender:
			if broken.Gender != "" {
				text += "   " + string(broken.Gender)
			}
		case provider.PartCheckDigit:
			digitsShown = true
			text += shouldBe(broken.CheckDigits)
		}
		rows = append(rows, [2]string{words.Part(i18n.English, part), text})
	}
	if !digitsShown && len(broken.CheckDigits.At) > 0 {
		label := i18n.English.T(i18n.InspectPartCheckDigit)
		if len(broken.CheckDigits.At) > 1 {
			label = i18n.English.T(i18n.InspectPartCheckDigits)
		}
		rows = append(rows, [2]string{label, broken.CheckDigits.Written + shouldBe(broken.CheckDigits)})
	}
	width := 0
	for _, row := range rows {
		width = max(width, len(row[0]))
	}
	lines := make([]string, 0, len(rows)+1)
	for _, row := range rows {
		lines = append(lines, fmt.Sprintf("  %-*s   %s", width, row[0], row[1]))
	}
	if broken.HarbourAsked {
		lines = append(lines, wrapped(i18n.English.T(words.Harbour(broken.Harbour))))
	}
	return lines
}

// shouldBe says what check digits the rest of a value calls for, where they
// are not the ones written.
func shouldBe(digits inspect.CheckDigits) string {
	if digits.Correct == "" || digits.Correct == digits.Written {
		return ""
	}
	return inspectShouldBe + digits.Correct
}

// sayInspected writes the count, the kind of the list and the limit of the
// answer on the log channel.
func sayInspected(out *streams, result inspect.Result) {
	sum := result.Summary()
	if sum.Total > 1 {
		out.note(inspectSummary(sum))
	}
	if result.ListKind != "" && readByList(result) {
		out.note(fmt.Sprintf(inspectListKind, result.ListKind))
	}
	if sum.Ambiguous > 0 {
		out.note(inspectNameTheKind)
	}
	out.note(i18n.English.T(i18n.InspectBoundary))
}

// readByList says whether any value took the kind of the list, which is when
// naming that kind tells somebody something.
func readByList(result inspect.Result) bool {
	for _, answer := range result.Answers {
		if answer.Basis == inspect.ByList {
			return true
		}
	}
	return false
}

// inspectSummary is the count of a result: how many values, how many of each
// answer, leaving out the answers nobody got.
func inspectSummary(sum inspect.Summary) string {
	said := []string{fmt.Sprintf("%d valid", sum.Valid)}
	invalid := fmt.Sprintf("%d invalid", sum.Invalid)
	if sum.CheckDigitOnly > 0 {
		invalid += fmt.Sprintf(" (%d with only the check digit wrong)", sum.CheckDigitOnly)
	}
	said = append(said, invalid)
	for _, other := range []struct {
		count int
		word  string
	}{
		{sum.Unchecked, "not checked"},
		{sum.Unrecognised, "unrecognised"},
		{sum.Ambiguous, "ambiguous"},
	} {
		if other.count > 0 {
			said = append(said, fmt.Sprintf("%d %s", other.count, other.word))
		}
	}
	return fmt.Sprintf("%d values: ", sum.Total) + strings.Join(said, ", ") + "."
}

// The words of this verb on the command line. The words about a value that the
// window says too come from the catalogue through inspect/words.
const (
	inspectNothingFits = "no kind this build checks has this form. Name one with --kind to hear what is wrong with it."
	inspectNameTheKind = "Some values read as several kinds that disagree. Name the kind with --kind to read every value one way."
	inspectApart       = "Most of the other values read as %s."
	inspectListKind    = "Values that did not settle their own kind were read as %s, the kind most of the values are."
	inspectShouldBe    = "   should be "
	// inspectNoKind stands in the second field of a value read as no kind, so
	// that the line keeps its four fields.
	inspectNoKind = "-"

	problemInspectNoValues        = "nothing to inspect"
	problemInspectNoValuesWhy     = "inspect answers about the values it is given, and it was given none"
	problemInspectNoValuesAllowed = "one or more values, or - alone to read them from standard input, one to a line"
	problemInspectNoValuesDo      = "qadg inspect 44051401458"

	problemInspectDashAmong    = "- stands among values"
	problemInspectDashAmongWhy = "- reads every value from standard input, so it cannot stand beside values given here"
	problemInspectDashAmongDo  = "give the values here, or - alone and the values on standard input"

	problemInspectUnknownKind = "no kind called "
	problemInspectNoScheme    = "nothing to check in a value of the kind "
	problemInspectKindWhy     = "--kind takes a kind whose values follow a rule a value can break, such as a check digit or a fixed form"
	problemInspectKindDo      = "leave --kind out to let each value say what it is"

	problemInspectInput   = "cannot read standard input"
	problemInspectInputDo = "check what is piped in, or give the values as arguments"

	problemInspectTooMuch    = "more than inspect reads in one go, which is "
	problemInspectTooMuchWhy = "the whole list is held and answered at once"
	problemInspectBecause    = ", because "
	problemInspectBytesUnit  = " MiB of text"
	problemInspectValuesUnit = " values"
	problemInspectTooMuchDo  = "split the list and inspect each part on its own"
)
