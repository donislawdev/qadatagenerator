package quickview

import (
	"maps"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// What a press asks for and what the screen does with the answer: the request the
// fields make, why it is turned down, and the line that asks a terminal for the
// same.

// drawAgain asks for another value of the same kind.
//
// It draws a new seed, which is what running the command a second time does.
// Everything else about the request is left as the person set it.
func (v *View) drawAgain() {
	v.seedBox.SetText("")
	v.draw()
}

// apply is what Generate and Enter in a typed field do: carry out what the
// fields now ask for.
//
// 🔴 Fields asking for exactly what is on screen give the same values, because
// the seed is the same, and producing them again changed nothing a person could
// see: Generate looked like a button that did nothing, while new values came
// from Again at the other end of the screen (UX-GUI-018). So the screen says
// why the values stay, and the clipboard keeps saying what it holds.
func (v *View) apply() {
	if v.asksForWhatIsShown() {
		v.told.SetText(v.text.T(i18n.QuickSameValues))
		v.settle()
		return
	}
	v.draw()
}

// asksForWhatIsShown reports whether the fields, as they stand, ask for the
// request the values on screen came from. An empty seed field asks for a new
// seed, so it never does.
func (v *View) asksForWhatIsShown() bool {
	typedSeed := strings.TrimSpace(v.seedBox.Text)
	if len(v.values) == 0 || typedSeed == "" {
		return false
	}
	wanted, refused := quick.CountFrom(strings.TrimSpace(v.howMany.Text))
	if refused.Refused() {
		return false
	}
	return sameRequest(v.request(v.chooser.Selected, wanted, typedSeed), v.shown)
}

// sameRequest reports whether two requests ask for the same values.
func sameRequest(one, other quick.Request) bool {
	return one.Generator == other.Generator && one.Locale == other.Locale &&
		one.Seed == other.Seed && one.Count == other.Count && maps.Equal(one.Agrees, other.Agrees) &&
		sameSettings(one, other)
}

// draw produces the value for whatever is chosen, and says why when it cannot.
// draw works out what this screen says, then settles what is shown.
//
// Two steps rather than one, because the first has six ways out and the second
// has to happen on every one of them. Written as a single function it would be
// six calls to remember, and the day somebody added a seventh way out the
// screen would show an empty box again.
func (v *View) draw() {
	v.produce()
	v.settle()
}

// produce works out the values and the line that would ask a terminal for
// them, or says why there are none.
func (v *View) produce() {
	v.told.SetText("")
	chosen := v.chooser.Selected
	if chosen == "" {
		v.letGo()
		v.show(nil, quick.Request{}, "")
		v.showRows("")
		return
	}
	v.showRows(chosen)
	// A press that met an empty field is refused, so the field says so too
	// (UX-GUI-016). Typing turns the mark off again (countIsWrong).
	v.howMany.SetInvalid(strings.TrimSpace(v.howMany.Text) == "" || v.countIsWrong(v.howMany.Text))
	v.own.unmark()

	asked, said, carried := v.judge(chosen)
	if said != "" {
		v.letGo()
		v.refuse(said, carried)
		return
	}
	v.ask(asked)
}

// answered puts what the mode produced on the screen, or says why there is
// nothing, back on the thread that draws.
func (v *View) answered(asked quick.Request, produced []string, err error) {
	v.doneWorking()
	defer v.settle()
	v.told.SetText("")
	if err != nil {
		v.refuse(err.Error(), "")
		return
	}
	// The field shows whichever seed produced what is on screen, whether the
	// person typed it or the screen drew it. SetText is guarded by the callback
	// above rather than here, so this cannot start drawing again.
	if v.seedBox.Text != asked.Seed {
		v.seedBox.SetText(asked.Seed)
	}
	// One to a row, which is the same order the command line writes them in, so
	// a person comparing the two surfaces sees one answer rather than two.
	v.show(produced, asked, v.commandFor(asked))
	// Said only where it can happen. One value cannot repeat, and a warning
	// standing beside a screen it does not apply to is how a person learns to
	// stop reading warnings.
	if len(produced) > 1 {
		v.told.SetText(v.text.T(i18n.QuickMayRepeat))
	}
}

// judge builds the request the fields make and says whether it is carried out:
// the request, or the sentence saying why not, with the line a terminal would
// still carry out where there is one.
//
// 🔴 The text of the count is read BEFORE the request is built, because a
// request carries an int and the field carries text. The two questions - is
// this a number, and is this a number of values - keep their two answers: the
// first is the mode's CountFrom, the second is the mode's Check. Only the
// ceiling belongs to this screen, so it is asked last, and it is the one
// refusal that comes with a line: the command line takes any number, and the
// sentence says so.
func (v *View) judge(chosen string) (quick.Request, string, string) {
	wanted, refused := quick.CountFrom(strings.TrimSpace(v.howMany.Text))
	if refused.Refused() {
		return quick.Request{}, v.text.T(refusedSays[refused.Kind]), ""
	}
	// What the field holds is the request, and it is read HERE rather than as
	// somebody types (DEC-235). Trimmed, because a seed pasted out of a log
	// carries the spaces around it and a person cannot see them.
	seedAsked := strings.TrimSpace(v.seedBox.Text)
	if seedAsked == "" {
		drawn, err := quick.NewSeed()
		if err != nil {
			return quick.Request{}, err.Error(), ""
		}
		seedAsked = drawn
	}
	asked := v.request(chosen, wanted, seedAsked)
	if refusal := quick.Check(asked); refusal.Refused() {
		return asked, v.own.wordRefusal(refusal), ""
	}
	if wanted > mostShown {
		return asked, v.ceilingSays(), v.commandFor(asked)
	}
	return asked, "", ""
}

// refuse says why nothing new was produced, and puts the line at the foot.
//
// # Why the values on screen may stay (UX-GUI-016)
//
// Every refusal took them away until 2026-12-07, so a nought typed by mistake
// cost the set somebody was reading. They stay while they are still of the
// kind, the locale and the gender chosen, and the sentence says they are from
// before. A refusal that came with another choice takes them away, because
// values of one kind under the name of another would be a wrong answer rather
// than an old one.
//
// # Why the line follows the values rather than the request (B-267)
//
// The line was set before the request was judged, so after a refusal it offered
// a command the command line refuses too. It is now the line given, which only
// a request turned down by this screen's ceiling has, or else the line of the
// values on screen, or none.
func (v *View) refuse(said, line string) {
	if v.keepsValues() {
		said += " " + v.text.T(i18n.QuickRefusedKept)
	} else {
		v.show(nil, quick.Request{}, "")
	}
	v.told.SetText(said)
	if line == "" {
		line = v.shownLine
	}
	v.commandBar.SetText(line)
}

// keepsValues reports whether the values on screen are of what is chosen now:
// the same kind, and the same locale and gender where the screen asks for them.
func (v *View) keepsValues() bool {
	return len(v.values) > 0 && v.shown.Generator == v.chooser.Selected &&
		v.shown.Locale == v.localeAsked() &&
		v.shown.Agrees[quick.RoleGender] == v.bindings()[quick.RoleGender]
}

// show puts a set of values on screen with the request they came from and the
// line that reproduces them, or takes them away given none. New values mean the
// clipboard no longer holds what is on screen, so nothing says it does.
func (v *View) show(values []string, asked quick.Request, line string) {
	v.values, v.shown, v.shownLine = values, asked, line
	v.commandBar.SetText(line)
	v.copied.forget()
}

// request is what the person on this screen asked for.
func (v *View) request(generator string, count int, seed string) quick.Request {
	return quick.Request{
		Generator: generator, Locale: v.localeAsked(), Seed: seed, Agrees: v.bindings(),
		Count: count, Settings: v.own.asked(),
	}
}

// localeAsked is the locale the request carries, which is none where the screen
// shows no choice of locale.
//
// For the reason bindings sends only what is on screen: a locale chosen beside
// a first name and kept while a PESEL is chosen would be a setting nobody can
// see. Leaving it out changes no value, which the guard beside the register
// measures, and keeps the line at the foot free of a flag that does nothing.
func (v *View) localeAsked() string {
	if !v.showing[settingLocale] {
		return ""
	}
	return v.locale
}

// bindings are the values the two fields carry, with an unchosen gender
// carrying nothing.
//
// 🔴 Only a field that is ON SCREEN is part of the request, which is what
// v.showing records. A field showRows took away keeps what was typed into it,
// so coming back to a kind that reads it applies it again, but it is not sent
// while hidden. It was sent until 2026-11-12, and the mode refuses a role the
// chosen kind does not read: a gender chosen for a first name turned the next
// ISBN into a refusal naming a field nobody could see or clear, and the command
// at the foot carried the same flag (B-365).
func (v *View) bindings() map[string]string {
	bound := map[string]string{}
	if v.showing[quick.RoleGender] && v.gender.Selected != "" &&
		v.gender.Selected != v.text.T(i18n.QuickGenderAny) {
		bound[quick.RoleGender] = v.gender.Selected
	}
	if v.showing[quick.RoleBirthDate] && v.born.Text != "" {
		bound[quick.RoleBirthDate] = v.born.Text
	}
	return bound
}

// commandFor is the line that asks a terminal for what this screen is showing.
//
// The seed is always written out, and that is the point of the line rather
// than a detail of it. Without one the command line draws a fresh seed and
// says so, so a line copied without it would produce a different value from
// the one on screen, which is the one thing this bridge must not do.
func (v *View) commandFor(asked quick.Request) string {
	// The count is written only where it differs from what the verb does
	// without it. A line carrying --count 1 would say something the verb
	// already does, and every flag on this line is one more thing to read.
	count := strconv.Itoa(asked.Count)
	if count == commandDefault {
		count = ""
	}
	line := commandline.New(commandline.Quick).
		Flag(commandline.Count, count).
		Flag(commandline.Locale, asked.Locale).
		Flag(commandline.Gender, asked.Agrees[quick.RoleGender]).
		Flag(commandline.BirthDate, asked.Agrees[quick.RoleBirthDate])
	// In the order of their names, never of a map, so the line is the same
	// line on every draw (commandline.Line says why).
	for _, name := range quick.SettingNames() {
		line.Flag(commandline.Setting(name), asked.Settings[name])
	}
	return line.Flag(commandline.Seed, asked.Seed).
		Argument(asked.Generator).
		String()
}

// refusedSays is every refusal the mode can produce, in the words of this
// surface.
//
// A register rather than a switch, for the reason the command line writes
// beside its own: a switch has a last branch, and a kind added to the mode and
// forgotten here would land in it and show a confident sentence about a
// different refusal. The guard beside this file holds it against quick.Kinds in
// both directions.
var refusedSays = map[quick.RefusalKind]i18n.Key{
	quick.UnknownGenerator: i18n.QuickRefusedGenerator,
	quick.RoleNotRead:      i18n.QuickRefusedRole,
	quick.UnreadableGender: i18n.QuickRefusedGender,
	quick.UnreadableDate:   i18n.QuickRefusedDate,
	quick.CountNotPositive: i18n.QuickRefusedCount,
	quick.CountNotWhole:    i18n.QuickRefusedCountShape,
	quick.Unavailable:      i18n.QuickRefusedUnavailable,
	quick.SettingNotRead:   i18n.QuickRefusedSetting,
	// Said only for a setting this screen has no field for, which cannot
	// happen while every declared setting has one: wordRefusal says a refused
	// setting in its own words first.
	quick.SettingRefused: i18n.QuickRefusedSettingValue,
	// The same: every pair this build can refuse has a sentence of its own.
	quick.SettingsDisagree: i18n.QuickRefusedTogether,
}
