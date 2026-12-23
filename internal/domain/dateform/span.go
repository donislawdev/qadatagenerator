package dateform

import "slices"

// Range is the moments values are drawn from: the days between two of them and,
// on each of those days, the seconds between two, both ends included.
//
// A second is included whole, so a pattern that writes milliseconds gives the
// last one of them up to .999.
type Range struct {
	FirstDay, LastDay       int
	FirstSecond, LastSecond int
	// Edges keeps only the days programs handling dates go wrong on (edgeDay).
	Edges bool
}

// days and seconds are how many of each the range spans.
func (r Range) days() int64    { return int64(r.LastDay - r.FirstDay + 1) }
func (r Range) seconds() int64 { return int64(r.LastSecond - r.FirstSecond + 1) }

// Distinct is every value a pattern writes over a range, each of them once and
// the earliest first.
//
// # Why the values are counted and not the moments
//
// MM/YYYY writes one text for every day of a month, and HH one for every second
// of an hour. A unique column holds no more rows than there are texts, and a
// plan that counted days would promise rows the run cannot write.
type Distinct struct {
	pattern       Pattern
	over          Range
	days, seconds axis
	millis        int64
}

// axis is the days or the seconds that stand for one text each: every one a
// step apart, or a list where the texts do not follow each other evenly.
type axis struct {
	first, step int
	count       int64
	listed      []int32
}

// at is the one at a place.
func (a axis) at(index int64) int {
	if a.listed != nil {
		return int(a.listed[index])
	}
	return a.first + int(index)*a.step
}

// evenly is the axis of every step from the one holding first to the one
// holding last. Neither is negative where a step is more than one.
func evenly(first, last, step int) axis {
	if step == 1 {
		return axis{first: first, step: 1, count: int64(last-first) + 1}
	}
	return axis{first: first / step * step, step: step, count: int64(last/step-first/step) + 1}
}

// one is the axis of a pattern that writes no part of it.
func one(value int) axis { return axis{first: value, step: 1, count: 1} }

// Over is what the pattern writes over a range.
//
// It costs one step for every day of a range whose dates are not all written
// whole, at most about four million of them, so a caller that asks for each
// value keeps the answer.
func (p Pattern) Over(r Range) Distinct {
	found := Distinct{pattern: p, over: r, days: p.daysOver(r), seconds: p.secondsOver(r), millis: 1}
	if p.shows(Milli) || p.shows(sinceMillis) {
		found.millis = 1000
	}
	return found
}

// Size is how many values there are.
func (d Distinct) Size() int64 { return d.days.count * d.seconds.count * d.millis }

// At is the moment of the value at a place from nought to Size-1.
func (d Distinct) At(index int64) Moment {
	milli := index % d.millis
	index /= d.millis
	return Moment{Day: d.days.at(index / d.seconds.count), Second: d.seconds.at(index % d.seconds.count),
		Milli: int(milli)}
}

// Draw is one moment out of the range. Each draw is asked for a number below a
// bound, one for the day, one for the second and one for the millisecond.
//
// # Why the draws are bound by the range and not by the values
//
// So that one seed gives one moment in every pattern that writes a date whole,
// and over a whole day in every pattern of a time: a person who changes
// YYYY-MM-DD HH:mm:ss to DD.MM.YYYY HH:mm sees the moments they had. The draw is
// made among the days or the seconds of the range and then carried to the place
// it has among the values.
//
// A pattern that writes a part of a date, such as MM/YYYY or DD, gives each of
// its values as often as any other instead, the month and the hour a range ends
// in included. Taking the month of a drawn day would leave the hour 16 out of
// nearly every column that asks for 08:00 to 16:00.
func (d Distinct) Draw(day, second, milli func(bound int64) int64) Moment {
	drawn := Moment{
		Day:    d.days.at(scaled(day, d.over.days(), d.days.count)),
		Second: d.seconds.at(scaled(second, d.over.seconds(), d.seconds.count)),
	}
	if d.millis > 1 {
		drawn.Milli = int(milli(d.millis))
	}
	return drawn
}

// scaled draws below a span and carries the draw to a place among count.
func scaled(draw func(bound int64) int64, span, count int64) int64 {
	if count == 1 {
		return 0
	}
	return draw(span) * count / span
}

// daysOver are the days that write one date each.
func (p Pattern) daysOver(r Range) axis {
	shown := p.dateShown()
	switch {
	case !shown.any():
		return one(r.FirstDay)
	case r.Edges:
		return shown.listed(r, edgeDay)
	case shown.whole():
		return evenly(r.FirstDay, r.LastDay, 1)
	}
	return shown.listed(r, func(Range, int, Calendar) bool { return true })
}

// dateShown is what of a date a pattern writes, which is what tells two of its
// dates apart.
type dateShown struct{ year, yearCut, month, day, weekday bool }

func (p Pattern) dateShown() dateShown {
	every := p.Number()
	return dateShown{
		year:    every || p.shows(Year) && p.styleOf(Year) == padded,
		yearCut: p.shows(Year) && p.styleOf(Year) == short,
		month:   every || p.shows(Month), day: every || p.shows(Day), weekday: p.shows(Weekday),
	}
}

