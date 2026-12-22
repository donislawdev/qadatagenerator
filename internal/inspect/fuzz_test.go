package inspect

import (
	"fmt"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
)

// answerFaults are the ways the answer to one value contradicts itself or the
// value it is about.
func answerFaults(value string, answer Answer) []string {
	var found []string
	if answer.Value != value {
		found = append(found, fmt.Sprintf("it is about %q", answer.Value))
	}
	for _, reading := range answer.Readings {
		if !reading.Verdict.Valid && reading.Verdict.Reason == "" {
			found = append(found, "it is refused as "+reading.Kind+" without a reason")
		}
	}
	broken, read := Break(answer)
	if read != (len(answer.Readings) == 1) {
		found = append(found, fmt.Sprintf("%d readings and a breakdown: %v", len(answer.Readings), read))
	}
	return append(found, breakdownFaults(value, broken)...)
}

// breakdownFaults are the ways a breakdown points outside its value or counts
// its check digits wrong. The window underlines these stretches, so one past
// the end is a crash there.
func breakdownFaults(value string, broken Breakdown) []string {
	var found []string
	from := 0
	for _, part := range broken.Parts {
		if part.Start < from || part.End <= part.Start || part.End > len(value) {
			found = append(found, fmt.Sprintf("a part runs from %d to %d of %d", part.Start, part.End, len(value)))
			break
		}
		from = part.End
	}
	digits := broken.CheckDigits
	for _, at := range digits.At {
		if at < 0 || at >= len(value) {
			found = append(found, fmt.Sprintf("a check digit stands at %d of %d", at, len(value)))
		}
	}
	if len(digits.Written) != len(digits.At) || digits.Correct != "" && len(digits.Correct) != len(digits.At) {
		found = append(found, fmt.Sprintf("%d check digits, %q written and %q correct",
			len(digits.At), digits.Written, digits.Correct))
	}
	return found
}

// The checks above, asked about answers made wrong by hand.
func TestTheCheckOfAnAnswerSeesEveryWayItCanBeWrong(t *testing.T) {
	const pesel = "44051401459"
	result, refused := Inspect(Request{Values: []string{pesel}})
	if refused.Refused() || len(result.Answers) != 1 {
		t.Fatalf("one value gave %d answers, refused %v", len(result.Answers), refused.Refused())
	}
	right := result.Answers[0]
	if found := answerFaults(pesel, right); len(found) != 0 {
		t.Fatalf("a right answer is called wrong: %v", found)
	}
	if len(answerFaults("44051401458", right)) == 0 {
		t.Error("an answer about another value was not noticed")
	}
	silent := right
	silent.Readings = []Reading{{Kind: right.Readings[0].Kind}}
	if len(answerFaults(pesel, silent)) == 0 {
		t.Error("a refusal without a reason was not noticed")
	}
	unknown := right
	unknown.Readings = []Reading{{Kind: "nobody's kind", Verdict: right.Readings[0].Verdict}}
	if len(answerFaults(pesel, unknown)) == 0 {
		t.Error("a reading that cannot be broken down was not noticed")
	}
	for why, broken := range map[string]Breakdown{
		"a part past the end":            {Parts: []provider.Part{{Start: 0, End: 12}}},
		"a part of nothing":              {Parts: []provider.Part{{Start: 3, End: 3}}},
		"two parts on one stretch":       {Parts: []provider.Part{{Start: 0, End: 6}, {Start: 5, End: 11}}},
		"a check digit past the end":     {CheckDigits: CheckDigits{At: []int{11}, Written: "9", Correct: "9"}},
		"more written than there are":    {CheckDigits: CheckDigits{At: []int{10}, Written: "99", Correct: "9"}},
		"another number of right digits": {CheckDigits: CheckDigits{At: []int{10}, Written: "9", Correct: "99"}},
	} {
		if len(breakdownFaults(pesel, broken)) == 0 {
			t.Errorf("%s was not noticed", why)
		}
	}
}

// 🔴 Whatever somebody pastes, every value on it gets one answer that holds
// together, read as each kind in turn and with no kind named.
func FuzzEveryPastedValueGetsAnAnswerThatHoldsTogether(f *testing.F) {
	for _, text := range []string{
		"4111111111111111\n378282246310005", "PL61109010140000071219812874", "PL61 1090 1014 0000 0712 1981 2874",
		"44051401359\r\n1. 44051401358\n- 123-45-6789", "1HGCM82633A004352", "0000127206", "\xef\xbb\xbf5260250274",
		"```\nABA300000\n```", "DEUTDEFF500", "12/29", "", "\n\n", "\xff\xfe4\x001\x00", "\x00", "\xd9\xa1\xd9\xa2\xd9\xa3",
		"978-3-16-148410-0", "\xe2\x80\xa2 123",
	} {
		f.Add(text)
	}
	kinds := append([]string{""}, Checkable()...)
	f.Fuzz(func(t *testing.T, text string) {
		lines, refused := Lines(text)
		if refused.Refused() {
			return
		}
		for _, line := range lines {
			if line == "" || strings.Contains(line, "\n") {
				t.Errorf("%q gave the value %q", text, line)
			}
		}
		for _, kind := range kinds {
			for _, found := range listFaults(lines, kind) {
				t.Errorf("read as %q, %s", kind, found)
			}
		}
	})
}

// listFaults are the ways a list of values read as one kind is answered wrong:
// not once for each value, or with an answer that contradicts itself.
func listFaults(lines []string, kind string) []string {
	result, refused := Inspect(Request{Values: lines, Kind: kind})
	if refused.Refused() != (len(lines) == 0) || len(result.Answers) != len(lines) && !refused.Refused() {
		return []string{fmt.Sprintf("%d values gave %d answers, refused %v",
			len(lines), len(result.Answers), refused.Refused())}
	}
	var found []string
	for at, answer := range result.Answers {
		for _, fault := range answerFaults(lines[at], answer) {
			found = append(found, fmt.Sprintf("%q: %s", lines[at], fault))
		}
	}
	return found
}
