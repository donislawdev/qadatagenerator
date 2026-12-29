// Package quick answers the shortest question this tool takes: one value, from
// one generator, with no recipe and nothing written anywhere.
//
// # Why this is a package of its own rather than part of a surface
//
// It sits where the take and corrupt mode sits: above the use cases, below both
// surfaces, knowing neither. The layer test forbids the two surfaces to know
// each other, and the rule is not bookkeeping: a screen doing the same work
// from its own code is how one surface quietly becomes a reimplementation of
// the other. What is here is everything the command line and the window have to
// agree on, and none of it is a word meant for a person to read.
//
// # What this deliberately does not do
//
// It writes nothing, it plans nothing and it produces one value. Everything a
// recipe brings with it, the rows, the tables, the relations, the manifest and
// the files, is absent by definition rather than by omission: docs/07 defines
// this as the shortest path to one value, without a recipe and without any
// configuration.
package quick

import (
	"crypto/rand"
	"encoding/hex"
	"maps"
	"slices"

	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// Entity is the name a value produced here is addressed under.
//
// # Why an address is needed at all for a single value
//
// Every value in this tool comes from a seed and an address, and there is no
// other way to draw one. A recipe gives the address a meaning, an entity and a
// column, and here there is neither, so one is chosen and written down. What
// matters is that it is FIXED: the same seed and the same generator have to
// give the same value, which is the promise the seed flag makes, and a made up
// address that moved would break it silently.
//
// The address is also what lets one oracle serve both this and a run of a
// recipe. A recipe with an entity of this name and one column named after the
// generator produces the same value, and the guard beside this package checks
// that rather than trusting the sentence.
const Entity = "quick"

// FirstRow and Purpose complete the address. The rows are counted from the
// first one, and the purpose is the one the engine uses for a value.
//
// 🔴 # Why more than one value is a ROW rather than a repeated draw
//
// Every value in this tool has an address of four parts, and the row is the
// part that means "another one of the same kind". Asking the engine twice at
// the same address would give the same value twice, and drawing from a fresh
// seed each time would break the promise the seed flag makes. Counting the row
// up is neither: it is the address a recipe of that many rows would use, so a
// run of ten here and a recipe of ten rows produce the same ten values, in the
// same order. The guard beside this package holds that rather than trusting
// this sentence.
const (
	FirstRow = 0
	Purpose  = "value"
)

// Request is one question.
type Request struct {
	// Generator is the name of the value wanted, such as pesel.
	Generator string
	// Locale is which locale's data to draw from. Empty means the default.
	Locale string
	// Seed makes the answer repeatable. Empty draws from a fresh one, which
	// is the one place in this tool where that happens, and the surfaces say
	// so where somebody can read it.
	Seed string
	// Agrees carries the values the answer has to be consistent with, keyed
	// by the role each plays. A role the chosen generator does not read is
	// refused rather than ignored.
	Agrees map[string]string
	// Count is how many values are wanted. It has no default here on purpose:
	// a zero that WORKS is worse than one that is refused, because a surface
	// that forgot to say would go on producing one value and nobody would find
	// out. Check refuses anything below one, so forgetting is loud.
	Count int
	// Settings are what the chosen generator is told beyond the rest, keyed
	// by the name of the setting, such as the pattern of a SKU (DEC-363). A
	// setting left out takes its default, and one the generator does not take
	// is refused rather than ignored, for the reason a bound role is.
	Settings map[string]string
}

// Genders are the two spellings a surface OFFERS, sorted.
//
// # Why offering two and accepting twelve is not an inconsistency
//
// A recipe may write a gender twelve ways, because a column of test data is
// often copied out of a system that already had one and the digits of ISO 5218
// are what a database export gives. Everything that reads a gender reads all
// twelve, through one vocabulary in the domain, which is what DEC-214 settled.
//
// A list on a screen is a different question. It is a choice being offered
// rather than a value being read, and offering k, kobieta, 2 and female as four
// separate things to pick would suggest they differ. They do not.
//
// 🔴 Until 2026-09-06 this list was also what this mode ACCEPTED, and the
// reason recorded here was that a first name compared the bound value against
// the word female itself while a PESEL took all twelve. That defect is gone,
// so that reason is gone with it, and this list now means only what its name
// says.
func Genders() []string {
	return []string{string(provider.Female), string(provider.Male)}
}

// AcceptedGenders is every spelling a request may carry, sorted, for a refusal
// that has to name what it would have taken.
func AcceptedGenders() []string { return provider.GenderSpellings() }

// DateLayout is how a bound date of birth is written, which is what the scheme
// reading it accepts. DateShape is the same thing as a person writes it,
// which is the only form of it fit to put on a screen or in a message.
const (
	DateLayout = "2006-01-02"
	DateShape  = "YYYY-MM-DD"
)

// NewSeed draws a seed nobody chose.
//
// # Why this exists, when everything else in this tool is repeatable
//
// A person asking for a PESEL twice needs two of them, not the same one twice.
// The seventh rule says the same seed gives the same result, and it stays whole:
// this draws a DIFFERENT seed, and naming one brings the repeatability back
// entirely. It is the only place in this tool where a run is not repeatable by
// default, and both surfaces say so where it can be read rather than found out.
func NewSeed() (string, error) {
	drawn := make([]byte, drawnSeedBytes)
	if _, err := rand.Read(drawn); err != nil {
		// Loud rather than falling back to a clock. A seed taken from the
		// clock would be repeatable by anybody who knows when the run was, and
		// this failing at all means the machine has no randomness, which is
		// news rather than something to work around.
		return "", fault.Wrap(fault.Runtime, err, "cannot draw a seed")
	}
	return hex.EncodeToString(drawn), nil
}

// drawnSeedBytes is how much chance a drawn seed carries.
//
// # Why eight bytes, lowered from sixteen on 2026-12-07 (UX-GUI-020)
//
// Sixteen made a seed of thirty two characters, and the field of the Quick
// screen showed about half of it: the whole seed stood only in the line at the
// foot. A field wide enough for thirty two did not fit the widest row of that
// screen in the window it opens in. Eight bytes make sixteen characters, which
// the field shows whole, and which a person can read out and type again.
//
// Sixty four bits are still more than an accident can reach. A seed only has
// to differ from the last one somebody drew, and two equal seeds give two equal
// sets of test values, which harms nothing. What would move it: a use where two
// drawn seeds meeting by chance costs something.
const drawnSeedBytes = 8

// DrawnSeedShape is a seed as NewSeed writes it, made of noughts, for a surface
// that sizes a field to the seeds it is given.
var DrawnSeedShape = hex.EncodeToString(make([]byte, drawnSeedBytes))

// The roles a value can be bound to, named here so that a surface talks to one
// package rather than reaching past this one into the domain for two constants.
const (
	RoleGender    = provider.RoleGender
	RoleBirthDate = provider.RoleBirthDate
)

// DefaultLocale is the locale a surface starts on when nobody has said.
//
// It is the one the mode itself falls back to, asked of the mode rather than
// spelled again on a screen, so that a screen and a command line cannot start
// somewhere different.
const DefaultLocale = "en-US"

// Locales are the locales this build carries data for, sorted.
func Locales() []string { return values.Locales() }

// CountryOf is the country a locale names, such as PL for pl-PL, read the way
// the values themselves read it.
func CountryOf(locale string) string { return values.CountryOf(locale) }

// Generators are the values this build can produce in that locale, sorted.
//
// Asked of the mode rather than listed on a screen, so that a screen offering a
// value this build cannot produce is not a thing that can be built.
func Generators(locale string) []string {
	return values.New(locale, "").Names()
}

// Reads reports whether that generator takes account of that role in that
// locale.
//
// 🔴 It takes a locale because the answer depends on one, which was measured
// rather than assumed: a surname reads the gender in Polish, where surnames
// inflect, and reads nothing in English. A surface asking without the locale
// would offer a field that does nothing for half of the runs.
func Reads(generator, role, locale string) bool {
	return values.New(locale, "").ReadsRole(generator, role)
}

// DependsOnLocale reports whether choosing another locale can change what that
// generator gives: its values, whether it gives any, or which fields beside it
// it takes account of.
//
// It takes no locale, because it is a question about all of them. A surface
// asks it to decide whether a choice of locale belongs beside the chosen kind
// at all, and the answer is measured by the guard beside the register rather
// than written on a screen (B-367).
func DependsOnLocale(generator string) bool {
	return values.New("", "").DependsOnLocale(generator)
}

// Idle names what changes nothing in the values of that generator while its
// settings stand as given: InputLocale, or the name of a setting. Known is false
// while the settings cannot be read, and the names are then all that could be
// idle.
//
// A surface asks it to leave out a choice that would do nothing, such as the
// locale beside a date written in numbers, and the answer is measured by the
// guard beside the rule (values.Idle).
func Idle(generator string, settings map[string]string) (names []string, known bool) {
	return values.New("", "").Idle(generator, settingsOf(settings))
}

// InputLocale is the locale among the names Idle gives.
const InputLocale = values.InputLocale

// FormatExample is one moment written by a format of a setting that takes one,
// in the language of a locale, for a list to show what each format gives. False
// for a setting that takes no format.
func FormatExample(setting, format, locale string) (string, bool) {
	return values.FormatExample(setting, format, locale)
}

// SettingsOf names the settings that generator takes, sorted, so a surface
// offers a control for each of them beside it and for nothing else.
func SettingsOf(generator string) []string {
	return values.New("", "").SettingsOf(generator)
}

// SettingDefault is what that generator takes for a setting nobody gave, for a
// surface to show where the setting is typed.
func SettingDefault(generator, name string) string {
	fallback, _ := values.New("", "").SettingDefault(generator, name)
	return fallback
}

// SettingNames names every setting some generator of this build takes, sorted,
// so a surface can hold its words for each of them to the declarations.
func SettingNames() []string { return values.SettingNames() }

// SettingsJoined names every setting that can be refused against another one
// (SettingsDisagree), sorted, so a surface can hold its words to them.
func SettingsJoined() []string { return values.SettingsJoined() }

// TakersOf names the generators that take a setting, sorted, so a surface
// listing a setting can say whose it is rather than only that it exists.
func TakersOf(name string) []string { return takersOf(values.New("", ""), name) }

// The names of the settings a surface words a field for.
const (
	// SettingPattern gives the shape of a value.
	SettingPattern = values.SettingPattern
	// SettingCost gives how much work a hash takes.
	SettingCost = values.SettingCost
	// SettingBrand gives the brand of payment card a value is drawn for.
	SettingBrand = values.SettingBrand
	// SettingGrouping gives how the digits of a card number are written.
	SettingGrouping = values.SettingGrouping
	// SettingFirstYear and SettingLastYear give the years a date is drawn
	// from, both included.
	SettingFirstYear = values.SettingFirstYear
	SettingLastYear  = values.SettingLastYear
	// SettingYearDigits gives how many digits the year of a date has.
	SettingYearDigits = values.SettingYearDigits
	// SettingCodeFormat gives which form of its code a country is written in.
	SettingCodeFormat = values.SettingCodeFormat
	// SettingDateFormat, SettingTimeFormat and SettingDateTimeFormat give how a
	// date, a time of day and the two together are written.
	SettingDateFormat     = values.SettingDateFormat
	SettingTimeFormat     = values.SettingTimeFormat
	SettingDateTimeFormat = values.SettingDateTimeFormat
	// SettingFirstDate and SettingLastDate give the days a date is drawn
	// between, SettingFirstTime and SettingLastTime the times, all included.
	SettingFirstDate = values.SettingFirstDate
	SettingLastDate  = values.SettingLastDate
	SettingFirstTime = values.SettingFirstTime
	SettingLastTime  = values.SettingLastTime
	// SettingDates gives which days of the range are drawn.
	SettingDates = values.SettingDates
	// SettingUTCOffset gives the offset from UTC a time is written with.
	SettingUTCOffset = values.SettingUTCOffset
)

// Setting is one setting as a surface offers it: its kind, its default, and
// what a field for it lets through (DEC-367).
type Setting = values.Setting

// The kinds of value a setting takes.
const (
	SettingText   = values.SettingText
	SettingWhole  = values.SettingWhole
	SettingChoice = values.SettingChoice
)

// SettingOf is one setting of that generator, with that generator's default
// and bounds, and false when the generator does not take it.
func SettingOf(generator, name string) (Setting, bool) {
	return values.New("", "").SettingOf(generator, name)
}

// SettingNamed is a setting as every generator taking it shares it, which is
// what a surface builds one field per setting name from.
func SettingNamed(name string) (Setting, bool) { return values.SettingNamed(name) }

// settingsOf is what a request said for the settings, as a recipe carries the
// same, in the order of their names so the request is the same whichever
// order the map gives them in.
func settingsOf(given map[string]string) []recipe.Parameter {
	settings := make([]recipe.Parameter, 0, len(given))
	for _, name := range slices.Sorted(maps.Keys(given)) {
		settings = append(settings, recipe.Parameter{Name: name, Value: given[name]})
	}
	return settings
}

// Each produces the values the request asks for, in order, and hands each one
// to take before the next is drawn.
//
// Check above has to have passed. A request that would be refused reaches the
// engine here and is answered by whatever the engine says about it, which is a
// worse message than the refusal beside it and, for an unknown generator, a
// different exit code. The two surfaces both ask first, and the test beside
// this package holds that they cannot stop.
//
// The first error ends it and comes back as it was, whether the engine said it
// or take did. That is how a caller whose output has failed stops the drawing:
// every value after a failed write would go nowhere too.
//
// 🔴 # Why one value at a time
//
// A count has no ceiling on the command line, on purpose, and until 2026-10-28
// every value was held until the last one was drawn. A large count therefore
// wrote nothing until the end, and a count of a hundred million asked the
// runtime for 1.6 GB at once and ended in its out of memory failure, which no
// recover can catch. Nothing is held here between two values.
//
// # Why the values are not promised to differ from each other
//
// They are drawn, not dealt. Ten values of a generator whose data is a short
// list will repeat, and that is the same thing a recipe of ten rows does with
// the same seed. Uniqueness is a promise a recipe makes with a rule of its own,
// and making it quietly here would be a second spelling of it that nobody
// asked for. Both surfaces say so where it can be read.
func Each(req Request, take func(value string) error) error {
	return EachUntil(req, nil, take)
}

// EachUntil is Each with the Halt a value asks in the middle of its own
// arithmetic (generate.Request.Stopped), or nil for a caller nothing stops.
// The window holds one and so does a caller running the command line inside a
// process of its own. A command typed at a terminal is ended by the signal
// itself, which leaves nothing half written on standard output that a whole
// value would not.
func EachUntil(req Request, halt generate.Halt, take func(value string) error) error {
	source := values.New(req.Locale, req.Seed)
	settings := settingsOf(req.Settings)
	for row := int64(FirstRow); row < int64(FirstRow)+int64(req.Count); row++ {
		value, err := source.Produce(generate.Request{
			Generator: req.Generator,
			At:        seed.Coordinate{Entity: Entity, Row: row, Field: req.Generator, Purpose: Purpose},
			Agrees:    provider.NewAgreement(req.Agrees),
			Settings:  settings,
			Halt:      halt,
		})
		if err != nil {
			return err
		}
		if refused := take(value); refused != nil {
			return refused
		}
	}
	return nil
}

// Run produces the values the request asks for, in order, and holds all of
// them.
//
// It is for a caller that bounds the count before asking, which is the window
// and its MostShownAtOnce, and the window asks through RunUntil below so that it
// can stop the drawing. A caller with no ceiling uses Each, for the reason
// written there, and nothing is reserved here for the count up front, so that
// a caller who takes this for the other one pays for the values it gets rather
// than for the number it asked for.
func Run(req Request) ([]string, error) { return RunUntil(req, neverHalts{}) }

// Halt is how a surface that can stop the drawing asks it to, and how it learns
// how far the drawing has got.
//
// A window draws off the thread that paints it, because values of some kinds
// take long enough to freeze it (DEC-368), and a person waiting on them is owed
// a count and a way out. The command line catches nothing and needs neither.
type Halt interface {
	// Stopped is asked before every value and returns the failure that ends
	// the drawing, or nil to carry on.
	Stopped() error
	// Wrote is told of every value drawn.
	Wrote()
}

// neverHalts is a Halt for a caller nothing can interrupt.
type neverHalts struct{}

func (neverHalts) Stopped() error { return nil }
func (neverHalts) Wrote()         {}

// RunUntil is Run for a caller holding a Halt: it is asked before every value
// and told of each one drawn, and the failure it answers with ends the drawing
// and comes back as it was.
func RunUntil(req Request, halt Halt) ([]string, error) {
	if stopped := halt.Stopped(); stopped != nil {
		return nil, stopped
	}
	var produced []string
	err := EachUntil(req, halt, func(value string) error {
		produced = append(produced, value)
		halt.Wrote()
		return halt.Stopped()
	})
	if err != nil {
		return nil, err
	}
	return produced, nil
}
