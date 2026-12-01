package manifestview

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
)

// 🔴 The part of a value that damage changed is the part marked, counted the
// way a reader counts (DEC-350, UX-GUI-023).
//
// The audit read "was 44051401359 now 44051401358" and had to compare eleven
// digits by eye. Each case names what is marked on each side. A code point
// written out is marked whole rather than by its last digit, and a changed
// accent marks the letter it sits on rather than a mark drawn on nothing.
func TestThePartOfAValueThatChangedIsMarked(t *testing.T) {
	for _, tc := range []struct {
		name, before, after, wantBefore, wantAfter string
	}{
		{"one digit", "44051401359", "44051401358", "9", "8"},
		{"inserted", "abc", "abXc", "", "X"},
		{"removed", "abc", "ac", "b", ""},
		{"unchanged", "same", "same", "", ""},
		{"emptied", "x", "", "x", ""},
		{"a repeat is marked where it ends", "aa", "aaa", "", "a"},
		{"a code point written out", "a<U+200B>b", "a<U+200C>b", "<U+200B>", "<U+200C>"},
		{"a letter with its accent", "aéb", "aèb", "é", "è"},
		{"text that only looks like the notation", "<U+12>", "<U+13>", "2", "3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inBefore, inAfter := changedMiddle(tc.before, tc.after)
			if got := tc.before[inBefore.From:inBefore.To]; got != tc.wantBefore {
				t.Errorf("marked before: %q, want %q", got, tc.wantBefore)
			}
			if got := tc.after[inAfter.From:inAfter.To]; got != tc.wantAfter {
				t.Errorf("marked after: %q, want %q", got, tc.wantAfter)
			}
		})
	}
}

// The marks reach the card: the line carrying both halves marks the changed
// digit of each, and the card draws exactly those with weight and an
// underline. A value without its other half marks nothing.
func TestTheCardDrawsTheChangedPartWithWeightAndAnUnderline(t *testing.T) {
	values := screenOf(t, nil, applied("d1", 1, catalog.Rejection, catalog.Hard)).Rows[0].Values
	var marked []string
	for _, mark := range values.Marked {
		marked = append(marked, values.Text[mark.From:mark.To])
	}
	if len(marked) != 2 || marked[0] != "9" || marked[1] != "8" {
		t.Fatalf("the line %q marks %q, want the last digit of each value", values.Text, marked)
	}

	drawn, ok := markedParagraph(values).(*fyne.Container)
	if !ok || len(drawn.Objects) != 1 {
		t.Fatalf("the marked line is drawn as %T", drawn)
	}
	text, ok := drawn.Objects[0].(*widget.RichText)
	if !ok {
		t.Fatalf("the marked line holds %T rather than rich text", drawn.Objects[0])
	}
	var heavy, all string
	for _, segment := range text.Segments {
		piece, isText := segment.(*widget.TextSegment)
		if !isText {
			t.Fatalf("a piece of the marked line is %T", segment)
		}
		all += piece.Text
		if piece.Style.TextStyle.Bold && piece.Style.TextStyle.Underline {
			heavy += piece.Text
		}
	}
	if heavy != "98" || all != values.Text {
		t.Errorf("drawn with weight: %q of %q, want \"98\" of %q", heavy, all, values.Text)
	}

	alone := applied("d2", 1, catalog.Rejection, catalog.Hard)
	alone.HasValueAfter = false
	if got := screenOf(t, nil, alone).Rows[0].Values; len(got.Marked) != 0 {
		t.Errorf("a value without its other half marks %v in %q", got.Marked, got.Text)
	}
}
