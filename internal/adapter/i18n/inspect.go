package i18n

// The keys of the mode that says whether values are correct (DEC-379): the words
// it has for the parts of one value, which the command line takes in English,
// and the Check values screen.
//
// # Why a file of their own
//
// i18n.go stands past the ceiling on the length of a file (B-473), which may be
// lowered and never raised, and this screen brings more keys than a screen
// usually does, because it answers about any of sixteen kinds in sentences of
// its own. The keys the command line shares with the screen moved here with
// them, so that one mode has one file.
//
// # Why the reasons of a scheme are not keys
//
// What a scheme says is wrong with a value is a sentence of the scheme, in
// English, and the screen shows it as data, as it shows the reasons of a
// manifest, until there is a second language to translate it into (DEC-379).
// What this screen says AROUND those sentences is translated here.
const (
	// What the mode inspecting a value says about the parts of one value
	// (provider.PartRole). Words for a closed set of roles the domain owns, so
	// that no scheme can name a part nobody has a word for. The register that
	// picks one per role lives in inspect/words, with the test holding it to
	// every role in both directions.
	InspectPartBirthDate  Key = "inspect.part.birth-date"
	InspectPartSerial     Key = "inspect.part.serial"
	InspectPartGender     Key = "inspect.part.gender"
	InspectPartCheckDigit Key = "inspect.part.check-digit"
	// InspectPartCheckDigits is the same part where it is two characters or
	// more, as an account number's is.
	InspectPartCheckDigits Key = "inspect.part.check-digits"
	InspectPartCountry     Key = "inspect.part.country"
	InspectPartBank        Key = "inspect.part.bank"
	InspectPartAccount     Key = "inspect.part.account"
	// 🔴 Whether ONE value somebody brought could belong to somebody. Said
	// only of a valid value, and read off that value where the scheme can tell
	// (a social security number inside or outside the block never assigned),
	// which is why these are sentences of their own rather than the ones
	// above about every value of a kind (DEC-379).
	InspectHarbourNone     Key = "inspect.harbour.none"
	InspectHarbourReserved Key = "inspect.harbour.reserved"
	InspectHarbourUnissued Key = "inspect.harbour.unissued"
	InspectHarbourTestOnly Key = "inspect.harbour.test-only"
	InspectHarbourPublic   Key = "inspect.harbour.public"
	// InspectBoundary is what every answer of the mode is not: it reads how a
	// value is written and never asks a register whether it was issued.
	InspectBoundary Key = "inspect.boundary"

	// ScreenInspect names the screen in the column, and PurposeInspect is the
	// sentence under its name, which the screen follows with InspectBoundary:
	// the command line says that sentence on its log after every answer, and a
	// window has no log.
	ScreenInspect  Key = "screen.inspect"
	PurposeInspect Key = "purpose.inspect"

	// The field and the choice under it. InspectKindAny is the first choice,
	// which lets every value say what it is, and InspectNoteKind says what
	// choosing a kind changes, so that it is known before anybody picks one.
	InspectHeadingValues Key = "inspect.heading.values"
	InspectPlaceholder   Key = "inspect.placeholder"
	InspectLabelKind     Key = "inspect.label.kind"
	InspectKindAny       Key = "inspect.kind.any"
	InspectNoteKind      Key = "inspect.note.kind"

	// The answers: their heading, what stands beside it while a check is
	// going on, the headings of the table's columns, and what the table says
	// before there is anything in the field, a sentence and then each column
	// with what it holds (the way the manifest browser waits for a manifest).
	InspectHeadingAnswers Key = "inspect.heading.answers"
	InspectChecking       Key = "inspect.checking"
	InspectColumnLine     Key = "inspect.column.line"
	InspectColumnValue    Key = "inspect.column.value"
	InspectColumnKind     Key = "inspect.column.kind"
	InspectColumnAnswer   Key = "inspect.column.answer"
	InspectColumnWhy      Key = "inspect.column.why"
	InspectWait           Key = "inspect.wait"
	InspectWaitLine       Key = "inspect.wait.line"
	InspectWaitValue      Key = "inspect.wait.value"
	InspectWaitKind       Key = "inspect.wait.kind"
	InspectWaitAnswer     Key = "inspect.wait.answer"
	InspectWaitWhy        Key = "inspect.wait.why"

	// The answer about one value, one word for each answer the mode gives
	// (inspect.Outcome), which the table, the count over it and the card under
	// it all use. The register that picks one per answer lives beside the
	// screen, with the test holding it to every answer in both directions.
	InspectAnswerValid        Key = "inspect.answer.valid"
	InspectAnswerInvalid      Key = "inspect.answer.invalid"
	InspectAnswerUnchecked    Key = "inspect.answer.unchecked"
	InspectAnswerUnrecognised Key = "inspect.answer.unrecognised"
	InspectAnswerAmbiguous    Key = "inspect.answer.ambiguous"

	// Why, where the scheme has no sentence of its own to say it: a value no
	// kind reads, a value of another kind than the rest of the list (the kind
	// put in), and a value read as several kinds that disagree (the kinds put
	// in, joined).
	InspectWhyNothing  Key = "inspect.why.nothing"
	InspectWhyApart    Key = "inspect.why.apart"
	InspectWhyDisagree Key = "inspect.why.disagree"

	// The card under the table, about the line chosen in it: its heading with
	// the number of the line put in, what it says before a line is chosen, the
	// words after check digits that are not the ones the value calls for (the
	// right ones put in), what it says of a value read two ways, which has no
	// parts to show, and the gender a value carries.
	InspectHeadingLine   Key = "inspect.heading.line"
	InspectDetailChoose  Key = "inspect.detail.choose"
	InspectShouldBe      Key = "inspect.should-be"
	InspectDetailSeveral Key = "inspect.detail.several"
	InspectGenderFemale  Key = "inspect.gender.female"
	InspectGenderMale    Key = "inspect.gender.male"

	// The refusals of the mode, in the words of this screen. Two cannot be
	// reached from it, because a kind is picked from a list of the kinds it
	// takes, and an empty field is the state the screen opens in rather than a
	// refusal. They are worded anyway, because the register is closed against
	// the mode's list of refusals, and a refusal reachable one day would
	// otherwise have nothing to say.
	InspectRefusedUnknownKind       Key = "inspect.refused.unknown-kind"
	InspectRefusedKindWithoutScheme Key = "inspect.refused.kind-without-scheme"
	InspectRefusedNoValues          Key = "inspect.refused.no-values"
	InspectRefusedTooMany           Key = "inspect.refused.too-many"
	InspectRefusedTooLong           Key = "inspect.refused.too-long"
	// InspectCrashed stands in the card when a check failed inside this
	// program, which is a defect of the build rather than of the values.
	InspectCrashed Key = "inspect.crashed"

	// InspectCommandStdin stands under the line for a terminal when the line
	// reads the values from standard input rather than carrying them, with the
	// most values it carries put in.
	InspectCommandStdin Key = "inspect.command.stdin"
)

