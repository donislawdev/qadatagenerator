package mutators_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

const foreignFormat catalog.ID = "L2.date.wrong_format"

// column is a format of dates or times with the same format as the standard
// library writes it, which is the calendar these tests ask.
type column struct {
	kind, setting, format, layout string
}

// columns are the formats this build offers and a few it does not. Unix times
// are absent, because a column of them holds numbers and no date damage
// reaches it.
var columns = []column{
	{values.Date, values.SettingDateFormat, "YYYY-MM-DD", "2006-01-02"},
	{values.Date, values.SettingDateFormat, "DD.MM.YYYY", "02.01.2006"},
	{values.Date, values.SettingDateFormat, "DD/MM/YYYY", "02/01/2006"},
	{values.Date, values.SettingDateFormat, "MM/DD/YYYY", "01/02/2006"},
	{values.Date, values.SettingDateFormat, "DD-MM-YYYY", "02-01-2006"},
	{values.Date, values.SettingDateFormat, "YYYYMMDD", "20060102"},
	{values.Date, values.SettingDateFormat, "D MMMM YYYY", "2 January 2006"},
	{values.Date, values.SettingDateFormat, "MM/YYYY", "01/2006"},
	{values.Date, values.SettingDateFormat, "YYYY-MM", "2006-01"},
	{values.Date, values.SettingDateFormat, "MM", "01"},
	{values.Date, values.SettingDateFormat, "DD", "02"},
	{values.Date, values.SettingDateFormat, "DD.MM.YY", "02.01.06"},
	{values.Date, values.SettingDateFormat, "ddd, D MMM YYYY", "Mon, 2 Jan 2006"},
	{values.Time, values.SettingTimeFormat, "HH:mm:ss", "15:04:05"},
	{values.Time, values.SettingTimeFormat, "HH:mm", "15:04"},
	{values.Time, values.SettingTimeFormat, "HH:mm:ss.SSS", "15:04:05.000"},
	{values.Time, values.SettingTimeFormat, "hh:mm A", "03:04 PM"},
	{values.Time, values.SettingTimeFormat, "HH", "15"},
	{values.Time, values.SettingTimeFormat, "mm:ss", "04:05"},
	{values.DateTime, values.SettingDateTimeFormat, "YYYY-MM-DD HH:mm:ss", "2006-01-02 15:04:05"},
	{values.DateTime, values.SettingDateTimeFormat, "YYYY-MM-DDTHH:mm:ssZ", "2006-01-02T15:04:05Z07:00"},
	{values.DateTime, values.SettingDateTimeFormat, "YYYY-MM-DDTHH:mm:ss.SSSZ", "2006-01-02T15:04:05.000Z07:00"},
	{values.DateTime, values.SettingDateTimeFormat, "DD.MM.YYYY HH:mm", "02.01.2006 15:04"},
	{values.DateTime, values.SettingDateTimeFormat, "MM/DD/YYYY hh:mm A", "01/02/2006 03:04 PM"},
	{values.DateTime, values.SettingDateTimeFormat, "D MMMM YYYY, HH:mm", "2 January 2006, 15:04"},
	{values.DateTime, values.SettingDateTimeFormat, "http", "Mon, 02 Jan 2006 15:04:05 GMT"},
}

// drawn is values of a column, with what the schema of a recipe says about the
// column holding them.
func (c column) drawn(t *testing.T) ([]string, recipe.FieldInfo) {
	t.Helper()
	const rows = 200
	source := values.New("en-US", "damage to dates")
	field := recipe.Field{Name: "when", Generator: c.kind,
		Parameters: []recipe.Parameter{{Name: c.setting, Value: c.format}}}
	request := generate.FieldRequest(field)
	made := make([]string, rows)
	for row := range made {
		request.At = seed.Coordinate{Entity: "order", Row: int64(row), Field: "when", Purpose: "value"}
		value, err := source.Produce(request)
		if err != nil {
			t.Fatalf("%s: %v", c.format, err)
		}
		if _, exists := c.real(value); !exists {
			t.Fatalf("%s: the calendar does not know %q, so it can say nothing about damage to it", c.format, value)
		}
		made[row] = value
	}
	view := values.SchemaOf(recipe.Recipe{Entities: []recipe.Entity{{Name: "order", Fields: []recipe.Field{field}}}}, source)
	return made, view.FieldsOf("order")[0]
}

