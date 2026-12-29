package sourcecsv

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/app/corrupt"
)

// inPieces hands out a text a few bytes at a time.
type inPieces struct {
	text string
	size int
}

func (p *inPieces) Read(into []byte) (int, error) {
	if p.text == "" {
		return 0, io.EOF
	}
	given := copy(into, p.text[:min(p.size, len(p.text))])
	p.text = p.text[given:]
	return given, nil
}

// widenedWhole is what lineEnds has to hand out, worked out over the whole text
// at once: a CRLF with an odd number of quotation marks before it gets one more
// carriage return.
func widenedWhole(text string) string {
	var made strings.Builder
	for at := range len(text) {
		if text[at] == '\n' && at > 0 && text[at-1] == '\r' && strings.Count(text[:at], `"`)%2 != 0 {
			made.WriteByte('\r')
		}
		made.WriteByte(text[at])
	}
	return made.String()
}

// everyText calls look with every text of up to longest of the characters that
// matter here.
func everyText(longest int, look func(text string)) {
	var grow func(text []byte)
	grow = func(text []byte) {
		look(string(text))
		if len(text) == longest {
			return
		}
		for _, each := range []byte("\r\n\",a") {
			grow(append(text, each))
		}
	}
	grow(make([]byte, 0, longest))
}

// 🔴 What the parser gets does not depend on where a reading of the file ends.
//
// Every text of up to six of the characters that matter, handed over one, two
// and three bytes at a time and asked for in rooms of one, two and seven.
func TestALineEndIsFoundWhereverAReadingOfTheFileEnds(t *testing.T) {
	everyText(6, func(text string) {
		want := widenedWhole(text)
		for _, each := range [][2]int{{1, 1}, {1, 2}, {1, 7}, {2, 1}, {2, 2}, {2, 7}, {3, 1}, {3, 2}, {3, 7}} {
			ends := &lineEnds{file: &inPieces{text: text, size: each[0]}}
			got, err := inRooms(ends, each[1])
			if !errors.Is(err, io.EOF) || got != want || ends.added != int64(len(want)-len(text)) {
				t.Fatalf("%q in pieces of %d and rooms of %d came out as %q with %d added and %v, and has to be %q",
					text, each[0], each[1], got, ends.added, err, want)
			}
		}
	})
}

// inRooms reads everything there is, asking for a few bytes at a time.
func inRooms(from io.Reader, room int) (string, error) {
	var got []byte
	into := make([]byte, room)
	for {
		read, err := from.Read(into)
		got = append(got, into[:read]...)
		if err != nil {
			return string(got), err
		}
	}
}

// sameRefusal says whether the parser refused a text with lineEnds as it did
// alone. A quotation mark never closed is named at the place after the last
// byte, which may be one column further.
func sameRefusal(text string, ours, alone error) bool {
	var got, want *csv.ParseError
	if !errors.As(ours, &got) || !errors.As(alone, &want) {
		return false
	}
	further := *want
	further.Column++
	return *got == *want ||
		*got == further && errors.Is(got.Err, csv.ErrQuote) && strings.Contains(text, "\r\n")
}

// sameButForLineEnds says whether two readings of a text hold the same values,
// once every CRLF in the first is a newline.
func sameButForLineEnds(ours, alone [][]string) bool {
	return slices.EqualFunc(ours, alone, func(our, their []string) bool {
		return slices.EqualFunc(our, their, func(a, b string) bool {
			return strings.ReplaceAll(a, "\r\n", "\n") == b
		})
	})
}

// 🔴 The parser refuses the same files as without lineEnds, at the same place,
// and reads the same records from the others but for the line ends inside.
//
// The number of carriage returns counted out of the values has to be the number
// that was added, because the limit on a record is worked out from it.
func TestLineEndsChangeNothingButTheLineEndsInsideValues(t *testing.T) {
	kept := 0
	everyText(7, func(text string) {
		plain, plainErr := csv.NewReader(strings.NewReader(text)).ReadAll()
		ends := &lineEnds{file: strings.NewReader(text)}
		ours, oursErr := csv.NewReader(ends).ReadAll()
		if plainErr != nil {
			if !sameRefusal(text, oursErr, plainErr) {
				t.Fatalf("%q is answered with %v and by the parser alone with %v", text, oursErr, plainErr)
			}
			return
		}
		added := addedTo(slices.Concat(ours...))
		if oursErr != nil || !sameButForLineEnds(ours, plain) || added != ends.added {
			t.Fatalf("%q is read as %q with %d added and %d counted, and the parser alone reads %q",
				text, ours, ends.added, added, plain)
		}
		if added > 0 {
			kept++
		}
	})
	if kept == 0 {
		t.Error("no text here had a line end inside a value, so this looked at nothing")
	}
}

// 🔴 The limit on a record counts the bytes of the file and none that were
// added on the way to the parser, in the record itself and in those before it.
func TestTheLimitCountsNothingThatIsNotInTheFile(t *testing.T) {
	const opening, closing = "x,\"", "\"\r\n"
	record := func(size int) string {
		lines := (size - len(opening) - len(closing)) / 2
		filler := strings.Repeat("y", size-len(opening)-len(closing)-2*lines)
		return opening + filler + strings.Repeat("\r\n", lines) + closing
	}
	open := func(content string) (*File, error) {
		path := filepath.Join(t.TempDir(), "source.csv")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return Open(path, ',', corrupt.NeverStops{})
	}

	whole := record(MaxRecordBytes)
	file, err := open("a,b\r\n" + whole + whole + "1,2\r\n")
	if err != nil {
		t.Fatalf("a record of exactly the limit was refused: %v", err)
	}
	first, _, err := file.Next()
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.TrimSuffix(strings.TrimPrefix(whole, opening), closing); first.Values[1] != want {
		t.Errorf("a value of %d bytes came out as %d", len(want), len(first.Values[1]))
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := open("a,b\r\n" + whole + record(MaxRecordBytes+1)); err == nil {
		t.Error("a record a byte longer than the limit was read")
	}
}

// BenchmarkReadingAFile is what reading costs for a file of each kind.
func BenchmarkReadingAFile(b *testing.B) {
	for _, each := range []struct{ name, record string }{
		{"newlines", "1,Zofia,Nowak,zofia@example.com\n"},
		{"windows", "1,Zofia,Nowak,zofia@example.com\r\n"},
		{"windows-quoted", "\"1\",\"Zofia\",\"Nowak\",\"zofia@example.com\"\r\n"},
		{"lines-inside", "1,Zofia,\"Long Street 1\r\nWarsaw\",zofia@example.com\r\n"},
	} {
		content := bytes.Repeat([]byte(each.record), 200_000)
		b.Run(each.name+"/parser alone", func(b *testing.B) {
			b.SetBytes(int64(len(content)))
			for b.Loop() {
				readToTheEnd(bytes.NewReader(content))
			}
		})
		b.Run(each.name+"/with line ends", func(b *testing.B) {
			b.SetBytes(int64(len(content)))
			for b.Loop() {
				readToTheEnd(&lineEnds{file: bytes.NewReader(content)})
			}
		})
	}
}

// readToTheEnd reads every record and keeps none.
func readToTheEnd(from io.Reader) {
	parser := csv.NewReader(from)
	for {
		if _, err := parser.Read(); err != nil {
			return
		}
	}
}
