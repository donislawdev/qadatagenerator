package intl

import (
	"fmt"

	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
)

// checkCharacter is one check character at a fixed place of a value of a fixed
// length, which is the shape of the article number, the book number, the
// equipment identity and the vehicle number.
//
// The arithmetic stays with each scheme and is handed in. What stands here is
// the part that is the same in all of them: a value of the wrong length is
// refused, a value with a character outside the scheme is refused, and any other
// gets the character the arithmetic says.
type checkCharacter struct {
	// scheme starts every refusal, so that a reader of a log knows whose it is.
	scheme string
	length int
	// size and stranger are the length and a character outside the scheme, in
	// the words of a refusal.
	size, stranger string
	// at is the position of the check character, counted from nought.
	at      int
	compute func(value []byte) (byte, bool)
}

// completed is a value with its check character recomputed.
func (c checkCharacter) completed(value string) (string, error) {
	if len(value) != c.length {
		return "", fmt.Errorf("%s: %s is not %s", c.scheme, provider.Show(value), c.size)
	}
	rebuilt := []byte(value)
	digit, ok := c.compute(rebuilt)
	if !ok {
		return "", fmt.Errorf("%s: %s carries %s, so no check digit completes it",
			c.scheme, provider.Show(value), c.stranger)
	}
	rebuilt[c.at] = digit
	return string(rebuilt), nil
}

// drawn is a value a generator has just drawn, with its check character put in.
//
// The refusal is unreachable while the draws come from the characters of the
// scheme, and loud rather than silent if that ever stops being true.
func (c checkCharacter) drawn(value []byte) (string, error) {
	digit, ok := c.compute(value)
	if !ok {
		return "", fmt.Errorf("%s: the drawn characters do not form a value this scheme can complete", c.scheme)
	}
	value[c.at] = digit
	return string(value), nil
}
