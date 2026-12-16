package inspect_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/inspect"
)

func TestALinePastedFromAListKeepsOnlyItsValue(t *testing.T) {
	pasted := "\xef\xbb\xbf```\r\n" +
		"1. 44051401458\r\n" +
		"2) 02070803628\n" +
		"- PL61 1090 1014 0000 0712 1981 2874\n" +
		"* 123-456-32-18\n" +
		"\xe2\x80\xa2 EUR\n" +
		"\t  \n" +
		"   123-45-6789   \n" +
		"-5\n" +
		"10.5\n" +
		"44051401458 - a man born in 1944\n" +
		"```\n"
	got, refused := inspect.Lines(pasted)
	if refused.Refused() {
		t.Fatalf("refused: %+v", refused)
	}
	want := []string{"44051401458", "02070803628", "PL61 1090 1014 0000 0712 1981 2874", "123-456-32-18",
		"EUR", "123-45-6789", "-5", "10.5", "44051401458 - a man born in 1944"}
	if !slices.Equal(got, want) {
		t.Errorf("lines\n%q\nwant\n%q", got, want)
	}
}

// The window numbers the lines of its field, so a value has to carry the line
// it stood on, counted past the lines Lines leaves out: a fence, an empty line,
// a line of spaces, and a line ended by a carriage return and a line feed,
// which is one line and not two.
func TestAValueKeepsTheLineItStoodOn(t *testing.T) {
	pasted := "\xef\xbb\xbf```\r\n" + "1. 44051401458\r\n" + "\n" + "\t  \n" + "EUR\n" + "```\n" + "-5"
	got, refused := inspect.List(pasted)
	if refused.Refused() {
		t.Fatalf("refused: %+v", refused)
	}
	want := []inspect.Listed{{Value: "44051401458", Line: 2}, {Value: "EUR", Line: 5}, {Value: "-5", Line: 7}}
	if !slices.Equal(got, want) {
		t.Errorf("listed\n%+v\nwant\n%+v", got, want)
	}
	values, _ := inspect.Lines(pasted)
	if len(values) != len(got) {
		t.Errorf("Lines gave %d values and List %d", len(values), len(got))
	}
}

func TestTextPastTheLimitIsRefusedRatherThanRead(t *testing.T) {
	_, refused := inspect.Lines(strings.Repeat("1", inspect.MaxBytes+1))
	if refused.Kind != inspect.TooLong || refused.Limit != inspect.MaxBytes {
		t.Errorf("text one byte past the limit: %+v", refused)
	}
	if got, refused := inspect.Lines("\n\n  \r\n"); refused.Refused() || len(got) != 0 {
		t.Errorf("empty lines gave %q, %+v", got, refused)
	}
}

func TestKindsIsEveryRefusalAndNothingElse(t *testing.T) {
	kinds := inspect.Kinds()
	if len(kinds) == 0 || slices.Contains(kinds, inspect.NotRefused) {
		t.Errorf("refusal kinds %v", kinds)
	}
	for i, kind := range kinds {
		if int(kind) != i+1 {
			t.Errorf("refusal kinds are not every number from one: %v", kinds)
		}
	}
}
