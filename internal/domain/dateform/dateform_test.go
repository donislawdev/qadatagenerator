package dateform_test

import (
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/donislawdev/qadatagenerator/internal/domain/dateform"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// read takes a pattern the test knows is one.
func read(t testing.TB, text string, kind dateform.Kind) dateform.Pattern {
	t.Helper()
	pattern, err := dateform.Read(text, kind)
	if err != nil {
		t.Fatalf("%q was refused as a %s: %v", text, kind, err)
	}
	return pattern
}

// at is a moment by its calendar and its clock.
func at(year, month, day, hour, minute, second, milli int) dateform.Moment {
	return dateform.Moment{Day: dateform.Calendar{Year: year, Month: month, Day: day}.Number(),
		Second: hour*3600 + minute*60 + second, Milli: milli}
}

// The calendar is checked against the one of the standard library on every day
// it has, which a package of the domain may not import and a test may.
func TestEveryDayMatchesTheCalendarOfTheStandardLibrary(t *testing.T) {
	first := dateform.Calendar{Year: dateform.FirstYear, Month: 1, Day: 1}.Number()
	last := dateform.Calendar{Year: dateform.LastYear, Month: 12, Day: 31}.Number()
	when := time.Date(dateform.FirstYear, time.January, 1, 0, 0, 0, 0, time.UTC)
	if got := when.Unix() / 86400; int64(first) != got {
		t.Fatalf("the first day is number %d and the library counts %d", first, got)
	}
	for number := first; number <= last; number++ {
		year, month, day := when.Date()
		want := dateform.Calendar{Year: year, Month: int(month), Day: day}
		if got := dateform.DayOf(number); got != want || want.Number() != number || !want.Real() {
			t.Fatalf("day %d reads as %v and counts back to %d, and the library says %v", number, got, want.Number(), want)
		}
		when = when.AddDate(0, 0, 1)
	}
	if year, _, _ := when.Date(); year != dateform.LastYear+1 {
		t.Fatalf("the walk ended in %d", year)
	}
}

func TestDaysThatDoNotExistAreNotReal(t *testing.T) {
	for _, text := range []string{"2026-02-29", "1900-02-29", "2026-04-31", "2026-13-01", "2026-00-10", "2026-01-00",
		"0000-01-01", "2026-1-01", "2026/01/01", "26-01-01", "", "2026-01-01 ", "+026-01-01", "2026-01-0x"} {
		if day, is := dateform.ParseDay(text); is {
			t.Errorf("%q was read as the day %v", text, day)
		}
	}
	for _, text := range []string{"2000-02-29", "2024-02-29", "0001-01-01", "9999-12-31"} {
		if day, is := dateform.ParseDay(text); !is || day.String() != text {
			t.Errorf("%q was read as %v, %v", text, day, is)
		}
	}
}

func TestAClockAndAnOffsetAreReadOrRefused(t *testing.T) {
	clocks := map[string]int{"00:00": 0, "08:05": 8*3600 + 300, "23:59:59": dateform.LastSecond, "12:00:01": 43201}
	for text, want := range clocks {
		if got, is := dateform.ParseClock(text); !is || got != want {
			t.Errorf("%q was read as %d, %v", text, got, is)
		}
	}
	for _, text := range []string{"24:00", "8:05", "08:60", "08:05:60", "08.05", "08:05:", "", "0805", "08:05:0x", "-8:05"} {
		if got, is := dateform.ParseClock(text); is {
			t.Errorf("%q was read as %d", text, got)
		}
	}
	offsets := map[string]int{"+00:00": 0, "-00:00": 0, "+01:00": 60, "-03:30": -210, "+14:00": 840, "-12:00": -720}
	for text, want := range offsets {
		if got, is := dateform.ParseOffset(text); !is || got != want {
			t.Errorf("%q was read as %d, %v", text, got, is)
		}
	}
	for _, text := range []string{"+14:01", "-12:01", "+1:00", "01:00", "+01.00", "Z", "", "+01:60", "+0100"} {
		if got, is := dateform.ParseOffset(text); is {
			t.Errorf("%q was read as %d", text, got)
		}
	}
}

func TestWhatEachPatternWrites(t *testing.T) {
	evening := at(2026, 12, 31, 14, 5, 9, 123)
	midnight := at(2026, 3, 4, 0, 0, 0, 0)
	noon := at(2026, 3, 4, 12, 0, 0, 7)
	english, polish := dateform.Voice{}, dateform.Voice{Language: dateform.Polish}
	for _, each := range []struct {
		pattern string
		kind    dateform.Kind
		when    dateform.Moment
		voice   dateform.Voice
		want    string
	}{
		{"YYYY-MM-DD", dateform.Date, evening, english, "2026-12-31"},
		{"yyyy-MM-dd", dateform.Date, evening, english, "2026-12-31"},
		{"D/M/YY", dateform.Date, midnight, english, "4/3/26"},
		{"YYYYMMDD", dateform.Date, midnight, english, "20260304"},
		{"D MMMM YYYY", dateform.Date, evening, english, "31 December 2026"},
		{"D MMMM YYYY", dateform.Date, evening, polish, "31 grudnia 2026"},
		{"MMMM YYYY", dateform.Date, evening, polish, "grudzie\u0144 2026"},
		{"DD MMM YYYY", dateform.Date, evening, polish, "31 gru 2026"},
		{"dddd, D MMMM", dateform.Date, evening, polish, "czwartek, 31 grudnia"},
		{"ddd", dateform.Date, evening, polish, "czw."},
		{"D MMMM YYYY 'r.'", dateform.Date, evening, polish, "31 grudnia 2026 r."},
		{"YYYY\u5e74M\u6708D\u65e5", dateform.Date, midnight, english, "2026\u5e743\u67084\u65e5"},
		{"HH:mm:ss.SSS", dateform.Time, evening, english, "14:05:09.123"},
		{"HH:mm:ss.SSS", dateform.Time, noon, english, "12:00:00.007"},
		{"hh:mm A", dateform.Time, evening, english, "02:05 PM"},
		{"h:mm A", dateform.Time, midnight, english, "12:00 AM"},
		{"h:mm A", dateform.Time, noon, english, "12:00 PM"},
		{"H 'o''clock'", dateform.Time, evening, english, "14 o'clock"},
		{"Hmm", dateform.Time, at(2026, 1, 1, 9, 5, 0, 0), english, "905"},
		{"YYYY-MM-DDTHH:mm:ssZ", dateform.DateTime, evening, english, "2026-12-31T14:05:09Z"},
		{"YYYY-MM-DD'T'HH:mm:ss.SSSZ", dateform.DateTime, evening, dateform.Voice{Offset: 60}, "2026-12-31T14:05:09.123+01:00"},
		{"YYYY-MM-DDTHH:mm:ssZ", dateform.DateTime, evening, dateform.Voice{Offset: -210}, "2026-12-31T14:05:09-03:30"},
		// The example of RFC 9110, section 5.6.7, and the same moment counted
		// from 1970, which `date -u -d` gives as well.
		{"http", dateform.DateTime, at(1994, 11, 6, 8, 49, 37, 0), polish, "Sun, 06 Nov 1994 08:49:37 GMT"},
		{"unix", dateform.DateTime, at(1994, 11, 6, 8, 49, 37, 0), english, "784111777"},
		{"unix_ms", dateform.DateTime, at(1994, 11, 6, 8, 49, 37, 5), english, "784111777005"},
		{"unix", dateform.DateTime, at(1969, 12, 31, 23, 59, 59, 0), english, "-1"},
		{"unix", dateform.DateTime, at(2038, 1, 19, 3, 14, 7, 0), english, "2147483647"},
	} {
		if got := read(t, each.pattern, each.kind).Write(each.when, each.voice); got != each.want {
			t.Errorf("%s writes %q, and %q was wanted", each.pattern, got, each.want)
		}
	}
}

func TestAPatternWritesWhatTheStandardLibraryWrites(t *testing.T) {
	same := map[string]string{
		"YYYY-MM-DD HH:mm:ss.SSS": "2006-01-02 15:04:05.000", "DD.MM.YYYY HH:mm": "02.01.2006 15:04",
		"M/D/YY h:mm:ss A": "1/2/06 3:04:05 PM", "dddd, D MMMM YYYY hh A": "Monday, 2 January 2006 03 PM",
		"ddd DD MMM YYYY HH:mm:ss": "Mon 02 Jan 2006 15:04:05", "http": "Mon, 02 Jan 2006 15:04:05 GMT",
	}
	for pattern, layout := range same {
		held := read(t, pattern, dateform.DateTime)
		for step := range 4000 {
			when := time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, step*913).
				Add(time.Duration(step*7919%86400)*time.Second + time.Duration(step%1000)*time.Millisecond)
			hour, minute, second := when.Clock()
			year, month, day := when.Date()
			moment := at(year, int(month), day, hour, minute, second, when.Nanosecond()/1e6)
			if got, want := held.Write(moment, dateform.Voice{}), when.Format(layout); got != want {
				t.Fatalf("%s writes %q and the library writes %q", pattern, got, want)
			}
		}
	}
}

