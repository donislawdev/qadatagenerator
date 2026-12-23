package quickview

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// Every setting a generator declares has a field worded here, and nothing is
// worded for a setting nobody declares, so a setting added tomorrow cannot
// reach the window without its words.
func TestEverySettingHasAFieldWorded(t *testing.T) {
	for _, gap := range settingFieldGaps(settingFields) {
		t.Error(gap)
	}
	// The canary: a register missing the one setting there is, and one holding
	// a setting nobody declares, are both found.
	planted := maps.Clone(settingFields)
	delete(planted, quick.SettingPattern)
	planted["no-such-setting"] = settingFields[quick.SettingPattern]
	if gaps := settingFieldGaps(planted); len(gaps) != 2 {
		t.Errorf("a register with one setting missing and one extra gave %d findings: %v", len(gaps), gaps)
	}
	// The same for the words of a pair: one missing, and one given to a
	// setting nothing holds against another.
	planted = maps.Clone(settingFields)
	year, cost := planted[quick.SettingLastYear], planted[quick.SettingCost]
	year.together, cost.together = "", i18n.QuickRefusedYears
	planted[quick.SettingLastYear], planted[quick.SettingCost] = year, cost
	if gaps := settingFieldGaps(planted); len(gaps) != 2 {
		t.Errorf("a register with a pair unworded and one worded for nothing gave %d findings: %v", len(gaps), gaps)
	}
}

// A note saying the bounds of a setting is true for every kind taking it,
// because the row is kept when the kind changes to another with the same
// settings and the note under the field stays as it was built.
func TestANoteWithBoundsIsTrueForEveryKindTakingTheSetting(t *testing.T) {
	noted := 0
	for name, words := range settingFields {
		if !words.noteBounds {
			continue
		}
		noted++
		takers := quick.TakersOf(name)
		first, _ := quick.SettingOf(takers[0], name)
		if first.Least >= first.Most {
			t.Errorf("the note of %s says %d to %d", name, first.Least, first.Most)
		}
		for _, taker := range takers[1:] {
			if own, _ := quick.SettingOf(taker, name); own.Least != first.Least || own.Most != first.Most {
				t.Errorf("%s runs from %d to %d for %s and from %d to %d for %s, and its note says one of them",
					name, first.Least, first.Most, takers[0], own.Least, own.Most, taker)
			}
		}
	}
	if noted == 0 {
		t.Error("no note says the bounds of its setting, so nothing here was checked")
	}
}

// settingFieldGaps is every way the register fails the declared settings.
func settingFieldGaps(register map[string]settingField) []string {
	var gaps []string
	declared := quick.SettingNames()
	for _, name := range declared {
		words, held := register[name]
		switch {
		case !held:
			gaps = append(gaps, "the setting "+name+" has no field worded on the Quick value screen")
		case words.label == "":
			gaps = append(gaps, "the field of the setting "+name+" has no label")
		case settingShape(name).Kind == quick.SettingChoice:
			gaps = append(gaps, choiceGaps(name, words)...)
		case words.note == "" || words.refused == "":
			gaps = append(gaps, "the field of the setting "+name+" is worded only in part")
		case words.sample == "" && settingShape(name).Kind != quick.SettingWhole:
			// A whole number is as wide as its digits (fieldSample), and text
			// has no width without a sample.
			gaps = append(gaps, "the field of the setting "+name+" has no sample to be as wide as")
		}
		for offered := range words.explains {
			if shape := settingShape(name); !slices.Contains(shape.Choices, offered) && !slices.Contains(shape.Suggested, offered) {
				gaps = append(gaps, "the list of the setting "+name+" explains "+offered+", which it does not offer")
			}
		}
		if joined := slices.Contains(quick.SettingsJoined(), name); held && joined != (words.together != "") {
			gaps = append(gaps, "the setting "+name+" can be refused against another one, or has words for it, and not both")
		}
		// What the field takes comes from the declaration, so a declaration
		// that leaves it out would give a field that takes nothing.
		if shape, found := quick.SettingNamed(name); !found || shape.Longest <= 0 || shape.Takes == nil {
			gaps = append(gaps, "the setting "+name+" does not say what its field takes")
		}
		// showing holds the settings beside the roles and the locale, so a
		// setting named like one of them would show or hide the wrong field.
		if name == settingLocale || name == quick.RoleGender || name == quick.RoleBirthDate {
			gaps = append(gaps, "the setting "+name+" is named like another field of the screen")
		}
	}
	for name := range register {
		if !slices.Contains(declared, name) {
			gaps = append(gaps, "the Quick value screen words a field for "+name+", which no generator declares")
		}
	}
	return gaps
}

