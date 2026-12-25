// Package jsontext writes one value the way JSON writes it.
//
// # Why this is in the domain and not beside the writer
//
// Two places have to write a value in exactly the same way. The writer of
// objects puts it in a file, and damage says in the manifest what it wrote
// there. With a copy in each, the manifest would one day promise text the file
// does not hold. Nothing here opens a file or knows what an object is.
package jsontext

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

// Kind is what the values of a column are in JSON.
type Kind uint8

const (
	// Text is written in quotes, whatever it looks like. Digits that name
	// something, such as a national identifier or a postal code, are text.
	Text Kind = iota
	// Number is written without quotes, when the value is one.
	Number
	// Boolean is written without quotes, when the value is true or false.
	Boolean
)

// Null is how JSON writes that there is no value, which is not the same as the
// empty text.
const Null = "null"

// Bare reports whether a value of a column of this kind is written without
// quotes.
//
// A value that is not what its column holds stays text: abc among numbers is
// exactly what damage puts there, and 007 is not a number JSON has.
func (k Kind) Bare(value string) bool {
	switch k {
	case Number:
		return number(value)
	case Boolean:
		return value == "true" || value == "false"
	case Text:
	}
	return false
}

// Write writes a value of a column of this kind. Nothing is rounded or written
// again, so 10.50 stays 10.50.
func (k Kind) Write(value string) string {
	if k.Bare(value) {
		return value
	}
	return Quote(value)
}

// number reports whether a text is a number exactly as JSON writes one.
//
// The standard library knows the grammar, and the two ends are looked at first
// because it also takes a number with spaces around it.
func number(value string) bool {
	if value == "" {
		return false
	}
	first, last := value[0], value[len(value)-1]
	return (first == '-' || digit(first)) && digit(last) && json.Valid([]byte(value))
}

func digit(symbol byte) bool { return symbol >= '0' && symbol <= '9' }

// Quote writes a text in quotes.
//
// Only what the grammar requires is escaped. The characters a browser cares
// about are left alone, because a dataset is not a web page and a mutator that
// puts a control character in a value has to survive being written out.
func Quote(value string) string {
	var built strings.Builder
	built.Grow(len(value) + 2)
	built.WriteByte('"')
	for _, symbol := range value {
		switch symbol {
		case '"':
			built.WriteString(`\"`)
		case '\\':
			built.WriteString(`\\`)
		case '\n':
			built.WriteString(`\n`)
		case '\r':
			built.WriteString(`\r`)
		case '\t':
			built.WriteString(`\t`)
		default:
			writeSymbol(&built, symbol)
		}
	}
	built.WriteByte('"')
	return built.String()
}

// writeSymbol writes one character, escaping the ones the grammar forbids raw
// and the one that is not a character at all.
func writeSymbol(into *strings.Builder, symbol rune) {
	const hex = "0123456789abcdef"
	switch {
	case symbol < 0x20:
		into.WriteString(`\u00`)
		into.WriteByte(hex[symbol>>4])
		into.WriteByte(hex[symbol&0xF])
	case symbol == utf8.RuneError:
		// A byte that is not valid UTF-8 arrives here as the replacement
		// character. Writing it as an escape keeps the file readable rather
		// than carrying a byte no reader can interpret. In two pieces, because an
		// editor that reads escapes turned the whole one into the character.
		into.WriteString(`\u` + "fffd")
	default:
		into.WriteRune(symbol)
	}
}
