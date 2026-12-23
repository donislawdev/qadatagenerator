package values

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// dateRequest asks one of the three kinds for a value, with settings given as
// pairs of a name and a value.
func dateRequest(generator string, row int64, settings ...string) generate.Request {
	req := generate.Request{Generator: generator, Unit: string(recipe.Characters),
		At: seed.Coordinate{Entity: "orders", Row: row, Field: "placed", Purpose: "value"}}
	for i := 0; i+1 < len(settings); i += 2 {
		req.Settings = append(req.Settings, recipe.Parameter{Name: settings[i], Value: settings[i+1]})
	}
	return req
}

// sameMoment holds the value of one row in one format to the value of that row
// by default, both read by the standard library. A format of a part of a date
// gives each of its values as often as any other, rather than the part of the
// date drawn, so with partOnly it is only read.
func sameMoment(t *testing.T, generator string, row int64, layouts map[string]string, format string, partOnly bool) {
	t.Helper()
	written := momentKinds[generator].format
	source := New("en-US", "one-moment")
	plain, err := source.Produce(dateRequest(generator, row))
	if err != nil {
		t.Fatal(err)
	}
	moment, err := time.Parse(layouts[written.fallback], plain)
	if err != nil {
		t.Fatalf("%s gave %q by default: %v", generator, plain, err)
	}
	value, err := source.Produce(dateRequest(generator, row, written.name, format))
	if err != nil {
		t.Fatalf("%s %s: %v", generator, format, err)
	}
	if whole, rest, cut := strings.Cut(value, "."); cut && strings.Contains(format, "SSS") {
		// The milliseconds are drawn only where they are written, so the value
		// by default has none to compare them with.
		value = whole + ".000" + rest[len("000"):]
	}
	if _, err := time.Parse(layouts[format], value); err != nil {
		t.Fatalf("%s row %d as %s is %q: %v", generator, row, format, value, err)
	}
	if want := moment.Format(layouts[format]); value != want && !partOnly {
		t.Fatalf("%s row %d is %q by default and %q as %s, want %q", generator, row, plain, value, format, want)
	}
}

// The formats offered, read by the standard library. A format it cannot read,
// such as a month in Polish, is held by the tests of the engine instead.
func TestEveryFormatOfferedWritesTheSameMomentInItsOwnWay(t *testing.T) {
	layouts := map[string]map[string]string{
		Date: {"YYYY-MM-DD": "2006-01-02", "DD.MM.YYYY": "02.01.2006", "DD/MM/YYYY": "02/01/2006",
			"MM/DD/YYYY": "01/02/2006", "DD-MM-YYYY": "02-01-2006", "YYYYMMDD": "20060102",
			"D MMMM YYYY": "2 January 2006", "MM/YYYY": "01/2006", "YYYY-MM": "2006-01", "YYYY": "2006",
			"MM": "01", "DD": "02"},
		Time: {"HH:mm:ss": "15:04:05", "HH:mm": "15:04", "HH:mm:ss.SSS": "15:04:05.000", "hh:mm A": "03:04 PM", "HH": "15"},
		DateTime: {"YYYY-MM-DD HH:mm:ss": "2006-01-02 15:04:05", "YYYY-MM-DDTHH:mm:ssZ": "2006-01-02T15:04:05Z07:00",
			"YYYY-MM-DDTHH:mm:ss.SSSZ": "2006-01-02T15:04:05.000Z07:00", "DD.MM.YYYY HH:mm": "02.01.2006 15:04",
			"MM/DD/YYYY hh:mm A": "01/02/2006 03:04 PM", "D MMMM YYYY, HH:mm": "2 January 2006, 15:04",
			"http": "Mon, 02 Jan 2006 15:04:05 GMT"},
	}
	partOfADate := map[string]bool{"MM/YYYY": true, "YYYY-MM": true, "YYYY": true, "MM": true, "DD": true}
	formats := map[string]setting{Date: dateFormat, Time: timeFormat, DateTime: dateTimeFormat}
	for generator, declared := range formats {
		for _, format := range declared.suggested {
			if format == "unix" || format == "unix_ms" {
				continue
			}
			if _, known := layouts[generator][format]; !known {
				t.Errorf("%s offers %q and this test has no other reading of it", generator, format)
				continue
			}
			for row := range int64(200) {
				sameMoment(t, generator, row, layouts[generator], format, partOfADate[format])
			}
		}
	}
}

