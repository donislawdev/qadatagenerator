package cli

// The words of the settings of a generator, apart from the rest of the help.
//
// A file of their own because messages.go stands past the ceiling on the
// length of a file (B-473), which may be lowered and never raised, and every
// generator that declares a setting brings an entry here.

import "github.com/donislawdev/qadatagenerator/internal/quick"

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
	quick.SettingPattern:  {"<pattern>", "The shape of each value: # for a digit, ? for a capital letter, * for either, anything else as written, such as \"PL-??-####\". Quote it, because a shell reads # ? and *. It is not a regular expression."},
	quick.SettingCost:     {"<number>", "How much work each hash takes. Each step up doubles the time, so a high cost with a large --count is slow."},
	quick.SettingBrand:    {"<brand>", "The card brand to draw for. An American Express card has a number of 15 digits and a security code of 4. The other brands have 16 and 3."},
	quick.SettingGrouping: {"<grouping>", "How the digits of a card number are written: together, or in groups separated by spaces or hyphens. The groups are four digits each, and 4, 6 and 5 for American Express."},
}