// refusals is every way a pattern is turned down: what stands in the reason and
// what stands in the advice.
var refusals = []struct {
	pattern      string
	kind         dateform.Kind
	why, instead string
}{
	{"", dateform.Date, "is empty", "DD.MM.YYYY"},
	{"   ", dateform.Time, "is empty", "HH:mm"},
	{strings.Repeat("-", 65), dateform.Date, "65 characters", "64"},
	{"YYYY\tMM", dateform.Date, "does not print", "YYYY"},
	{"YYYY\xffMM", dateform.Date, "does not print", "YYYY"},
	{"=YYYY", dateform.Date, "formula", "begin"},
	{"'=1+1' YYYY", dateform.Date, "formula", "begin"},
	{"YYYY-mm-DD", dateform.Date, "minutes, and a date has none", "MM in capital"},
	{"HH:MM", dateform.Time, "the month, and a time of day has none", "mm in small"},
	{"YYYY-MM-DD HH:MM", dateform.DateTime, "holds MM, which is the month, among the parts of the time", "mm in small"},
	{"YYYY-mm-DD", dateform.DateTime, "holds mm, which is minutes, among the parts of the date", "MM in capital"},
	{"YYYY-mm-DD HH:mm", dateform.DateTime, "minutes, among the parts of the date", "MM in capital"},
	{"DD.mm.YYYY HH:MM", dateform.DateTime, "minutes, among the parts of the date", "MM in capital"},
	{"HH:MM 'on' DD.mm.YYYY", dateform.DateTime, "minutes, among the parts of the date", "MM in capital"},
	{"dddd h:M A", dateform.DateTime, "holds M, which is the month, among the parts of the time", "mm in small"},
	{"MM/DD/YYYY HH:mm MM.YYYY", dateform.DateTime, "the month twice", "leave one"},
	{"YYYY YY", dateform.Date, "the year twice", "leave one"},
	{"HH hh A", dateform.Time, "the hour twice", "leave one"},
	{"YYYY-MM-DD HH:mm:SS", dateform.DateTime, "holds SS", "seconds are ss"},
	{"EEEE, d MMMM", dateform.Date, "holds EEEE", "dddd"},
	{"HH:mm tt", dateform.Time, "holds tt", "AM or PM is A"},
	{"YYYY-MM-DDTHH:mm:ssXXX", dateform.DateTime, "holds XXX", "offset is Z"},
	{"%Y-%m-%d", dateform.Date, "holds Y,", "the year is YYYY"},
	{"DDD", dateform.Date, "holds DDD", "D for the day"},
	{"MMMMM", dateform.Date, "holds MMMMM", "MMMM"},
	{"D MMMM YYYY r.", dateform.Date, "holds r", "'text'"},
	{"D MMMM 'at", dateform.Date, "never closes", "close it"},
	{"YYYY-MM-DD HH", dateform.Date, "the hour, and a date has none", "datetime"},
	{"YYYY-MM-DDZ", dateform.Date, "the UTC offset, and a date has none", "leave Z out"},
	{"HH:mmZ", dateform.Time, "the UTC offset, and a time of day has none", "datetime"},
	{"DD HH:mm", dateform.Time, "the day, and a time of day has none", "datetime"},
	{"YYYY-MM-DD", dateform.DateTime, "a date and no time", "generator date"},
	{"HH:mm:ss", dateform.DateTime, "a time and no date", "generator time"},
	{"'week'", dateform.Date, "no part of a date", "YYYY"},
	{"--T--", dateform.DateTime, "begins with", "begin"},
	{"T--", dateform.DateTime, "no part of a date with a time", "YYYY"},
	{"MD", dateform.Date, "no mark between them", "MM and DD"},
	{"D1M", dateform.Date, "no mark between them", "DD and MM"},
	{"YYYYMDHH h", dateform.DateTime, "the hour twice", "leave one"},
	{"unix", dateform.Date, "a format of a date with a time", "datetime"},
	{"http", dateform.Time, "a format of a date with a time", "HH:mm"},
	{"Unix", dateform.DateTime, "holds U", "YYYY"},
}

