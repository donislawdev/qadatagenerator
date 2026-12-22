package i18n

// The keys of the settings of a generator on the Quick value screen: the
// field a setting of the chosen kind is typed into, or the list it is chosen
// from, with one set of words for each setting (the quick screen holds which
// set is whose).
//
// Apart from the other keys of that screen in quick.go, because every generator
// that declares a setting brings a set of words here.
const (
	// QuickLabelPattern names the field, QuickNotePattern stands under it and
	// says the language a pattern is written in, and QuickRefusedPattern
	// answers a pattern the generator refused or a paste the field left out,
	// with the most characters a pattern takes put into it.
	QuickLabelPattern   Key = "quick.label.pattern"
	QuickNotePattern    Key = "quick.note.pattern"
	QuickRefusedPattern Key = "quick.refused.pattern"
	// QuickLabelCost, QuickNoteCost and QuickRefusedCost are the same three
	// for the cost of a bcrypt hash. The note says what a higher cost does to
	// the wait, which is what a person choosing one needs to know.
	QuickLabelCost   Key = "quick.label.cost"
	QuickNoteCost    Key = "quick.note.cost"
	QuickRefusedCost Key = "quick.refused.cost"
	// QuickLabelBrand names the list of card brands, and the words after it
	// are its choices, one for each choice the command line writes. A brand
	// is written the way it writes itself, which is the same in every
	// language. A list offers only what the generator takes, so it has no
	// note and no refusal.
	QuickLabelBrand      Key = "quick.label.brand"
	QuickBrandAny        Key = "quick.brand.any"
	QuickBrandVisa       Key = "quick.brand.visa"
	QuickBrandMastercard Key = "quick.brand.mastercard"
	QuickBrandAmex       Key = "quick.brand.amex"
	QuickBrandDiscover   Key = "quick.brand.discover"
	QuickBrandJCB        Key = "quick.brand.jcb"
	QuickBrandUnionPay   Key = "quick.brand.unionpay"
	// QuickLabelGrouping names the list of the ways the digits of a card
	// number are written, and the three words after it are its choices.
	QuickLabelGrouping   Key = "quick.label.grouping"
	QuickGroupingNone    Key = "quick.grouping.none"
	QuickGroupingSpaces  Key = "quick.grouping.spaces"
	QuickGroupingHyphens Key = "quick.grouping.hyphens"
	// The first and the last year a date is drawn from: a label, a note and a
	// refusal for each, and QuickRefusedYears for the two in the wrong order,
	// where each holds a year inside its own bounds. A note is the rule of its
	// field, because it turns red with the field, and it is short, because the
	// field is as wide as the note and three of them stand in one row. The
	// bounds are put into the first one where it says %d.
	QuickLabelFirstYear   Key = "quick.label.first-year"
	QuickNoteFirstYear    Key = "quick.note.first-year"
	QuickRefusedFirstYear Key = "quick.refused.first-year"
	QuickLabelLastYear    Key = "quick.label.last-year"
	QuickNoteLastYear     Key = "quick.note.last-year"
	QuickRefusedLastYear  Key = "quick.refused.last-year"
	QuickRefusedYears     Key = "quick.refused.years"
	// QuickLabelYearDigits names the list of the ways an expiry date is
	// written, and the two after it are its choices, as a payment form shows
	// them.
	QuickLabelYearDigits Key = "quick.label.year-digits"
	QuickYearDigitsTwo   Key = "quick.year-digits.two"
	QuickYearDigitsFour  Key = "quick.year-digits.four"
	// QuickLabelCodeFormat names the list of the forms a country code is written
	// in, and the three after it are its choices, each with the same country as
	// the example.
	QuickLabelCodeFormat   Key = "quick.label.code-format"
	QuickCodeFormatAlpha2  Key = "quick.code-format.alpha-2"
	QuickCodeFormatAlpha3  Key = "quick.code-format.alpha-3"
	QuickCodeFormatNumeric Key = "quick.code-format.numeric"
	// QuickRefusedTogether is several settings that do not fit each other,
	// said only for a pair this screen has no sentence of its own for.
	QuickRefusedTogether Key = "quick.refused.together"
)

// settingKeys is every key of this file. Keys, beside the keys of the other
// screens and of the catalogue of controls, is what the test closes.
var settingKeys = []Key{
	QuickLabelPattern, QuickNotePattern, QuickRefusedPattern,
	QuickLabelCost, QuickNoteCost, QuickRefusedCost,
	QuickLabelBrand, QuickBrandAny, QuickBrandVisa, QuickBrandMastercard, QuickBrandAmex,
	QuickBrandDiscover, QuickBrandJCB, QuickBrandUnionPay,
	QuickLabelGrouping, QuickGroupingNone, QuickGroupingSpaces, QuickGroupingHyphens,
	QuickLabelFirstYear, QuickNoteFirstYear, QuickRefusedFirstYear,
	QuickLabelLastYear, QuickNoteLastYear, QuickRefusedLastYear, QuickRefusedYears,
	QuickLabelYearDigits, QuickYearDigitsTwo, QuickYearDigitsFour,
	QuickLabelCodeFormat, QuickCodeFormatAlpha2, QuickCodeFormatAlpha3, QuickCodeFormatNumeric,
	QuickRefusedTogether,
}