// inspectKeys is every key of this file. Keys, beside the keys of the other
// screens and of the catalogue of controls, is what the test closes.
var inspectKeys = []Key{
	InspectPartBirthDate, InspectPartSerial, InspectPartGender, InspectPartCheckDigit, InspectPartCheckDigits,
	InspectPartCountry, InspectPartBank, InspectPartAccount,
	InspectHarbourNone, InspectHarbourReserved, InspectHarbourUnissued, InspectHarbourTestOnly,
	InspectHarbourPublic, InspectBoundary,
	ScreenInspect, PurposeInspect,
	InspectHeadingValues, InspectPlaceholder, InspectLabelKind, InspectKindAny, InspectNoteKind,
	InspectHeadingAnswers, InspectChecking,
	InspectColumnLine, InspectColumnValue, InspectColumnKind, InspectColumnAnswer, InspectColumnWhy,
	InspectWait, InspectWaitLine, InspectWaitValue, InspectWaitKind, InspectWaitAnswer, InspectWaitWhy,
	InspectAnswerValid, InspectAnswerInvalid, InspectAnswerUnchecked, InspectAnswerUnrecognised,
	InspectAnswerAmbiguous,
	InspectWhyNothing, InspectWhyApart, InspectWhyDisagree,
	InspectHeadingLine, InspectDetailChoose, InspectShouldBe, InspectDetailSeveral,
	InspectGenderFemale, InspectGenderMale,
	InspectRefusedUnknownKind, InspectRefusedKindWithoutScheme, InspectRefusedNoValues,
	InspectRefusedTooMany, InspectRefusedTooLong, InspectCrashed,
	InspectCommandStdin,
}
