package inspect

import (
	"strings"
	"unicode/utf8"
)

// MaxBytes is the most text this mode reads as a list, whether it arrives on
// standard input or is pasted into the window.
//
// The number is the one the take and corrupt mode reads a sample of somebody's
// file under (sourcecsv.SampleBytes), because the question is the same one:
// how much text a person may hand over in one go before the tool says no
// rather than holding all of it. Reading under it costs the text itself and
// one string per value.
const MaxBytes = 16 << 20

// MaxValues is the most values one request answers about.
//
// It is the number of values the window draws at once on the Quick screen
// (quick.MostShownAtOnce), for the reason that number was raised to it: a
// list the window shows builds rows only for what is in view, so what grows is
// the answering, which is a few validators per value.
const MaxValues = 100000

// byteOrderMark is what a text saved by some editors begins with. It is not
// part of the first value and nobody typed it. Written as its bytes in UTF-8,
// U+FEFF, because the mark itself is invisible in this file.
const byteOrderMark = "\xef\xbb\xbf"

// Lines splits text somebody pasted or piped in into the values it holds, one
// value to a line, and refuses text past MaxBytes.
//
// # What is taken away, and why each one is safe to take
//
//   - The spaces, tabs and carriage returns around a line. A list copied from
//     anywhere carries them, and a value surrounded by spaces is a value
//     written with spaces round it, which is what the line break already says.
//   - A list marker at the start of a line: a number followed by a full stop or
//     a bracket, or a dash, an asterisk or a bullet, always with a space after
//     it. That is how a list from a chat assistant looks, and no scheme this
//     build carries begins with any of them followed by a space.
//   - Lines that are only a fence of backticks, which is how a chat assistant
//     shows a block of text. No value begins with a backtick.
//   - Empty lines.
//
// Everything else on the line is the value, spaces inside included, because an
// account number is written in groups of four. A line with a description after
// the value is checked whole and says why it fails, rather than having the
// value guessed out of it (DEC-379).
func Lines(text string) ([]string, Refusal) {
	listed, refused := List(text)
	if refused.Refused() {
		return nil, refused
	}
	values := make([]string, len(listed))
	for i, one := range listed {
		values[i] = one.Value
	}
	return values, Refusal{}
}

// Listed is one value of a text and the line of the text it stood on, counted
// from one.
type Listed struct {
	Value string
	Line  int
}

// List is Lines with the line each value stood on, for a surface that points
// back at the text it was handed: the window numbers the lines of its field,
// and the lines Lines leaves out would otherwise put every value after them on
// a number the field does not show.
func List(text string) ([]Listed, Refusal) {
	if len(text) > MaxBytes {
		return nil, Refusal{Kind: TooLong, Limit: MaxBytes}
	}
	text = strings.TrimPrefix(text, byteOrderMark)
	var listed []Listed
	for at, line := range strings.Split(text, "\n") {
		value := strings.Trim(withoutMarker(strings.Trim(line, " \t\r")), " \t")
		if value == "" || strings.HasPrefix(value, "```") {
			continue
		}
		listed = append(listed, Listed{Value: value, Line: at + 1})
	}
	return listed, Refusal{}
}

// bullets are the marks a list puts before an item instead of a number. The
// last is the bullet U+2022, written as its bytes in UTF-8 so that this file
// stays readable as plain ASCII.
var bullets = []string{"-", "*", "\xe2\x80\xa2"}

// withoutMarker returns a line without the list marker it begins with, or the
// line as it was when it begins with none.
func withoutMarker(line string) string {
	for _, bullet := range bullets {
		if rest, found := strings.CutPrefix(line, bullet); found && spaceFirst(rest) {
			return rest
		}
	}
	digits := 0
	for digits < len(line) && line[digits] >= '0' && line[digits] <= '9' {
		digits++
	}
	if digits == 0 || digits == len(line) {
		return line
	}
	if mark := line[digits]; (mark == '.' || mark == ')') && spaceFirst(line[digits+1:]) {
		return line[digits+1:]
	}
	return line
}

// spaceFirst says whether text begins with a space or a tab, which is what
// turns a mark into a list marker rather than the first character of a value.
func spaceFirst(text string) bool {
	first, _ := utf8.DecodeRuneInString(text)
	return first == ' ' || first == '\t'
}
