package manifestview

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// Mark is a stretch of a line's text, as byte offsets, drawn with weight and an
// underline: the part of a value that damage changed (DEC-350, UX-GUI-023).
type Mark struct{ From, To int }

// changedMiddle is where two values, as the card writes them, stop being the
// same and where they start being the same again: the part of each that is not
// the start or the end they share, as byte offsets into each.
//
// # Why units rather than bytes or characters
//
// The values are compared as a reader sees them. A character written out as
// its code point is one thing on the screen, so <U+200B> against <U+200C> is
// the whole notation marked rather than its last digit. A letter with an accent
// stored after it is one letter, so a changed accent marks the letter it sits
// on rather than a mark drawn on nothing.
//
// The start is taken first, so of two values where one is the other with a
// unit repeated, the repeat is marked where it ends.
func changedMiddle(before, after string) (inBefore, inAfter Mark) {
	unitsBefore, unitsAfter := units(before), units(after)
	shared := 0
	for shared < len(unitsBefore) && shared < len(unitsAfter) && unitsBefore[shared] == unitsAfter[shared] {
		shared++
	}
	ending := 0
	for ending < len(unitsBefore)-shared && ending < len(unitsAfter)-shared &&
		unitsBefore[len(unitsBefore)-1-ending] == unitsAfter[len(unitsAfter)-1-ending] {
		ending++
	}
	return Mark{From: bytesOf(unitsBefore[:shared]), To: len(before) - bytesOf(unitsBefore[len(unitsBefore)-ending:])},
		Mark{From: bytesOf(unitsAfter[:shared]), To: len(after) - bytesOf(unitsAfter[len(unitsAfter)-ending:])}
}

// units cuts a value as the card writes it into what a reader counts as one
// thing each: a code point written out, or a character with the marks that
// combine with it.
func units(shown string) []string {
	var cut []string
	for rest := shown; rest != ""; {
		size := codePointNotation(rest)
		if size == 0 {
			_, size = utf8.DecodeRuneInString(rest)
			for size < len(rest) {
				next, width := utf8.DecodeRuneInString(rest[size:])
				if !unicode.In(next, unicode.Mn, unicode.Mc, unicode.Me) {
					break
				}
				size += width
			}
		}
		cut = append(cut, rest[:size])
		rest = rest[size:]
	}
	return cut
}

// codePoint is the notation writeCodePoint writes, at the start of a value:
// <U+ then four to six digits in upper case, then >.
var codePoint = regexp.MustCompile(`^<U\+[0-9A-F]{4,6}>`)

// codePointNotation is the length of that notation when a value begins with
// one, and nought otherwise.
func codePointNotation(shown string) int {
	if !strings.HasPrefix(shown, "<U+") {
		return 0
	}
	return len(codePoint.FindString(shown))
}

// markedParagraph is a wrapping sentence in the ink of its line with its
// marked stretches drawn with weight and an underline.
//
// Weight and an underline rather than another colour, because the line is
// already in the accent ink and a shape is what docs/17 asks of anything that
// carries meaning. Marks out of the text or out of order are drawn as plain
// text rather than trusted, since a line is a value anybody can build.
func markedParagraph(line Line) fyne.CanvasObject {
	ink := line.Color
	if ink == "" {
		ink = palette.TextPrimary
	}
	piece := func(words string, heavy bool) widget.RichTextSegment {
		style := widget.RichTextStyle{ColorName: fyne.ThemeColorName(ink), Inline: true}
		if heavy {
			style.TextStyle = fyne.TextStyle{Bold: true, Underline: true}
		}
		return &widget.TextSegment{Text: words, Style: style}
	}
	var segments []widget.RichTextSegment
	at := 0
	for _, mark := range line.Marked {
		if mark.From < at || mark.To <= mark.From || mark.To > len(line.Text) {
			continue
		}
		if mark.From > at {
			segments = append(segments, piece(line.Text[at:mark.From], false))
		}
		segments = append(segments, piece(line.Text[mark.From:mark.To], true))
		at = mark.To
	}
	if at < len(line.Text) {
		segments = append(segments, piece(line.Text[at:], false))
	}
	text := widget.NewRichText(segments...)
	text.Wrapping = fyne.TextWrapWord
	return container.NewStack(text)
}

func bytesOf(pieces []string) int {
	total := 0
	for _, piece := range pieces {
		total += len(piece)
	}
	return total
}
