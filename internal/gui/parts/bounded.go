package parts

import (
	"strings"

	"fyne.io/fyne/v2/widget"
)

// Bounded keeps a field inside what this product will accept, as somebody
// types or pastes into it.
//
// # Why the field refuses rather than the screen
//
// A screen refusing afterwards is the older answer and it is still there: the
// mode says whether a request is carried out, and it says so in four parts.
// What it cannot do is stop a person believing, for the seconds before they
// press the button, that what they typed is a thing this tool takes.
//
// 🔴 The owner found the gap by typing into the real window on 2026-09-09: a
// number of thirty seven digits went into how many, the screen answered "How
// many is a whole number, such as 10", and the line at the foot offered
// qadg quick --count 1000000000000000000000000000000000000 to copy. Three
// things were wrong at once and only one of them was the refusal: the sentence
// named the wrong fault, because the text IS a whole number and what it is not
// is a number this machine can hold, and the command bridge offered a line the
// screen had just refused to carry out.
//
// A field that will not take the thirty seventh digit answers all three, and it
// answers them before anybody has pressed anything. Since 2026-12-07 a pasted
// number of thirty seven digits is left out whole and the screen says why,
// rather than cut to the digits the field holds (below).
//
// # What this is NOT
//
// It is not validation and it does not replace any refusal. Every rule the mode
// holds - at least one value, no more than the screen draws, a date this
// product reads - stays where it is, because a limit on what can be TYPED says
// nothing about a request arriving from the command line. This narrows one
// surface's field to what that surface can carry, which is the smallest claim
// that closes the gap the owner found.
//
// # Why a key is silent and a paste is not
//
// A character that never appears is its own message, and it arrives at the
// moment the key is pressed rather than a sentence later. Nothing was refused,
// because nothing was asked for.
//
// 🔴 A paste is the other case, found by the audit of 2026-11-25 (UX-GUI-007).
// The field kept the characters it takes and dropped the rest, so 10.5 pasted
// into how many became 105 and 1e3 became 13: a different number, made by the
// field, with nothing on screen saying so. More than one character arriving at
// once is therefore taken whole or not at all. The spaces around it are taken
// off first, because a value copied out of a table or a log brings them and a
// person cannot see them. Anything else the field does not take, or a text
// longer than the field holds, leaves the field as it was and tells the
// screen why through refused, which may be nil.
func Bounded(entry *widget.Entry, longest int, takes func(rune) bool, refused func(PasteRefusal)) {
	previous := entry.OnChanged
	held := bound(entry.Text, longest, takes)
	entry.OnChanged = func(typed string) {
		whole, why := pasted(held, typed, longest, takes)
		if why != PasteTaken {
			entry.SetText(held)
			if refused != nil {
				refused(why)
			}
			return
		}
		if whole != typed {
			entry.SetText(whole)
			return
		}
		kept := bound(typed, longest, takes)
		if kept != typed {
			// 🔴 Guarded, because SetText calls OnChanged again and an
			// ungurded write here is an endless loop on the thread that draws
			// - which is to say a frozen window rather than a wrong value.
			entry.SetText(kept)
			return
		}
		held = kept
		if previous != nil {
			previous(typed)
		}
	}
}

// PasteRefusal is why a bounded field left out what was pasted into it.
type PasteRefusal int

const (
	// PasteTaken is no refusal: the text was typed, or the paste fitted.
	PasteTaken PasteRefusal = iota
	// PasteForeign held a character the field does not take.
	PasteForeign
	// PasteTooLong would have made the field longer than it holds.
	PasteTooLong
)

// pasted judges a change of the field's text from held to typed. A change that
// put in one character is a key and is taken as it is, to be bounded as typed.
// A change that put in more is a paste: it comes back with the spaces around
// the pasted part taken off, or with the reason it is left out.
//
// The pasted part is what lies between the longest start and the longest end
// the two texts share, which is exactly the text that arrived, wherever the
// caret stood and whatever was selected when it did.
func pasted(held, typed string, longest int, takes func(rune) bool) (string, PasteRefusal) {
	before, after := []rune(held), []rune(typed)
	start := 0
	for start < len(before) && start < len(after) && before[start] == after[start] {
		start++
	}
	end := 0
	for end < len(before)-start && end < len(after)-start &&
		before[len(before)-1-end] == after[len(after)-1-end] {
		end++
	}
	arrived := after[start : len(after)-end]
	if len(arrived) <= 1 {
		return typed, PasteTaken
	}
	clean := []rune(strings.TrimSpace(string(arrived)))
	for _, letter := range clean {
		if takes != nil && !takes(letter) {
			return held, PasteForeign
		}
	}
	whole := string(after[:start]) + string(clean) + string(after[len(after)-end:])
	if longest > 0 && len([]rune(whole)) > longest {
		return held, PasteTooLong
	}
	return whole, PasteTaken
}

// bound is what survives of the text, and it is separate so that a test can ask
// it directly rather than through a widget.
func bound(text string, longest int, takes func(rune) bool) string {
	var kept strings.Builder
	for _, letter := range text {
		if takes != nil && !takes(letter) {
			continue
		}
		// Counted in RUNES rather than in bytes, because a person pasting a
		// seed out of somebody else's log may bring anything with them, and a
		// limit counted in bytes would cut a character in half and leave the
		// field holding something no longer readable as text.
		if longest > 0 && len([]rune(kept.String())) >= longest {
			break
		}
		kept.WriteRune(letter)
	}
	return kept.String()
}

// Digits is the rule for a field holding a count: nothing but the ten digits.
//
// 🔴 A minus sign is NOT among them, and that is a decision rather than an
// omission. A count below one is refused by the mode, on both surfaces, with a
// sentence saying what would have been taken instead - so a person who types
// -5 on the command line is told why. Here the character simply never appears,
// which says the same thing sooner. The two answers agree because the mode
// still holds the rule, and what differs is only how early this surface stops.
func Digits(letter rune) bool { return letter >= '0' && letter <= '9' }

// DigitsAndDashes is the rule for a field holding a date written YYYY-MM-DD.
//
// The shape itself is the mode's DateShape and is refused there, so this takes
// the characters that shape is made of and nothing else. A person typing a
// month name gets no characters rather than a refusal three fields later.
func DigitsAndDashes(letter rune) bool { return Digits(letter) || letter == '-' }
