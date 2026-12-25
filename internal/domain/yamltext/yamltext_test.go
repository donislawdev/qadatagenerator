package yamltext_test

import (
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/yamltext"
)

// A text goes without quotes only when no reader of YAML could take it for
// anything else. That it reads back as itself is held by the tests of the
// recipes and the requests, which are read by the parser.
func TestATextGoesWithoutQuotesOnlyWhenItIsAWord(t *testing.T) {
	backslash := string(rune(92))
	for text, want := range map[string]string{
		"city": "city", "_id": "_id", "order-line": "order-line", "address.city": "address.city", "A1": "A1",
		"": `""`, "1a": `"1a"`, "-a": `"-a"`, ".a": `".a"`, "a b": `"a b"`, "a: b": `"a: b"`, "a#": `"a#"`,
		"yes": `"yes"`, "No": `"No"`, "TRUE": `"TRUE"`, "null": `"null"`, "n": `"n"`,
		`say "x"`:    `"say ` + backslash + `"x` + backslash + `""`,
		backslash:    `"` + backslash + backslash + `"`,
		"a\nb":       `"a` + backslash + `u000ab"`,
		"\x1b[2J":    `"` + backslash + `u001b[2J"`,
		"\U000e0001": `"` + backslash + `U000e0001"`,
		"żółć":       `"żółć"`,
	} {
		if got := yamltext.Write(text); got != want {
			t.Errorf("%q is written %s, want %s", text, got, want)
		}
	}
}
