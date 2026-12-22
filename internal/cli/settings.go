package cli

// The words of the settings of a generator, apart from the rest of the help.
//
// Apart from the other flags in commands.go, because every generator that
// declares a setting brings an entry here.

import (
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// settingFlag is the flag of a setting as the flag package takes it, without
// its dashes.
func settingFlag(name string) string { return strings.TrimPrefix(commandline.Setting(name), "--") }

// asFlags is what a generator said about the named settings, with each of them
// spelled as its flag, first-year for first_year.
func asFlags(said string, names []string) string {
	for _, name := range names {
		said = strings.ReplaceAll(said, name, settingFlag(name))
	}
	return said
}

// settingDoc is what the command line says about one setting of a generator.
type settingDoc struct {
	// value is what follows the flag in the help, such as <pattern>.
	value string
	// what says what the setting changes, in sentences that name no generator
	// and no bound. Which generators take it comes from the register and the
	// bounds, the choices and the default from its declaration (DEC-367), so
	// none of them can go stale here the way "from 4 to 31" could when it was
	// written into this sentence.
	what string
}

// settingDocs are the words of every setting, one entry per name, read by the
// help of quick and by the page of each generator that takes the setting. The
// test beside kind.go holds them to the settings this build declares in both
// directions.
var settingDocs = map[string]settingDoc{
	quick.SettingFirstYear:  {"<year>", "The earliest year a date is drawn from. It cannot be after --last-year. Years in the past give dates that are already over."},
	quick.SettingLastYear:   {"<year>", "The latest year a date is drawn from. The dates never depend on today, so the same seed gives the same ones next year."},
	quick.SettingYearDigits: {"<digits>", "How many digits the year is written in: 03/31 with 2, 03/2031 with 4."},
	quick.SettingPattern:    {"<pattern>", "The shape of each value: # for a digit, ? for a capital letter, * for either, anything else as written, such as \"PL-??-####\". Quote it, because a shell reads # ? and *. It is not a regular expression."},
	quick.SettingCost:       {"<number>", "How much work each hash takes. Each step up doubles the time, so a high cost with a large --count is slow."},
	quick.SettingBrand:      {"<brand>", "The card brand to draw for. An American Express card has a number of 15 digits and a security code of 4. The other brands have 16 and 3."},
	quick.SettingCodeFormat: {"<format>", "How a country code is written: PL with alpha-2, POL with alpha-3, 616 with numeric. The same seed gives the same countries in every form."},
	quick.SettingGrouping:   {"<grouping>", "How the digits of a card number are written: together, or in groups separated by spaces or hyphens. The groups are four digits each, and 4, 6 and 5 for American Express."},
}
