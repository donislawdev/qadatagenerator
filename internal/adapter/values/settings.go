package values

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// What a generator can be told beyond the keys every field has (DEC-363).
//
// # One declaration, read by every surface
//
// A setting is declared once, beside the generator in the registry, and
// everything that offers it reads that declaration: a recipe checks the value
// before the first row, quick takes it as a flag named after it, and the window
// draws a field for it beside the kinds that take it. Nothing else lists the
// settings, so a new one is a line in the registry and words on each screen,
// and the guards beside this file and beside those screens hold the words to
// the declarations from both sides.
//
// The words a person reads about a setting are not declared here. This package
// makes values and knows nothing of a window, so each surface keeps its own
// words by the name of the setting. Names repeat across generators, so that
// list stays short however many generators take them.

// The settings a generator of this build can take.
const (
	// SettingPattern is the shape of a value written in the language of
	// pattern.go, such as ???-#####.
	SettingPattern = "pattern"
	// SettingCost is how much work a hash takes, as the power of two its
	// rounds are counted in, such as 12 for 4096 rounds.
	SettingCost = "cost"
	// SettingBrand is the brand of payment card a value is drawn for, such as
	// amex (DEC-380).
	SettingBrand = "brand"
	// SettingGrouping is how the digits of a card number are written: all
	// together, or in the groups a card prints them in (DEC-380).
	SettingGrouping = "grouping"
	// SettingFirstYear and SettingLastYear are the earliest and the latest
	// year a date is drawn from, both included (DEC-380).
	SettingFirstYear = "first_year"
	SettingLastYear  = "last_year"
	// SettingYearDigits is how many digits the year of a date is written in
	// (DEC-380).
	SettingYearDigits = "year_digits"
	// SettingCodeFormat is the form the code of a country is written in, such
	// as alpha-3 for POL.
	SettingCodeFormat = "code_format"
	// SettingDateFormat, SettingTimeFormat and SettingDateTimeFormat are how a
	// date, a time of day and the two together are written, such as DD.MM.YYYY
	// (DEC-396). Each is a name of its own because each takes other formats.
	SettingDateFormat     = "date_format"
	SettingTimeFormat     = "time_format"
	SettingDateTimeFormat = "datetime_format"
	// SettingFirstDate and SettingLastDate are the days a date is drawn
	// between, SettingFirstTime and SettingLastTime the times of a day, all
	// included (DEC-396).
	SettingFirstDate = "first_date"
	SettingLastDate  = "last_date"
	SettingFirstTime = "first_time"
	SettingLastTime  = "last_time"
	// SettingDates is which days of the range are drawn: any, or only the ones
	// programs handling dates go wrong on (DEC-396).
	SettingDates = "dates"
	// SettingUTCOffset is the offset from UTC a time is written with, such as
	// +01:00 (DEC-396).
	SettingUTCOffset = "utc_offset"
)

// The kinds of value a setting takes (DEC-367).
//
// # Why a kind, and why only these three
//
// The kind is what every surface derives the rest from: what a field of the
// window lets through and how long it is, how the recipe has to write the
// value, what the facts of the website say. Without it each new setting would
// bring its own parser and its own field. A yes or no and a list of values are
// kinds this design leaves room for and does not have, because no generator
// takes one yet, and a kind nothing uses is a branch nothing checks. Adding one
// is a case in verdict and in spec below. The choice came with the brand of a
// payment card (DEC-380).
const (
	// SettingText is text the setting checks by a rule of its own, such as a
	// pattern.
	SettingText = "text"
	// SettingWhole is a whole number between two bounds, both included, read
	// in base ten as every number a surface takes is (quick.CountFrom).
	SettingWhole = "integer"
	// SettingChoice is one word out of a list the setting names, written
	// exactly as the list writes it, such as amex.
	SettingChoice = "choice"
)

