package cli

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/quick"
	"github.com/donislawdev/qadatagenerator/internal/quick/words"
)

// The page of one kind of value: what qadg help <generator> prints (DEC-376).
//
// # Why the facts are the window's and the words partly the window's too
//
// Every fact comes from quick.Describe, the answer the Quick value panel of
// the window draws from, so the two surfaces cannot disagree about a kind.
// The sentences that make a claim about the values (whether a wrong character
// is caught, whether a value could belong to somebody, how long it is) come
// from quick/words in the English catalogue, the same sentences the window
// shows. The headings and the lines about the command line are this surface's
// own and stand in messages.go.

// kindPage is everything the page of one kind says, gathered apart from the
// text it becomes, because the website shows the same page as a card and the
// test that writes the facts of the website reads this rather than the text.
type kindPage struct {
	// name is the generator as a recipe and the command line write it.
	name string
	// title is what the window calls it, such as PESEL number.
	title string
	// produces is the kind of column, with the scheme behind it, as qadg help
	// generators prints it.
	produces string
	// group is the heading the window lists it under, empty for none.
	group string
	// countries are the countries a scheme of no one country produces values
	// for, by name, where it covers some only.
	countries []string
	// masks and length are the written form of a value and how long it is.
	// Only a kind with a scheme has them.
	masks  []string
	length string
	// checkDigit and harbourSaid are the two claims about a value of a scheme,
	// and harbour the mark the second stands under. Empty for a kind with no
	// scheme, for the reason quick.Harbour gives.
	checkDigit, harbour, harbourSaid string
	// carriesCheckDigit and answer are the two claims as facts rather than
	// sentences, for a surface that words or colours them itself, such as the
	// card of the website. Read only where harbour is not empty.
	carriesCheckDigit bool
	answer            quick.Harbour
	// flags are the flags of quick that change what this kind produces.
	flags []flagDoc
	// locales are every locale of this build, with the reason the kind cannot
	// be produced in one, empty where it can.
	locales []kindLocale
	// example is a command somebody can paste and the value it prints.
	example kindExample
}

// kindLocale is whether a kind can be produced in one locale, and why not.
type kindLocale struct {
	locale, unavailable string
}

// kindExample is one run of quick for a kind. value is empty when the run was
// refused, and refused then says why, so the page never shows a command
// without either what it prints or why it prints nothing.
type kindExample struct {
	command, value, refused string
}

// exampleSeed is the seed of every example, so the page of a kind prints the
// same value every time and the value can be checked against the command.
const exampleSeed = "example"

// gatherKindPage collects the page of one generator this build has.
func gatherKindPage(generator string) kindPage {
	source := values.New("", "help")
	about := quick.Describe(generator, quick.DefaultLocale)
	text := i18n.English
	page := kindPage{
		name:     generator,
		title:    text.T(i18n.KindKey(generator)),
		produces: producedBy(source, generator),
		group:    words.Group(text, about.Group),
	}
	for _, code := range about.Countries {
		page.countries = append(page.countries, text.T(i18n.CountryKey(code)))
	}
	if about.Scheme != "" {
		page.masks = about.Masks
		page.length = words.Length(text, about.Masks)
		page.checkDigit = text.T(words.CheckDigit(about))
		page.carriesCheckDigit, page.answer = about.CheckDigit, about.Harbour()
		said := words.Harbour(page.answer)
		page.harbour, page.harbourSaid = text.T(said.Mark), text.T(said.Said)
	}
	for _, locale := range values.Locales() {
		_, why := source.CanProduce(generator, locale)
		page.locales = append(page.locales, kindLocale{locale: locale, unavailable: why})
	}
	page.flags = append(roleFlagDocsOf(generator), settingFlagDocsOf(generator)...)
	page.example = kindExampleOf(generator, page.locales)
	return page
}

// roleFlagDocsOf are the flags for the values beside it that a kind agrees
// with, each where at least one locale reads it.
//
// # Why a locale can be named in the line
//
// Because whether a kind reads a gender depends on the locale: a surname reads
// it in Polish, where surnames inflect, and nothing in English. A line saying
// only that the surname takes --gender would send somebody to a flag that is
// refused in half the locales.
func roleFlagDocsOf(generator string) []flagDoc {
	var docs []flagDoc
	for _, role := range []struct {
		name string
		doc  flagDoc
	}{
		{quick.RoleGender, genderFlagDoc},
		{quick.RoleBirthDate, birthDateFlagDoc},
	} {
		var readIn []string
		for _, locale := range quick.Locales() {
			if quick.Reads(generator, role.name, locale) {
				readIn = append(readIn, locale)
			}
		}
		if len(readIn) == 0 {
			continue
		}
		doc := role.doc
		if len(readIn) < len(quick.Locales()) {
			doc.what += " " + fmt.Sprintf(kindReadOnlyIn, fault.Listed(readIn))
		}
		docs = append(docs, doc)
	}
	return docs
}

// settingFlagDocsOf are the flags of the settings one kind takes, with what
// each changes and what it may be. The bounds, the list and the default are
// read from the declaration of the setting for this kind, so they cannot go
// stale here.
func settingFlagDocsOf(generator string) []flagDoc {
	var docs []flagDoc
	for _, name := range quick.SettingsOf(generator) {
		declared, _ := quick.SettingOf(generator, name)
		doc := settingDocs[name]
		what := doc.what
		switch {
		case declared.Kind == quick.SettingWhole:
			what += " " + fmt.Sprintf(kindSettingWhole, declared.Least, declared.Most, declared.Default)
		case declared.Kind == quick.SettingChoice:
			what += " " + fmt.Sprintf(kindSettingChoice, strings.Join(declared.Choices, ", "), declared.Default)
		case declared.Longest > 0:
			what += " " + fmt.Sprintf(kindSettingText, declared.Longest, declared.Default)
		}
		if len(declared.Suggested) > 0 {
			// Quoted one by one, because a format can hold a comma and a space.
			ready := make([]string, len(declared.Suggested))
			for i, offered := range declared.Suggested {
				ready[i] = strconv.Quote(offered)
			}
			what += " " + fmt.Sprintf(kindSettingReady, strings.Join(ready, ", "))
		}
		flag := commandline.Setting(name)
		docs = append(docs, flagDoc{flag + " " + doc.value, []string{flag}, what})
	}
	return docs
}