func TestAPatternNoValueCouldFollowIsRefused(t *testing.T) {
	for _, each := range refusals {
		_, err := dateform.Read(each.pattern, each.kind)
		if err == nil {
			t.Errorf("%q was taken as a %s", each.pattern, each.kind)
			continue
		}
		if !strings.Contains(err.Error(), each.why) {
			t.Errorf("%q is refused with %q, which does not say %q", each.pattern, err, each.why)
		}
		if instead := fault.InsteadOf(err); !strings.Contains(instead, each.instead) {
			t.Errorf("%q is refused with the advice %q, which does not say %q", each.pattern, instead, each.instead)
		}
	}
}

// tried are patterns that tell their values apart in every way there is, with
// the kind of each.
var tried = map[string]dateform.Kind{
	"YYYY-MM-DD": dateform.Date, "DD.MM.YY": dateform.Date, "MM/YYYY": dateform.Date, "YYYY": dateform.Date,
	"MM": dateform.Date, "D": dateform.Date, "dddd": dateform.Date, "ddd D": dateform.Date, "D MMMM": dateform.Date,
	"YY MMM": dateform.Date, "YYYY dddd": dateform.Date, "DMMYYYY": dateform.Date, "MMMM D, YYYY": dateform.Date,
	"HH:mm:ss": dateform.Time, "HH:mm": dateform.Time, "H": dateform.Time, "hh:mm A": dateform.Time, "h": dateform.Time,
	"A": dateform.Time, "mm:ss": dateform.Time, "ss": dateform.Time, "h:mm:ss": dateform.Time, "HH ss": dateform.Time,
	"A mm": dateform.Time, "YYYY-MM-DD HH:mm": dateform.DateTime, "MM/YYYY h A": dateform.DateTime,
	"dddd HH": dateform.DateTime, "http": dateform.DateTime, "unix": dateform.DateTime,
	"YYYYMMDDHHmm": dateform.DateTime, "HH:mm MM/DD": dateform.DateTime, "D MMM HH:mm": dateform.DateTime,
}

