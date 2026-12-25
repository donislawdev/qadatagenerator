// Package yamltext writes a text as YAML that reads back as the same text.
//
// It is in the domain for the reason jsontext is: a file of a request and a
// recipe both have to write one, and neither writer may know the other.
package yamltext

import (
	"fmt"
	"strings"
	"unicode"
)

// Quote is a text as YAML in double quotes. Everything that cannot be seen is
// written as an escape, because YAML takes some of it for the end of a line and
// refuses the rest.
func Quote(text string) string {
	var built strings.Builder
	built.WriteByte('"')
	for _, symbol := range text {
		switch {
		case symbol == '"' || symbol == '\\':
			built.WriteByte('\\')
			built.WriteRune(symbol)
		case unicode.IsPrint(symbol):
			built.WriteRune(symbol)
		case symbol > 0xffff:
			fmt.Fprintf(&built, `\U%08x`, symbol)
		default:
			// In two pieces, for the reason jsontext gives.
			fmt.Fprintf(&built, `\`+`u%04x`, symbol)
		}
	}
	built.WriteByte('"')
	return built.String()
}

// Write is a text as a person would write it: without quotes when it is a word
// YAML reads as text and nothing else, and in quotes otherwise.
func Write(text string) string {
	if word(text) && !meansSomething[strings.ToLower(text)] {
		return text
	}
	return Quote(text)
}

// meansSomething are the words some reader of YAML takes for a value that is
// not text. The two letters are yes and no in its older version.
var meansSomething = map[string]bool{"true": true, "false": true, "null": true, "yes": true, "no": true,
	"on": true, "off": true, "y": true, "n": true}

// word reports a letter or an underscore followed by letters, digits,
// underscores, hyphens and dots, in ASCII.
func word(text string) bool {
	for at, symbol := range []byte(text) {
		letter := symbol == '_' || symbol >= 'a' && symbol <= 'z' || symbol >= 'A' && symbol <= 'Z'
		if !letter && (at == 0 || symbol != '-' && symbol != '.' && (symbol < '0' || symbol > '9')) {
			return false
		}
	}
	return text != ""
}
