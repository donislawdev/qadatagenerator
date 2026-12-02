package pick

import (
	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
)

// Waiting is what the window says while the chooser of the system is open in
// a window of its own, and the one answer it offers: stop choosing, which
// closes that chooser and changes nothing here.
//
// # Why the window says anything
//
// The chooser of a Linux desktop is another program's window. It does not hold
// this one still, and on some desktops it is not even kept in front of it, so
// without a word here a person could press a button again, see nothing happen,
// and not know the chooser is waiting behind. Until it answers, the window is
// covered by this question, as it is by every other question it asks, and the
// way out is one press away when the chooser cannot be found.
//
// It is also what a person sees in the moment before the chooser appears,
// which on a desktop that starts its portal only when asked takes a while.
func Waiting(text i18n.Catalogue, stop func()) *parts.Question {
	return parts.NewQuestion(text.T(i18n.PickWaiting), parts.Reply{Words: text.T(i18n.PickStop), Do: stop})
}
