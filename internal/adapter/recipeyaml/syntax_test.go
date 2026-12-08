package recipeyaml

import (
	"strings"
	"testing"
)

// A file the YAML reader refuses is told in our words for the mistakes people
// make most, on the line of the mistake, with what to do and the reader's own
// words kept at the end (UX-GUI-013).
//
// Each file is one of the mistakes measured on the reader this build carries,
// so a reader that words a refusal differently, or stops naming the line, turns
// this red rather than turning the sentence back into the reader's words
// without anybody noticing.
func TestAFileTheYAMLReaderRefusesIsToldInOurWordsOnItsLine(t *testing.T) {
	for _, each := range []struct {
		name, yaml string
		line       int
		said, hint string
	}{
		{"a second colon on a line", "version: \"0.1\"\nentities:\n  customers: count: 3\n",
			3, "it has a colon YAML cannot place", "quotation marks"},
		{"a tab before a key", "version: \"0.1\"\nentities:\n\tcustomers:\n",
			3, "it is indented with a tab", "indent with spaces"},
		{"a quotation mark never closed", "version: \"0.1\nentities:\n",
			1, "a quotation mark opened here is never closed", "same quotation mark"},
		{"an apostrophe never closed", "version: '0.1\nentities:\n",
			1, "an apostrophe opened here is never closed", "same apostrophe"},
		{"a key with no colon", "version: \"0.1\"\nentities\n  customers:\n",
			2, "its key has no colon after it", "as in entities:"},
		{"a key out of line", "version: \"0.1\"\nentities:\n    customers:\n      count: 3\n  orders:\n",
			5, "it does not line up with the lines above it", "as many spaces"},
		{"a line under a key that has its value", "version: \"0.1\"\n  bad indentation\n",
			2, "it adds to a key that already has its value", "a line of its own"},
		{"two keys on one line", "version: \"0.1\" entities:\n",
			1, "it adds to a key that already has its value", "a line of its own"},
		{"a list item among keys", "version: \"0.1\"\nentities:\n  customers:\n    count: 3\n    - a\n",
			5, "it is a list item among keys", "holds a list"},
		{"a bracket never closed", "version: \"0.1\"\nentities: [a, b\n",
			2, "a [ opened here is never closed", "close it with ]"},
		{"a brace never closed", "version: \"0.1\"\nentities: {a: b\n",
			2, "a { opened here is never closed", "close it with }"},
		{"a key written twice", "version: \"0.1\"\nversion: \"0.1\"\n",
			2, "it repeats the key version from line 1", "keep one"},
		{"a mistake this file does not name", "version: \"0.1\"\nx: *nothing\n",
			2, "line 2 is not valid YAML (", "check the indentation"},
	} {
		t.Run(each.name, func(t *testing.T) {
			problems := Decode([]byte(each.yaml)).Problems
			if len(problems) != 1 {
				t.Fatalf("want one problem, got %d: %+v", len(problems), problems)
			}
			found := problems[0]
			if found.Line != each.line {
				t.Errorf("the problem is on line %d, want %d, the line of the mistake: %q",
					found.Line, each.line, found.What)
			}
			if !strings.Contains(found.What, each.said) || !strings.Contains(found.Hint, each.hint) {
				t.Errorf("the problem says %q and %q, want %q and %q", found.What, found.Hint, each.said, each.hint)
			}
			if !strings.Contains(found.What, "(the YAML reader says: ") || strings.Contains(found.What, "\t") {
				t.Errorf("the reader's own words are not kept readable at the end: %q", found.What)
			}
		})
	}
}

// The reader's line is read from the brackets its refusals begin with, and a
// message without them keeps no line and loses no word.
func TestTheLineIsReadFromTheReadersWordsOrNotAtAll(t *testing.T) {
	for _, each := range []struct {
		said  string
		line  int
		words string
	}{
		{"[12:3] unexpected key name", 12, "unexpected key name"},
		{"unexpected key name", 0, "unexpected key name"},
		{"[x:3] unexpected key name", 0, "[x:3] unexpected key name"},
		{"[0:3] unexpected key name", 0, "[0:3] unexpected key name"},
		{"[12 unexpected key name", 0, "[12 unexpected key name"},
		{"[12] unexpected key name", 0, "[12] unexpected key name"},
	} {
		line, words := located(each.said)
		if line != each.line || words != each.words {
			t.Errorf("%q reads as line %d and %q, want line %d and %q", each.said, line, words, each.line, each.words)
		}
	}
}
