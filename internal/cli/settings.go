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

// aFormat is what follows a flag that takes the way a value is written.
const aFormat = "<format>"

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
	quick.SettingCodeFormat: {aFormat, "How a country code is written: PL with alpha-2, POL with alpha-3, 616 with numeric. The same seed gives the same countries in every form."},
	quick.SettingGrouping:   {"<grouping>", "How the digits of a card number are written: together, or in groups separated by spaces or hyphens. The groups are four digits each, and 4, 6 and 5 for American Express."},
	quick.SettingDateFormat: {aFormat, "How a date is written: YYYY or YY is the year, MM or M the month, MMMM or MMM its name, DD or D the day, dddd or ddd the day of the week. Text goes between single quotes. DD.MM.YYYY gives 31.12.2026."},
	quick.SettingTimeFormat: {aFormat, "How a time is written: HH or H is the hour from 0 to 23, hh or h the hour from 1 to 12 with A for AM or PM, mm the minutes, ss the seconds, SSS the milliseconds. HH:mm gives 14:05."},
	quick.SettingDateTimeFormat: {aFormat, "How a date with a time is written, with the letters of --date-format and --time-format, and Z for the offset from UTC. " +
		"unix counts the seconds since 1970, unix_ms the milliseconds, and http is the date of an HTTP header."},
	quick.SettingFirstDate: {"<YYYY-MM-DD>", "The earliest day a date can be. It cannot be after --last-date."},
	quick.SettingLastDate:  {"<YYYY-MM-DD>", "The latest day a date can be. The dates never depend on today, so the same seed gives the same ones next year."},
	quick.SettingDates: {"<which>", "Which days of the range are drawn. With edge only the ones programs often get wrong: the first and the last day of a month, 28 and 29 February, " +
		"19 and 20 January 2038, and both ends of the range. The year 2038 needs a later --last-date."},
	quick.SettingFirstTime: {"<HH:mm>", "The earliest time of day, with seconds if you need them: 08:00 or 08:00:30. It cannot be after --last-time."},
	quick.SettingLastTime:  {"<HH:mm>", "The latest time of day, written the same way. A range stays within one day, so it cannot run past midnight."},
	quick.SettingUTCOffset: {"<offset>", "The offset written where the format has Z, such as +01:00. It does not move the time: 08:00 stays 08:00. Without it Z is written as the letter Z, which means UTC."},
}
