package cli

import (
	"cmp"
	"errors"
	"flag"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// quickWith writes one value and nothing else, once its arguments have been
// read.
//
// # Why this verb has no output beyond the value
//
// It is the one command whose whole answer is meant to be piped, pasted or read
// off a terminal in a second. A note about what was produced, a manifest or a
// summary would each be another line to skip past, and the run writes nothing
// to a disk for any of them to describe.
//
// The seed is the exception to that silence and it is deliberate: a run that
// drew its own seed says so on the log channel, because otherwise the one thing
// somebody needs in order to ask for the same value again is the one thing they
// cannot get. The log channel rather than the data channel, so a pipe reading
// the value never sees it.
//
// Both documents describing this verb write the name first and the flags after
// it, and so does anybody typing it, which is why this verb was the first to
// read its flags on either side of what they apply to.
func quickWith(out *streams, given parsed[*quickFlags]) int {
	own := given.own
	named, arity := oneGenerator(given.rest)
	if arity.what != "" {
		return usage(out, arity)
	}

	if refusal, tooLong := seedRefused(*own.seed); tooLong {
		return usage(out, refusal)
	}

	wanted, shape := wholeCount(*own.count)
	if shape.what != "" {
		return usage(out, shape)
	}

	return writeValues(out, quick.Request{
		Generator: named, Locale: *own.locale, Seed: *own.seed, Count: wanted,
		Agrees:   boundBy(given.set, *own.gender, *own.birthDate),
		Settings: settingsBy(given.set, own.settings),
	})
}

// quickFlags are the flags quick takes beside the flags of the tool.
//
// Declared in a function of their own, as generate and corrupt declare theirs,
// because that function is what the table of verbs builds the set from. Until
// 2026-11-03 they were declared inside the body of the verb, and the guard over
// flags nobody documented went past quick as a verb it could not build.
type quickFlags struct {
	locale    *string
	seed      *string
	gender    *string
	birthDate *string
	count     *string
	// settings holds one flag for every setting a generator of this build
	// takes, keyed by its name (DEC-363).
	settings map[string]*string
}

func declareQuick(set *flag.FlagSet) *quickFlags {
	own := &quickFlags{
		locale:    set.String("locale", "", ""),
		seed:      set.String("seed", "", ""),
		gender:    set.String("gender", "", ""),
		birthDate: set.String("birth-date", "", ""),
		// A string rather than set.Int, as every other flag of this tool is,
		// so that a number nobody could read is refused in the four parts this
		// project writes rather than in the flag package's own one line.
		count:    set.String("count", "1", ""),
		settings: map[string]*string{},
	}
	// Named after the settings the generators declare rather than written
	// out here, so a setting a generator gains is a flag without a line of
	// this file. The flag package refuses a name declared twice by stopping
	// the program, and the guard beside this file declares the set to show
	// no setting is named like a flag this command already has.
	for _, name := range quick.SettingNames() {
		own.settings[name] = set.String(settingFlag(name), "", "")
	}
	return own
}

// oneGenerator is the one generator the command line named, wherever it stood
// among the flags, or the refusal when there was not exactly one.
//
// Apart from quickWith because that function passed the limit on the length of
// a function. The seam is the one wholeCount below already uses: the flags are
// read there, and what the arguments left over mean is answered here.
func oneGenerator(left []string) (string, problem) {
	if len(left) != 1 {
		return "", problem{
			what:    problemQuickArguments,
			why:     problemQuickArgumentsWhy,
			allowed: problemQuickArgumentsAllowed,
			instead: problemQuickArgumentsDo,
		}
	}
	return left[0], problem{}
}

// wholeCount reads how many values were asked for, and says which way the text
// failed rather than that it failed.
//
// 🔴 # Why only the SHAPE is decided here
//
// A count below one is refused too, and not here: it is refused by the mode,
// which is where the reason lives, so that the window and the command line
// cannot come to disagree about it. What cannot be asked of the mode is text
// that never became a number, because the mode takes an int. So this answers
// "is this a number" and the mode answers "is this a number of values".
//
// strconv.Atoi is base ten whatever the digits look like, which matters here
// for a reason this project has already paid for: a count of 010 in a recipe
// once produced eight rows, because the reader it went through read a leading
// nought as octal. Atoi reads 010 as ten, and the guard beside this says so.
func wholeCount(text string) (int, problem) {
	// 🔴 The reading is the mode's since 2026-09-09, so that the window's field
	// and this flag cannot come to disagree about what 010 means. What stays
	// here is the WORDING: this surface says what, why and instead, and the
	// window says one sentence out of a catalogue.
	number, refused := quick.CountFrom(text)
	if refused.Kind == quick.NotRefused {
		return number, problem{}
	}
	_, err := strconv.Atoi(text)
	if errors.Is(err, strconv.ErrRange) {
		return 0, problem{
			what:    problemQuickCountRange + text,
			why:     problemQuickCountRangeWhy,
			instead: problemQuickCountRangeDo,
		}
	}
	return 0, problem{
		what:    problemQuickCountShape + text,
		why:     problemQuickCountShapeWhy,
		instead: problemQuickCountShapeDo,
	}
}

// boundBy is what the two consistency flags said, and nothing for the ones that
// were left out.
//
// A flag left out is not the same as a flag given empty, and the agreement
// carries only what was actually said. Binding an empty gender would make the
// run refuse a value nobody typed.
func boundBy(set *flag.FlagSet, gender, birthDate string) map[string]string {
	agrees := map[string]string{}
	if isSet(set, "gender") {
		agrees[provider.RoleGender] = gender
	}
	if isSet(set, "birth-date") {
		agrees[provider.RoleBirthDate] = birthDate
	}
	return agrees
}

// settingsBy is what the setting flags said, and nothing for the ones that were
// left out, for the reason boundBy gives: a flag given empty is a value the
// generator is asked about, and a flag left out is its default.
func settingsBy(set *flag.FlagSet, flags map[string]*string) map[string]string {
	settings := map[string]string{}
	for name, given := range flags {
		if isSet(set, settingFlag(name)) {
			settings[name] = *given
		}
	}
	return settings
}

// quickRefusalSays is every refusal this mode can produce, in the words this
// surface uses for it.
//
// A register rather than a switch, for the reason written beside the one next
// door: a switch has a last branch, and a kind added to the mode and forgotten
// here lands in it, producing a confident four part message about a different
// refusal entirely. A register can be held against the list of kinds in both
// directions, and the guard beside it does that.
var quickRefusalSays = map[quick.RefusalKind]refusalWords{
	quick.UnknownGenerator: {
		what: problemQuickUnknownGenerator, why: problemQuickUnknownGeneratorWhy,
		instead: problemQuickUnknownGeneratorDo,
	},
	quick.RoleNotRead: {
		what: problemQuickRoleNotRead, why: problemQuickRoleNotReadWhy,
		instead: problemQuickRoleNotReadDo,
	},
	quick.UnreadableGender: {
		what: problemQuickGender, why: problemQuickGenderWhy,
		instead: problemQuickGenderDo,
	},
	quick.UnreadableDate: {
		what: problemQuickDate, why: problemQuickDateWhy,
		allowed: problemQuickDateAllowed, instead: problemQuickDateDo,
	},
	quick.CountNotPositive: {
		what: problemQuickCount, why: problemQuickCountWhy,
		allowed: problemQuickCountAllowed, instead: problemQuickCountDo,
	},
	// Worded although this surface reads the count itself and never hands
	// the mode text, because the register is closed in both directions and a
	// kind left unworded is a refusal with nothing to say on the day it is
	// reached. The words are the ones the reading of --count already uses.
	quick.CountNotWhole: {
		what: problemQuickCountShape, why: problemQuickCountShapeWhy,
		instead: problemQuickCountShapeDo,
	},
	quick.Unavailable: {
		what: problemQuickUnavailable, why: problemQuickUnavailableWhy,
		instead: problemQuickUnavailableDo,
	},
	quick.SettingNotRead: {
		what: problemQuickSettingNotRead, why: problemQuickSettingNotReadWhy,
		instead: problemQuickSettingNotReadDo,
	},
	// The generator's own reason is the heart of this one, so the words here
	// join it to the flag and stand in for what to do only where the reason
	// carries nothing.
	quick.SettingRefused: {
		what: problemQuickSettingRefused, why: problemQuickSettingRefusedWhy,
		instead: problemQuickSettingRefusedDo,
	},
	// The same words, because the generator's reason names both settings.
	quick.SettingsDisagree: {
		what: problemQuickSettingRefused, why: problemQuickSettingRefusedWhy,
		instead: problemQuickSettingRefusedDo,
	},
}

// quickRefusalOf turns a refusal of the mode into the four parts a person reads.
func quickRefusalOf(refusal quick.Refusal) problem {
	words, known := quickRefusalSays[refusal.Kind]
	if !known {
		// Loud rather than a message about the wrong thing. A kind with no
		// words here is a defect of ours, and the guard beside this register
		// exists so that this branch stays unreachable.
		return problem{
			what:    problemQuickUnknownRefusal,
			why:     problemQuickUnknownRefusalWhy,
			instead: doAboutRuntime,
		}
	}
	what := words.what + refusal.Value
	instead := words.instead
	switch refusal.Kind {
	case quick.RoleNotRead:
		what += problemQuickRoleNotReadJoin + refusal.Role + inLocale(refusal.Locale)
	case quick.Unavailable:
		what += inLocale(refusal.Locale)
	case quick.SettingNotRead:
		what = commandline.Setting(refusal.Setting) + words.what + refusal.Value
	case quick.SettingRefused, quick.SettingsDisagree:
		// The generator names a setting as a recipe writes it, and here it was
		// typed as a flag. Only the names it can be about are respelled, so a
		// value somebody typed is quoted back as they typed it.
		named := []string{refusal.Setting}
		if refusal.Kind == quick.SettingsDisagree {
			named = quick.SettingNames()
		}
		what = commandline.Setting(refusal.Setting) + words.what + asFlags(refusal.Reason.Error(), named)
		if said := fault.InsteadOf(refusal.Reason); said != "" {
			instead = asFlags(said, named)
		}
	case quick.NotRefused, quick.UnknownGenerator, quick.UnreadableGender, quick.UnreadableDate,
		quick.CountNotPositive, quick.CountNotWhole:
		// The words of the register and the value typed say all of it.
	}
	// The register wins where it has an answer, because a refusal whose
	// accepted values are a sentence rather than a list has no list to carry.
	allowed := words.allowed
	if allowed == "" {
		allowed = strings.Join(refusal.Allowed, ", ")
	}
	return problem{
		what:    what,
		why:     words.why,
		allowed: allowed,
		instead: instead,
	}
}

// inLocale names the locale only where it is what makes the answer no.
//
// A surname reads the gender in Polish and not in English, so a refusal leaving
// the locale out would read as a rule of the tool rather than as a property of
// the data somebody asked for.
func inLocale(locale string) string {
	if locale == "" {
		return ""
	}
	return problemQuickInLocale + locale
}

// writeValues draws the values and puts them on the data channel as they come.
//
// Split from reading the command line above it for the reason every other verb
// here is split the same way: what was asked for and what is done about it are
// two things, and the second one is what a test wants to reach.
//
// 🔴 # Why a signal is not caught here, unlike in generate and corrupt
//
// The command line contract catches a signal only where a run has something to
// take back (docs/09), and this verb writes no file. Catching it would also
// change what a shell does: measured 2026-10-28 with bash 5.3.9, a loop whose
// command catches the interrupt and exits with 130 runs on to its next round,
// while a loop whose command dies of it ends. This is the verb people put in a
// loop. A value is never cut in half by the kill either, see batchBytes.
func writeValues(out *streams, asked quick.Request) int {
	chosenSeed := asked.Seed
	if asked.Seed == "" {
		fresh, err := quick.NewSeed()
		if err != nil {
			return fail(out, err)
		}
		asked.Seed = fresh
	}
	drawn := asked.Seed

	if refusal := quick.Check(asked); refusal.Refused() {
		return usage(out, quickRefusalOf(refusal))
	}

	// One value to a line, and nothing around them. A count, a heading or a
	// blank line between them would each be something for a pipe to strip, and
	// this is the one verb whose whole answer is meant to be piped. The first
	// failed write ends the drawing, because nothing after it can arrive.
	wrote := false
	until := out.untilStopped()
	err := quick.EachUntil(asked, until, func(value string) error {
		wrote = true
		out.emitBatched(value)
		return cmp.Or(out.dataErr, until.Stopped())
	})
	out.flushBatch()
	if chosenSeed == "" && wrote {
		// note rather than info, and the difference is the whole point: info is
		// silent unless somebody asked for progress detail, and this is not
		// progress. It is the one thing needed to ask for the same value
		// again, so it is silent only under --quiet, which asked for failures
		// alone.
		//
		// Said after the value rather than before it, so that a person reading
		// a terminal sees what they asked for first. The two channels are
		// separate, so the order only matters to a pair of eyes.
		//
		// Said also when the output failed after the first value, because a
		// reader that took the first values and left needs this line to get
		// the same ones again. Not said when nothing was drawn at all.
		out.note(quickSeedDrawn + drawn)
	}
	if err != nil {
		return finishFailed(out, err)
	}
	return finish(out, codeOK)
}

// isSet reports whether that flag was given on the command line.
//
// The flag package has no other way to tell an absent flag from one given its
// zero value, and here the difference is the whole meaning: an absent gender
// draws one, and an empty gender is a value no scheme can encode.
func isSet(set *flag.FlagSet, name string) bool {
	given := false
	set.Visit(func(f *flag.Flag) {
		if f.Name == name {
			given = true
		}
	})
	return given
}
