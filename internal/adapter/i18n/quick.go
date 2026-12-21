package i18n

// The keys of the Quick value screen. The words of the settings of a generator
// stand in settings.go.
const (
	QuickNothingWritten Key = "quick.nothing-written"
	QuickLabelValue     Key = "quick.label.value"
	// QuickValueHeading names the part of the screen the value appears in,
	// which is not the same thing as the label on the list that chooses which
	// KIND of value. Both read "Value" until 2026-09-08, on one screen, and
	// the accepted drawing names the list "Kind" for exactly that reason.
	QuickValueHeading Key = "quick.heading.value"
	// QuickValuesCounted is the same heading once there is a NUMBER in front
	// of it, which is a different word and not a different sentence.
	//
	// 🔴 It exists because the screen said "10 Value" on the day it learned to
	// draw a list, and that is the shape of fault a catalogue of single words
	// invites: the code joined a number to a noun nobody had told it to
	// pluralise. Keeping the two forms as two keys is what lets a translator
	// answer for a language where the number changes the noun, and a language
	// where the number governs several forms needs a count aware catalogue
	// rather than a third key here.
	QuickValuesCounted Key = "quick.heading.values-counted"

	// What the panel beside the values says about the KIND that produced
	// them. Every one of these is rendered from a fact the mode derived from
	// what a provider declares, so none of them is a sentence somebody wrote
	// about a scheme and nothing checks.
	QuickAboutProduces   Key = "quick.about.produces"
	QuickAboutCheckDigit Key = "quick.about.check-digit"
	QuickAboutRange      Key = "quick.about.range"
	// QuickAboutCountries heads the countries a scheme of no one country
	// produces values for, where it covers some only (DEC-281). The names
	// under it are the country.XX keys the headings of the list use.
	QuickAboutCountries Key = "quick.about.countries"
	// QuickAboutFormat heads the written form of one value, and the two
	// after it are what the places in that form may hold.
	//
	// 🔴 They are words for a COUNT the mode works out, not sentences about
	// a scheme. The window puts the number in front of one of them, which is
	// the same shape as the count over the card of values, and it is what
	// keeps a claim about a scheme out of a translation file where nothing
	// could check it.
	QuickAboutFormat          Key = "quick.about.format"
	QuickAboutDigits          Key = "quick.about.digits"
	QuickAboutLetters         Key = "quick.about.letters"
	QuickAboutLettersOrDigits Key = "quick.about.letters-or-digits"
	// QuickAboutOr joins the counts of a scheme with more than one form, as
	// in "15 or 16 digits". A word rather than a sentence, for the reason
	// the ones above give.
	QuickAboutOr Key = "quick.about.or"
	// QuickAboutAnd joins the counts of one form whose places hold different
	// things, as in "3 letters and 6 digits".
	QuickAboutAnd Key = "quick.about.and"
	// 🔴 The four sentences below are the only place this window tells
	// somebody whether a value it just produced could belong to a real
	// person, and both halves of that are said out loud.
	//
	// A scheme with a reserved block gets the reassuring one. A scheme
	// without one gets a sentence saying so plainly rather than getting
	// nothing, because a missing line reads as reassurance and rule nine of
	// the handbook is about exactly this. Two schemes in this build narrow
	// what they generate WITHOUT claiming a block, which is why the wording
	// says what is set aside rather than what is generated.
	QuickAboutCheckDigitCarried Key = "quick.about.check-digit.carried"
	QuickAboutCheckDigitNone    Key = "quick.about.check-digit.none"
	QuickAboutRangeReserved     Key = "quick.about.range.reserved"
	QuickAboutRangeNone         Key = "quick.about.range.none"
	// QuickAboutHarbour is the badge on a kind whose values come from a block
	// nobody is ever issued.
	QuickAboutHarbour Key = "quick.about.harbour"
	// QuickAboutUnissued is the badge on a kind whose values nobody hands out,
	// and QuickAboutRangeUnissued the sentence under it. Neither a block set
	// aside nor its absence is true of such a scheme (provider.Unissued).
	QuickAboutUnissued      Key = "quick.about.unissued"
	QuickAboutRangeUnissued Key = "quick.about.range.unissued"
	// QuickAboutTestOnly is the badge on a kind whose every value is set aside
	// for testing, and QuickAboutRangeTestOnly the sentence under it. A test
	// value may be somebody's, so it is not a harbour, and it is meant for
	// testing, so the warning for no harbour would be wrong too
	// (provider.TestForm).
	QuickAboutTestOnly      Key = "quick.about.test-only"
	QuickAboutRangeTestOnly Key = "quick.about.range.test-only"
	// QuickAboutPublic is the badge on a kind whose every value is a code a
	// public standard gives to a thing, and QuickAboutRangePublic the sentence
	// under it. The code is issued and in use, so it is not a harbour, and it
	// names nobody, so the warning for no harbour would be wrong too
	// (provider.Public).
	QuickAboutPublic      Key = "quick.about.public"
	QuickAboutRangePublic Key = "quick.about.range.public"

	// QuickAboutUnavailable heads the reason this build cannot produce the
	// chosen kind in the chosen locale.
	QuickAboutUnavailable Key = "quick.about.unavailable"
	// What stands where the value will be, before there is one. The drawing
	// this screen was built from only ever shows a value, so the state this
	// screen opens in was never drawn at all, and it opened as an empty box
	// with a border round it.
	QuickLabelLocale Key = "quick.label.locale"
	QuickLabelSeed   Key = "quick.label.seed"
	QuickLabelGender Key = "quick.label.gender"
	QuickLabelBorn   Key = "quick.label.born"
	QuickGenderAny   Key = "quick.gender.any"
	// QuickCopy is what a row of values says under the pointer, QuickCopyAll
	// the button over them, and QuickCopied what either says for a moment once
	// it has filled the clipboard (2026-10-21, in place of a sentence that stood
	// beside the button until the next copy).
	QuickCopy    Key = "quick.copy"
	QuickCopyAll Key = "quick.copy-all"
	QuickAgain   Key = "quick.again"
	QuickCopied  Key = "quick.copied"
	// QuickGenerate names the one action this screen is for.
	//
	// It exists because a field somebody TYPES into stopped producing on every
	// keystroke (DEC-235), so there has to be something that says when what was
	// typed should take effect. Choosing from a list still produces at once.
	QuickGenerate Key = "quick.generate"
	// QuickStop takes the place of QuickGenerate while values are still being
	// worked out, QuickWorking says how many of them are ready so far, the
	// two numbers put in by the screen, and QuickStopped answers Stop. Values
	// of some kinds take long enough to wait for (DEC-368), and the screen
	// says so only once a quarter of a second has passed, so a kind that
	// answers at once never shows any of the three.
	QuickStop    Key = "quick.stop"
	QuickWorking Key = "quick.working"
	QuickStopped Key = "quick.stopped"
	// QuickRefusedCountShape is text asked for as a number that never became
	// one, and QuickRefusedCountMany is more values than this SCREEN shows.
	//
	// 🔴 The second one is a limit of the window and of nothing else, so it
	// names the line at the foot of the screen, which carries no limit at all.
	// A screen that refuses without saying where the thing it refused can be
	// had is a screen that made somebody's problem its own.
	QuickRefusedCountShape Key = "quick.refused.count-shape"
	QuickRefusedCountMany  Key = "quick.refused.count-many"
	// QuickLabelCount names the list that chooses how many values to produce,
	// and QuickMayRepeat is the limit that goes with it. A person asking for
	// fifty of something drawn from a short list of data will see repeats, and
	// this screen says so rather than letting them be found out. The engine
	// makes no promise of uniqueness, because that is a promise a recipe makes
	// with a rule of its own.
	QuickLabelCount Key = "quick.label.count"
	QuickMayRepeat  Key = "quick.may-repeat"
	// QuickRefusedCount is a nought or less typed into the field saying how
	// many values to produce.
	QuickRefusedCount Key = "quick.refused.count"
	// QuickCountNote stands under that field and says the range it takes, the
	// fewest and the most in order, so that the limit is read before it is
	// reached and turns red with the field when it is passed (DEC-335). Both
	// ends since 2026-12-07: a nought turned the field red under a note naming
	// only the ceiling, which is not what was wrong (UX-GUI-016).
	QuickCountNote Key = "quick.note.count"
	// QuickRefusedSeedLong is a seed pasted longer than a seed may be, put
	// after the number the way QuickRefusedCountMany is.
	QuickRefusedSeedLong Key = "quick.refused.seed-long"
	// QuickRefusedKept follows a refusal while the values of the last request
	// that worked stay on screen, so that nobody reads them as the answer to
	// the request that was turned down (UX-GUI-016).
	QuickRefusedKept Key = "quick.refused.kept"
	// QuickPastedNone opens what the screen says when a field left out a paste
	// whole, and the rule of that field follows it (UX-GUI-007).
	QuickPastedNone Key = "quick.pasted.none"
	// QuickSameValues answers Generate pressed when nothing changed, which
	// gives the same values and would otherwise look like a button that did
	// nothing (UX-GUI-018). It is kept to one line of the column at the size
	// the window opens at, because a second line pushes the list down by one.
	QuickSameValues Key = "quick.same-values"

	// The refusals this mode can produce, in the words of this surface.
	//
	// Some cannot be reached from this screen, because a kind and a gender
	// are chosen from lists and a field that is not read is not shown. They
	// are worded anyway: the register is closed in both directions by a test,
	// and a screen that met an unworded refusal would have nothing to say.
	QuickRefusedGenerator Key = "quick.refused.generator"
	QuickRefusedRole      Key = "quick.refused.role"
	QuickRefusedGender    Key = "quick.refused.gender"
	QuickRefusedDate      Key = "quick.refused.date"
	// QuickRefusedSetting is a setting given to a kind that takes none of that
	// name, which this screen cannot send: it shows the field of a setting
	// only beside a kind that takes it.
	QuickRefusedSetting Key = "quick.refused.setting"
	// QuickRefusedSettingValue is a setting refused for a field this screen
	// has no words of its own for. Every setting has them today, so it stands
	// where a setting declared without its words would otherwise say nothing.
	QuickRefusedSettingValue Key = "quick.refused.setting-value"
	// QuickRefusedUnavailable is a kind this build carries no data for in the
	// locale chosen beside it, and the list of locales is the way out.
	QuickRefusedUnavailable Key = "quick.refused.unavailable"

	// The panel a kind is picked from, which groups the kinds under headings
	// and filters them as somebody types (DEC-244).
	//
	// The headings and the name of each kind are keys built from a name
	// (ShelfKey, CountryKey, KindKey), not constants here.
	//
	// QuickPickPrompt is what the empty search field says. QuickPickKinds is
	// the noun after the count in the foot of the panel, and QuickPickMatches
	// replaces both when a filter is on, with the two counts in order:
	// matching, then all. QuickPickNothing stands where the rows were when
	// nothing matches, because a list that quietly goes blank reads as a
	// list that broke.
	QuickPickPrompt  Key = "quick.pick.prompt"
	QuickPickKinds   Key = "quick.pick.kinds"
	QuickPickMatches Key = "quick.pick.matches"
	QuickPickEnter   Key = "quick.pick.enter"
	QuickPickNothing Key = "quick.pick.nothing"
)

