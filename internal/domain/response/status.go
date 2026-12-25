package response

import (
	"slices"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// The statuses read as an answer about the record when nobody says otherwise.
//
// UsualRefusals say the data in a request was judged and found wrong: a
// malformed request, one too large, one of a type the application does not take,
// and one it understood and could not process.
//
// # Why that is a list and not every status from 400 to 499
//
// The others say something about the request rather than about the record in
// it. An application answering 401 to everything refused nobody's data, and
// counting it as a rejection passes every test there is (B-496). 409 is left
// out for the same reason: it says the record is already there, which is what
// a second run of the same dataset gets.
const (
	UsualAcceptances = "2xx"
	UsualRefusals    = "400,413,415,422"
)

// Statuses is a set of HTTP statuses, kept as it was written.
type Statuses struct {
	written string
	spans   []StatusSpan
}

// StatusSpan is one status, or one class of them, both ends included.
type StatusSpan struct{ From, To int }

// StatusesOf reads statuses written as codes and classes with commas between
// them, such as 400,422 or 2xx. When it cannot, it answers with the word it
// stopped at, which is empty when there was no word at all.
//
// A class is written in small letters only. The same words go into a file people
// keep in a repository, and there one spelling is easier to search for than two.
func StatusesOf(written string) (statuses Statuses, wrong string, ok bool) {
	statuses.written = written
	for _, word := range strings.Split(written, ",") {
		word = strings.TrimSpace(word)
		span, read := spanOf(word)
		if !read {
			return Statuses{}, word, false
		}
		statuses.spans = append(statuses.spans, span)
	}
	return statuses, "", true
}

func spanOf(word string) (StatusSpan, bool) {
	if len(word) != 3 || word[0] < '1' || word[0] > '5' {
		return StatusSpan{}, false
	}
	if word[1:] == "xx" {
		from := int(word[0]-'0') * 100
		return StatusSpan{From: from, To: from + 99}, true
	}
	status, err := strconv.Atoi(word)
	return StatusSpan{From: status, To: status}, err == nil
}

// String is the statuses as they were written.
func (s Statuses) String() string { return s.written }

// Spans is the statuses in the order they were written.
func (s Statuses) Spans() []StatusSpan { return slices.Clone(s.spans) }

// Holds reports whether a status is one of them.
func (s Statuses) Holds(status int) bool {
	return slices.ContainsFunc(s.spans, func(span StatusSpan) bool {
		return status >= span.From && status <= span.To
	})
}

// Said is the statuses the way a sentence lists them, so that no surface spells
// them out a second time.
func (s Statuses) Said() string {
	said := make([]string, 0, len(s.spans))
	for _, span := range s.spans {
		if span.From == span.To {
			said = append(said, strconv.Itoa(span.From))
			continue
		}
		said = append(said, strconv.Itoa(span.From)+" to "+strconv.Itoa(span.To))
	}
	return fault.Listed(said)
}

// Reading is what the statuses of one application mean.
type Reading struct {
	// Accept are the statuses that say the record was taken, and Reject the
	// ones that say it was judged and refused. Every other one says nothing
	// about the record.
	Accept, Reject Statuses
}

// UsualReading is what statuses mean when nobody says otherwise.
func UsualReading() Reading {
	accept, _, _ := StatusesOf(UsualAcceptances)
	reject, _, _ := StatusesOf(UsualRefusals)
	return Reading{Accept: accept, Reject: reject}
}

// VerdictOf is what an HTTP status says about the record that was sent.
func (r Reading) VerdictOf(status int) Verdict {
	switch {
	case r.Accept.Holds(status):
		return Accepted
	case r.Reject.Holds(status):
		return Rejected
	}
	return Errored
}

// Both is a status that would mean taken and refused at once, or nought. A
// reading with one says nothing, because such an answer agrees with any
// manifest.
func (r Reading) Both() int {
	for _, reject := range r.Reject.spans {
		for _, accept := range r.Accept.spans {
			if low := max(accept.From, reject.From); low <= min(accept.To, reject.To) {
				return low
			}
		}
	}
	return 0
}