// Both ends of a range are drawn, and nothing beside it is.
func TestADateIsDrawnFromTheRangeAsked(t *testing.T) {
	source := New("pl-PL", "range")
	for _, test := range []struct {
		generator   string
		settings    []string
		first, last string
		size        int64
	}{
		{Date, nil, "2020-01-01", "2029-12-31", 3653},
		{Date, []string{SettingFirstDate, "2026-02-27", SettingLastDate, "2026-03-01"}, "2026-02-27", "2026-03-01", 3},
		{Date, []string{SettingFirstDate, "2026-02-27", SettingLastDate, "2026-02-27"}, "2026-02-27", "2026-02-27", 1},
		{Date, []string{SettingDateFormat, "MM/YYYY", SettingFirstDate, "2026-11-30", SettingLastDate, "2027-01-01"},
			"11/2026", "01/2027", 3},
		{Date, []string{SettingDateFormat, "D MMMM YYYY", SettingFirstDate, "2026-12-30", SettingLastDate, "2027-01-02"},
			"30 grudnia 2026", "2 stycznia 2027", 4},
		{Time, nil, "00:00:00", "23:59:59", 86400},
		{Time, []string{SettingTimeFormat, "HH:mm", SettingFirstTime, "08:00", SettingLastTime, "08:04"}, "08:00", "08:04", 5},
		{Time, []string{SettingTimeFormat, "HH:mm:ss.SSS", SettingFirstTime, "08:00", SettingLastTime, "08:00:01"},
			"08:00:00.000", "08:00:01.999", 2000},
		{Time, []string{SettingTimeFormat, "HH", SettingFirstTime, "08:00", SettingLastTime, "16:00"}, "08", "16", 9},
		{DateTime, nil, "2020-01-01 00:00:00", "2029-12-31 23:59:59", 3653 * 86400},
		{DateTime, []string{SettingDateTimeFormat, "YYYY-MM-DDTHH:mm:ssZ", SettingUTCOffset, "+01:00",
			SettingFirstDate, "2026-12-31", SettingLastDate, "2026-12-31", SettingFirstTime, "23:59:58"},
			"2026-12-31T23:59:58+01:00", "2026-12-31T23:59:59+01:00", 2},
		{DateTime, []string{SettingDateTimeFormat, "unix", SettingFirstDate, "1970-01-01", SettingLastDate, "1970-01-01",
			SettingLastTime, "00:00:09"}, "0", "9", 10},
	} {
		req := dateRequest(test.generator, 0, test.settings...)
		domain, known := source.DomainOf(req)
		if !known || domain.Size != test.size {
			t.Errorf("%s %v can take %d values, %v, want %d", test.generator, test.settings, domain.Size, known, test.size)
			continue
		}
		if first, last := domain.At(0), domain.At(domain.Size-1); first != test.first || last != test.last {
			t.Errorf("%s %v runs from %q to %q, want %q to %q", test.generator, test.settings, first, last, test.first, test.last)
		}
		if test.size > 20 {
			continue
		}
		drawn := map[string]bool{}
		for row := range int64(400) {
			value, err := source.Produce(dateRequest(test.generator, row, test.settings...))
			if err != nil {
				t.Fatal(err)
			}
			drawn[value] = true
		}
		if int64(len(drawn)) != test.size || !drawn[test.first] || !drawn[test.last] {
			t.Errorf("%s %v drew %d of its %d values: %v", test.generator, test.settings, len(drawn), test.size, drawn)
		}
	}
}

// The edge days of a range are the ones the description of the setting names,
// written here one by one.
func TestTheEdgeDaysAreTheOnesPromised(t *testing.T) {
	source := New("en-US", "edges")
	for _, test := range []struct{ first, last, want string }{
		{"2024-02-10", "2024-03-05", "2024-02-10 2024-02-28 2024-02-29 2024-03-01 2024-03-05"},
		{"2025-02-10", "2025-03-05", "2025-02-10 2025-02-28 2025-03-01 2025-03-05"},
		{"2025-12-31", "2026-01-02", "2025-12-31 2026-01-01 2026-01-02"},
		{"2038-01-15", "2038-01-25", "2038-01-15 2038-01-19 2038-01-20 2038-01-25"},
		{"2026-06-10", "2026-06-10", "2026-06-10"},
	} {
		domain, _ := source.DomainOf(dateRequest(Date, 0, SettingDates, "edge", SettingFirstDate, test.first,
			SettingLastDate, test.last))
		var days []string
		for index := range domain.Size {
			days = append(days, domain.At(index))
		}
		if got := strings.Join(days, " "); got != test.want {
			t.Errorf("%s to %s has the edge days %s, want %s", test.first, test.last, got, test.want)
		}
	}
}

