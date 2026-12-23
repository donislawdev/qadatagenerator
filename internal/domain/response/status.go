package response

import (
	"slices"
	"strconv"

	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// Refusals are the HTTP statuses that say the data in a request was judged and
// found wrong: a malformed request, one too large, one of a type the
// application does not take, and one it understood and could not process.
//
// # Why this is a list and not every status from 400 to 499
//
// The others say something about the request rather than about the record in
// it. An application answering 401 to everything refused nobody's data, and
// counting it as a rejection passes every test there is (B-496). 409 is left
// out for the same reason: it says the record is already there, which is what
// a second run of the same dataset gets.
var refusals = []int{400, 413, 415, 422}

// Refusals is that list, for a surface or a set of requests that has to say
// which answers it counts.
func Refusals() []int { return slices.Clone(refusals) }

// RefusalsSaid is that list the way a sentence lists it, so that no surface
// spells the statuses out a second time.
func RefusalsSaid() string {
	said := make([]string, 0, len(refusals))
	for _, status := range refusals {
		said = append(said, strconv.Itoa(status))
	}
	return fault.Listed(said)
}

// VerdictOf is what an HTTP status says about the record that was sent.
func VerdictOf(status int) Verdict {
	switch {
	case status >= 200 && status < 300:
		return Accepted
	case slices.Contains(refusals, status):
		return Rejected
	}
	return Errored
}
