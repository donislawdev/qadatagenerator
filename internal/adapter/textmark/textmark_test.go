package textmark_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/textmark"
)

// Every encoding with a mark of its own is named, and nothing else is.
func TestAnEncodingIsNamedByItsMark(t *testing.T) {
	for _, tc := range []struct {
		name  string
		start []byte
		says  string
	}{
		{"utf-16 little endian", []byte{0xFF, 0xFE, 'i', 0x00}, "UTF-16 little endian"},
		{"utf-16 big endian", []byte{0xFE, 0xFF, 0x00, 'i'}, "UTF-16 big endian"},
		// Begins with the two bytes of UTF-16 little endian, so the order of the
		// register is what tells the two apart.
		{"utf-32 little endian", []byte{0xFF, 0xFE, 0x00, 0x00}, "UTF-32 little endian"},
		{"utf-32 big endian", []byte{0x00, 0x00, 0xFE, 0xFF}, "UTF-32 big endian"},
		{"utf-8 with a mark", []byte{0xEF, 0xBB, 0xBF, 'i'}, ""},
		{"plain text", []byte("id,p"), ""},
		{"nothing", nil, ""},
		{"half a mark", []byte{0xFF}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, foreign := textmark.Foreign(tc.start)
			if got != tc.says || foreign != (tc.says != "") {
				t.Errorf("Foreign answered %q, %v, want %q", got, foreign, tc.says)
			}
		})
	}
}

// The mark comes off once, goes back on, and is counted at the size it has.
func TestTheMarkOfUTF8ComesOffOnceAndGoesBackOn(t *testing.T) {
	text := []byte("version: \"0.1\"\n")
	marked := textmark.With(text)
	if !textmark.Marked(marked) || textmark.Marked(text) {
		t.Fatal("a marked text and a plain one are not told apart")
	}
	if len(marked) != len(text)+textmark.Size {
		t.Errorf("the mark took %d bytes, and Size says %d", len(marked)-len(text), textmark.Size)
	}
	if got := textmark.Strip(marked); !bytes.Equal(got, text) {
		t.Errorf("the text came back as %q", got)
	}
	if got := textmark.Strip(textmark.With(marked)); !bytes.Equal(got, marked) {
		t.Errorf("the second of two marks went with the first, leaving %q", got)
	}
}

// The refusal carries the file and the encoding, and the fix names the way out
// for both programs that produce such files on Windows.
func TestTheRefusalNamesTheFileTheEncodingAndTheWayOut(t *testing.T) {
	said := textmark.SavedAs("people.csv", "UTF-16 little endian")
	for _, want := range []string{"people.csv", "UTF-16 little endian", "UTF-8"} {
		if !strings.Contains(said, want) {
			t.Errorf("the refusal %q does not say %q", said, want)
		}
	}
	for _, want := range []string{"Notepad", "Set-Content -Encoding utf8"} {
		if !strings.Contains(textmark.Fix, want) {
			t.Errorf("the fix %q does not say %q", textmark.Fix, want)
		}
	}
}
