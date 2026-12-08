package oracle

import "strings"

// The rule this file implements, from secondary descriptions of the Polish
// identity card number, because no official text read on 2026-12-08 states it:
// three capital letters, six digits, and the first of the digits a check digit.
//
// The provider computes the check digit over eight characters and compares.
// This states the same rule the other way the descriptions give it: weigh all
// nine characters by 7 3 1 9 7 3 1 7 3 and require the total to be a multiple
// of ten. The two agree because nine is minus one modulo ten, so the check
// digit weighed by nine cancels exactly the remainder the other eight leave.
// Two shapes of one rule disagree when one of them is wrong.

// idCardWeightsOverAllNine are the weights of the second shape, check digit
// included.
var idCardWeightsOverAllNine = [9]int{7, 3, 1, 9, 7, 3, 1, 7, 3}

// IDCardFinding is one reason a value is not a valid identity card number. An
// empty list means the value is valid.
type IDCardFinding string

// CheckIDCard reports every rule a value breaks.
func CheckIDCard(value string) []IDCardFinding {
	bare, ok := idCardBare(value)
	if !ok {
		return []IDCardFinding{"the value is not three capital letters and six digits, bare or with one space after the letters"}
	}

	// A character counts as its place in this run, so a digit counts as itself
	// and A counts as ten. The provider adds an offset to the letter instead.
	const counted = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	total := 0
	for at, weight := range idCardWeightsOverAllNine {
		total += strings.IndexByte(counted, bare[at]) * weight
	}
	if total%10 != 0 {
		return []IDCardFinding{"the weighted total of the nine characters is not a multiple of ten"}
	}
	return nil
}

// idCardBare returns the nine characters with the optional space removed, and
// refuses any other shape.
func idCardBare(value string) (string, bool) {
	if len(value) == 10 {
		if value[3] != ' ' {
			return "", false
		}
		value = value[:3] + value[4:]
	}
	if len(value) != 9 {
		return "", false
	}
	for at := 0; at < 9; at++ {
		symbol := value[at]
		if at < 3 && (symbol < 'A' || symbol > 'Z') {
			return "", false
		}
		if at >= 3 && (symbol < '0' || symbol > '9') {
			return "", false
		}
	}
	return value, true
}
