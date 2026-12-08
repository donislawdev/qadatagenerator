// Package prose shapes the program's own phrases for the window.
//
// It knows nothing of the toolkit, so that a screen held as plain values, the
// manifest browser's model, can use it as well as a screen that draws.
package prose

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Standalone is a phrase written to follow other words, made to stand on a
// line of its own: a capital at the front and a full stop at the end.
//
// Only for phrases this program writes. A value from somebody's data at the
// front would have its first letter changed, and a value is shown as it is.
func Standalone(words string) string {
	if words == "" {
		return words
	}
	first, size := utf8.DecodeRuneInString(words)
	if unicode.IsLower(first) {
		words = string(unicode.ToUpper(first)) + words[size:]
	}
	last, _ := utf8.DecodeLastRuneInString(words)
	if !strings.ContainsRune(".!?", last) {
		words += "."
	}
	return words
}
