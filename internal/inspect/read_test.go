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