// spans are ranges small enough to write every moment of.
func spans() []dateform.Range {
	leap, end := at(2024, 2, 27, 0, 0, 0, 0).Day, at(2025, 12, 30, 0, 0, 0, 0).Day
	rollover := at(2038, 1, 1, 0, 0, 0, 0).Day
	return []dateform.Range{
		{FirstDay: leap, LastDay: leap, FirstSecond: 0, LastSecond: 0},
		{FirstDay: leap, LastDay: leap + 3, FirstSecond: 12*3600 - 2, LastSecond: 13*3600 + 61},
		{FirstDay: end, LastDay: end + 40, FirstSecond: 30, LastSecond: 95},
		{FirstDay: leap, LastDay: end + 3, FirstSecond: 3599, LastSecond: 3600},
		{FirstDay: rollover, LastDay: rollover + 30, FirstSecond: 5, LastSecond: 9, Edges: true},
	}
}

func TestAPatternGivesEachOfItsValuesOnceAndNoOther(t *testing.T) {
	voice := dateform.Voice{Language: dateform.Polish}
	for text, kind := range tried {
		pattern := read(t, text, kind)
		for number, over := range spans() {
			written := map[string]bool{}
			for day := over.FirstDay; day <= over.LastDay; day++ {
				if over.Edges && !edge(over, day) {
					continue
				}
				for second := over.FirstSecond; second <= over.LastSecond; second++ {
					written[pattern.Write(dateform.Moment{Day: day, Second: second}, voice)] = true
				}
			}
			compareDistinct(t, fmt.Sprintf("%s over range %d", text, number), pattern, over, voice, written)
		}
	}
}