// setting is one thing a generator can be told.
type setting struct {
	name string
	// kind is SettingText, SettingWhole or SettingChoice.
	kind string
	// fallback is what the generator takes when nothing says otherwise. A
	// guard beside this file holds that it passes its own check.
	fallback string
	// check refuses a text value the generator could not draw from as it was
	// meant, in the words a person reads. The same function answers the
	// recipe, the command line and the window, and the generator asks it again
	// before it draws, so a path that never asked still gets the refusal
	// rather than a value drawn from a pattern nobody checked. A whole number
	// and a choice leave it nil, because their bounds or their list are the
	// whole of their rule.
	check func(value string) error
	// longest and takes are what a text value may be: at most that many
	// characters, each one takes accepts. A whole number and a choice leave
	// them out and spec works them out from the bounds or the list.
	longest int
	takes   func(character rune) bool
	// suggested are values of a text setting ready to pick, the fallback
	// first, for a surface to offer beside a field for any other (DEC-396).
	// Empty for a setting that has none to offer.
	suggested []string
	// least and most bound a whole number, both included.
	least, most int
	// choices are what a choice takes, in the order a surface offers them.
	// The fallback is one of them, which the guard beside this file holds.
	choices []string
	// under is the role whose value in the row decides instead of this
	// setting, for a generator that reads that role. Empty for a setting
	// nothing in the row can overrule.
	under string
}

// joint is a rule over several settings of one generator, for what none of them
// can see alone, such as a first year after the last one.
type joint struct {
	// names are the settings the rule reads, any of which it can blame.
	names []string
	// check answers with the setting to change and why, or with no error when
	// the settings fit. It is asked about values that each passed their own
	// check, so that nothing is refused twice for one reason. The locale is
	// there for a setting that fits one and not another, such as a format
	// naming months in a language this build has no names in.
	check func(locale string, req generate.Request) (string, error)
}

// Setting is one setting as a surface offers it: what kind of value it takes,
// what the generator falls back to, and what a field for it lets through.
type Setting struct {
	Name string
	// Kind is SettingText, SettingWhole or SettingChoice.
	Kind string
	// Default is what the generator takes when nothing is given.
	Default string
	// Least and Most bound a whole number. Both are zero for the other kinds.
	Least, Most int
	// Choices are what a choice takes, in the order to offer them. Empty for
	// the other kinds.
	Choices []string
	// Suggested are values of a text ready to pick, the default first, beside
	// which any other text the check takes may be written. Empty for a text
	// with none to offer and for the other kinds.
	Suggested []string
	// Longest is the most characters a value has, and Takes says which
	// characters a value may hold, so a field keeps out what the check would
	// refuse.
	Longest int
	Takes   func(character rune) bool
}

// SettingOf is one setting of one generator as a surface offers it, and false
// when the generator does not take it.
func (s Source) SettingOf(generator, name string) (Setting, bool) {
	declared, takes := settingOf(generator, name)
	if !takes {
		return Setting{}, false
	}
	return declared.spec(), true
}

// SettingNamed is a setting as every generator taking it shares it: its kind,
// and a field long enough for the longest value any of them takes. A name
// means one thing whichever generator takes it (DEC-366), and a guard beside
// this file holds that every declaration of a name has the same kind, and a
// choice the same list. The default and the bounds are each generator's own,
// so they are left out here and read through SettingOf.
func SettingNamed(name string) (Setting, bool) {
	var shared Setting
	found := false
	for _, generator := range slices.Sorted(maps.Keys(producers)) {
		declared, takes := settingOf(generator, name)
		if !takes {
			continue
		}
		offered := declared.spec()
		if !found {
			shared, found = offered, true
		}
		shared.Longest = max(shared.Longest, offered.Longest)
	}
	shared.Default, shared.Least, shared.Most = "", 0, 0
	return shared, found
}