// choiceGaps is every way the words of a list fail its declared choices: a
// choice the list would show as an empty line, and a word for a choice nobody
// declares.
func choiceGaps(name string, words settingField) []string {
	var gaps []string
	choices := settingShape(name).Choices
	for _, choice := range choices {
		if words.choices[choice] == "" {
			gaps = append(gaps, "the list of the setting "+name+" has no words for "+choice)
		}
	}
	for choice := range words.choices {
		if !slices.Contains(choices, choice) {
			gaps = append(gaps, "the list of the setting "+name+" words "+choice+", which it does not offer")
		}
	}
	return gaps
}

// The canary of the words of a list: one choice left unworded and one worded
// that the declaration does not offer are both found.
func TestEveryChoiceOfAListIsWorded(t *testing.T) {
	planted := settingFields[quick.SettingBrand]
	planted.choices = maps.Clone(planted.choices)
	delete(planted.choices, "visa")
	planted.choices["diners"] = i18n.QuickBrandAny
	if gaps := choiceGaps(quick.SettingBrand, planted); len(gaps) != 2 {
		t.Errorf("a list with one choice unworded and one extra gave %d findings: %v", len(gaps), gaps)
	}
}

// The form of a country code is a list only beside a country code, and the line
// at the foot carries it only while it is not the default.
func TestTheFormOfACountryCodeIsChosenFromAList(t *testing.T) {
	view := New(i18n.English, &heldClipboard{}, here)
	view.UseSeed("for-the-test")
	view.Choose("currency")
	if view.Shows(quick.SettingCodeFormat) {
		t.Error("a currency code has one form and the list of forms is on screen")
	}
	view.Choose("country_code")
	if !view.Shows(quick.SettingCodeFormat) {
		t.Fatal("a country code has three forms and the list of them is not on screen")
	}
	shapedLike(t, view, `^[A-Z]{2}$`)
	if strings.Contains(view.commandBar.Line.Text, "--code-format") {
		t.Errorf("the default was put on the line: %q", view.commandBar.Line.Text)
	}
	for choice, shape := range map[string]string{"alpha-3": `^[A-Z]{3}$`, "numeric": `^[0-9]{3}$`} {
		view.SetSetting(quick.SettingCodeFormat, choice)
		shapedLike(t, view, shape)
		if !strings.Contains(view.commandBar.Line.Text, "--code-format "+choice) {
			t.Errorf("the line at the foot does not carry %s: %q", choice, view.commandBar.Line.Text)
		}
	}
}

// The brand and the grouping are lists only beside a card. Choosing in them
// draws the card numbers of that brand in those groups, and the line at the
// foot carries each only while it is not the default (DEC-380).
func TestABrandAndAGroupingAreChosenOnlyBesideACard(t *testing.T) {
	view := New(i18n.English, &heldClipboard{}, here)
	view.UseSeed("for-the-test")
	view.Choose("sku")
	if view.Shows(quick.SettingBrand) || view.Shows(quick.SettingGrouping) {
		t.Error("a SKU takes no brand and no grouping and a list is on screen")
	}

	view.Choose("card")
	if !view.Shows(quick.SettingBrand) || !view.Shows(quick.SettingGrouping) {
		t.Fatal("a card takes a brand and a grouping and a list is not on screen")
	}
	if got := view.own.lists[quick.SettingBrand].Selected; got != view.text.T(i18n.QuickBrandAny) {
		t.Errorf("the brand list opens on %q rather than on the default", got)
	}
	if strings.Contains(view.commandBar.Line.Text, "--brand") || strings.Contains(view.commandBar.Line.Text, "--grouping") {
		t.Errorf("the defaults were put on the line: %q", view.commandBar.Line.Text)
	}
	shapedLike(t, view, `^[0-9]{15,16}$`)

	view.SetSetting(quick.SettingBrand, "amex")
	view.SetSetting(quick.SettingGrouping, "spaces")
	shapedLike(t, view, `^3[47][0-9]{2} [0-9]{6} [0-9]{5}$`)
	if !strings.Contains(view.commandBar.Line.Text, "--brand amex") || !strings.Contains(view.commandBar.Line.Text, "--grouping spaces") {
		t.Errorf("the line at the foot does not carry the choices: %q", view.commandBar.Line.Text)
	}
	if got := view.own.lists[quick.SettingBrand].Selected; got != "American Express" {
		t.Errorf("the brand list shows %q for amex", got)
	}

	// A kind that takes neither leaves both out of the request and the line,
	// and coming back draws with them again.
	view.Choose("sku")
	if strings.Contains(view.commandBar.Line.Text, "--brand") || view.Value() == "" {
		t.Errorf("a brand nobody can see reached a SKU: %q, %q", view.commandBar.Line.Text, view.Told())
	}
	view.Choose("card")
	shapedLike(t, view, `^3[47][0-9]{2} [0-9]{6} [0-9]{5}$`)

	// A security code takes the brand and no grouping, and four digits are
	// what an American Express card has.
	view.Choose("card_cvc")
	if !view.Shows(quick.SettingBrand) || view.Shows(quick.SettingGrouping) {
		t.Error("a security code takes a brand alone and the screen shows something else")
	}
	shapedLike(t, view, `^[0-9]{4}$`)
	view.SetSetting(quick.SettingBrand, "visa")
	shapedLike(t, view, `^[0-9]{3}$`)
}