// edge is the rule for an edge day, written here a second time from its
// description so that the test does not ask the code about itself.
func edge(over dateform.Range, number int) bool {
	day := dateform.DayOf(number)
	tomorrow := dateform.DayOf(number + 1)
	return number == over.FirstDay || number == over.LastDay || day.Day == 1 || tomorrow.Day == 1 ||
		day.Month == 2 && day.Day == 28 || strings.HasPrefix(day.String(), "2038-01-19") ||
		strings.HasPrefix(day.String(), "2038-01-20")
}

// compareDistinct holds what a pattern says it gives to what it was seen to
// give.
func compareDistinct(t testing.TB, where string, pattern dateform.Pattern, over dateform.Range, voice dateform.Voice,
	written map[string]bool) {
	t.Helper()
	distinct := pattern.Over(over)
	if distinct.Size() != int64(len(written)) {
		t.Errorf("%s: %d values are promised and %d were written", where, distinct.Size(), len(written))
		return
	}
	given := map[string]bool{}
	for index := range distinct.Size() {
		value := pattern.Write(distinct.At(index), voice)
		if given[value] || !written[value] {
			t.Errorf("%s: value %d is %q, given before: %v, in the range: %v", where, index, value, given[value], written[value])
			return
		}
		given[value] = true
	}
}

func TestMillisecondsMultiplyTheValues(t *testing.T) {
	over := dateform.Range{FirstSecond: 10, LastSecond: 11}
	distinct := read(t, "HH:mm:ss.SSS", dateform.Time).Over(over)
	if distinct.Size() != 2000 {
		t.Fatalf("two seconds hold %d milliseconds", distinct.Size())
	}
	if last := distinct.At(1999); last.Second != 11 || last.Milli != 999 {
		t.Errorf("the last one is %+v", last)
	}
}

func TestTheWholeCalendarIsCounted(t *testing.T) {
	whole := dateform.Range{FirstDay: at(1, 1, 1, 0, 0, 0, 0).Day, LastDay: at(9999, 12, 31, 0, 0, 0, 0).Day,
		LastSecond: dateform.LastSecond}
	for text, want := range map[string]int64{"YYYY-MM-DD": 3652059, "MM/YYYY": 9999 * 12, "YYYY": 9999, "MM": 12,
		"DD.MM": 366, "DD.MM.YY": 36525, "dddd": 7} {
		if got := read(t, text, dateform.Date).Over(whole).Size(); got != want {
			t.Errorf("%s gives %d values over every year, and %d were wanted", text, got, want)
		}
	}
	if got := read(t, "unix_ms", dateform.DateTime).Over(whole).Size(); got != 3652059*86400*1000 {
		t.Errorf("every millisecond is %d values", got)
	}
}