// spec is the declaration as a surface reads it.
//
// A choice is offered as a list rather than typed, and still says how long its
// longest word is and which characters its words hold, so a surface that types
// it, the command line or a pasted recipe, can be held to the same words.
func (declared setting) spec() Setting {
	offered := Setting{Name: declared.name, Kind: declared.kind, Default: declared.fallback,
		Suggested: slices.Clone(declared.suggested), Longest: declared.longest, Takes: declared.takes}
	switch declared.kind {
	case SettingWhole:
		offered.Least, offered.Most = declared.least, declared.most
		offered.Longest = max(len(strconv.Itoa(declared.least)), len(strconv.Itoa(declared.most)))
		offered.Takes = func(character rune) bool {
			return character >= '0' && character <= '9' || character == '-' && declared.least < 0
		}
	case SettingChoice:
		offered.Choices = slices.Clone(declared.choices)
		offered.Longest = 0
		for _, choice := range declared.choices {
			offered.Longest = max(offered.Longest, len(choice))
		}
		offered.Takes = func(character rune) bool {
			return slices.ContainsFunc(declared.choices, func(choice string) bool {
				return strings.ContainsRune(choice, character)
			})
		}
	}
	return offered
}

// verdict refuses a value of this setting, or says nothing about one the
// generator will use.
func (declared setting) verdict(value string) error {
	switch declared.kind {
	case SettingWhole:
		return declared.checkWhole(value)
	case SettingChoice:
		return declared.checkChoice(value)
	}
	return declared.check(value)
}

// checkChoice refuses what is not one of the choices, naming the setting, the
// value, every choice and the default. A choice is written exactly as listed,
// so Amex is refused with the list beside it rather than read as amex: what a
// recipe holds is then what every surface shows.
func (declared setting) checkChoice(value string) error {
	if slices.Contains(declared.choices, value) {
		return nil
	}
	return fault.New(fault.Config, declared.name+" is "+strconv.Quote(value)+", and "+declared.name+
		" takes one of "+strings.Join(declared.choices, ", ")).
		DoInstead("write one of them, or leave " + declared.name + " out for " + declared.fallback)
}

// checkWhole refuses what is not a whole number between the bounds, naming the
// setting, the value, the bounds and the default.
func (declared setting) checkWhole(value string) error {
	bounds := "a whole number from " + strconv.Itoa(declared.least) + " to " + strconv.Itoa(declared.most)
	instead := "write " + bounds + ", or leave " + declared.name + " out for " + declared.fallback
	number, err := strconv.Atoi(value)
	if err != nil {
		return fault.New(fault.Config, declared.name+" is "+strconv.Quote(value)+
			", and "+declared.name+" takes "+bounds).DoInstead(instead)
	}
	if number < declared.least || number > declared.most {
		return fault.New(fault.Config, declared.name+" is "+value+
			", outside what "+declared.name+" takes, "+bounds).DoInstead(instead)
	}
	return nil
}

// WholeNumber reports whether that setting of that generator takes a whole
// number, which a recipe has to write as a number rather than as text.
func (s Source) WholeNumber(generator, name string) bool {
	declared, takes := settingOf(generator, name)
	return takes && declared.kind == SettingWhole
}

// SettingsOf names the settings a generator takes, sorted. An unknown
// generator takes none, which is the answer RolesRead gives for the reason
// written there.
func (s Source) SettingsOf(generator string) []string {
	known := producers[generator].settings
	names := make([]string, 0, len(known))
	for _, declared := range known {
		names = append(names, declared.name)
	}
	sort.Strings(names)
	return names
}

// SettingDefault is what a generator takes for a setting nobody gave, and
// whether it takes that setting at all.
func (s Source) SettingDefault(generator, name string) (string, bool) {
	declared, takes := settingOf(generator, name)
	return declared.fallback, takes
}

