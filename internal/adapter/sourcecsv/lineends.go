package sourcecsv

import (
	"bytes"
	"io"
	"strings"
)

// lineEnds hands the parser the file with one more carriage return in front of
// every CRLF that stands between quotation marks.
//
// # Why the file is changed on its way to the parser
//
// The parser of the standard library takes one carriage return off every CRLF,
// inside a value as well as at the end of a record. A value written with two
// lines on Windows would therefore leave this tool changed, with nothing in the
// manifest, because nobody ordered it. With one more in front of it, what the
// parser takes off is the one added here.
//
// # Why counting quotation marks is enough
//
// The parser is strict about them. One inside a value is written twice, which
// changes the count by two, and one anywhere else is refused on that very line,
// so nothing after it is read. A carriage return is added only at the end of a
// line, so the line and the column a refusal names stay the ones in the file.
// The one exception is a quotation mark never closed: the parser names the
// place after the last byte of the file, and after a CRLF that is one column
// further.
type lineEnds struct {
	file io.Reader
	// quoted says whether the next byte stands between quotation marks, and
	// returned whether the last one was a carriage return. Both live between
	// two readings, because a CRLF may be cut in half by the end of one.
	quoted, returned bool
	// added is how many carriage returns the parser got that the file does not
	// have.
	added int64
	// left is what did not fit in a reading, and err what the file answered
	// together with it.
	left []byte
	err  error
	// widened is the room left is cut out of, kept for the next reading.
	widened []byte
}

// Read is io.Reader.
func (l *lineEnds) Read(into []byte) (int, error) {
	if len(l.left) == 0 {
		if l.err != nil {
			return 0, l.err
		}
		read, err := l.file.Read(into)
		if !l.widen(into[:read]) {
			return read, err
		}
		l.left, l.err = l.widened, err
	}
	given := copy(into, l.left)
	l.left = l.left[given:]
	return given, nil
}

// widen puts into widened what the parser gets in place of read, and says
// whether that is anything else than read itself.
//
// Most of a file is answered without looking at each byte: text without a
// carriage return has nothing to add to, and neither has text outside of
// quotation marks.
func (l *lineEnds) widen(read []byte) bool {
	if len(read) == 0 {
		return false
	}
	if !l.returned && bytes.IndexByte(read, '\r') < 0 {
		if bytes.Count(read, []byte{'"'})%2 != 0 {
			l.quoted = !l.quoted
		}
		return false
	}
	if !l.quoted && bytes.IndexByte(read, '"') < 0 {
		l.returned = read[len(read)-1] == '\r'
		return false
	}
	before := l.added
	l.widened = l.widened[:0]
	for _, each := range read {
		if each == '"' {
			l.quoted = !l.quoted
		}
		if each == '\n' && l.returned && l.quoted {
			l.widened = append(l.widened, '\r')
			l.added++
		}
		l.returned = each == '\r'
		l.widened = append(l.widened, each)
	}
	return l.added > before
}

// addedTo is how many carriage returns were added on the way to the values of
// one record. Every CRLF still standing in a value got one, and nothing else
// did.
func addedTo(fields []string) int64 {
	var added int
	for _, field := range fields {
		added += strings.Count(field, "\r\n")
	}
	return int64(added)
}
