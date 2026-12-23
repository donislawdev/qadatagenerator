package quickview

import (
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// The words of the settings of a kind on this screen, and the order they stand
// in.
//
// # Why the words live here and the rule does not
//
// What a setting is called in a recipe, what it falls back to and what it
// refuses belong to the generator that declares it, and the screen asks the
// mode for each. What the FIELD says belongs to the language of the interface,
// so this register holds the words and the size of the field and nothing of
// the rule. The guard beside this file holds it to quick.SettingNames in both
// directions, so a setting declared tomorrow turns it red until its field is
// worded.

// settingField is how the field of one setting is worded and sized.
//
// How many characters the field takes and which ones are not here: they come
// from the declaration (quick.SettingNamed), so the field keeps out exactly
// what the generator would refuse, and a whole number gets a field of digits
// without a line of this file (DEC-367).
type settingField struct {
	// label names the field and note stands under it. refused answers a value
	// the generator refused or a paste the field left out, with the most
	// characters the field takes put in where it says %d.
	label, note, refused i18n.Key
	// noteBounds says that the note takes the bounds of a whole number where
	// it says %d. They are read when the row is built and the row is kept
	// between two kinds taking the same settings, so every kind taking such a
	// setting has to have the same bounds, which the guard beside this file
	// holds.
	noteBounds bool
	// together answers a value that is fine alone and does not fit the field
	// beside it, such as a first year after the last one. Only a setting that
	// can be refused that way has one (quick.SettingsJoined).
	together i18n.Key
	// sample is the shape of a value the field is as wide as, for a setting
	// of text. A whole number is as wide as its upper bound (fieldSample).
	sample string
	// choices word every choice of a setting offered as a list, by the choice
	// as a recipe and the command line write it. Such a setting is chosen like
	// the locale and the gender: it has a label and no note, and no refusal,
	// because a list offers only what the generator takes.
	choices map[string]i18n.Key
	// explains says what a choice means where its words do not, beside it in
	// the open list.
	explains map[string]i18n.Key
}

// settingFields is the register, one entry per setting name.
var settingFields = map[string]settingField{
	quick.SettingPattern: {
		label: i18n.QuickLabelPattern, note: i18n.QuickNotePattern, refused: i18n.QuickRefusedPattern,
		sample: patternSample,
	},
	quick.SettingCost: {
		label: i18n.QuickLabelCost, note: i18n.QuickNoteCost, refused: i18n.QuickRefusedCost,
	},
	quick.SettingBrand: {label: i18n.QuickLabelBrand, choices: map[string]i18n.Key{
		"any": i18n.QuickBrandAny, "visa": i18n.QuickBrandVisa, "mastercard": i18n.QuickBrandMastercard,
		"amex": i18n.QuickBrandAmex, "discover": i18n.QuickBrandDiscover, "jcb": i18n.QuickBrandJCB,
		"unionpay": i18n.QuickBrandUnionPay,
	}},
	quick.SettingGrouping: {label: i18n.QuickLabelGrouping, choices: map[string]i18n.Key{
		"none": i18n.QuickGroupingNone, "spaces": i18n.QuickGroupingSpaces, "hyphens": i18n.QuickGroupingHyphens,
	}},
	quick.SettingFirstYear: {
		label: i18n.QuickLabelFirstYear, note: i18n.QuickNoteFirstYear, refused: i18n.QuickRefusedFirstYear,
		noteBounds: true, together: i18n.QuickRefusedYears,
	},
	quick.SettingLastYear: {
		label: i18n.QuickLabelLastYear, note: i18n.QuickNoteLastYear, refused: i18n.QuickRefusedLastYear,
		together: i18n.QuickRefusedYears,
	},
	quick.SettingYearDigits: {label: i18n.QuickLabelYearDigits, choices: map[string]i18n.Key{
		"2": i18n.QuickYearDigitsTwo, "4": i18n.QuickYearDigitsFour,
	}},
	quick.SettingCodeFormat: {label: i18n.QuickLabelCodeFormat, choices: map[string]i18n.Key{
		"alpha-2": i18n.QuickCodeFormatAlpha2, "alpha-3": i18n.QuickCodeFormatAlpha3,
		"numeric": i18n.QuickCodeFormatNumeric,
	}},
	quick.SettingDateFormat: {
		label: i18n.QuickLabelFormat, note: i18n.QuickNoteDateFormat, refused: i18n.QuickRefusedDateFormat,
		together: i18n.QuickRefusedFormatNames, sample: "dddd, D MMMM YYYY",
	},
	quick.SettingTimeFormat: {
		label: i18n.QuickLabelFormat, note: i18n.QuickNoteTimeFormat, refused: i18n.QuickRefusedTimeFormat,
		sample: "hh:mm:ss.SSS A",
	},
	quick.SettingDateTimeFormat: {
		label: i18n.QuickLabelFormat, note: i18n.QuickNoteDateTimeFormat, refused: i18n.QuickRefusedDateTimeFormat,
		together: i18n.QuickRefusedFormatNames, sample: "YYYY-MM-DDTHH:mm:ss.SSSZ",
		explains: map[string]i18n.Key{
			"unix": i18n.QuickFormatUnix, "unix_ms": i18n.QuickFormatUnixMillis, "http": i18n.QuickFormatHTTP,
		},
	},
	quick.SettingFirstDate: {
		label: i18n.QuickLabelFirstDate, note: i18n.QuickNoteFirstDate, refused: i18n.QuickRefusedFirstDate,
		together: i18n.QuickRefusedDates, sample: "YYYY-MM-DD",
	},
	quick.SettingLastDate: {
		label: i18n.QuickLabelLastDate, note: i18n.QuickNoteLastDate, refused: i18n.QuickRefusedLastDate,
		together: i18n.QuickRefusedDates, sample: "YYYY-MM-DD",
	},
	quick.SettingDates: {
		label:    i18n.QuickLabelDates,
		choices:  map[string]i18n.Key{"any": i18n.QuickDatesAny, "edge": i18n.QuickDatesEdge},
		explains: map[string]i18n.Key{"edge": i18n.QuickDatesEdgeMeans},
	},
	quick.SettingFirstTime: {
		label: i18n.QuickLabelFirstTime, note: i18n.QuickNoteFirstTime, refused: i18n.QuickRefusedFirstTime,
		together: i18n.QuickRefusedTimes, sample: "HH:mm:ss",
	},
	quick.SettingLastTime: {
		label: i18n.QuickLabelLastTime, note: i18n.QuickNoteLastTime, refused: i18n.QuickRefusedLastTime,
		together: i18n.QuickRefusedTimes, sample: "HH:mm:ss",
	},
	quick.SettingUTCOffset: {
		label: i18n.QuickLabelUTCOffset, note: i18n.QuickNoteUTCOffset, refused: i18n.QuickRefusedUTCOffset,
		together: i18n.QuickRefusedOffsetUnwritten, sample: "+00:00",
	},
}

// Where each setting stands, in the order they are read in. The guard beside the
// register holds that every setting stands in one of the three once.
//
// # Why a date has two rows of its own
//
// Beside Generate there is room for two or three short fields in the window at
// the size it opens in, and a date with a time takes up to eight. So how a value
// is written has a row under the first one, and what it is drawn from has the
// next. In each of them what comes and goes stands last, the field for a format
// of one's own and the offset, so nothing already on screen is pushed aside when
// it appears (UX-GUI-019).
var (
	settingsBeside = []string{
		quick.SettingPattern, quick.SettingCost, quick.SettingBrand, quick.SettingGrouping,
		quick.SettingFirstYear, quick.SettingLastYear, quick.SettingYearDigits, quick.SettingCodeFormat,
	}
	settingsWritten = []string{quick.SettingDateFormat, quick.SettingTimeFormat, quick.SettingDateTimeFormat}
	settingsDrawn   = []string{
		quick.SettingFirstDate, quick.SettingLastDate, quick.SettingDates,
		quick.SettingFirstTime, quick.SettingLastTime, quick.SettingUTCOffset,
	}
)

// fieldSample is what the field of a setting is as wide as: the sample its
// words give, or for a whole number as many digits as the longest value any
// generator taking it accepts, so that a number setting needs no sample
// written for it.
func fieldSample(name string) string {
	if shape := settingShape(name); shape.Kind == quick.SettingWhole {
		return strings.Repeat("0", shape.Longest)
	}
	return settingFields[name].sample
}

// patternSample is a pattern as long as the ones a person writes for a stock
// code: the default with a prefix and a suffix of its own. A longer one scrolls
// inside the field, which takes as many characters as the declaration says.
const patternSample = "PL-???-#####-**"

// settingShape is what the field of a setting takes, from the declaration
// every generator taking it shares.
func settingShape(name string) quick.Setting {
	shape, _ := quick.SettingNamed(name)
	return shape
}
