package verify

import (
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
)

// How the rows were sent, as far as it decides what an answer says about one of
// them.
//
// # Why an answer can be about more than its row
//
// An application answers a request. An order sent with its lines inside is
// refused because of one damaged line, and that answer stands beside the order
// and beside every line. Read row by row it would say that good records were
// refused, which is the one thing that fails a run whatever the manifest holds.

// expected is what the application should have done with every record that
// carries damage, or was sent in one request with a record that does.
type expected struct {
	// own is the outlook of a record by itself, and sent of everything that got
	// the same answer.
	own, sent map[response.Place]manifest.Outlook
}

func (r *Report) expectedOf(promised manifest.Manifest) expected {
	own := map[response.Place]manifest.Outlook{}
	for _, defect := range promised.Defects() {
		if defect.Applied {
			at := r.tables.key(defect.Location.Entity, defect.Location.Row)
			own[at] = own[at].With(defect)
		}
	}
	requests := map[string]manifest.Outlook{}
	for at, answer := range r.answers {
		if answer.Request != "" {
			requests[answer.Request] = requests[answer.Request].And(own[at])
		}
	}
	sent := make(map[response.Place]manifest.Outlook, len(own))
	for at, outlook := range own {
		sent[at] = outlook
	}
	for at, answer := range r.answers {
		if whole := requests[answer.Request]; whole.Damaged() {
			sent[at] = whole
		}
	}
	return expected{own: own, sent: sent}
}

// overruled is why an entry that expects the record to be taken has no answer
// of its own when the record was refused, and empty when it has one.
//
// Measured on 2026-12-23 before the first of the two: a perfect application over
// records with two kinds of damage ended with the expectation code, 55 errors
// and 1081 warnings, every one of them about such a record (B-497).
func (e expected) overruled(at response.Place) string {
	switch {
	case e.own[at].Rejects():
		return "the record was rejected and other damage in it calls for that, so whether this value " +
			"alone would have been taken is not known. One damage in a record settles it"
	case e.sent[at].Rejects():
		return "the record was rejected and damage in another record of the same request calls for that, " +
			"so whether this value alone would have been taken is not known. One damage in a request " +
			"settles it"
	}
	return ""
}

// unproved is why a refusal that agrees with the manifest shows nothing, and
// empty when there is no reason to doubt it.
//
// The same record without its damage is the one thing that tells an application
// refusing the damage from an application refusing the record. Refused as well,
// it shows that the damage was not the reason.
func (r *Report) unproved(at response.Place) string {
	original, sent := r.originals[at]
	if !sent {
		return ""
	}
	const doubt = "the record was rejected, and that does not show the damage was noticed: the same record " +
		"sent without the damage "
	switch original.Verdict {
	case response.Rejected:
		return doubt + "was rejected as well" + answersSaid([]response.Row{original})
	case response.Errored:
		return doubt + Unjudged(original.Code)
	case response.Accepted:
	}
	return ""
}

// inRequestsAlone is what is said about an entry whose damage no file holds, when
// the answer does not say it is about a request. The application may have read
// the file, and there the record is whole.
const inRequestsAlone = "this damage is only in the request made for the row, and the response record does " +
	"not say which request the row was sent in. An application that read the file got this row whole. Give " +
	"every row the request it was sent in, to settle it"

// unknownRoad reports whether an entry is about damage the answer may never have
// met.
func unknownRoad(defect manifest.Defect, answer response.Row) bool {
	return defect.OnlyIn != "" && answer.Request == "" && answer.Verdict != response.Errored
}

// agreedRefusal reports whether an entry waited for a refusal and got it.
func agreedRefusal(defect manifest.Defect, answer response.Row) bool {
	return defect.Expectation == catalog.Rejection && answer.Verdict == response.Rejected
}