// Every refusal names what is wrong and what to write, the plan hears it from
// an empty domain before a row is written, and a rule over several settings
// names the one to change.
func TestADateThatCannotBeDrawnIsRefused(t *testing.T) {
	for _, test := range []struct {
		req                    generate.Request
		locale                 string
		culprit, says, instead string
	}{
		{dateRequest(Date, 0, SettingDateFormat, "YYYY-mm-DD"), "en-US", SettingDateFormat, "minutes", "MM in capital"},
		{dateRequest(Date, 0, SettingFirstDate, "2026-02-30"), "en-US", SettingFirstDate,
			`first_date is "2026-02-30"`, "leave first_date out for 2020-01-01"},
		{dateRequest(Date, 0, SettingFirstDate, "2030-01-01"), "en-US", SettingFirstDate,
			"last_date is 2029-12-31 when it is not given", "not after last_date"},
		{dateRequest(Date, 0, SettingFirstDate, "2026-02-01", SettingLastDate, "2026-01-01"), "en-US", SettingLastDate,
			"first_date is 2026-02-01 and last_date is 2026-01-01", "not after last_date"},
		{dateRequest(Date, 0, SettingDates, "edges"), "en-US", SettingDates, "any, edge", "leave dates out for any"},
		{dateRequest(Date, 0, SettingDateFormat, "D MMMM YYYY"), "de-DE", SettingDateFormat, "not for de-DE", "en-US or pl-PL"},
		{dateRequest(Time, 0, SettingFirstTime, "24:00"), "en-US", SettingFirstTime, "from 00:00 to 23:59:59", "00:00:00"},
		{dateRequest(Time, 0, SettingFirstTime, "22:00", SettingLastTime, "06:00"), "en-US", SettingLastTime,
			"first_time is 22:00 and last_time is 06:00", "stays within one day"},
		{dateRequest(DateTime, 0, SettingUTCOffset, "+01:00"), "en-US", SettingUTCOffset, "does not write the offset",
			"add Z to datetime_format"},
		{dateRequest(DateTime, 0, SettingUTCOffset, "+01:00", SettingDateTimeFormat, "unix"), "en-US", SettingUTCOffset,
			"always in UTC", "leave utc_offset out"},
		{dateRequest(DateTime, 0, SettingUTCOffset, "+15:00"), "en-US", SettingUTCOffset, "from -12:00 to +14:00", "+00:00"},
	} {
		source := New(test.locale, "refused")
		_, err := source.Produce(test.req)
		if err == nil || fault.KindOf(err) != fault.Config || !strings.Contains(err.Error(), test.says) ||
			!strings.Contains(fault.InsteadOf(err), test.instead) {
			t.Errorf("%v in %s: got %v, instead %q", test.req.Settings, test.locale, err, fault.InsteadOf(err))
			continue
		}
		if domain, known := source.DomainOf(test.req); !known || domain.Size != 0 {
			t.Errorf("%v: the domain has %d values, so the plan would not refuse first", test.req.Settings, domain.Size)
		}
		if culprit, together := source.CheckTogether(test.req.Generator, test.req.Settings); together == nil || culprit != test.culprit {
			t.Errorf("%v: the setting to change is said to be %q, want %q", test.req.Settings, culprit, test.culprit)
		}
	}
}

// A field is long enough when the longest value of its range fits, and the
// refusal gives the length that would do.
func TestAFieldTooShortForADateIsRefused(t *testing.T) {
	source := New("pl-PL", "short")
	limitedTo := func(limit int, unit recipe.LengthUnit, generator string, settings ...string) generate.Request {
		req := dateRequest(generator, 0, settings...)
		req.MaxLength, req.HasMaxLength, req.Unit = limit, true, string(unit)
		return req
	}
	written := []string{SettingDateFormat, "D MMMM YYYY"}
	onlyMay := append([]string{SettingFirstDate, "2026-05-01", SettingLastDate, "2026-05-31"}, written...)
	for _, test := range []struct {
		enough int
		unit   recipe.LengthUnit
		kind   string
		given  []string
	}{
		{10, recipe.Characters, Date, nil},
		{8, recipe.Bytes, Time, nil},
		{19, recipe.Characters, DateTime, nil},
		// 10 października 2026, whose z has two bytes in UTF-8.
		{20, recipe.Characters, Date, written},
		{21, recipe.Bytes, Date, written},
		// Only May, so the longest is 10 maja 2026.
		{12, recipe.Characters, Date, onlyMay},
	} {
		if _, err := source.Produce(limitedTo(test.enough, test.unit, test.kind, test.given...)); err != nil {
			t.Errorf("%s %v in %d %s was refused: %v", test.kind, test.given, test.enough, test.unit, err)
		}
		short := limitedTo(test.enough-1, test.unit, test.kind, test.given...)
		_, err := source.Produce(short)
		if err == nil || !strings.Contains(fault.InsteadOf(err), "raise max_length to "+strconv.Itoa(test.enough)+" or more") {
			t.Errorf("%s %v in %d %s: got %v, instead %q", test.kind, test.given, test.enough-1, test.unit, err, fault.InsteadOf(err))
		}
		if domain, _ := source.DomainOf(short); domain.Size != 0 {
			t.Errorf("%s %v too short has %d values", test.kind, test.given, domain.Size)
		}
	}
}
