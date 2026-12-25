package manifest

import "github.com/donislawdev/qadatagenerator/internal/domain/catalog"

// Outlook is how an application should answer everything it is sent at once,
// worked out from the damage in it.
//
// # Why one answer has to stand for several entries
//
// An application answers what it was sent and not the values in it. A record
// holding a name it should take beside a number it should refuse is refused, and
// rightly. The same goes for a request carrying an order with its lines inside:
// one damaged line has the whole request refused.
//
// # Why the rule is here
//
// The comparison after a run and the requests that check their own answers both
// need it. Written in each of them, one could call an answer right that the
// other calls wrong, about the same record on the same day.
type Outlook struct {
	damaged bool
	// rejects says something in it is expected to be refused, and hardReject
	// that this holds whatever the rules of the application are. hardAccept is
	// the same for what is expected to be taken.
	rejects, hardReject, hardAccept bool
}

// With is the outlook once this entry is counted in. Damage that never happened
// changes nothing.
func (o Outlook) With(defect Defect) Outlook {
	if !defect.Applied {
		return o
	}
	o.damaged = true
	hard := defect.Confidence == catalog.Hard
	if defect.Expectation == catalog.Rejection {
		o.rejects, o.hardReject = true, o.hardReject || hard
		return o
	}
	o.hardAccept = o.hardAccept || hard
	return o
}

// And is the outlook of two things sent together.
func (o Outlook) And(other Outlook) Outlook {
	return Outlook{
		damaged: o.damaged || other.damaged, rejects: o.rejects || other.rejects,
		hardReject: o.hardReject || other.hardReject, hardAccept: o.hardAccept || other.hardAccept,
	}
}

// Damaged reports whether anything was done to it.
func (o Outlook) Damaged() bool { return o.damaged }

// Rejects reports whether it should be refused. One damage that calls for that
// is enough, whatever the others expect.
func (o Outlook) Rejects() bool { return o.rejects }

// Certain reports whether another answer than the expected one is a fault
// whatever the rules of the application are.
//
// Something nothing was done to is certain to be taken here. The manifest
// promises nothing about it, but an application that refuses a good record makes
// every refusal beside it worthless, and that is what an expired token looks
// like.
func (o Outlook) Certain() bool {
	switch {
	case !o.damaged:
		return true
	case o.rejects:
		return o.hardReject
	}
	return o.hardAccept
}
