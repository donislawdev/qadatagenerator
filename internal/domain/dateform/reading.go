package dateform

import (
	"slices"
	"strings"
)

// Reading is a value taken apart by the pattern it was written by, so that one
// part of it can be changed and the rest left as it stands.
type Reading struct {
	pattern Pattern
	// texts is what stands in the value for each piece of the pattern.
	texts []string
}

// ReadValue takes a value apart, and says whether it is a real date or time
// written by this pattern. A day no calendar has is not one, and neither is a
// number written another way, such as 5 where the pattern writes 05.
func (p Pattern) ReadValue(value string) (Reading, bool) {
	if p.Number() {
		return Reading{}, false
	}
	read := Reading{pattern: p, texts: make([]string, len(p.pieces))}
	rest := value
	for at, held := range p.pieces {
		taken := p.take(at, held, rest)
		if taken == 0 {
			return Reading{}, false
		}
		read.texts[at], rest = rest[:taken], rest[taken:]
	}
	return read, rest == "" && read.real()
}

// take is how much of the start of a text one piece reads, or nothing when the
// text does not begin with it.
func (p Pattern) take(at int, held piece, text string) int {
	switch {
	case held.part == literal:
		return begins(text, held.text)
	case held.part == HalfDay:
		return begins(text, halves[0]) + begins(text, halves[1])
	case held.part == offset:
		return takeOffset(text)
	case held.named():
		return p.takeName(held, text)
	}
	return p.takeDigits(at, held, text)
}

// takeOffset is take for the UTC offset: the letter Z or hours and minutes.
func takeOffset(text string) int {
	if begins(text, "Z") > 0 {
		return 1
	}
	if _, is := ParseOffset(text[:min(len(text), len("+01:00"))]); is {
		return len("+01:00")
	}
	return 0
}

// takeName is take for the name of a month or of a day of the week.
func (p Pattern) takeName(held piece, text string) int {
	for _, language := range p.languages() {
		for _, name := range p.listOf(held, language) {
			if begins(text, name) > 0 {
				return len(name)
			}
		}
	}
	return 0
}

// takeDigits is take for a part written in digits.
func (p Pattern) takeDigits(at int, held piece, text string) int {
	width := held.width()
	if held.style == bare || held.style == bare12 {
		// At most one number in a run of digits has no width of its own
		// (tellsApart), so it is what the others leave.
		width = digitsAtStart(text) - p.widthAfter(at)
		if width < 1 || width > 2 || width == 2 && text[0] == '0' {
			return 0
		}
	}
	if len(text) < width || !digitsOnly(text[:width]) {
		return 0
	}
	return width
}

// languages are the languages the names of a value may be in.
func (p Pattern) languages() []Language {
	if p.english {
		return []Language{English}
	}
	return []Language{English, Polish}
}

// begins is how long a word is when a text begins with it, and nothing when it
// does not.
func begins(text, word string) int {
	if strings.HasPrefix(text, word) {
		return len(word)
	}
	return 0
}

// digitsAtStart is how many digits a text begins with.
func digitsAtStart(text string) int {
	count := 0
	for count < len(text) && text[count] >= '0' && text[count] <= '9' {
		count++
	}
	return count
}

// widthAfter is how many digits the pieces right after one write, up to the
// first of them that writes anything else.
func (p Pattern) widthAfter(at int) int {
	width := 0
	for _, held := range p.pieces[at+1:] {
		switch {
		case held.part == literal:
			digits := digitsAtStart(held.text)
			width += digits
			if digits < len(held.text) {
				return width
			}
		case held.named() || held.part == HalfDay || held.part == offset:
			return width
		default:
			width += held.width()
		}
	}
	return width
}

// real reports whether the parts of a value name a day and a time that exist.
// A part the pattern leaves out is taken as one that fits the others: with no
// year, 29 February is a day.
func (r Reading) real() bool {
	month, hasMonth := r.month()
	if hasMonth && (month < 1 || month > 12) {
		return false
	}
	if day, has := r.Number(Day); has && (day < 1 || day > r.daysInMonth()) {
		return false
	}
	if year, has := r.Number(Year); has && r.pattern.styleOf(Year) == padded && year < FirstYear {
		return false
	}
	least, most := 0, 23
	if style := r.pattern.styleOf(Hour); style == padded12 || style == bare12 {
		least, most = 1, 12
	}
	if hour, has := r.Number(Hour); has && (hour < least || hour > most) {
		return false
	}
	minute, _ := r.Number(Minute)
	second, _ := r.Number(Second)
	return minute < 60 && second < 60
}