func TestADrawStaysInTheRangeAndReachesBothEnds(t *testing.T) {
	over := dateform.Range{FirstDay: 100, LastDay: 109, FirstSecond: 8 * 3600, LastSecond: 16 * 3600}
	distinct := read(t, "YYYY-MM-DD HH", dateform.DateTime).Over(over)
	hours, days := map[int]int{}, map[int]int{}
	const draws = 28801
	for place := range int64(draws) {
		drawn := distinct.Draw(func(bound int64) int64 { return place % bound },
			func(bound int64) int64 { return place % bound }, func(int64) int64 { t.Error("no millisecond was asked for"); return 0 })
		hours[drawn.Second/3600]++
		days[drawn.Day]++
	}
	if len(days) != 10 || days[100] == 0 || days[109] == 0 {
		t.Errorf("the days drawn are %v", days)
	}
	for hour := 8; hour <= 16; hour++ {
		if share := hours[hour]; share < draws/9-1 || share > draws/9+1 {
			t.Errorf("the hour %d was drawn %d times out of %d", hour, share, draws)
		}
	}
	if len(hours) != 9 {
		t.Errorf("the hours drawn are %v", hours)
	}
}

func TestTheWidestValueIsAsLongAsAnyOther(t *testing.T) {
	day := func(year, month, day int) int { return at(year, month, day, 0, 0, 0, 0).Day }
	ranges := append(spans(),
		dateform.Range{FirstDay: day(2026, 1, 1), LastDay: day(2032, 12, 31), LastSecond: 23*3600 + 1},
		// The longest date is on the first day and the longest hour is the last
		// second, and nothing in between has both.
		dateform.Range{FirstDay: day(2026, 9, 30), LastDay: day(2026, 10, 1), FirstSecond: 10*3600 - 1, LastSecond: 10*3600 + 5},
		dateform.Range{FirstDay: day(2026, 1, 1), LastDay: day(2070, 12, 31), LastSecond: 1, Edges: true})
	for text, kind := range tried {
		pattern := read(t, text, kind)
		for number, over := range ranges {
			voice := dateform.Voice{Language: dateform.Polish}
			if number%2 == 0 {
				voice.Language = dateform.English
			}
			distinct := pattern.Over(over)
			widest := utf8.RuneCountInString(distinct.Widest(voice, utf8.RuneCountInString))
			longest := 0
			// A short range is walked whole. A long one is sampled, which is
			// enough to meet a value of each length.
			stride := distinct.Size()/20011 + 1
			for index := int64(0); index < distinct.Size(); index += stride {
				longest = max(longest, utf8.RuneCountInString(pattern.Write(distinct.At(index), voice)))
			}
			if widest != longest {
				t.Errorf("%s: the widest is said to have %d characters and the longest written has %d", text, widest, longest)
			}
		}
	}
}

// readsBack stops the test unless a moment written by a pattern is read back as
// the text it was written as, with the day it was written from.
func readsBack(t *testing.T, pattern dateform.Pattern, when dateform.Moment, language dateform.Language) {
	t.Helper()
	value := pattern.Write(when, dateform.Voice{Language: language})
	got, is := pattern.ReadValue(value)
	if !is || got.String() != value {
		t.Fatalf("%s: %q was read as %q, %v", pattern, value, got, is)
	}
	if shown, has := got.Number(dateform.Day); has && shown != dateform.DayOf(when.Day).Day {
		t.Fatalf("%s: the day of %q was read as %d", pattern, value, shown)
	}
}

func TestAValueReadsBackAndEveryPartOfItCanBeChanged(t *testing.T) {
	for text, kind := range tried {
		pattern := read(t, text, kind)
		if pattern.Number() {
			if _, is := pattern.ReadValue("1"); is {
				t.Errorf("%s: a number of seconds was read as a date", text)
			}
			continue
		}
		for day := at(2024, 1, 1, 0, 0, 0, 0).Day; day < at(2025, 1, 1, 0, 0, 0, 0).Day; day++ {
			when := dateform.Moment{Day: day, Second: (day * 7919) % 86400}
			readsBack(t, pattern, when, dateform.English)
			readsBack(t, pattern, when, dateform.Polish)
		}
	}
}