func (s dateShown) any() bool   { return s.year || s.yearCut || s.month || s.day || s.weekday }
func (s dateShown) whole() bool { return s.year && s.month && s.day }

// code is one number for each date the pattern tells apart, below codes.
func (s dateShown) code(on Calendar, weekday, firstYear int) int {
	code := 0
	switch {
	case s.year:
		code = on.Year - firstYear
	case s.yearCut:
		code = on.Year % 100
	}
	code *= 12 * 31 * 7
	if s.month {
		code += (on.Month - 1) * 31 * 7
	}
	if s.day {
		code += (on.Day - 1) * 7
	}
	if s.weekday {
		code += weekday
	}
	return code
}

// listed goes through the days of a range and keeps the first one of each date
// the pattern tells apart, among the days a rule lets in.
func (s dateShown) listed(r Range, let func(Range, int, Calendar) bool) axis {
	last := r.LastDay
	if !s.year && !r.Edges {
		// Without the whole year a date comes round again every 400 years, the
		// day of the week included.
		last = min(last, r.FirstDay+cycle-1)
	}
	on := DayOf(r.FirstDay)
	firstYear := on.Year
	years := 100
	if s.year {
		years = DayOf(last).Year - firstYear + 1
	}
	seen := make([]uint64, years*12*31*7/64+1)
	kept := []int32{}
	for number := r.FirstDay; number <= last; number++ {
		if let(r, number, on) {
			code := s.code(on, weekdayOf(number), firstYear)
			if seen[code/64]&(1<<(code%64)) == 0 {
				seen[code/64] |= 1 << (code % 64)
				kept = append(kept, int32(number))
			}
		}
		on = on.next()
	}
	return axis{count: int64(len(kept)), listed: slices.Clip(kept)}
}

// next is the day after this one.
func (c Calendar) next() Calendar {
	switch {
	case c.Day < DaysIn(c.Year, c.Month):
		c.Day++
	case c.Month < 12:
		c.Month, c.Day = c.Month+1, 1
	default:
		c.Year, c.Month, c.Day = c.Year+1, 1, 1
	}
	return c
}

// edgeDay reports whether a day is one programs handling dates go wrong on.
//
// They are the first and the last day of a month, which the ends of a year are
// two of, 28 February of a leap year beside the 29th and the 1st the first rule
// lets in, and the two days around the moment a count of seconds kept in 32 bits
// runs out, 03:14:07 UTC on 19 January 2038. Both ends of the range are in as
// well, so a range always has at least one.
func edgeDay(r Range, number int, on Calendar) bool {
	switch {
	case number == r.FirstDay || number == r.LastDay:
		return true
	case on.Day == 1 || on.Day == DaysIn(on.Year, on.Month):
		return true
	case on.Month == 2 && on.Day == 28:
		return true
	}
	return on.Year == 2038 && on.Month == 1 && (on.Day == 19 || on.Day == 20)
}

// secondsOver are the seconds of a day that write one time each.
func (p Pattern) secondsOver(r Range) axis {
	shown := p.timeShown()
	if step := shown.step(); step > 0 {
		return evenly(r.FirstSecond, r.LastSecond, step)
	}
	if !shown.any() {
		return one(r.FirstSecond)
	}
	seen := make([]bool, secondsDay)
	kept := []int32{}
	for second := r.FirstSecond; second <= r.LastSecond; second++ {
		if code := shown.code(second); !seen[code] {
			seen[code] = true
			kept = append(kept, int32(second))
		}
	}
	return axis{count: int64(len(kept)), listed: slices.Clip(kept)}
}

// timeShown is what of a time a pattern writes. An hour of twelve and the half
// of the day are together an hour of twenty four.
type timeShown struct{ hour, hourTwelve, half, minute, second bool }

func (p Pattern) timeShown() timeShown {
	every := p.Number()
	twelve := p.styleOf(Hour) == padded12 || p.styleOf(Hour) == bare12
	return timeShown{
		hour:       every || p.shows(Hour) && (!twelve || p.shows(HalfDay)),
		hourTwelve: p.shows(Hour) && twelve && !p.shows(HalfDay),
		half:       p.shows(HalfDay),
		minute:     every || p.shows(Minute), second: every || p.shows(Second),
	}
}

func (s timeShown) any() bool { return s.hour || s.hourTwelve || s.half || s.minute || s.second }

// step is how many seconds one text stands for where the texts of a day follow
// each other evenly, and nothing where they do not.
func (s timeShown) step() int {
	switch {
	case s.hour && s.minute && s.second:
		return 1
	case s.hour && s.minute:
		return 60
	case s.hour && !s.second:
		return 3600
	}
	return 0
}

// code is one number for each time the pattern tells apart, below the seconds
// of a day.
func (s timeShown) code(second int) int {
	code, hour := 0, second/3600
	switch {
	case s.hour:
		code = hour
	case s.hourTwelve:
		code = hour % 12
	case s.half:
		code = hour / 12
	}
	code *= 3600
	if s.minute {
		code += second / 60 % 60 * 60
	}
	if s.second {
		code += second % 60
	}
	return code
}
