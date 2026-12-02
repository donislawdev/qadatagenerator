//go:build !ios

package chooser

import (
	"slices"
	"strings"
	"testing"
)

// A kind is offered by the extensions its patterns name, and a pattern that is
// not a star and an extension names none.
func TestAKindIsOfferedByTheExtensionsItsPatternsName(t *testing.T) {
	cases := []struct {
		patterns   []string
		extensions []string
	}{
		{[]string{"*.csv", "*.tsv", "*.txt"}, []string{"csv", "tsv", "txt"}},
		{[]string{"*", "data.*", "*.c?v", "*.tar.gz", "*.", "*.json"}, []string{"json"}},
		{nil, nil},
	}
	for _, c := range cases {
		if got := extensionsOf(c.patterns); !slices.Equal(got, c.extensions) {
			t.Errorf("extensionsOf(%q) = %q, expected %q", c.patterns, got, c.extensions)
		}
	}
}

// The C walks the extensions to the empty text after the last, so each must
// end in exactly one zero, and a zero written inside one is dropped rather
// than read as the end of the list.
func TestTheExtensionsAreWrittenAsTheCReadsThem(t *testing.T) {
	cases := []struct {
		texts   []string
		written string
	}{
		{[]string{"csv", "t\x00sv"}, "csv\x00tsv\x00\x00"},
		{nil, "\x00"},
	}
	for _, c := range cases {
		if got := string(listed(c.texts)); got != c.written {
			t.Errorf("listed(%q) = %q, expected %q", c.texts, got, c.written)
		}
	}
	if zeros := strings.Count(string(encoded("a\x00b")), "\x00"); zeros != 1 {
		t.Errorf("one text was written with %d zeros, and the C reads it to the first", zeros)
	}
}
