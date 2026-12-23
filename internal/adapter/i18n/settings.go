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
	// QuickLabelFormat names the list of the formats a date or a time is written
	// in, each beside the same moment written by it. QuickFormatOwn is its last
	// choice, which QuickNoteFormat under the list points at. It opens the field
	// QuickLabelOwnFormat names, and QuickFormatOwnMeans stands beside it. The
	// three formats with a name instead of letters say what they are.
	QuickLabelFormat      Key = "quick.label.format"
	QuickNoteFormat       Key = "quick.note.format"
	QuickLabelOwnFormat   Key = "quick.label.own-format"
	QuickFormatOwn        Key = "quick.format.own"
	QuickFormatOwnMeans   Key = "quick.format.own-means"
	QuickFormatUnix       Key = "quick.format.unix"
	QuickFormatUnixMillis Key = "quick.format.unix-ms"
	QuickFormatHTTP       Key = "quick.format.http"
	// The letters of a format under its field, and all of them in the refusal,
	// with the most characters a format takes put into it. The last one is a
	// format with names in a locale this build has none for.
	QuickNoteDateFormat        Key = "quick.note.date-format"
	QuickNoteTimeFormat        Key = "quick.note.time-format"
	QuickNoteDateTimeFormat    Key = "quick.note.datetime-format"
	QuickRefusedDateFormat     Key = "quick.refused.date-format"
	QuickRefusedTimeFormat     Key = "quick.refused.time-format"
	QuickRefusedDateTimeFormat Key = "quick.refused.datetime-format"
	QuickRefusedFormatNames    Key = "quick.refused.format-names"
	// The first and the last day a date is drawn from, worded like the years
	// above, with QuickRefusedDates for the two in the wrong order.
	QuickLabelFirstDate   Key = "quick.label.first-date"
	QuickNoteFirstDate    Key = "quick.note.first-date"
	QuickRefusedFirstDate Key = "quick.refused.first-date"
	QuickLabelLastDate    Key = "quick.label.last-date"
	QuickNoteLastDate     Key = "quick.note.last-date"
	QuickRefusedLastDate  Key = "quick.refused.last-date"
	QuickRefusedDates     Key = "quick.refused.dates"
	// QuickLabelDates names the list of which days of the range are drawn, and
	// QuickDatesEdgeMeans says beside the second choice which days those are.
	QuickLabelDates     Key = "quick.label.dates"
	QuickDatesAny       Key = "quick.dates.any"
	QuickDatesEdge      Key = "quick.dates.edge"
	QuickDatesEdgeMeans Key = "quick.dates.edge-means"
	// The first and the last time of day, worded the same way.
	QuickLabelFirstTime   Key = "quick.label.first-time"
	QuickNoteFirstTime    Key = "quick.note.first-time"
	QuickRefusedFirstTime Key = "quick.refused.first-time"
	QuickLabelLastTime    Key = "quick.label.last-time"
	QuickNoteLastTime     Key = "quick.note.last-time"
	QuickRefusedLastTime  Key = "quick.refused.last-time"
	QuickRefusedTimes     Key = "quick.refused.times"
	// The offset from UTC a time is written with. The last one is an offset
	// beside a format that writes none.
	QuickLabelUTCOffset         Key = "quick.label.utc-offset"
	QuickNoteUTCOffset          Key = "quick.note.utc-offset"
	QuickRefusedUTCOffset       Key = "quick.refused.utc-offset"
	QuickRefusedOffsetUnwritten Key = "quick.refused.offset-unwritten"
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
	QuickLabelFormat, QuickNoteFormat, QuickLabelOwnFormat, QuickFormatOwn, QuickFormatOwnMeans,
	QuickFormatUnix, QuickFormatUnixMillis, QuickFormatHTTP,
	QuickNoteDateFormat, QuickNoteTimeFormat, QuickNoteDateTimeFormat,
	QuickRefusedDateFormat, QuickRefusedTimeFormat, QuickRefusedDateTimeFormat, QuickRefusedFormatNames,
	QuickLabelFirstDate, QuickNoteFirstDate, QuickRefusedFirstDate,
	QuickLabelLastDate, QuickNoteLastDate, QuickRefusedLastDate, QuickRefusedDates,
	QuickLabelDates, QuickDatesAny, QuickDatesEdge, QuickDatesEdgeMeans,
	QuickLabelFirstTime, QuickNoteFirstTime, QuickRefusedFirstTime,
	QuickLabelLastTime, QuickNoteLastTime, QuickRefusedLastTime, QuickRefusedTimes,
	QuickLabelUTCOffset, QuickNoteUTCOffset, QuickRefusedUTCOffset, QuickRefusedOffsetUnwritten,
	QuickRefusedTogether,
}