// The years and the way of writing one reach the dates on screen and the line
// at the foot, each only beside a kind that takes it (DEC-380).
func TestTheYearsAndTheirDigitsReachAnExpiryDate(t *testing.T) {
	view := New(i18n.English, &heldClipboard{}, here)
	view.UseSeed("for-the-test")
	settings := []string{quick.SettingFirstYear, quick.SettingLastYear, quick.SettingYearDigits}
	view.Choose("card")
	for _, name := range settings {
		if view.Shows(name) {
			t.Errorf("a card number takes no %s and its field is on screen", name)
		}
	}
	view.Choose("card_expiry")
	for _, name := range settings {
		if !view.Shows(name) {
			t.Fatalf("an expiry date takes %s and its field is not on screen", name)
		}
	}
	if first, last := view.own.boxes[quick.SettingFirstYear].PlaceHolder,
		view.own.boxes[quick.SettingLastYear].PlaceHolder; first != "2030" || last != "2039" {
		t.Errorf("the empty fields show %q and %q rather than the years the dates are drawn from", first, last)
	}
	shapedLike(t, view, `^(0[1-9]|1[0-2])/3[0-9]$`)

	view.SetSetting(quick.SettingFirstYear, "2038")
	shapedLike(t, view, `^(0[1-9]|1[0-2])/3[89]$`)
	view.SetSetting(quick.SettingLastYear, "2038")
	view.SetSetting(quick.SettingYearDigits, "4")
	shapedLike(t, view, `^(0[1-9]|1[0-2])/2038$`)
	for _, carried := range []string{"--first-year 2038", "--last-year 2038", "--year-digits 4"} {
		if !strings.Contains(view.commandBar.Line.Text, carried) {
			t.Errorf("the line at the foot does not carry %s: %q", carried, view.commandBar.Line.Text)
		}
	}
}

// Two years in the wrong order are refused in the words of the pair rather than
// with the bounds of one field, which both of them keep, and correcting either
// one takes the mark off.
func TestYearsInTheWrongOrderAreSaidAsAPairAndEitherOneMends(t *testing.T) {
	view := New(i18n.English, &heldClipboard{}, here)
	view.UseSeed("for-the-test")
	view.Choose("card_expiry")
	view.SetSetting(quick.SettingLastYear, "2032")
	before := view.Value()
	view.SetSetting(quick.SettingFirstYear, "2035")

	first, last := view.own.boxes[quick.SettingFirstYear], view.own.boxes[quick.SettingLastYear]
	if !strings.Contains(view.Told(), view.text.T(i18n.QuickRefusedYears)) || view.Value() != before {
		t.Errorf("2035 to 2032 was answered with %q, and the values moved from %q to %q", view.Told(), before, view.Value())
	}
	if first.Invalid() || !last.Invalid() {
		t.Errorf("the first year is marked %v and the last %v, and the last one is what is refused", first.Invalid(), last.Invalid())
	}
	view.SetSetting(quick.SettingFirstYear, "2031")
	if last.Invalid() || view.Value() == before {
		t.Errorf("the first year was mended and the last one is marked %v beside %q", last.Invalid(), view.Value())
	}

	view.SetSetting(quick.SettingFirstYear, "1999")
	if !first.Invalid() || !strings.Contains(view.Told(), "from 2000 to 2099") {
		t.Errorf("1999 was answered with %q and the field is marked %v", view.Told(), first.Invalid())
	}
}

