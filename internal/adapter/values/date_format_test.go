package values

import (
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
)

// drawnIn is the first values of a generator in one locale with these settings,
// and the word refused for each that is refused.
func drawnIn(generator, locale string, settings ...string) string {
	const rows = 40
	var values strings.Builder
	source := New(locale, "idle")
	for row := range int64(rows) {
		value, err := source.Produce(dateRequest(generator, row, settings...))
		if err != nil {
			value = "refused"
		}
		values.WriteString(value + "\n")
	}
	return values.String()
}

// idleMeasured holds what is said to be idle beside one format to what is drawn
// with it, and says which of the four answers it met.
func idleMeasured(t *testing.T, generator, format string) []string {
	t.Helper()
	written := momentKinds[generator].format.name
	idle, known := New("en-US", "").Idle(generator, []recipe.Parameter{{Name: written, Value: format}})
	if !known {
		t.Errorf("%s in %q is said to be unreadable", generator, format)
	}
	english := drawnIn(generator, "en-US", written, format)
	if strings.Contains(english, "refused") {
		t.Fatalf("%s in %q is refused, so nothing about it was measured", generator, format)
	}
	// A time of day has no word in it, so no locale stands beside it at all.
	if generator == Time {
		if slices.Contains(idle, InputLocale) {
			return []string{"locale idle"}
		}
		return nil
	}
	same := english == drawnIn(generator, "pl-PL", written, format)
	if same != slices.Contains(idle, InputLocale) {
		t.Errorf("%s in %q is the same in two locales %v and what is idle beside it is %v", generator, format, same, idle)
	}
	met := []string{map[bool]string{true: "locale idle", false: "locale matters"}[same]}
	if generator != DateTime {
		return met
	}
	with := drawnIn(generator, "en-US", written, format, utcOffset.name, "+05:30")
	without := strings.HasPrefix(with, "refused") || with == english
	if without != slices.Contains(idle, utcOffset.name) {
		t.Errorf("%s in %q takes no offset %v and what is idle beside it is %v", generator, format, without, idle)
	}
	return append(met, map[bool]string{true: "offset idle", false: "offset matters"}[without])
}

// What is said to change nothing beside a format is measured to change nothing,
// and what is not said to is measured to change something: the locale by drawing
// the same values in two of them, and the offset by asking for one.
func TestWhatIsIdleBesideAFormatChangesNothing(t *testing.T) {
	formats := map[string][]string{
		Date:     append([]string{"dddd", "ddd DD", "D MMM YY", "'MMMM' YYYY"}, dateFormat.suggested...),
		Time:     append([]string{"H", "hh A", "'Z' HH"}, timeFormat.suggested...),
		DateTime: append([]string{"dddd HH", "YYYY HH 'MMMM Z'", "MMM D HH:mm Z"}, dateTimeFormat.suggested...),
	}
	found := map[string]int{}
	for generator, asked := range formats {
		for _, format := range asked {
			for _, answer := range idleMeasured(t, generator, format) {
				found[answer]++
			}
		}
	}
	if len(found) != 4 {
		t.Errorf("the measurement met only %v, and there are formats of all four kinds above", found)
	}
}

// A format that cannot be read says so and names all that could be idle, and a
// generator that is no date has nothing idle beside it.
func TestAFormatThatCannotBeReadSaysSo(t *testing.T) {
	source := New("en-US", "")
	for generator, want := range map[string][]string{
		Date: {InputLocale}, Time: nil, DateTime: {InputLocale, utcOffset.name},
	} {
		written := momentKinds[generator].format.name
		names, known := source.Idle(generator, []recipe.Parameter{{Name: written, Value: "Q"}})
		if known || !slices.Equal(names, want) {
			t.Errorf("%s in a format nobody can read is said to have %v idle and to be read %v", generator, names, known)
		}
	}
	if names, known := source.Idle("first_name", nil); !known || names != nil {
		t.Errorf("a first name is said to have %v idle and to be known %v", names, known)
	}
}

// withoutMillis cuts the three digits of the milliseconds a value ends with,
// before the Z when there is one.
func withoutMillis(value string) string {
	value = strings.TrimSuffix(value, "Z")
	return value[:len(value)-len("987")]
}

// exampleHolds holds the example beside one format to the value drawn with
// settings that leave one moment to draw. The milliseconds are drawn and cannot
// be asked for, so a format writing them is compared without its last three
// digits.
func exampleHolds(t *testing.T, generator, format, locale string, moment []string) {
	t.Helper()
	name := momentKinds[generator].format.name
	got, err := New(locale, "example").Produce(dateRequest(generator, 0, append([]string{name, format}, moment...)...))
	if err != nil {
		t.Fatal(err)
	}
	shown, taken := FormatExample(name, format, locale)
	if strings.Contains(format, "SSS") || format == "unix_ms" {
		got, shown = withoutMillis(got), withoutMillis(shown)
	}
	if !taken || got != shown {
		t.Errorf("%s in %s: the list shows %q and the generator writes %q", format, locale, shown, got)
	}
}

// The example beside a format is what the generator writes for that moment.
func TestTheExampleOfAFormatIsWhatTheGeneratorWrites(t *testing.T) {
	that := map[string][]string{
		Date:     {firstDate.name, "2026-12-31", lastDate.name, "2026-12-31"},
		Time:     {firstTime.name, "21:05:09", lastTime.name, "21:05:09"},
		DateTime: {firstDate.name, "2026-12-31", lastDate.name, "2026-12-31", firstTime.name, "21:05:09", lastTime.name, "21:05:09"},
	}
	for generator, kind := range momentKinds {
		for _, format := range kind.format.suggested {
			for _, locale := range []string{"en-US", "pl-PL"} {
				exampleHolds(t, generator, format, locale, that[generator])
			}
		}
	}
	for _, asked := range [][2]string{{SettingPattern, "###"}, {dateFormat.name, "Q"}} {
		if shown, taken := FormatExample(asked[0], asked[1], "en-US"); taken || shown != "" {
			t.Errorf("%s of %q has the example %q", asked[0], asked[1], shown)
		}
	}
}
