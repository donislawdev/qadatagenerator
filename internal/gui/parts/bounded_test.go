package parts_test

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
)

// A field that takes anything takes a file, and that is how the owner found
// this on 2026-09-09: thirty seven digits went into a field asking how many
// values to produce. Typed, the field stops at the length it was given.
func TestABoundedFieldStopsAtTheLengthItWasGiven(t *testing.T) {
	field := widget.NewEntry()
	parts.Bounded(field, 5, parts.Digits, nil)

	test.Type(field, "1234567890")

	if field.Text != "12345" {
		t.Errorf("a field bounded at five characters holds %q, want %q", field.Text, "12345")
	}
}

// The characters that could never be part of the answer never appear as they
// are typed, which says what is taken sooner than any sentence could.
func TestABoundedFieldKeepsOnlyTheCharactersItTakes(t *testing.T) {
	field := widget.NewEntry()
	told := 0
	parts.Bounded(field, 0, parts.Digits, func(parts.PasteRefusal) { told++ })

	test.Type(field, "1a2-3 4")

	if field.Text != "1234" {
		t.Errorf("a field taking digits holds %q, want %q", field.Text, "1234")
	}
	if told != 0 {
		t.Errorf("typing one character at a time told the screen %d time(s) that a paste was left out", told)
	}
}

// 🔴 A paste is taken whole or not at all (UX-GUI-007). Kept to the characters
// the field takes, 10.5 became 105 and 1e3 became 13: a different number made
// by the field, with nothing on screen saying so.
//
// SetText stands in for the paste here, because the field cannot tell the two
// apart and should not: both put more than one character in at once. The test
// after this one goes through the real paste.
func TestAPasteIsTakenWholeOrNotAtAll(t *testing.T) {
	for _, paste := range []struct {
		name, held, typed, want string
		why                     parts.PasteRefusal
	}{
		{"a number with spaces around it", "", " 500\t", "500", parts.PasteTaken},
		{"a decimal point", "7", "10.5", "7", parts.PasteForeign},
		{"an exponent", "7", " 1e3 ", "7", parts.PasteForeign},
		{"a space inside the number", "7", "1 000", "7", parts.PasteForeign},
		{"more digits than the field holds", "7", "1234567", "7", parts.PasteTooLong},
		{"digits put into the middle", "12", "1342", "1342", parts.PasteTaken},
		{"a letter put into the middle", "12", "1x92", "12", parts.PasteForeign},
		{"digits over a selection", "123", "1993", "1993", parts.PasteTaken},
	} {
		t.Run(paste.name, func(t *testing.T) {
			field := widget.NewEntry()
			field.SetText(paste.held)
			told := parts.PasteTaken
			parts.Bounded(field, 5, parts.Digits, func(why parts.PasteRefusal) { told = why })

			field.SetText(paste.typed)

			if field.Text != paste.want {
				t.Errorf("after %q the field holds %q, want %q", paste.typed, field.Text, paste.want)
			}
			if told != paste.why {
				t.Errorf("after %q the screen was told %d, want %d", paste.typed, told, paste.why)
			}
		})
	}
}

// The same rule through the way a person really pastes: the shortcut the
// keyboard and the menu of the field both send. A field that judged SetText
// and not this would pass the test above and still cut 10.5 to 105.
func TestARealPasteIsJudgedTheSameWay(t *testing.T) {
	field := widget.NewEntry()
	field.SetText("7")
	told := parts.PasteTaken
	parts.Bounded(field, 5, parts.Digits, func(why parts.PasteRefusal) { told = why })

	field.TypedShortcut(&fyne.ShortcutPaste{Clipboard: &heldText{text: "10.5"}})

	if field.Text != "7" || told != parts.PasteForeign {
		t.Errorf("pasting 10.5 left %q and told %d, want %q and %d", field.Text, told, "7", parts.PasteForeign)
	}

	field.TypedShortcut(&fyne.ShortcutPaste{Clipboard: &heldText{text: "5"}})
	if field.Text != "75" {
		t.Errorf("pasting one digit left %q, want %q", field.Text, "75")
	}
}

