package quickview

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// Every setting stands in one of the three rows of settings, once, so a setting
// worded tomorrow cannot be left off the screen.
func TestEverySettingStandsInOneRow(t *testing.T) {
	for _, gap := range placeGaps(settingsBeside, settingsWritten, settingsDrawn) {
		t.Error(gap)
	}
	// Canary: a setting in no row and one in two rows are both found.
	if gaps := placeGaps(settingsBeside[1:], settingsWritten, settingsWritten, settingsDrawn[1:]); len(gaps) != 2+len(settingsWritten) {
		t.Errorf("rows with two settings missing and %d doubled gave %d findings: %v", len(settingsWritten), len(gaps), gaps)
	}
}

// placeGaps is every setting that does not stand in exactly one row, and every
// name in a row that is no setting.
func placeGaps(rows ...[]string) []string {
	var gaps []string
	standing := slices.Concat(rows...)
	for _, name := range quick.SettingNames() {
		held := 0
		for _, stands := range standing {
			if stands == name {
				held++
			}
		}
		if held != 1 {
			gaps = append(gaps, "the setting "+name+" does not stand in exactly one row")
		}
	}
	for _, name := range standing {
		if !slices.Contains(quick.SettingNames(), name) {
			gaps = append(gaps, name+" stands in a row and no generator declares it")
		}
	}
	return gaps
}

// Every format of a list stands beside a moment written by it, and the last
// choice is a format of one's own.
func TestEveryFormatIsShownWithAnExample(t *testing.T) {
	view := New(i18n.English, &heldClipboard{}, here)
	for _, name := range settingsWritten {
		formats, offered := view.own.formats(name), settingShape(name).Suggested
		if len(formats) != len(offered)+1 || formats[len(offered)].Value != view.text.T(i18n.QuickFormatOwn) {
			t.Fatalf("%s offers %d formats and its list holds %d choices ending with %q",
				name, len(offered), len(formats), formats[len(formats)-1].Value)
		}
		seen := map[string]string{}
		for i, format := range offered {
			shown := formats[i]
			if shown.Value != format || shown.Detail == "" || shown.Detail == format {
				t.Errorf("the list of %s shows %q as %q beside %q", name, format, shown.Value, shown.Detail)
			}
			if twin, twice := seen[shown.Detail]; twice {
				t.Errorf("%s and %s of %s are both shown as %q, so the list does not tell them apart",
					twin, format, name, shown.Detail)
			}
			seen[shown.Detail] = format
		}
	}
}

// Picking a format writes the values in it at once and puts it on the line at
// the foot, and going back to the default takes it off.
func TestAFormatPickedFromTheListWritesTheValues(t *testing.T) {
	view := New(i18n.English, &heldClipboard{}, here)
	view.UseSeed("for-the-test")
	view.Choose("date")
	shapedLike(t, view, `^20[0-9]{2}-[0-9]{2}-[0-9]{2}$`)
	if strings.Contains(view.commandBar.Line.Text, "--date-format") {
		t.Errorf("the default format was put on the line: %q", view.commandBar.Line.Text)
	}
	view.own.lists[quick.SettingDateFormat].SetSelected("DD.MM.YYYY")
	shapedLike(t, view, `^[0-9]{2}\.[0-9]{2}\.20[0-9]{2}$`)
	if !strings.Contains(view.commandBar.Line.Text, "--date-format DD.MM.YYYY") {
		t.Errorf("the line at the foot does not carry the format: %q", view.commandBar.Line.Text)
	}
	view.SetSetting(quick.SettingDateFormat, "")
	shapedLike(t, view, `^20[0-9]{2}-[0-9]{2}-[0-9]{2}$`)

	// The time beside it has a list of its own and keeps none of this.
	view.Choose("time")
	shapedLike(t, view, `^[0-9]{2}:[0-9]{2}:[0-9]{2}$`)
}