// RoleOverSetting is the role whose value in the row decides instead of that
// setting of that generator, and whether there is one. A generator that takes
// the same setting and does not read the role is never overruled: a card is
// what its brand says, and the security code beside it is what the card says.
func (s Source) RoleOverSetting(generator, name string) (string, bool) {
	declared, takes := settingOf(generator, name)
	if !takes || declared.under == "" || !s.ReadsRole(generator, declared.under) {
		return "", false
	}
	return declared.under, true
}

// CheckSetting refuses a value of a setting, or the setting itself when the
// generator does not take it. Nil means the value will be used as it is.
func (s Source) CheckSetting(generator, name, value string) error {
	declared, takes := settingOf(generator, name)
	if !takes {
		return fault.New(fault.Config, generator+" takes no setting called "+strconv.Quote(name))
	}
	return declared.verdict(value)
}

// CheckTogether refuses settings of a generator that each pass CheckSetting and
// do not fit each other, and names the one to change. Nil means the generator
// will draw from them. A surface asks it after CheckSetting has passed every
// one of them.
func (s Source) CheckTogether(generator string, given []recipe.Parameter) (string, error) {
	rule := producers[generator].together
	if rule == nil {
		return "", nil
	}
	return rule.check(s.locale, generate.Request{Generator: generator, Settings: given})
}

// disordered refuses a first setting after its last one, which neither can see
// alone. It names the setting to change: the last when it was given, and the
// first when it alone was, because the other is then a default nobody wrote.
func disordered(req generate.Request, first, last setting) (string, error) {
	said := func(declared setting) string {
		if value, given := req.Setting(declared.name); given {
			return declared.name + " is " + value
		}
		return declared.name + " is " + declared.fallback + " when it is not given"
	}
	culprit := first.name
	if _, given := req.Setting(last.name); given {
		culprit = last.name
	}
	return culprit, fault.New(fault.Config, said(first)+" and "+said(last)+", so there is nothing to draw from").
		DoInstead("write a " + first.name + " that is not after " + last.name)
}

// SettingsJoined names every setting a rule over several of them can refuse,
// sorted and once each, so a surface that words a refusal for each setting can
// be held to wording that one as well.
func SettingsJoined() []string {
	seen := map[string]bool{}
	for _, known := range producers {
		if known.together == nil {
			continue
		}
		for _, name := range known.together.names {
			seen[name] = true
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

// SettingNames names every setting a generator of this build takes, sorted and
// once each, for a surface that offers one control per setting.
func SettingNames() []string {
	seen := map[string]bool{}
	var names []string
	for _, known := range producers {
		for _, declared := range known.settings {
			if !seen[declared.name] {
				seen[declared.name] = true
				names = append(names, declared.name)
			}
		}
	}
	sort.Strings(names)
	return names
}

// settingOf finds the declaration of one setting of one generator.
func settingOf(generator, name string) (setting, bool) {
	for _, declared := range producers[generator].settings {
		if declared.name == name {
			return declared, true
		}
	}
	return setting{}, false
}

// valueIn is what a request says for this setting, or the default when it says
// nothing, checked either way.
//
// A method of the declaration rather than a lookup in the registry by the name
// of the generator, because a generator asking the registry would make the
// registry's own initialiser refer to itself, which Go refuses as a cycle. So a
// generator holds its declaration in a variable, and the registry lists the
// same variable.
func (declared setting) valueIn(req generate.Request) (string, error) {
	value, given := req.Setting(declared.name)
	if !given {
		value = declared.fallback
	}
	if err := declared.verdict(value); err != nil {
		return "", err
	}
	return value, nil
}

// wholeIn is valueIn for a setting that takes a whole number, as a number.
func (declared setting) wholeIn(req generate.Request) (int, error) {
	written, err := declared.valueIn(req)
	if err != nil {
		return 0, err
	}
	number, err := strconv.Atoi(written)
	if err != nil {
		// valueIn has checked it already. Reaching here is a defect.
		return 0, fmt.Errorf("%s %q passed its check and is not a number: %w", declared.name, written, err)
	}
	return number, nil
}
