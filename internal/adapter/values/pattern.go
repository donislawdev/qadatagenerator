package values

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// The language a pattern is written in (DEC-363): # is a digit, ? a capital
// letter, * a capital letter or a digit, and every other character stands as
// it is written, letters and digits included, so SKU-#### gives SKU-4071.
//
// # Why these three characters
//
// The owner chose them on 2026-12-09, over the characters of the mask the
// Quick value panel shows (0, A and X). Those would need a backslash in front
// of every literal A, X and 0 a pattern holds, and a backslash doubles inside
// a quoted YAML string, so a prefix such as AX-0 would be written \\A\\X-\\0.
// Capital letters only, also the owner's choice: a code that mixes cases is a
// common source of duplicates in systems that compare it without case.
//
// # Why so much is refused
//
// Every refusal below can be loosened later without breaking a recipe somebody
// wrote, and an acceptance cannot be taken back. So the backslash is refused
// rather than taken as itself, which keeps it free to mean "the next # ? or *
// as written" one day, and a pattern beginning with a character a spreadsheet
// reads as a formula is refused for the reason a password never begins with
// one (password.go).

// The characters that draw.
const (
	patternDigit  = '#'
	patternLetter = '?'
	patternEither = '*'
	// patternReserved is refused, for the reason written above.
	patternReserved = '\\'
)

// What each of them draws from.
const (
	patternDigits  = "0123456789"
	patternLetters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	patternEithers = patternDigits + patternLetters
)

// LongestPattern is how many characters a pattern takes at most.
//
// Sixty four is past what the systems a SKU comes from hold (a material number
// in SAP takes 40), so it refuses a mistake rather than a code somebody uses.
// The declaration of the setting hands it to every surface (Setting.Longest),
// so the window bounds its field by this same number.
const LongestPattern = 64

// patternHowTo says how to write a pattern, for every refusal to point at.
const patternHowTo = "# for a digit, ? for a capital letter, * for either, and any other " +
	"printable ASCII character as it is written"

// patternTakes reports whether a pattern may hold that character: printable
// ASCII, the space included, apart from the reserved backslash.
//
// It is the rule checkPattern refuses by, handed to every surface through the
// declaration of the setting (Setting.Takes), so the field of the window keeps
// out the same characters rather than a copy of them.
func patternTakes(character rune) bool {
	return character >= ' ' && character <= '~' && character != patternReserved
}

// checkPattern refuses a pattern no value can be drawn from as it was meant,
// with the reason first and what to write instead.
//
// The order is the order a person fixes them in: say something, say less,
// say it in characters a pattern takes, then make it draw.
func checkPattern(text string) error {
	switch {
	case text == "":
		return fault.New(fault.Config, "the pattern is empty").
			DoInstead("write a pattern such as \"???-#####\", in quotes. Unquoted in a recipe, " +
				"a # after a space starts a comment, so pattern: ### is read as nothing")
	case utf8.RuneCountInString(text) > LongestPattern:
		return fault.New(fault.Config, fmt.Sprintf(
			"the pattern is %d characters long, and a pattern takes at most %d",
			utf8.RuneCountInString(text), LongestPattern)).
			DoInstead("shorten it to " + strconv.Itoa(LongestPattern) + " characters or fewer")
	}
	for _, character := range text {
		switch {
		case patternTakes(character):
		case character == patternReserved:
			return fault.New(fault.Config, "the pattern "+strconv.Quote(text)+
				" holds a backslash, which a pattern does not take").
				DoInstead("leave the backslash out. A pattern takes " + patternHowTo)
		default:
			return fault.New(fault.Config, "the pattern "+strconv.Quote(text)+" holds "+
				strconv.QuoteRune(character)+", which a pattern does not take").
				DoInstead("write it with " + patternHowTo)
		}
	}
	if !strings.ContainsAny(text, string([]rune{patternDigit, patternLetter, patternEither})) {
		return fault.New(fault.Config, "the pattern "+strconv.Quote(text)+
			" has no #, ? or *, so every value would be "+strconv.Quote(text)).
			DoInstead("put # for a digit, ? for a capital letter or * for either where the value should change")
	}
	if strings.IndexByte(formulaStarts, text[0]) >= 0 {
		return fault.New(fault.Config, "the pattern "+strconv.Quote(text)+" begins with "+
			strconv.Quote(text[:1])+", and a spreadsheet opening the data reads a value "+
			"beginning with = + - or @ as a formula").
			DoInstead("begin the pattern with a letter, a digit, #, ? or *")
	}
	return nil
}

// patternAlphabet is what a character of a pattern draws from, or nothing for
// a character that stands as it is written.
func patternAlphabet(character byte) string {
	switch character {
	case patternDigit:
		return patternDigits
	case patternLetter:
		return patternLetters
	case patternEither:
		return patternEithers
	}
	return ""
}

// drawPattern draws one value of a pattern checkPattern took.
//
// Every place draws at an address of its own, so a value does not depend on
// the order the rows are asked for, and two places of one value are drawn
// apart rather than read off one number.
func drawPattern(s Source, req generate.Request, text string) string {
	drawn := []byte(text)
	for place := range len(drawn) {
		if alphabet := patternAlphabet(drawn[place]); alphabet != "" {
			drawn[place] = drawFrom(s, req, ":place:"+strconv.Itoa(place), alphabet)
		}
	}
	return string(drawn)
}

// patternDomain is every value of a pattern checkPattern took, in the order of
// a number whose digits are its places, the last place turning fastest.
//
// It is known only while the count fits an int64. Past that, which is fourteen
// places of * or so, no table is large enough to run out of values, and a
// unique column draws again rather than walking a domain.
func patternDomain(key, text string) (generate.Domain, bool) {
	size := int64(1)
	for place := range len(text) {
		if alphabet := patternAlphabet(text[place]); alphabet != "" {
			width := int64(len(alphabet))
			if size > (1<<63-1)/width {
				return generate.Domain{}, false
			}
			size *= width
		}
	}
	return generate.Domain{Key: key, Size: size, At: func(index int64) string {
		value := []byte(text)
		for place := len(value) - 1; place >= 0; place-- {
			if alphabet := patternAlphabet(value[place]); alphabet != "" {
				width := int64(len(alphabet))
				value[place] = alphabet[index%width]
				index /= width
			}
		}
		return string(value)
	}}, true
}