// daysInMonth is how many days the month of a value can have, the most any
// month has when the value names none.
func (r Reading) daysInMonth() int {
	const leapYear = 2000
	month, hasMonth := r.month()
	if !hasMonth {
		return 31
	}
	year, hasYear := r.Number(Year)
	if !hasYear {
		return DaysIn(leapYear, month)
	}
	// The last two digits of a year tell a leap one from another in every
	// century but the ones that begin with a year like 1900, so 00 is read as
	// the leap year 2000.
	if r.pattern.styleOf(Year) == short {
		year += leapYear
	}
	return DaysIn(year, month)
}

// styleOf is how the pattern writes a part in digits.
func (p Pattern) styleOf(part Part) style {
	for _, held := range p.pieces {
		if held.part == part && !held.named() {
			return held.style
		}
	}
	return padded
}

// Number is a part of the value written in digits, and whether it has one. The
// year of a value that shows two digits is those two digits.
func (r Reading) Number(part Part) (int, bool) {
	for at, held := range r.pattern.pieces {
		if held.part == part && !held.named() {
			return number(r.texts[at]), true
		}
	}
	return 0, false
}

// month is the month of the value, in digits or by its name.
func (r Reading) month() (int, bool) {
	if month, has := r.Number(Month); has {
		return month, true
	}
	for at, held := range r.pattern.pieces {
		if held.part != Month {
			continue
		}
		for _, language := range r.pattern.languages() {
			if found := slices.Index(r.pattern.listOf(held, language), r.texts[at]); found >= 0 {
				return found + 1, true
			}
		}
	}
	return 0, false
}

// With is the value with other digits standing for one part, everything else as
// it was. The digits are written as they are given, so a part can be put out of
// the range it has.
func (r Reading) With(part Part, digits string) Reading {
	changed := Reading{pattern: r.pattern, texts: slices.Clone(r.texts)}
	for at, held := range r.pattern.pieces {
		if held.part == part && !held.named() {
			changed.texts[at] = digits
		}
	}
	return changed
}

// String is the value put together again.
func (r Reading) String() string { return strings.Join(r.texts, "") }

// DayPastMonth is the first day the month of the value never has, whatever the
// year: 30 for February, because a leap year has a 29th.
func (r Reading) DayPastMonth() int {
	const leapYear = 2000
	month, hasMonth := r.month()
	if !hasMonth {
		return 32
	}
	return DaysIn(leapYear, month) + 1
}

// TwelveHours reports whether the value shows its hour on a clock of twelve.
func (r Reading) TwelveHours() bool {
	style := r.pattern.styleOf(Hour)
	return style == padded12 || style == bare12
}

// DateBy is the value with its date written by another pattern of a date and
// everything else as it was, and whether that can be done. It cannot when the
// value does not show a day, a month and a year, or when its time stands inside
// its date.
//
// A year of two digits stays one, because nothing in the value says which
// century it is.
func (r Reading) DateBy(other Pattern) (string, bool) {
	day, hasDay := r.Number(Day)
	month, hasMonth := r.month()
	year, hasYear := r.Number(Year)
	first, last := r.pattern.dateSpan()
	if !hasDay || !hasMonth || !hasYear || first < 0 {
		return "", false
	}
	written := Pattern{text: other.text, kind: other.kind, english: other.english, pieces: slices.Clone(other.pieces)}
	if r.pattern.styleOf(Year) == short {
		year += 2000
		for at, held := range written.pieces {
			if held.part == Year {
				written.pieces[at].style = short
			}
		}
	}
	date := written.Write(Moment{Day: Calendar{Year: year, Month: month, Day: day}.Number()}, Voice{})
	return strings.Join(r.texts[:first], "") + date + strings.Join(r.texts[last+1:], ""), true
}

// dateSpan is the first and the last piece of the date, or -1 when a part of
// the time stands between them.
func (p Pattern) dateSpan() (first, last int) {
	first = slices.IndexFunc(p.pieces, func(held piece) bool { return held.part.ofDate() })
	if first < 0 {
		return -1, -1
	}
	for at, held := range p.pieces {
		if held.part.ofDate() {
			last = at
		}
	}
	for _, held := range p.pieces[first : last+1] {
		if !held.part.ofDate() && held.part != literal {
			return -1, -1
		}
	}
	return first, last
}