// settingFlagDocs are the setting flags as the help of quick lists them: one
// line each, naming the kinds that take it and the page that says the rest.
// They are flags of quick, so they are listed there, and the guard over the
// flags of every verb holds that none is missing.
func settingFlagDocs() []flagDoc {
	var docs []flagDoc
	for _, name := range quick.SettingNames() {
		takers := quick.TakersOf(name)
		page := "<generator>"
		if len(takers) == 1 {
			page = takers[0]
		}
		what := fmt.Sprintf(quickSettingFor, fault.Listed(takers), page)
		if len(takers) == 0 {
			what = quickSettingNobody
		}
		flag := commandline.Setting(name)
		docs = append(docs, flagDoc{flag + " " + settingDocs[name].value, []string{flag}, what})
	}
	return docs
}

// kindExampleOf runs quick once for the kind, in the default locale where it
// can be produced there and in the first that can otherwise.
func kindExampleOf(generator string, locales []kindLocale) kindExample {
	locale, why := "", ""
	for _, each := range locales {
		switch {
		case each.unavailable != "" && each.locale == quick.DefaultLocale:
			why = each.unavailable
		case each.unavailable == "" && (locale == "" || each.locale == quick.DefaultLocale):
			locale = each.locale
		}
	}
	args := []string{"qadg", commandQuick, generator}
	if locale != "" && locale != quick.DefaultLocale {
		args = append(args, "--locale", locale)
	}
	example := kindExample{command: strings.Join(append(args, "--seed", exampleSeed), " ")}
	if locale == "" {
		example.refused = kindExampleNone + why
		return example
	}
	got, err := quick.Run(quick.Request{Generator: generator, Locale: locale, Seed: exampleSeed, Count: 1})
	if err != nil || len(got) == 0 {
		example.refused = kindExampleNone + fmt.Sprint(err)
		return example
	}
	example.value = got[0]
	return example
}

// renderKindPage is the page as qadg help <generator> prints it.
//
// A block is left out rather than printed empty when the kind has nothing to
// say in it: a first name has no form, no check digit and no settings, and a
// heading over nothing reads as something that failed to load.
func renderKindPage(page kindPage) string {
	blocks := []string{page.name + "   " + page.title, kindProducesHeading + "\n  " + page.produces}
	if page.group != "" {
		blocks = append(blocks, kindGroupHeading+"\n  "+page.group)
	}
	if len(page.countries) > 0 {
		blocks = append(blocks, kindCountriesHeading+"\n"+strings.TrimRight(indented(page.countries), "\n"))
	}
	if len(page.masks) > 0 {
		format := kindFormatHeading + "\n" + indented(page.masks)
		if page.length != "" {
			format += "  " + page.length
		}
		blocks = append(blocks, strings.TrimRight(format, "\n"))
	}
	if page.checkDigit != "" {
		blocks = append(blocks, kindCheckDigitHeading+"\n"+wrapped(page.checkDigit))
	}
	if page.harbour != "" {
		blocks = append(blocks, page.harbour+":\n"+wrapped(page.harbourSaid))
	}
	if len(page.flags) > 0 {
		blocks = append(blocks, renderFlagList(kindFlagsHeading, page.flags))
	}
	blocks = append(blocks, kindLocalesHeading+"\n"+renderKindLocales(page.locales))
	blocks = append(blocks, kindRecipeHeading+"\n  "+page.name+": { generator: "+page.name+" }")
	example := exampleHeading + "\n  " + page.example.command + "\n"
	if page.example.value != "" {
		example += "  " + page.example.value
	} else {
		example += wrapped(page.example.refused)
	}
	return strings.Join(append(blocks, example), "\n\n")
}

// renderKindLocales says where the kind can be produced, one locale to a line.
func renderKindLocales(locales []kindLocale) string {
	width := 0
	for _, each := range locales {
		width = max(width, len(each.locale))
	}
	lines := make([]string, 0, len(locales))
	for _, each := range locales {
		answer := generatorsYes
		if each.unavailable != "" {
			answer = generatorsNo + ", " + each.unavailable
		}
		lines = append(lines, fmt.Sprintf("  %-*s   %s", width, each.locale, answer))
	}
	return strings.Join(lines, "\n")
}

// helpWidth is how wide the help is, the width the paragraphs of commandDocs
// are broken at by hand.
const helpWidth = 88

// wrapped sets a paragraph two spaces in, broken between words so that no line
// is wider than the help. A word longer than a line stands alone on its line
// rather than being cut, because a cut word in a terminal reads as two.
func wrapped(paragraph string) string {
	const indent = "  "
	var lines []string
	line := ""
	for _, word := range strings.Fields(paragraph) {
		switch {
		case line == "":
			line = word
		case utf8.RuneCountInString(indent+line+" "+word) > helpWidth:
			lines = append(lines, line)
			line = word
		default:
			line += " " + word
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return indent + strings.Join(lines, "\n"+indent)
}

// isGenerator says whether help was asked about a generator of this build.
func isGenerator(name string) bool {
	return slices.Contains(values.New("", "help").Names(), name)
}
