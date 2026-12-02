//go:build windows

package chooser

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf16"
)

// Each kind is a name with its patterns after it and the patterns themselves,
// every file comes last, and a kind with no pattern is left out. The C reads
// the text by the count, two texts ending in a zero for each kind, so the
// zeros in it are counted too, with a zero written inside a name among them.
func TestTheKindsOfFileAreWrittenAsTheDialogReadsThem(t *testing.T) {
	sorts := []Sort{
		{Name: "Columns", Patterns: []string{"*.csv", "*.tsv"}},
		{Name: "Nothing", Patterns: nil},
		{Name: "Rec\x00ipes", Patterns: []string{"*.yaml"}},
	}
	text, count := typesOf(sorts, "All files")
	expected := []string{
		"Columns (*.csv;*.tsv)", "*.csv;*.tsv", // punctuation: test data
		"Recipes (*.yaml)", "*.yaml",
		"All files (*.*)", "*.*",
	}
	if got := textsOf(text); !slices.Equal(got, expected) || count != len(expected)/2 {
		t.Fatalf("offered %d kinds as %q, expected %d as %q", count, got, len(expected)/2, expected)
	}
	if zeros := strings.Count(string(utf16.Decode(text)), "\x00"); zeros != 2*count {
		t.Fatalf("%d kinds were written with %d zeros, and the C reads two for each", count, zeros)
	}

	for _, none := range [][]Sort{nil, {{Name: "Nothing"}}} {
		if text, count := typesOf(none, "All files"); text != nil || count != 0 {
			t.Errorf("no kind with a pattern offered %d kinds, %q, where the dialog should show every file "+
				"without a list", count, textsOf(text))
		}
	}
}

// A name typed without an extension gets that of the first kind, and only when
// its first pattern is a star and an extension Windows can add.
func TestANameTypedWithoutAnExtensionGetsThatOfTheFirstKind(t *testing.T) {
	cases := []struct {
		sorts     []Sort
		extension string
	}{
		{[]Sort{{Patterns: []string{"*.yaml", "*.yml"}}, {Patterns: []string{"*.json"}}}, "yaml"},
		{nil, ""},
		{[]Sort{{Patterns: nil}}, ""},
		{[]Sort{{Patterns: []string{"*"}}}, ""},
		{[]Sort{{Patterns: []string{"data.*"}}}, ""},
		{[]Sort{{Patterns: []string{"*.c?v"}}}, ""},
		{[]Sort{{Patterns: []string{"*.tar.gz"}}}, ""},
	}
	for _, c := range cases {
		if got := extensionOf(c.sorts); got != c.extension {
			t.Errorf("extensionOf(%+v) = %q, expected %q", c.sorts, got, c.extension)
		}
	}
}

// textsOf splits text written for the dialog at its zeros.
func textsOf(text []uint16) []string {
	if len(text) == 0 {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(utf16.Decode(text)), "\x00"), "\x00")
}
