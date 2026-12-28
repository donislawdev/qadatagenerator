package draft

import (
	"regexp"
	"regexp/syntax"
	"slices"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// The way from a regular expression to a field.
//
// The expression is unfolded into places, each with the characters it takes. A
// repeat without an end is tried at several lengths until the whole fits the
// length the description gives, and a part that can be left out is left out
// first: a postal code of five digits reads better than one of nine. The places
// are then written as a pattern of this build, which has a digit, a capital
// letter and either of the two, or drawn a few times and written out as values
// when a pattern cannot say them.
//
// An expression says how a value is written and not what it means. Digits drawn
// for ^\d{4}-\d{2}-\d{2}$ are the thirty ninth of a seventieth month, so before
// any of that the generators of such values are tried against it.

// The largest expressions used. A description is not trusted, and an expression
// costs what its repeats unfold into rather than what it is long: two thousand
// characters can ask for half a million places, and a body can hold thousands of
// such expressions. Measured on 2026-12-25: one of them took 689 MB, and the
// largest one people write, for an e-mail address, unfolds into some hundreds.
const (
	// longestPattern is in characters of the expression.
	longestPattern = 2000
	// mostUnfolded and mostUnfoldedInAll are in places, for one expression and
	// for all of one body.
	mostUnfolded      = 10_000
	mostUnfoldedInAll = 200_000
)

// readable is an expression ready to hold values to, and nil when this build
// cannot use it: it is too large, or it uses a part of the language of
// expressions this build does not have.
func (m *maker) readable(pattern string) *regexp.Regexp {
	if len(pattern) > longestPattern {
		return nil
	}
	parsed, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil {
		return nil
	}
	size := unfolded(parsed)
	if size > mostUnfolded || m.unfolded+size > mostUnfoldedInAll {
		return nil
	}
	read, err := regexp.Compile(pattern)
	if err != nil {
		return nil
	}
	m.unfolded += size
	return read
}

// unfolded is how many places an expression has once its repeats are written
// out, which is what matching it costs.
func unfolded(read *syntax.Regexp) int {
	size := max(len(read.Rune), 1)
	if read.Op == syntax.OpCharClass {
		size = 1
	}
	for _, part := range read.Sub {
		size += unfolded(part)
	}
	if read.Op == syntax.OpRepeat {
		size *= max(read.Min, read.Max, 1)
	}
	return size
}

// mostPlaces is the longest text an expression is unfolded into.
const mostPlaces = 1000

// repeats are the lengths tried for a repeat without an end, best first.
var repeats = []int{8, 6, 5, 4, 3, 10, 12, 2, 1, 16, 20, 24, 32, 48, 64, 0, 100, 200, 500}

// place is the characters one place of a text takes, as pairs of the first and
// the last of a range, the way the reader of expressions writes a class.
type place []rune

func (p place) takes(symbol rune) bool {
	for at := 0; at+1 < len(p); at += 2 {
		if symbol >= p[at] && symbol <= p[at+1] {
			return true
		}
	}
	return false
}

func (p place) takesAll(alphabet string) bool {
	return !strings.ContainsFunc(alphabet, func(symbol rune) bool { return !p.takes(symbol) })
}

const (
	digits   = "0123456789"
	capitals = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	small    = "abcdefghijklmnopqrstuvwxyz"
	marks    = "-_. @/:+,()"
)

// ordinary are texts of the kinds a loose expression takes. One that takes any
// of them asks for text, and a date there would only be odd.
var ordinary = []string{"Text 123456", "Text", "text-text", "TEXT_1", "12345678", "a.b", "12-34"}

// meant are the generators whose values an expression can describe.
var meant = []recipe.Field{
	{Generator: values.Date}, momentField,
	withSetting(values.Time, values.SettingTimeFormat, "HH:mm:ss"), {Generator: values.Time},
	{Generator: values.UUID}, {Generator: values.Email}, patterned(spaced("https://example.com/????????")),
	patterned("192.0.2.#"),
}

// byMeaning are the fields to try for a text with patterns before the patterns
// themselves: plain text where they would take it, and otherwise the generators
// whose values they may describe.
func byMeaning(asked rules) []recipe.Field {
	switch {
	case len(asked.patterns) == 0:
		return nil
	case slices.ContainsFunc(ordinary, asked.takes):
		return plainText(asked)
	}
	return meant
}

// fromExpression are the fields an expression proposes, best first.
func fromExpression(expression string, asked rules) []recipe.Field {
	read, err := syntax.Parse(expression, syntax.Perl)
	if err != nil {
		return nil
	}
	for _, whole := range []bool{false, true} {
		for _, many := range repeats {
			places, fits := unfolding{many: many, whole: whole}.unfold(read, nil)
			if !fits || len(places) == 0 || len(places) < asked.least || asked.bounded && len(places) > asked.most {
				continue
			}
			drawn := samples(places, asked)
			if len(drawn) == 0 {
				continue
			}
			var proposed []recipe.Field
			if pattern, written := asPattern(places); written {
				proposed = append(proposed, patterned(pattern))
			}
			return append(proposed, chosen(drawn, asked)...)
		}
	}
	return nil
}

// unfolding is how an expression is unfolded: how many times a repeat without
// an end is taken, and whether the parts that can be left out are there.
type unfolding struct {
	many  int
	whole bool
}

// unfold adds the places of an expression. Of two alternatives it takes the
// first.
func (u unfolding) unfold(read *syntax.Regexp, into []place) ([]place, bool) {
	if len(into) > mostPlaces {
		return nil, false
	}
	switch read.Op {
	case syntax.OpLiteral:
		for _, symbol := range read.Rune {
			into = append(into, place{symbol, symbol})
		}
	case syntax.OpCharClass:
		if len(read.Rune) == 0 {
			return nil, false
		}
		into = append(into, place(read.Rune))
	case syntax.OpAnyChar, syntax.OpAnyCharNotNL:
		into = append(into, place{' ', '~'})
	case syntax.OpNoMatch:
		return nil, false
	case syntax.OpCapture, syntax.OpAlternate:
		return u.unfold(read.Sub[0], into)
	case syntax.OpConcat:
		return u.each(read.Sub, 1, into)
	case syntax.OpStar:
		return u.each(read.Sub, u.outer(read), into)
	case syntax.OpPlus:
		return u.each(read.Sub, max(u.outer(read), 1), into)
	case syntax.OpQuest:
		if !u.whole {
			return into, true
		}
		return u.each(read.Sub, 1, into)
	case syntax.OpRepeat:
		times := max(u.outer(read), read.Min)
		if read.Max >= 0 {
			times = min(times, read.Max)
		}
		return u.each(read.Sub, times, into)
	case syntax.OpEmptyMatch, syntax.OpBeginLine, syntax.OpEndLine, syntax.OpBeginText, syntax.OpEndText,
		syntax.OpWordBoundary, syntax.OpNoWordBoundary:
		// These take no place. A value is held to the whole expression later.
	}
	return into, true
}

// outer is how many times a repeat is taken: once at most when it repeats
// another one, so ([a-z]+-)* gives two words rather than eight.
func (u unfolding) outer(read *syntax.Regexp) int {
	if repeatsInside(read.Sub[0]) {
		return min(u.many, 1)
	}
	return u.many
}

func repeatsInside(read *syntax.Regexp) bool {
	if read.Op == syntax.OpStar || read.Op == syntax.OpPlus || read.Op == syntax.OpRepeat && read.Max < 0 {
		return true
	}
	return slices.ContainsFunc(read.Sub, repeatsInside)
}

func (u unfolding) each(parts []*syntax.Regexp, times int, into []place) ([]place, bool) {
	var fits bool
	for range times {
		for _, part := range parts {
			if into, fits = u.unfold(part, into); !fits {
				return nil, false
			}
		}
	}
	return into, true
}

// asPattern is the places as a pattern of this build, and false when one of
// them cannot be written or none of them changes.
//
// A place that takes only some of the digits or letters is written as the first
// character it takes, so [1-9]\d{4} becomes 1####.
func asPattern(places []place) (string, bool) {
	if len(places) > values.LongestPattern {
		return "", false
	}
	pattern := make([]byte, 0, len(places))
	for _, one := range places {
		switch digit, letter := one.takesAll(digits), one.takesAll(capitals); {
		case digit && letter:
			pattern = append(pattern, '*')
		case digit:
			pattern = append(pattern, '#')
		case letter:
			pattern = append(pattern, '?')
		default:
			symbol, found := first(one)
			if !found || strings.ContainsRune(`#?*\`, symbol) {
				return "", false
			}
			pattern = append(pattern, byte(symbol))
		}
	}
	return string(pattern), true
}

// first is the first character of a place a person would use, in ASCII.
func first(one place) (rune, bool) {
	for _, symbol := range digits + capitals + small + marks {
		if one.takes(symbol) {
			return symbol, true
		}
	}
	for symbol := ' '; symbol <= '~'; symbol++ {
		if one.takes(symbol) {
			return symbol, true
		}
	}
	return 0, false
}

// mostSamples is how many values are written out for an expression.
const mostSamples = 10

// samples are values drawn from the places that keep the rules, each once. The
// draw is the same every time, so a recipe made twice is the same recipe.
func samples(places []place, asked rules) []string {
	from := seed.New("draft")
	var drawn []string
	for row := range int64(2 * mostSamples) {
		value := make([]rune, 0, len(places))
		for at, one := range places {
			alphabet := usable(one)
			if len(alphabet) == 0 {
				return nil
			}
			value = append(value, alphabet[from.IntN(seed.Coordinate{Entity: "draft", Field: number(at), Row: row,
				Purpose: "value"}, int64(len(alphabet)))])
		}
		if text := string(value); asked.takes(text) && !slices.Contains(drawn, text) {
			drawn = append(drawn, text)
		}
		if len(drawn) == mostSamples {
			break
		}
	}
	return drawn
}

// usable are the characters of a place worth drawing: its letters and digits,
// or whatever else it takes when it has none.
func usable(one place) []rune {
	var found []rune
	for _, symbol := range small + digits + capitals {
		if one.takes(symbol) {
			found = append(found, symbol)
		}
	}
	if len(found) > 0 {
		return found
	}
	if symbol, known := first(one); known {
		return []rune{symbol}
	}
	if len(one) > 0 {
		return []rune{one[0]}
	}
	return nil
}
