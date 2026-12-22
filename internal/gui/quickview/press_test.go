package quickview

import (
	"strconv"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// 🔴 Generate pressed with nothing changed gives the same values, because the
// seed is the same, and until 2026-12-07 nothing on screen changed: the button
// looked as if it did nothing, while Again gave new values (UX-GUI-018). The
// screen now says why the values stay and where new ones come from.
func TestGenerateWithNothingChangedSaysWhyTheValuesStay(t *testing.T) {
	view := New(i18n.English, &heldClipboard{}, here)
	view.UseSeed("for-the-test")
	view.Choose("pesel")
	before := view.Value()

	view.Generate()

	if view.Value() != before {
		t.Error("Generate with nothing changed gave other values, so the seed did not decide them")
	}
	if said := view.Told(); said != i18n.English.T(i18n.QuickSameValues) {
		t.Errorf("Generate with nothing changed says %q, which does not say why the values stay", said)
	}

	// Anything changed is carried out as before.
	view.howMany.SetText("3")
	view.Generate()
	if got := len(strings.Split(view.Value(), "\n")); got != 3 || view.Told() == i18n.English.T(i18n.QuickSameValues) {
		t.Errorf("Generate after the count changed gave %d values and says %q", got, view.Told())
	}
}

// 🔴 B-267: after a refusal the line at the foot offered the request the screen
// had just refused, and the command line refuses it too. The line is now the
// one of the values on screen, or none when there are none.
func TestTheLineAtTheFootIsNeverARequestTheCommandLineRefuses(t *testing.T) {
	view := New(i18n.English, &heldClipboard{}, here)
	view.UseSeed("for-the-test")
	view.Choose("pesel")
	line := view.commandBar.Line.Text

	view.ChooseCount("0")
	if view.commandBar.Line.Text != line {
		t.Errorf("after a nought the line is %q, want the line of the values on screen %q", view.commandBar.Line.Text, line)
	}
	view.ChooseCount("10")
	view.SetBorn("05-05-1980")
	if view.commandBar.Line.Text != line {
		t.Errorf("after a date nobody can read the line is %q, want %q", view.commandBar.Line.Text, line)
	}

	// A refused choice takes the values away, and the line with them.
	view.UseLocale("pl-PL")
	view.Choose("postal_code")
	if view.Value() != "" || view.commandBar.Line.Text != "" || view.commandBar.OnScreen().Visible() {
		t.Errorf("a kind with no data in the locale left values %v and the line %q, shown %v",
			view.Value() != "", view.commandBar.Line.Text, view.commandBar.OnScreen().Visible())
	}
}

// 🔴 The seed and Generate keep their places whatever kind is chosen
// (UX-GUI-019). The settings only some kinds read stood between how many and the
// seed, so choosing an email pushed both about 130 units to the right. They
// stand after Generate now, where nothing is left to push.
func TestTheSeedAndGenerateStayWhereTheyAreWhateverIsChosen(t *testing.T) {
	view := New(i18n.English, &heldClipboard{}, here)
	window := test.NewWindow(view.Content())
	defer window.Close()
	window.Resize(fyne.NewSize(palette.StartWidth-palette.SidebarWidth, palette.StartHeight))
	view.UseSeed("for-the-test")
	at := fyne.CurrentApp().Driver().AbsolutePositionForObject

	view.Choose("ssn")
	seedAt, generateAt := at(view.seedBox), at(view.generate)
	// ssn reads no setting of its own, email a locale, a first name a locale
	// and a gender, a PESEL a gender and a date of birth.
	for _, kind := range []string{"email", "first_name", "pesel", "ssn"} {
		view.Choose(kind)
		if at(view.seedBox) != seedAt || at(view.generate) != generateAt {
			t.Errorf("beside %s the seed stands at %v and Generate at %v, where they stood at %v and %v",
				kind, at(view.seedBox), at(view.generate), seedAt, generateAt)
		}
	}
	view.Choose("first_name")
	if at(view.locales.OnScreen()).X <= generateAt.X || at(view.gender.OnScreen()).X <= generateAt.X {
		t.Errorf("the locale at %v and the gender at %v do not stand after Generate at %v",
			at(view.locales.OnScreen()), at(view.gender.OnScreen()), generateAt)
	}
}

// 🔴 The seed the screen draws for itself is read whole in its field
// (UX-GUI-020). It was thirty two characters in a field showing about
// seventeen, so the whole seed stood only in the line at the foot.
func TestASeedTheScreenDrawsFitsItsField(t *testing.T) {
	view := New(i18n.English, &heldClipboard{}, here)
	window := test.NewWindow(view.Content())
	defer window.Close()
	window.Resize(fyne.NewSize(palette.StartWidth-palette.SidebarWidth, palette.StartHeight))

	view.again.Tapped(nil)

	drawn := view.seedBox.Text
	if len(drawn) != len(quick.DrawnSeedShape) {
		t.Fatalf("the screen drew the seed %q, of another length than a drawn seed %q", drawn, quick.DrawnSeedShape)
	}
	if shown, needs := parts.Field(view.seedBox).Size().Width, paint.FieldWidth(drawn); shown < needs {
		t.Errorf("the seed field is %v wide and the seed it drew needs %v, so part of it is out of sight",
			shown, needs)
	}
}

// A paste a field leaves out is said on the screen, with the rule of that
// field, and changes nothing else (UX-GUI-007). The rule of each field is the
// one its press would say.
func TestAPasteAFieldLeavesOutIsSaidWithTheRuleOfThatField(t *testing.T) {
	view := New(i18n.English, &heldClipboard{}, here)
	view.UseSeed("for-the-test")
	view.Choose("pesel")
	values, line := view.Value(), view.commandBar.Line.Text
	none := i18n.English.T(i18n.QuickPastedNone)

	for _, paste := range []struct {
		name  string
		field *parts.FieldEntry
		text  string
		rule  string
	}{
		{"a decimal into how many", view.howMany, "10.5", i18n.English.T(i18n.QuickRefusedCountShape)},
		{"a count of more digits than the field holds", view.howMany, strings.Repeat("9", countDigits+1),
			view.ceilingSays()},
		{"a date with slashes", view.born, "1980/05/05", i18n.English.T(i18n.QuickRefusedDate)},
		{"a seed longer than a seed may be", view.seedBox, strings.Repeat("s", seed.Longest+1),
			strconv.Itoa(seed.Longest) + " " + i18n.English.T(i18n.QuickRefusedSeedLong)},
	} {
		t.Run(paste.name, func(t *testing.T) {
			held := paste.field.Text
			paste.field.SetText(paste.text)

			if paste.field.Text != held {
				t.Errorf("the field holds %q after the paste, want %q as before", paste.field.Text, held)
			}
			if want := none + " " + paste.rule; view.Told() != want {
				t.Errorf("the screen says %q, want %q", view.Told(), want)
			}
			if view.Value() != values || view.commandBar.Line.Text != line {
				t.Error("a paste that was left out changed the values or the line at the foot")
			}
		})
	}
}
