package yamlbounds

import (
	"strings"
	"testing"

	"github.com/goccy/go-yaml/lexer"
)

// The four measurements on the shapes they exist to tell apart. The recipe
// reader beside this package holds the refusals built on the first three.
func TestTheMeasurementsTellTheShapesApart(t *testing.T) {
	cases := map[string]struct {
		text                           string
		brackets, dashes, flow, widest int
	}{
		"nothing":                         {"", 0, 0, 0, 0},
		"three keys":                      {"a: 1\nb: 2\nc: 3\n", 0, 0, 0, 3},
		"a wider mapping inside":          {"a:\n  x: 1\n  y: 2\n  z: 3\nb: 1\n", 0, 0, 0, 3},
		"two narrow mappings":             {"a:\n  x: 1\n  y: 2\nb:\n  x: 1\n  y: 2\n", 0, 0, 0, 2},
		"a list of mappings":              {"a:\n  - x: 1\n  - x: 2\n  - x: 3\n  - x: 4\n", 0, 1, 0, 1},
		"a list level with its key":       {"a:\n- x: 1\n- x: 2\n- x: 3\nb: 1\n", 0, 1, 0, 2},
		"braces in square brackets":       {"a: [{b: [{c: 1}]}]\n", 4, 0, 4, 1},
		"keys in braces":                  {"a: {x: 1, y: 2, z: 3}\n", 1, 0, 1, 1},
		"a closing bracket inside quotes": {"a: [\"]\", [\"]\", [1]]]\n", 1, 0, 3, 1},
		"dashes along one line":           {"a:\n  - - - 1\n", 0, 3, 0, 1},
	}
	for name, one := range cases {
		tokens := lexer.Tokenize(one.text)
		got := [4]int{Brackets([]byte(one.text)), Dashes([]byte(one.text)), Flow(tokens), Widest(tokens)}
		if want := [4]int{one.brackets, one.dashes, one.flow, one.widest}; got != want {
			t.Errorf("%s: brackets, dashes, flow and widest are %v, want %v", name, got, want)
		}
	}
}

// A sentence costs what its marks cost, and a list costs far more for the same
// bytes, which is what the count is for.
func TestMarksCountsPiecesRatherThanBytes(t *testing.T) {
	sentence := "a: " + strings.Repeat("x", 1000)
	list := "a: [" + strings.Repeat("1,", 500) + "1]"
	if few, many := Marks([]byte(sentence)), Marks([]byte(list)); few != 1 || many != 503 {
		t.Errorf("a sentence has %d marks and a list %d, want 1 and 503", few, many)
	}
}