// The last choice opens a field holding the format picked before it, what is
// typed there writes the values, and picking from the list again closes it and
// keeps the text for the next time.
func TestAFormatOfOnesOwnStartsFromTheOnePickedBefore(t *testing.T) {
	view := New(i18n.English, &heldClipboard{}, here)
	view.UseSeed("for-the-test")
	view.Choose("date")
	list, box := view.own.lists[quick.SettingDateFormat], view.own.boxes[quick.SettingDateFormat]
	if view.Shows(ownOf(quick.SettingDateFormat)) {
		t.Fatal("the field for a format of one's own is on screen before anybody asked for it")
	}
	list.SetSelected("DD/MM/YYYY")
	list.SetSelected(view.text.T(i18n.QuickFormatOwn))
	if !view.Shows(ownOf(quick.SettingDateFormat)) || box.Text != "DD/MM/YYYY" {
		t.Fatalf("the field is on screen %v and holds %q rather than the format picked before",
			view.Shows(ownOf(quick.SettingDateFormat)), box.Text)
	}
	shapedLike(t, view, `^[0-9]{2}/[0-9]{2}/20[0-9]{2}$`)

	view.SetSetting(quick.SettingDateFormat, "YYYY 'Q'")
	shapedLike(t, view, `^20[0-9]{2} Q$`)
	list.SetSelected("MM")
	if view.Shows(ownOf(quick.SettingDateFormat)) {
		t.Error("a format was picked from the list and the field for one's own is still on screen")
	}
	shapedLike(t, view, `^[0-9]{2}$`)
	list.SetSelected(view.text.T(i18n.QuickFormatOwn))
	shapedLike(t, view, `^20[0-9]{2} Q$`)

	// A format the list does not offer opens the field by itself.
	view = New(i18n.English, &heldClipboard{}, here)
	view.UseSeed("for-the-test")
	view.Choose("time")
	view.SetSetting(quick.SettingTimeFormat, "HH.mm")
	if !view.own.opened(quick.SettingTimeFormat) {
		t.Error("a format the list does not offer was set and its field is not open")
	}
	shapedLike(t, view, `^[0-9]{2}\.[0-9]{2}$`)
}

// The locale stands beside a date whose format names a month, and the offset
// beside a time whose format writes one, and neither beside any other, where
// the first changes nothing and the second is refused. A format that cannot be
// read leaves both as they were.
func TestTheLocaleAndTheOffsetComeWithAFormatThatWritesThem(t *testing.T) {
	view := New(i18n.English, &heldClipboard{}, here)
	view.UseSeed("for-the-test")
	view.Choose("datetime")
	offers := func(format string, locale, offset bool) {
		t.Helper()
		view.SetSetting(quick.SettingDateTimeFormat, format)
		if got := view.Shows(settingLocale); got != locale {
			t.Errorf("beside %q the locale is shown %v", format, got)
		}
		if got := view.Shows(quick.SettingUTCOffset); got != offset {
			t.Errorf("beside %q the offset is shown %v", format, got)
		}
	}
	offers("", false, false)
	offers("YYYY-MM-DDTHH:mm:ssZ", false, true)
	view.SetSetting(quick.SettingUTCOffset, "+02:00")
	shapedLike(t, view, `\+02:00$`)
	offers("D MMMM YYYY HH Z", true, true)
	offers("D MMMM YYYY HH Zz", true, true)
	offers("D MMMM YYYY, HH:mm", true, false)
	// The offset typed before is off the screen, so it is not asked for and the
	// format that writes none is not refused for it.
	if strings.Contains(view.commandBar.Line.Text, "--utc-offset") || view.own.boxes[quick.SettingUTCOffset].Invalid() {
		t.Errorf("an offset nobody can see reached the request: %q, %q", view.commandBar.Line.Text, view.Told())
	}
	offers("DD.MM.YYYY HH", false, false)
	offers("Q", false, false)
}

// Another locale writes the examples of the list and the values in its own
// language.
func TestTheLocaleChangesTheExamplesOfTheFormats(t *testing.T) {
	view := New(i18n.English, &heldClipboard{}, here)
	view.UseSeed("for-the-test")
	view.Choose("date")
	window := test.NewTempWindow(t, view.Content())
	window.Resize(fyne.NewSize(palette.StartWidth, palette.StartHeight))
	// shows opens the list and asks it for an example, the way a person reads it.
	shows := func(example string) bool {
		list := view.own.lists[quick.SettingDateFormat]
		list.Open()
		found := textOnScreen(window.Canvas().Overlays().Top(), example) != nil
		window.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
		if list.IsOpen() {
			t.Fatal("Escape left the list of formats open, so the next look would read the old one")
		}
		return found
	}
	const english, polish = "31 December 2026", "31 grudnia 2026"
	if !shows(english) || shows(polish) {
		t.Errorf("in English the list shows %q %v and %q %v", english, shows(english), polish, shows(polish))
	}
	view.SetSetting(quick.SettingDateFormat, "D MMMM YYYY")
	view.UseLocale("pl-PL")
	if shows(english) || !shows(polish) {
		t.Errorf("in Polish the list shows %q %v and %q %v", english, shows(english), polish, shows(polish))
	}
	shapedLike(t, view, `^[0-9]{1,2} (stycznia|lutego|marca|kwietnia|maja|czerwca|lipca|sierpnia|września|października|listopada|grudnia) 20[0-9]{2}$`)
}

