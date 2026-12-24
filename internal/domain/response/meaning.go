package response

import "slices"

// Meaning is what the HTTP statuses of a span say about a request, when they say
// something about the request rather than about the record in it.
type Meaning struct {
	StatusSpan
	// Said is a sentence or two without the full stop at the end, with what to do
	// about it last.
	Said string
}

const notLetIn = "The application did not let the request in, so it never judged the data. Check the token"

// meanings is read from the top, so a status stands above the class it is in.
//
// One table for the report of a comparison and for the requests that check their
// own answers, so that a person sees one explanation of a 401 whichever of them
// they read.
var meanings = []Meaning{
	{StatusSpan{300, 399}, "The application sent the request somewhere else, often to a page for signing in"},
	{StatusSpan{401, 401}, notLetIn},
	{StatusSpan{403, 403}, notLetIn},
	{StatusSpan{404, 404}, "There is nothing at that address, so nothing judged the data. Check the address"},
	{StatusSpan{405, 405}, "The address does not take this kind of request. Check the address and the method"},
	{StatusSpan{409, 409}, "This usually means the record is already there. The same seed gives the same values, so " +
		"clear what the last run left or generate with another seed"},
	{StatusSpan{429, 429}, "The application asked for fewer requests. Send them more slowly"},
	{StatusSpan{500, 599}, "The application failed instead of taking or rejecting what it was sent"},
}

// Meanings is what statuses say about a request, the first one that holds a
// status being the one that explains it.
func Meanings() []Meaning { return slices.Clone(meanings) }

// MeaningOf explains a status, and says nothing about one that has no
// explanation of its own.
func MeaningOf(status int) string {
	for _, meaning := range meanings {
		if status >= meaning.From && status <= meaning.To {
			return meaning.Said
		}
	}
	return ""
}