func TestAValueThatIsNoDateIsNotRead(t *testing.T) {
	for _, each := range []struct {
		pattern string
		kind    dateform.Kind
		values  []string
	}{
		{"YYYY-MM-DD", dateform.Date, []string{"", "2026-02-30", "2025-02-29", "2026-13-01", "0000-01-01", "2026-1-01",
			"2026-01-011", "2026-01-01 ", " 2026-01-01", "2026/01/01", "null"}},
		{"DD.MM.YY", dateform.Date, []string{"29.02.25", "30.02.24", "00.01.24"}},
		{"D.M", dateform.Date, []string{"05.1", "30.2", "1.13", "123.1", ".1"}},
		{"D MMMM YYYY", dateform.Date, []string{"31 kwietnia 2026", "31 Foo 2026", "31  May 2026", "30 February 2024"}},
		{"HH:mm:ss", dateform.Time, []string{"24:00:00", "12:60:00", "12:00:60", "12:00"}},
		{"h:mm A", dateform.Time, []string{"0:10 AM", "13:10 PM", "1:10 XM", "1:10"}},
		{"YYYY-MM-DDTHH:mmZ", dateform.DateTime, []string{"2026-01-01T10:00", "2026-01-01T10:00+15:00", "2026-01-01T10:00z"}},
	} {
		pattern := read(t, each.pattern, each.kind)
		for _, value := range each.values {
			if got, is := pattern.ReadValue(value); is {
				t.Errorf("%s: %q was read as %q", each.pattern, value, got)
			}
		}
	}
}

func TestADateIsWrittenAnotherWayAndTheRestStays(t *testing.T) {
	american := read(t, "MM/DD/YYYY", dateform.Date)
	for _, each := range []struct {
		pattern     string
		kind        dateform.Kind
		value, want string
	}{
		{"YYYY-MM-DD", dateform.Date, "2026-03-04", "03/04/2026"},
		{"DD.MM.YY", dateform.Date, "31.12.26", "12/31/26"},
		{"D MMMM YYYY 'r.'", dateform.Date, "31 grudnia 2026 r.", "12/31/2026 r."},
		{"YYYY-MM-DDTHH:mm:ssZ", dateform.DateTime, "2026-12-31T14:05:09+01:00", "12/31/2026T14:05:09+01:00"},
		{"http", dateform.DateTime, "Sun, 06 Nov 1994 08:49:37 GMT", "11/06/1994 08:49:37 GMT"},
		{"HH:mm DD.MM.YYYY", dateform.DateTime, "14:05 29.02.2024", "14:05 02/29/2024"},
		{"MM/YYYY", dateform.Date, "03/2026", ""},
		{"DD.MM", dateform.Date, "04.03", ""},
		{"DD HH MM.YYYY", dateform.DateTime, "04 12 03.2026", ""},
	} {
		got, is := read(t, each.pattern, each.kind).ReadValue(each.value)
		if !is {
			t.Errorf("%s does not read %q", each.pattern, each.value)
			continue
		}
		if written, can := got.DateBy(american); written != each.want || can != (each.want != "") {
			t.Errorf("%s: %q became %q, %v, and %q was wanted", each.pattern, each.value, written, can, each.want)
		}
	}
}

func TestThePartsOfAPatternAreToldApart(t *testing.T) {
	for _, each := range []struct {
		pattern                         string
		kind                            dateform.Kind
		names, offset, number, fraction bool
	}{
		{"YYYY-MM-DD", dateform.Date, false, false, false, false},
		{"D MMMM", dateform.Date, true, false, false, false},
		{"ddd", dateform.Date, true, false, false, false},
		{"http", dateform.DateTime, false, false, false, false},
		{"unix", dateform.DateTime, false, false, true, false},
		{"unix_ms", dateform.DateTime, false, false, true, false},
		{"YYYY-MM-DD HH:mm:ss.SSSZ", dateform.DateTime, false, true, false, true},
	} {
		pattern := read(t, each.pattern, each.kind)
		if pattern.Names() != each.names || pattern.Offset() != each.offset || pattern.Number() != each.number ||
			pattern.Fraction() != each.fraction || pattern.String() != each.pattern {
			t.Errorf("%s answers names %v, offset %v, number %v, fraction %v", pattern, pattern.Names(),
				pattern.Offset(), pattern.Number(), pattern.Fraction())
		}
	}
	for locale, want := range map[string]bool{"en-US": true, "pl-PL": true, "pl": true, "de-DE": false, "": false, "plx": false} {
		if _, known := dateform.LanguageOf(locale); known != want {
			t.Errorf("the names of %q are known: %v", locale, known)
		}
	}
}