// real asks the standard library whether a value is a date or a time in the
// format of the column.
func (c column) real(value string) (time.Time, bool) {
	read, err := time.Parse(c.layout, value)
	return read, err == nil
}

// damageToDates is a damage with the knobs the catalog gives it, read once,
// because these tests damage thousands of values.
func damageToDates(t *testing.T, id catalog.ID) func(row int, value string, field recipe.FieldInfo) mutator.Outcome {
	t.Helper()
	knobs := defaultsOf(entryOf(t, id))
	return func(row int, value string, field recipe.FieldInfo) mutator.Outcome {
		return damage(t, id, mutator.Target{Value: value, Field: field,
			At:     seed.Coordinate{Entity: "order", Row: int64(row), Field: field.Name},
			Source: seed.New("damage to dates"), Params: knobs})
	}
}

// 🔴 The rejection the entry promises, in every format: the value is written the
// way its column writes it, one part of it changed, and no calendar and no clock
// has it.
func TestAnImpossibleDateKeepsTheFormatOfItsColumn(t *testing.T) {
	damaged := damageToDates(t, impossibleDate)
	for _, c := range columns {
		made, field := c.drawn(t)
		for row, before := range made {
			outcome := damaged(row, before, field)
			after := outcome.Value()
			if _, exists := c.real(after); !outcome.Applied() || exists {
				t.Fatalf("%s: %q became %q, which has to be a date or a time that does not exist (%s)",
					c.format, before, after, outcome.Reason())
			}
			if letters(before) != letters(after) {
				t.Fatalf("%s: %q became %q, and it is not written the same way", c.format, before, after)
			}
		}
	}
}

// letters is a value without its digits, which is what stays when one number of
// it changes.
func letters(value string) string {
	return strings.Map(func(character rune) rune {
		if character >= '0' && character <= '9' {
			return -1
		}
		return character
	}, value)
}

// Every format a setting offers is one of the columns above, so a format added
// tomorrow cannot be one no damage was tried on.
func TestEveryOfferedFormatIsDamagedInATest(t *testing.T) {
	source := values.New("en-US", "")
	// A year has nothing to put out of range, and a count from 1970 is a number.
	// TestDamageToADateSaysWhyItCannotBeDone holds what they get.
	without := []string{"YYYY", "unix", "unix_ms"}
	for kind, name := range map[string]string{values.Date: values.SettingDateFormat,
		values.Time: values.SettingTimeFormat, values.DateTime: values.SettingDateTimeFormat} {
		declared, _ := source.SettingOf(kind, name)
		if len(declared.Suggested) == 0 {
			t.Fatalf("%s offers no format", kind)
		}
		for _, format := range declared.Suggested {
			tried := slices.ContainsFunc(columns, func(c column) bool { return c.kind == kind && c.format == format })
			if !tried && !slices.Contains(without, format) {
				t.Errorf("%s offers the format %s and no test damages a date written in it", kind, format)
			}
		}
	}
}

// sameDayElsewhere stops the test unless a date written another way is the day it
// was and is no date to a reader of the column.
func (c column) sameDayElsewhere(t *testing.T, before, after string) {
	t.Helper()
	day, _ := c.real(before)
	if _, taken := c.real(after); taken {
		t.Fatalf("%s: %q became %q, which its column takes as a real date", c.format, before, after)
	}
	ways := []string{day.Format("01/02/2006"), day.Format("01/02/06"), day.Format("02/01/2006")}
	if !slices.ContainsFunc(ways, func(written string) bool { return strings.HasPrefix(after, written) }) {
		t.Fatalf("%s: %q became %q, which is not the same day", c.format, before, after)
	}
}

