package response

import (
	"regexp"
	"strconv"
	"strings"
)

// Held is one value the application holds now, as the producer wrote it.
type Held struct {
	Text string
	// Number says it was written as a number rather than as text.
	Number bool
}

// is reports whether this is the value that was sent.
//
// Text is compared as it stands. An application that answers with a number has
// no trailing zeros left to answer with, so its 10.5 is the 10.50 it was sent.
// A text of digits that is not a number, such as 007, is not the number 7: that
// is a value losing its zeros, which is worth knowing.
func (h Held) is(sent string) bool {
	if h.Text == sent {
		return true
	}
	if !h.Number {
		return false
	}
	held, first := numberIn(h.Text)
	given, second := numberIn(sent)
	return first && second && held == given
}

// number is a value taken apart so that two spellings of it are equal: its
// digits with no zeros at either end, and the power of ten they are times.
//
// It is compared digit by digit and never turned into a binary number, which
// would call 9007199254740993 and 9007199254740992 the same.
type number struct {
	negative bool
	digits   string
	power    int
}

// written is a number the way JSON writes one: its sign, the digits before and
// after the point, and the power of ten.
var written = regexp.MustCompile(`^(-?)(0|[1-9][0-9]*)(?:\.([0-9]+))?(?:[eE]([+-]?[0-9]+))?$`)

func numberIn(text string) (number, bool) {
	parts := written.FindStringSubmatch(text)
	if parts == nil {
		return number{}, false
	}
	power := 0
	if parts[4] != "" {
		var err error
		if power, err = strconv.Atoi(parts[4]); err != nil {
			return number{}, false
		}
	}
	digits := strings.TrimLeft(parts[2]+parts[3], "0")
	short := strings.TrimRight(digits, "0")
	if short == "" {
		return number{}, true
	}
	return number{negative: parts[1] == "-", digits: short,
		power: power - len(parts[3]) + len(digits) - len(short)}, true
}