// 🔴 The guard that would have caught the loop rather than the value.
//
// SetText inside OnChanged calls OnChanged again, and both a refused paste and a
// character dropped as it is typed write the field back. Without the guard in
// Bounded this is not a wrong value but a window that stops answering, on the
// thread that draws - and a test asserting only the text would pass right up
// until the moment it hangs forever.
func TestABoundedFieldSettlesInsteadOfCallingItselfForever(t *testing.T) {
	field := widget.NewEntry()
	calls := 0
	field.OnChanged = func(string) { calls++ }
	parts.Bounded(field, 3, parts.Digits, nil)

	field.SetText("123456789")
	test.Type(field, "12a")

	if field.Text != "12" {
		t.Fatalf("the field holds %q, want %q", field.Text, "12")
	}
	// One call for the refused paste written back, one for each of the two
	// digits. More than a handful means each correction provokes another round.
	if calls > 4 {
		t.Errorf("the callback ran %d times for three writes, so the correction is feeding itself", calls)
	}
}

// Text already inside the bounds reaches whatever the screen wired up first,
// because Bounded narrows a field rather than taking it over.
func TestABoundedFieldStillTellsTheScreenWhatWasTyped(t *testing.T) {
	field := widget.NewEntry()
	heard := ""
	field.OnChanged = func(typed string) { heard = typed }
	parts.Bounded(field, 10, parts.Digits, nil)

	field.SetText("42")

	if heard != "42" {
		t.Errorf("the screen heard %q, want %q", heard, "42")
	}
}

// 🔴 Counted in runes, not bytes.
//
// A seed is pasted out of somebody's log and may carry anything. A limit
// counted in bytes cuts a multi byte character in half, and half a character is
// not text: the field would then hold something that cannot be read back or
// typed again, which is the one thing a seed has to survive.
func TestABoundedFieldCountsCharactersRatherThanBytes(t *testing.T) {
	field := widget.NewEntry()
	parts.Bounded(field, 4, nil, nil)

	test.Type(field, "łódka")

	if field.Text != "łódk" {
		t.Errorf("a field bounded at four characters holds %q, want %q", field.Text, "łódk")
	}
	if strings.ContainsRune(field.Text, '�') {
		t.Error("the field holds a replacement character, so a character was cut in half")
	}

	// Four characters of eight bytes are a paste the field holds.
	field.SetText("")
	field.SetText("żółw")
	if field.Text != "żółw" {
		t.Errorf("a paste of four characters in a field of four holds %q, want %q", field.Text, "żółw")
	}
}

// A minus sign is not a digit here, and the reason is written beside Digits:
// the mode still refuses a count below one, in words, on both surfaces.
func TestTheDigitRuleTakesNoSign(t *testing.T) {
	for _, letter := range []rune{'-', '+', '.', ',', ' '} {
		if parts.Digits(letter) {
			t.Errorf("the digit rule takes %q, and a count is written in digits alone", letter)
		}
	}
	for letter := '0'; letter <= '9'; letter++ {
		if !parts.Digits(letter) {
			t.Errorf("the digit rule refuses %q", letter)
		}
	}
}

// A date is written YYYY-MM-DD, so the field takes what that shape is made of
// and nothing else. Whether the digits form a date is still the mode's answer.
func TestTheDateRuleTakesDigitsAndDashesOnly(t *testing.T) {
	if !parts.DigitsAndDashes('-') || !parts.DigitsAndDashes('7') {
		t.Error("the date rule refuses a character the shape YYYY-MM-DD is made of")
	}
	for _, letter := range []rune{'/', 'a', ' ', ':'} {
		if parts.DigitsAndDashes(letter) {
			t.Errorf("the date rule takes %q, which the shape YYYY-MM-DD does not contain", letter)
		}
	}
}

// heldText is a clipboard holding one text, for a paste without a desktop.
type heldText struct{ text string }

func (h *heldText) Content() string           { return h.text }
func (h *heldText) SetContent(content string) { h.text = content }