// 🔴 A date in a foreign format is the same day, and no reader of the format of
// its column takes it. One that such a reader would take is left alone.
func TestADateInAForeignFormatIsTheSameDayAndIsRefused(t *testing.T) {
	damaged := damageToDates(t, foreignFormat)
	for _, c := range columns {
		made, field := c.drawn(t)
		applied := 0
		for row, before := range made {
			outcome := damaged(row, before, field)
			if !outcome.Applied() {
				continue
			}
			applied++
			c.sameDayElsewhere(t, before, outcome.Value())
		}
		// Only a value with a day and a year in it is a date to write another way.
		whole := strings.Contains(c.format, "D") && strings.Contains(c.format, "Y") || c.format == "http"
		if whole != (applied > 0) {
			t.Errorf("%s: %d of %d values were written another way", c.format, applied, len(made))
		}
	}
	for _, given := range []struct{ format, before, after string }{
		{"YYYY-MM-DD", "2026-03-04", "03/04/2026"},
		{"DD.MM.YYYY", "31.12.2026", "12/31/2026"},
		{"DD.MM.YY", "31.12.26", "12/31/26"},
		{"DD/MM/YYYY", "31/12/2026", "12/31/2026"},
		{"MM/DD/YYYY", "12/31/2026", "31/12/2026"},
		{"D MMMM YYYY", "4 March 2026", "03/04/2026"},
		{"D MMMM YYYY", "31 grudnia 2026", "12/31/2026"},
	} {
		field := recipe.FieldInfo{Name: "when", Type: values.TypeDate, DateFormat: given.format}
		if got := damaged(0, given.before, field); got.Value() != given.after {
			t.Errorf("%s written as %s became %q, want %s (%s)", given.before, given.format, got.Value(), given.after, got.Reason())
		}
	}
}

// What cannot be damaged says why, and the reason names the format, because the
// person reading the manifest sees only the value.
func TestDamageToADateSaysWhyItCannotBeDone(t *testing.T) {
	for _, given := range []struct {
		id                 catalog.ID
		kind, format, says string
		value              string
	}{
		{impossibleDate, values.TypeDate, "YYYY", "no day, month, hour or minute", "2026"},
		{impossibleDate, values.TypeDate, "DD.MM.YYYY", "not a real date or time written as DD.MM.YYYY", "2026-12-31"},
		{impossibleDate, values.TypeDate, "DD.MM.YYYY", "not a real date or time written as DD.MM.YYYY", "31.02.2026"},
		{impossibleDate, values.TypeDate, "", "not a real date written as 2025-02-28", "31.12.2026"},
		{foreignFormat, values.TypeDate, "DD/MM/YYYY", "also a real date written as DD/MM/YYYY", "04/03/2026"},
		{foreignFormat, values.TypeDate, "MM/DD/YYYY", "also a real date written as MM/DD/YYYY", "03/04/2026"},
		{foreignFormat, values.TypeDate, "MM/YYYY", "does not show a day, a month and a year", "12/2026"},
		{foreignFormat, values.TypeDate, "YYYY-MM-DD", "not a real date or time", ""},
	} {
		field := recipe.FieldInfo{Name: "when", Type: given.kind, DateFormat: given.format}
		outcome := damageToDates(t, given.id)(0, given.value, field)
		if outcome.Applied() || !outcome.ValueUnfit() || !strings.Contains(outcome.Reason(), given.says) {
			t.Errorf("%s on %q written as %q: applied %v to %q, reason %q, want one saying %q",
				given.id, given.value, given.format, outcome.Applied(), outcome.Value(), outcome.Reason(), given.says)
		}
	}
}

// A list a recipe wrote itself names no format, so its values are read in the
// few forms nothing else looks like, and what follows a date stays.
func TestDamageReadsADateWithoutAFormatInTheFormsThatCannotBeMistaken(t *testing.T) {
	for _, given := range []struct {
		id                  catalog.ID
		kind, before, after string
	}{
		{impossibleDate, values.TypeDateTime, "2025-02-28 10:15", "2025-02-30 10:15"},
		{impossibleDate, values.TypeTime, "09:30", "25:30"},
		{impossibleDate, values.TypeTime, "09:30:15", "25:30:15"},
		{foreignFormat, values.TypeDateTime, "2025-02-28T10:15:00+01:00", "02/28/2025T10:15:00+01:00"},
	} {
		field := recipe.FieldInfo{Name: "when", Type: given.kind}
		if got := damageToDates(t, given.id)(0, given.before, field); got.Value() != given.after {
			t.Errorf("%s: %q became %q, want %q (%s)", given.id, given.before, got.Value(), given.after, got.Reason())
		}
	}
}