// FuzzPattern gives the reader any text at all. A pattern it takes has to write
// values it reads back, and to give as many as it says.
func FuzzPattern(f *testing.F) {
	for text := range tried {
		f.Add(text, uint8(2), 45000, uint16(3599))
	}
	for _, each := range refusals {
		f.Add(each.pattern, uint8(1), 0, uint16(0))
	}
	kinds := []dateform.Kind{dateform.Date, dateform.Time, dateform.DateTime}
	first := dateform.Calendar{Year: dateform.FirstYear, Month: 1, Day: 1}.Number()
	last := dateform.Calendar{Year: dateform.LastYear, Month: 12, Day: 28}.Number()
	f.Fuzz(func(t *testing.T, text string, which uint8, day int, second uint16) {
		pattern, err := dateform.Read(text, kinds[int(which)%len(kinds)])
		if err != nil {
			if fault.InsteadOf(err) == "" {
				t.Fatalf("%q is refused without a word on what to write: %v", text, err)
			}
			return
		}
		day = first + ((day%(last-first))+(last-first))%(last-first)
		over := dateform.Range{FirstDay: day, LastDay: day + 2, FirstSecond: int(second), LastSecond: int(second) + 3}
		polish := dateform.Voice{Language: dateform.Polish}
		compareDistinct(t, text, pattern, over, polish, everyMoment(t, pattern, over, polish))
	})
}

// everyMoment is every value a pattern writes in a range, each read back on the
// way.
func everyMoment(t *testing.T, pattern dateform.Pattern, over dateform.Range, voice dateform.Voice) map[string]bool {
	t.Helper()
	written := map[string]bool{}
	for on := over.FirstDay; on <= over.LastDay; on++ {
		for tick := over.FirstSecond; tick <= over.LastSecond; tick++ {
			for milli := range fractions(pattern) {
				value := pattern.Write(dateform.Moment{Day: on, Second: tick, Milli: milli}, voice)
				written[value] = true
				if got, is := pattern.ReadValue(value); !pattern.Number() && (!is || got.String() != value) {
					t.Fatalf("%q wrote %q and read it back as %q, %v", pattern, value, got, is)
				}
			}
		}
	}
	return written
}

// fractions is how many milliseconds of a second a pattern tells apart.
func fractions(pattern dateform.Pattern) int {
	if pattern.Fraction() || pattern.String() == dateform.UnixMillis {
		return 1000
	}
	return 1
}

// FuzzReadValue gives every pattern of the table any value. What it reads as a
// date has to be written back as it stood.
func FuzzReadValue(f *testing.F) {
	for _, value := range []string{"2026-02-30", "31 grudnia 2026", "14:05", "", "0", "99999999", "Sun, 06 Nov 1994 08:49:37 GMT"} {
		f.Add("D MMMM YYYY", value)
		f.Add("Hmm", value)
	}
	f.Fuzz(func(t *testing.T, text, value string) {
		for _, kind := range []dateform.Kind{dateform.Date, dateform.Time, dateform.DateTime} {
			pattern, err := dateform.Read(text, kind)
			if err != nil {
				continue
			}
			got, is := pattern.ReadValue(value)
			if !is {
				continue
			}
			if got.String() != value {
				t.Fatalf("%s read %q as %q", text, value, got)
			}
			if day := got.DayPastMonth(); day < 30 || day > 32 {
				t.Fatalf("%s: the day past the month of %q is %d", text, value, day)
			}
		}
	})
}