// The pattern is a field only beside a kind that takes one, the values are
// drawn in what is typed into it, and the line at the foot carries it only
// while it holds something (DEC-363).
func TestAPatternIsTypedOnlyBesideAKindThatTakesOne(t *testing.T) {
	view := New(i18n.English, &heldClipboard{}, here)
	view.UseSeed("for-the-test")
	view.Choose("first_name")
	if view.Shows(quick.SettingPattern) {
		t.Error("a given name takes no pattern and the field is on screen")
	}

	view.Choose("sku")
	if !view.Shows(quick.SettingPattern) {
		t.Fatal("a SKU takes a pattern and the field is not on screen")
	}
	box := view.own.boxes[quick.SettingPattern]
	if box.PlaceHolder != quick.SettingDefault("sku", quick.SettingPattern) {
		t.Errorf("the empty field shows %q rather than the pattern it is drawn in", box.PlaceHolder)
	}
	shapedLike(t, view, `^[A-Z]{3}-[0-9]{5}$`)

	view.SetSetting(quick.SettingPattern, "AB-##")
	shapedLike(t, view, `^AB-[0-9]{2}$`)
	if !strings.Contains(view.commandBar.Line.Text, "--pattern 'AB-##'") {
		t.Errorf("the line at the foot does not carry the pattern: %q", view.commandBar.Line.Text)
	}

	// A kind that takes no pattern leaves the typed one out of the request and
	// the line, and coming back applies it again.
	view.Choose("first_name")
	if strings.Contains(view.commandBar.Line.Text, "--pattern") || view.Value() == "" {
		t.Errorf("a pattern nobody can see reached a given name: %q, %q", view.commandBar.Line.Text, view.Told())
	}
	view.Choose("sku")
	shapedLike(t, view, `^AB-[0-9]{2}$`)

	view.SetSetting(quick.SettingPattern, "")
	shapedLike(t, view, `^[A-Z]{3}-[0-9]{5}$`)
	if strings.Contains(view.commandBar.Line.Text, "--pattern") {
		t.Errorf("an empty field put a pattern on the line: %q", view.commandBar.Line.Text)
	}
}

// shapedLike holds every value on screen to a shape, and asks that there is one.
func shapedLike(t *testing.T, view *View, shape string) {
	t.Helper()
	if view.Value() == "" {
		t.Fatalf("nothing is on screen, and the screen says %q", view.Told())
	}
	matching := regexp.MustCompile(shape)
	for _, value := range strings.Split(view.Value(), "\n") {
		if !matching.MatchString(value) {
			t.Errorf("%q is not shaped like %s", value, shape)
		}
	}
}

// A cost typed beside bcrypt is the cost of the hashes on screen, and one
// outside the format is refused with the bounds and the default of the kind on
// screen. The first version read those where they are left out and said "from
// 0 to 0", which only a render showed.
func TestACostReachesTheHashAndOneOutsideItsBoundsIsRefused(t *testing.T) {
	view := New(i18n.English, &heldClipboard{}, here)
	view.UseSeed("for-the-test")
	view.Choose("bcrypt")
	view.SetSetting(quick.SettingCost, "5")
	for _, value := range strings.Split(view.Value(), "\n") {
		if !strings.HasPrefix(value, "$2a$05$") {
			t.Fatalf("a cost of 5 gave %q", value)
		}
	}
	view.SetSetting(quick.SettingCost, "32")
	said := view.Told()
	if !strings.Contains(said, "from 4 to 31") || !strings.Contains(said, "empty for 4") {
		t.Errorf("a cost of 32 was answered with %q, without the bounds 4 to 31 and the default 4", said)
	}
	if !view.own.boxes[quick.SettingCost].Invalid() {
		t.Error("the cost field is not marked after its value was refused")
	}
}

// A pattern the generator refuses is said in the words of the field, the field
// is marked until the next key, and the values from before stay. The field
// keeps out what a pattern never holds, and a paste holding it is left out
// whole with the rule said.
func TestARefusedPatternMarksItsFieldAndSaysWhy(t *testing.T) {
	view := New(i18n.English, &heldClipboard{}, here)
	view.UseSeed("for-the-test")
	view.Choose("sku")
	before := view.Value()
	box := view.own.boxes[quick.SettingPattern]

	view.SetSetting(quick.SettingPattern, "SKU")
	if !strings.Contains(view.Told(), view.own.refusedSays(quick.SettingPattern)) {
		t.Errorf("a pattern with nothing to draw was answered with %q", view.Told())
	}
	if !strings.Contains(view.own.refusedSays(quick.SettingPattern), "64") {
		t.Errorf("the refusal does not say how long a pattern may be: %q",
			view.own.refusedSays(quick.SettingPattern))
	}
	if !box.Invalid() || view.Value() != before {
		t.Errorf("the field is marked %v and the values moved from %q to %q", box.Invalid(), before, view.Value())
	}
	box.SetText("SKU-")
	if box.Invalid() {
		t.Error("the field stayed marked after a key was typed into it")
	}

	box.SetText("")
	box.SetText("A")
	box.SetText(`A\`)
	if box.Text != "A" {
		t.Errorf("a backslash typed into the field left it holding %q", box.Text)
	}
	box.SetText("Aé#")
	if box.Text != "A" || !strings.Contains(view.Told(), view.text.T(i18n.QuickPastedNone)) {
		t.Errorf("a paste holding a letter a pattern never takes left %q and said %q", box.Text, view.Told())
	}
}
