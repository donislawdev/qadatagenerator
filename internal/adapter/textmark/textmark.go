// Package textmark answers whether a text file is in the encoding this build
// reads, and names the encoding of one that is not where the file says it.
//
// # Why one package for every file somebody hands over
//
// A recipe, a dataset, a manifest and a response record are all text, all of
// them pass through somebody's editor or shell, and each has a reader of its
// own. Only the reader of recipes named the encoding until 2026-12-22, and what
// the others did with the same file was measured that day: a dataset saved by
// Windows PowerShell was called a picture or an archive, a manifest and a
// response were refused over an invalid character, and a dataset of one column
// was accepted and damaged, with an exit code of zero and garbage in the output.
//
// # Why refused rather than converted
//
// Every one of these files is untrusted input, and converting encodings is a
// new surface for no gain. Naming the encoding removes the whole of the
// reader's loss, because the fix is one entry of the dialog they already used.
package textmark

import (
	"bytes"
	"strconv"
	"unicode/utf8"
)

// mark is the byte order mark of UTF-8, which Notepad and Windows PowerShell
// write at the start of a file saved as UTF-8.
var mark = []byte{0xEF, 0xBB, 0xBF}

// Longest is how many bytes from the start of a file Foreign has to see.
const Longest = 4

// Allowed is what this build reads, in the words of a refusal.
const Allowed = "UTF-8, with or without a byte order mark"

// Fix is what to do about a file in another encoding.
//
// Windows PowerShell is named beside Notepad because it writes UTF-16 whenever
// output is sent to a file with >, and nothing on the screen says so.
const Fix = "save the file again as UTF-8. In the Notepad save dialog that is the entry named " +
	"UTF-8, not the ones named Unicode. Windows PowerShell writes UTF-16 when > sends output to a " +
	"file, so use Set-Content -Encoding utf8 there instead"

// foreign are the marks of the encodings this build does not read.
//
// The four byte marks are tested first, because UTF-32 little endian begins
// with the two bytes of UTF-16 little endian and would otherwise be named as
// the wrong one.
var foreign = []struct {
	mark     []byte
	encoding string
}{
	{[]byte{0xFF, 0xFE, 0x00, 0x00}, "UTF-32 little endian"},
	{[]byte{0x00, 0x00, 0xFE, 0xFF}, "UTF-32 big endian"},
	{[]byte{0xFF, 0xFE}, "UTF-16 little endian"},
	{[]byte{0xFE, 0xFF}, "UTF-16 big endian"},
}

// Foreign names the encoding when a file announces one this build cannot read.
// The first Longest bytes of the file are enough.
func Foreign(start []byte) (string, bool) {
	for _, each := range foreign {
		if bytes.HasPrefix(start, each.mark) {
			return each.encoding, true
		}
	}
	return "", false
}

// SavedAs is the refusal of a file in such an encoding, in one wording for
// every reader. The subject is the file, by its path or by what it is.
func SavedAs(subject, encoding string) string {
	return subject + " is saved as " + encoding + " and this build reads UTF-8"
}

// FixUnnamed is what to do about a file in an encoding it does not announce.
const FixUnnamed = "save the file again as UTF-8, or have the program that writes it use UTF-8. A Polish " +
	"Windows writes Windows-1250 when the save dialog says ANSI"

// Broken finds the first line holding a byte UTF-8 text cannot hold.
//
// An encoding of one byte a letter announces nothing, so it is caught by the
// bytes rather than by a mark. It is the encoding the people this tool is for
// are most likely to meet: ANSI in a save dialog and plain CSV in a spreadsheet
// both mean the encoding of the country.
func Broken(data []byte) (line int, broken bool) {
	if utf8.Valid(data) {
		return 0, false
	}
	at := 0
	for at < len(data) {
		letter, size := utf8.DecodeRune(data[at:])
		if letter == utf8.RuneError && size == 1 {
			break
		}
		at += size
	}
	return bytes.Count(data[:at], []byte{'\n'}) + 1, true
}

// NotUTF8 is the refusal of a file Broken found a line in, in one wording for
// every reader.
func NotUTF8(subject string, line int) string {
	return subject + " is not valid UTF-8, so it was saved in some other encoding. Line " +
		strconv.Itoa(line) + " is the first that shows it"
}

// Strip removes a leading byte order mark of UTF-8.
//
// Only a leading mark and only one. Further into the file it is ordinary text
// that a comment or a value has every right to carry.
func Strip(data []byte) []byte { return bytes.TrimPrefix(data, mark) }

// Marked reports whether the file starts with the byte order mark of UTF-8.
func Marked(data []byte) bool { return bytes.HasPrefix(data, mark) }

// With puts the byte order mark of UTF-8 in front of the bytes, in a new slice.
func With(data []byte) []byte { return append(append([]byte{}, mark...), data...) }

// Size is how many bytes the byte order mark of UTF-8 takes.
const Size = 3