// quickKeys is every key of this file. Keys, beside the keys of the other
// screens, is what the test closes.
var quickKeys = []Key{
	QuickNothingWritten, QuickLabelValue, QuickValueHeading, QuickValuesCounted,
	QuickAboutProduces, QuickAboutCheckDigit, QuickAboutRange,
	QuickAboutFormat, QuickAboutCountries, QuickAboutDigits, QuickAboutLetters, QuickAboutLettersOrDigits,
	QuickAboutOr, QuickAboutAnd,
	QuickAboutCheckDigitCarried, QuickAboutCheckDigitNone,
	QuickAboutRangeReserved, QuickAboutRangeNone,
	QuickAboutHarbour, QuickAboutUnissued, QuickAboutRangeUnissued, QuickAboutTestOnly, QuickAboutRangeTestOnly,
	QuickAboutPublic, QuickAboutRangePublic,
	QuickAboutUnavailable,
	QuickLabelGender, QuickLabelBorn,
	QuickLabelLocale, QuickLabelSeed,
	QuickGenderAny, QuickCopy, QuickCopyAll, QuickAgain, QuickCopied, QuickGenerate,
	QuickStop, QuickWorking, QuickStopped,
	QuickLabelCount, QuickCountNote, QuickMayRepeat,
	QuickRefusedGenerator, QuickRefusedRole, QuickRefusedGender, QuickRefusedDate,
	QuickRefusedUnavailable, QuickRefusedCount, QuickRefusedCountShape, QuickRefusedCountMany,
	QuickRefusedSeedLong, QuickRefusedKept, QuickPastedNone, QuickSameValues,
	QuickRefusedSetting, QuickRefusedSettingValue,
	QuickPickPrompt, QuickPickKinds, QuickPickMatches, QuickPickEnter, QuickPickNothing,
}