// The range of days, the edge days picked from their list and the range of hours
// each reach the values, and stand on the line at the foot.
func TestTheRangeOfADateReachesTheValues(t *testing.T) {
	view := New(i18n.English, &heldClipboard{}, here)
	view.UseSeed("for-the-test")
	view.Choose("datetime")
	view.SetSetting(quick.SettingFirstDate, "2026-04-10")
	view.SetSetting(quick.SettingLastDate, "2026-05-20")
	view.SetSetting(quick.SettingFirstTime, "08:00")
	view.SetSetting(quick.SettingLastTime, "08:59")
	shapedLike(t, view, `^2026-0[45]-[0-9]{2} 08:[0-5][0-9]:[0-5][0-9]$`)
	view.SetSetting(quick.SettingDates, "edge")
	shapedLike(t, view, `^2026-(04-10|04-30|05-01|05-20) 08:`)
	for _, flag := range []string{"--first-date 2026-04-10", "--last-date 2026-05-20", "--dates edge",
		"--first-time 08:00", "--last-time 08:59"} {
		if !strings.Contains(view.commandBar.Line.Text, flag) {
			t.Errorf("the line at the foot does not carry %q: %q", flag, view.commandBar.Line.Text)
		}
	}
}

// Each refusal of a date is said in the words of what is wrong, with the field
// to change marked and the values from before kept.
func TestARefusedDateIsSaidInTheWordsOfItsField(t *testing.T) {
	for _, wrong := range []struct {
		kind   string
		set    [][2]string
		marked string
		said   i18n.Key
	}{
		{"date", [][2]string{{quick.SettingDateFormat, "YYYY-mm"}}, quick.SettingDateFormat, i18n.QuickRefusedDateFormat},
		{"time", [][2]string{{quick.SettingTimeFormat, "DD"}}, quick.SettingTimeFormat, i18n.QuickRefusedTimeFormat},
		{"datetime", [][2]string{{quick.SettingDateTimeFormat, "YYYY-mm-DD"}}, quick.SettingDateTimeFormat, i18n.QuickRefusedDateTimeFormat},
		{"date", [][2]string{{quick.SettingFirstDate, "2026-02-30"}}, quick.SettingFirstDate, i18n.QuickRefusedFirstDate},
		{"date", [][2]string{{quick.SettingLastDate, "2026-2"}}, quick.SettingLastDate, i18n.QuickRefusedLastDate},
		{"date", [][2]string{{quick.SettingLastDate, "2019-01-01"}}, quick.SettingLastDate, i18n.QuickRefusedDates},
		{"time", [][2]string{{quick.SettingFirstTime, "24:00"}}, quick.SettingFirstTime, i18n.QuickRefusedFirstTime},
		{"time", [][2]string{{quick.SettingLastTime, "7"}}, quick.SettingLastTime, i18n.QuickRefusedLastTime},
		{"time", [][2]string{{quick.SettingLastTime, "06:00"}, {quick.SettingFirstTime, "22:00"}},
			quick.SettingLastTime, i18n.QuickRefusedTimes},
		{"datetime", [][2]string{{quick.SettingDateTimeFormat, "DD/MM HH:mm Z"}, {quick.SettingUTCOffset, "+15:00"}},
			quick.SettingUTCOffset, i18n.QuickRefusedUTCOffset},
	} {
		view := New(i18n.English, &heldClipboard{}, here)
		view.UseSeed("for-the-test")
		view.Choose(wrong.kind)
		before := ""
		for _, setting := range wrong.set {
			before = view.Value()
			view.SetSetting(setting[0], setting[1])
		}
		said := view.own.text.T(wrong.said)
		if strings.Contains(said, "%d") {
			said = view.own.refusedSays(wrong.marked)
		}
		if !strings.Contains(view.Told(), said) || strings.Contains(view.Told(), "%") {
			t.Errorf("%s with %v was answered with %q rather than %q", wrong.kind, wrong.set, view.Told(), said)
		}
		if !view.own.boxes[wrong.marked].Invalid() || view.Value() != before {
			t.Errorf("%s with %v: the field %s is marked %v and the values moved from %q to %q",
				wrong.kind, wrong.set, wrong.marked, view.own.boxes[wrong.marked].Invalid(), before, view.Value())
		}
	}
}
