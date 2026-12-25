package response_test

import (
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/response"
)

// An answer that says nothing about the record is explained, with what to do
// about it, and one that is a verdict on the record is not explained away.
func TestAnAnswerThatIsNoVerdictIsExplained(t *testing.T) {
	for status, says := range map[int]string{
		302: "signing in", 401: "token", 403: "token", 404: "address", 405: "method", 409: "already there",
		429: "more slowly", 500: "failed", 503: "failed",
		200: "", 201: "", 400: "", 413: "", 415: "", 422: "", 418: "", 100: "",
	} {
		said := response.MeaningOf(status)
		if (said == "") != (says == "") || !strings.Contains(said, says) {
			t.Errorf("%d is explained with %q, want %q in it", status, said, says)
		}
		if strings.HasSuffix(said, ".") {
			t.Errorf("%d is explained with a full stop, and whoever says it adds one: %q", status, said)
		}
	}
	for _, status := range []int{200, 400, 413, 415, 422} {
		if response.UsualReading().VerdictOf(status) == response.Errored {
			t.Errorf("%d is a verdict by the usual reading and came back as none", status)
		}
	}
}

// The requests carry the whole table and read it from the top, so read that way
// it has to give what a comparison says.
func TestTheTableOfExplanationsSaysWhatOneAnswerIsTold(t *testing.T) {
	for status := 100; status < 600; status++ {
		first := ""
		for _, meaning := range response.Meanings() {
			if status >= meaning.From && status <= meaning.To {
				first = meaning.Said
				break
			}
		}
		if said := response.MeaningOf(status); said != first {
			t.Errorf("%d is %q in the table and %q when asked about", status, first, said)
		}
	}
}
