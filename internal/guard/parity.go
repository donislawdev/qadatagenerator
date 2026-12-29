package guard

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strings"
)

// The register of what the window can do, against what the command line can be
// asked to do.
//
// # Why this exists, and why prose was not enough
//
// The sixth unbreakable rule says every function has to be describable from
// both surfaces, and says of itself that it is a test rather than a postulate.
// It was carried out by hand once, on 2026-08-11, after ten days in which six
// functions had arrived. The matrix that came out of it lives in docs/08 and is
// true on the day it was written, which is the property every piece of prose in
// this project has.
//
// So the list of what can be asked for is not written here. It is handed in by
// the caller, which reads it from the register the command line already uses
// for its help, its refusals and its dispatcher. A verb or a flag added there
// appears here on the next run without anybody remembering to add it, and an
// unclassified one turns the run red.
//
// # What this cannot answer
//
// It does not look at the window. Reachability is declared below rather than
// read out of the screens, because a screen is a tree of widgets and no reading
// of it would tell a capability from a label that mentions one. That is the one
// manual part, and it is the part the ceilings below are aimed at: the list of
// what is not reachable may only shrink.

// Claim is a capability the window has, together with the test that shows the
// screen really does it.
//
// 🔴 The test name is the whole point of this type. Without it the register
// would be a list of PROMISES: an entry could name a screen nobody built, and
// every check here would stay green, because the rest of this file only asks
// whether each capability was classified. Naming a test moves the claim onto
// something that fails when it stops being true, which is the same bargain the
// register of protected behaviours already makes.
type Claim struct {
	// Screen is what a person opens to get at it.
	Screen string
	// Test is the test that fails if the screen stops doing it.
	Test string
}

// refusingStatuses is where three verbs ask for the same thing.
const refusingStatuses = "the statuses that mean it refused one, a field beside the one above"

// WindowReach is what a person can do in the window today.
var WindowReach = map[string]Claim{
	// Closed on 2026-09-08. The register waited for the window to PRODUCE the
	// file rather than show it, because the reader DEC-30 names is a compliance
	// scanner and a scanner reads documents rather than paragraphs. The About
	// screen now writes exactly what the flag writes, since both encode the
	// same report with the same tags.
	"--json": {
		Screen: "the About screen: a control that writes the licence report where a person " +
			"chooses, in the form a machine reads",
		Test: "TestTheScreenOffersTheReportInTheFormAMachineReads",
	},
	// 🔴 No help screen, and that stays recorded rather than repaired. What the
	// register waited for was the first control carrying a hint, and it says so
	// where it waited: a window with no hints answers nothing. The recipe
	// editor now carries the vocabulary this build can generate and an example
	// that runs, which is the same question help answers on the other surface
	// and the same answer qadg help generators prints there.
	"help": {
		Screen: "the recipe editor: the list of what this build can generate, with what each one " +
			"produces and where it cannot be filled, and a recipe that runs for anybody meeting " +
			"the format for the first time",
		Test: "TestTheListNamesEveryGeneratorThisBuildHas",
	},
	"-h/--help": {
		Screen: "the same as the verb above it",
		Test:   "TestTheListSaysWhereAGeneratorCannotBeFilled",
	},
	"--version": {
		Screen: "the About screen names the four versions this build speaks",
		Test:   "TestTheScreenCarriesAllFourVersions",
	},
	"--license": {
		Screen: "the About screen carries both licenses, every module and what each one covers",
		Test:   "TestTheScreenCarriesEveryFactTheLicenceFlagPrints",
	},
	"mcp": {
		Screen: "the Settings screen: two boxes for what an assistant may do, and the text that adds this " +
			"program to an assistant app with a button that copies it",
		Test: "TestTheBoxesChangeWhatAssistantsMayDo",
	},
	"mcp --folder": {
		Screen: "the list of folders on the Settings screen, with a button that adds one and one beside each that removes it",
		Test:   "TestTheFoldersOnTheScreenAreTheOnesAssistantsMayUse",
	},
	"verify": {
		Screen: "the second state of the manifest browser: the same entries, each carrying how the " +
			"application answered, with what could not be settled and what could not be seen",
		Test: "TestTheSecondStateShowsWhatTheApplicationDidWithEveryJudgedRow",
	},
	"verify --junit": {
		Screen: "the button beside the response once one is compared, which saves the result as JUnit XML " +
			"or as the JSON verify prints, by the ending of the name chosen",
		Test: "TestTheResultOfAComparisonIsSavedInTheFormItsNameAsksFor",
	},
	"verify --overwrite": {
		Screen: "the chooser of the system, which asks before a file that is there is replaced and answers " +
			"with a path only once the person agreed",
		Test: "TestAResultThatWasNotSavedSaysWhy",
	},
	"corrupt": {
		Screen: "the Take and corrupt screen: a file chosen or dropped, what it holds, what a run " +
			"would do, and the button that does it",
		Test: "TestTheScreenDamagesTheFileAndSaysWhatItWrote",
	},
	"corrupt --layers": {
		Screen: "the kinds of damage, as tick boxes built from the catalog this build carries",
		Test:   "TestEverySettingOnTheScreenReachesTheRun",
	},
	"corrupt --rows": {
		Screen: "the share of records, as a field beside the kinds",
		Test:   "TestEverySettingOnTheScreenReachesTheRun",
	},
	"corrupt --per-row": {
		Screen: "the defects per record, as a list of what the engine knows rather than a field",
		Test:   "TestEverySettingOnTheScreenReachesTheRun",
	},
	"corrupt --exclude-fields": {
		Screen: "the columns to leave alone, as a field taking names the way the flag does",
		Test:   "TestEverySettingOnTheScreenReachesTheRun",
	},
	"corrupt --delimiter": {
		Screen: "the field separator, which reads the file again when it changes rather than only " +
			"the run",
		Test: "TestEverySettingOnTheScreenReachesTheRun",
	},
	"corrupt --locale": {
		Screen: "the data locale, beside the interface language and never the same control",
		Test:   "TestEverySettingOnTheScreenReachesTheRun",
	},
	"quick": {
		Screen: "the Quick value screen: a value produced by choosing what kind it is, with " +
			"nothing written anywhere and a button that puts it in the clipboard",
		Test: "TestChoosingAValueProducesOneAndCopyingItReachesTheClipboard",
	},
	"quick --count": {
		Screen: "how many values to produce, as a list of four rather than a field. The " +
			"window offers less than the mode accepts, which is the distinction the " +
			"gender list already makes: what a command line takes and what a screen " +
			"offers are different questions, and the command shown on the screen " +
			"carries the number for anybody wanting more",
		Test: "TestEveryControlOnTheQuickScreenReachesTheValue",
	},
	"quick --locale": {
		Screen: "the data locale, beside the interface language and never the same control, " +
			"which also decides which values take account of a gender",
		Test: "TestEveryControlOnTheQuickScreenReachesTheValue",
	},
	"quick --seed": {
		Screen: "the seed, as a field the screen fills with the one it drew when nobody said",
		Test:   "TestEveryControlOnTheQuickScreenReachesTheValue",
	},
	"quick --gender": {
		Screen: "the gender, shown only beside a value that takes account of one",
		Test:   "TestEveryControlOnTheQuickScreenReachesTheValue",
	},
	"quick --birth-date": {
		Screen: "the date of birth, shown only beside a value that takes account of one",
		Test:   "TestEveryControlOnTheQuickScreenReachesTheValue",
	},
	"quick --pattern": {
		Screen: "the pattern, a field shown only beside a kind that takes one, with the " +
			"default as its placeholder and the language of a pattern written under it",
		Test: "TestAPatternIsTypedOnlyBesideAKindThatTakesOne",
	},
	"quick --cost": {
		Screen: "the cost, a field of digits shown only beside a kind that takes one, with the " +
			"default as its placeholder and what a higher cost does to the wait under it",
		Test: "TestACostReachesTheHashAndOneOutsideItsBoundsIsRefused",
	},
	"quick --brand": {
		Screen: "the brand, a list shown only beside a kind that takes one, opening on any and " +
			"naming each brand as it writes itself",
		Test: "TestABrandAndAGroupingAreChosenOnlyBesideACard",
	},
	"quick --grouping": {
		Screen: "the grouping, a list shown only beside a kind that takes one, opening on none",
		Test:   "TestABrandAndAGroupingAreChosenOnlyBesideACard",
	},
	"quick --code-format": {
		Screen: "the code format, a list shown only beside a kind that takes one, opening on two " +
			"letters and giving Poland as the example of each form",
		Test: "TestTheFormOfACountryCodeIsChosenFromAList",
	},
	"quick --first-year": {
		Screen: "the first year, a field of digits shown only beside a kind that takes one, with " +
			"the default as its placeholder and what a past year gives under it",
		Test: "TestTheYearsAndTheirDigitsReachAnExpiryDate",
	},
	"quick --last-year": {
		Screen: "the last year, a field of digits beside the first one, which says that the year " +
			"itself is included, and is marked when the two are in the wrong order",
		Test: "TestTheYearsAndTheirDigitsReachAnExpiryDate",
	},
	"quick --year-digits": {
		Screen: "how a date is written, a list shown only beside a kind that takes it, whose " +
			"choices are the two forms a payment form uses, MM/YY and MM/YYYY",
		Test: "TestTheYearsAndTheirDigitsReachAnExpiryDate",
	},
	"quick --date-format": {
		Screen: "how a date is written, a list shown only beside the kind that takes it, where " +
			"each format stands with an example and the last choice opens a field for one of " +
			"your own",
		Test: "TestAFormatPickedFromTheListWritesTheValues",
	},
	"quick --time-format": {
		Screen: "how a time of day is written, the same list beside its own kind",
		Test:   "TestEveryFormatIsShownWithAnExample",
	},
	"quick --datetime-format": {
		Screen: "how a date with a time is written, the same list beside its own kind, with the " +
			"Unix timestamps and the date of an HTTP header among the formats",
		Test: "TestAFormatOfOnesOwnStartsFromTheOnePickedBefore",
	},
	"quick --first-date": {
		Screen: "the first date, a field shown only beside a kind that takes one, with the " +
			"default as its placeholder",
		Test: "TestTheRangeOfADateReachesTheValues",
	},
	"quick --last-date": {
		Screen: "the last date, a field beside the first one, marked when the two are in the " +
			"wrong order",
		Test: "TestTheRangeOfADateReachesTheValues",
	},
	"quick --dates": {
		Screen: "which days of the range are drawn, a list of two that says what an edge day is",
		Test:   "TestTheRangeOfADateReachesTheValues",
	},
	"quick --first-time": {
		Screen: "the first time of day, a field shown only beside a kind that takes one, with " +
			"the default as its placeholder",
		Test: "TestTheRangeOfADateReachesTheValues",
	},
	"quick --last-time": {
		Screen: "the last time of day, a field beside the first one, marked when the two are in " +
			"the wrong order",
		Test: "TestTheRangeOfADateReachesTheValues",
	},
	"quick --utc-offset": {
		Screen: "the offset from UTC, a field shown only while the format has a place for it",
		Test:   "TestTheLocaleAndTheOffsetComeWithAFormatThatWritesThem",
	},
	"corrupt --seed": {
		Screen: "the seed, which the screen fills with the one the mode uses when nobody says",
		Test:   "TestEverySettingOnTheScreenReachesTheRun",
	},
	"corrupt --out": {
		Screen: "the directory to write to, as a field left empty for the folder of the chosen file, " +
			"which the answer above the button and the command at the foot both name",
		Test: "TestTheCopyIsWrittenBesideTheFileWhenNoDirectoryIsNamed",
	},
	"corrupt --manifest": {
		Screen: "the extra form of the manifest, as a list whose first entry names the absence of " +
			"one rather than leaving it blank",
		Test: "TestEverySettingOnTheScreenReachesTheRun",
	},
	"corrupt --overwrite": {
		Screen: "replacing files already there, as a tick box that is off until somebody says " +
			"otherwise",
		Test: "TestEverySettingOnTheScreenReachesTheRun",
	},
	"recipe": {
		Screen: "the recipe editor: a button on the empty screen, Open and a dropped file take the " +
			"description of an API and put a recipe for it in the field",
		Test: "TestARecipeIsMadeFromTheDescriptionOfAnAPI",
	},
	"recipe --operation": {
		Screen: "the list of operations in the question asked once a description is read",
		Test:   "TestARecipeIsMadeFromTheDescriptionOfAnAPI",
	},
	"recipe --locale": {
		Screen: "the data locale in the same question",
		Test:   "TestARecipeIsMadeFromTheDescriptionOfAnAPI",
	},
	"validate": {
		Screen: "the recipe editor: a recipe written or pasted, judged as it is typed, with each " +
			"problem at the place and the line it belongs to and a list of what was not checked",
		Test: "TestTheScreenJudgesTheRecipeWrittenOnIt",
	},
	"generate": {
		Screen: "the recipe editor: the button along the bottom writes the dataset the " +
			"recipe describes, into the directory named beside it",
		Test: "TestTheScreenWritesTheDatasetAndSaysWhatItWrote",
	},
	"generate --out": {
		Screen: "the directory to write to, as a field with a chooser beside it. It starts " +
			"empty on purpose: a window has no working directory anybody can see, so it " +
			"refuses to guess where somebody's files go",
		Test: "TestADisabledButtonSaysWhatIsMissingInTheCard",
	},
	"generate --overwrite": {
		Screen: "replacing files already there, as a tick box that is off until somebody " +
			"says otherwise",
		Test: "TestASecondRunRefusesToReplaceFilesUnlessItIsTold",
	},
	// 🔴 The three below waited for the editor from 2026-09-02 to 2026-09-24,
	// and two of them have no control on purpose (DEC-199, DEC-252). The seed and
	// the form of the output are written in the recipe, which is what this
	// screen edits, so a control would be a second place to say one thing. The
	// extra form of the manifest belongs to a run rather than to a recipe
	// (DEC-163), so it is a control. One test reads all three back out of what
	// the run wrote.
	"generate --seed": {
		Screen: "the seed: line of the recipe written on the screen, which the run reads, " +
			"rather than a control beside it that would say the same thing a second time",
		Test: "TestEverySettingOfARunReachesItFromTheScreen",
	},
	"generate --format": {
		Screen: "the output.format: line of the recipe written on the screen, which the run " +
			"reads, rather than a control beside it that would say the same thing a second time",
		Test: "TestEverySettingOfARunReachesItFromTheScreen",
	},
	"generate --dialect": {
		Screen: "the output.dialect: line of the recipe written on the screen, which the run " +
			"reads, rather than a control beside it that would say the same thing a second time",
		Test: "TestTheDatabaseInTheRecipeReachesTheRunFromTheScreen",
	},
	"generate --manifest": {
		Screen: "the extra form of the manifest, as the same list the take screen offers, whose " +
			"first entry names the absence of one. On a recipe that orders no damage the card " +
			"says there is nothing to export rather than the list going grey",
		Test: "TestEverySettingOfARunReachesItFromTheScreen",
	},
	"generate --dry-run": {
		Screen: "the state the screen is in before the button is pressed: the first rows of " +
			"every table and the names of the files a run would write. A window writes " +
			"nothing until it is told to, so this is what it does rather than a switch",
		Test: "TestWhatTheScreenSaysItWouldWriteIsWhatTheRunWrites",
	},
	"corrupt --dry-run": {
		Screen: "the state the screen is in before anybody presses the button. A window writes " +
			"nothing until it is told to, so this is what it does rather than a switch",
		Test: "TestTheScreenSaysWhatARunWouldDoBeforeItRunsAnything",
	},
	"generate --requests": {
		Screen: "the list of tools the requests are written for, whose first entry is none",
		Test:   "TestTheRequestsAskedForBesideARecipeAreTheOnesTheRunWrites",
	},
	"generate --url": {
		Screen: "a field for the address, and one for every table when a recipe has more than one",
		Test:   "TestTheRequestsAskedForBesideARecipeAreTheOnesTheRunWrites",
	},
	"generate --method": {
		Screen: "the method, a list beside the statuses that is there once a tool is chosen",
		Test:   "TestTheRequestsAskedForBesideARecipeAreTheOnesTheRunWrites",
	},
	"generate --accept": {
		Screen: "the statuses that mean the application took a record, a field that opens on 2xx",
		Test:   "TestTheRequestsAskedForBesideARecipeAreTheOnesTheRunWrites",
	},
	"generate --reject": {
		Screen: refusingStatuses,
		Test:   "TestTheRequestsAskedForBesideARecipeAreTheOnesTheRunWrites",
	},
	"generate --auth": {
		Screen: "a tick box for a bearer token, which says where the token is read from and never " +
			"asks for it",
		Test: "TestTheRequestsAskedForBesideARecipeAreTheOnesTheRunWrites",
	},
	"generate --send-original": {
		Screen: "a tick box that sends each damaged record again without the damage",
		Test:   "TestTheRequestsAskedForBesideARecipeAreTheOnesTheRunWrites",
	},
	"corrupt --requests": {
		Screen: "the list of tools the requests are written for, whose first entry is none",
		Test:   "TestTheRequestsAskedForOnTheScreenAreTheOnesTheRunWrites",
	},
	"corrupt --url": {
		Screen: "a field for the address, and one for every table when a recipe has more than one",
		Test:   "TestTheRequestsAskedForOnTheScreenAreTheOnesTheRunWrites",
	},
	"corrupt --method": {
		Screen: "the method, a list beside the statuses that is there once a tool is chosen",
		Test:   "TestTheRequestsAskedForOnTheScreenAreTheOnesTheRunWrites",
	},
	"corrupt --accept": {
		Screen: "the statuses that mean the application took a record, a field that opens on 2xx",
		Test:   "TestTheRequestsAskedForOnTheScreenAreTheOnesTheRunWrites",
	},
	"corrupt --reject": {
		Screen: refusingStatuses,
		Test:   "TestTheRequestsAskedForOnTheScreenAreTheOnesTheRunWrites",
	},
	"corrupt --auth": {
		Screen: "a tick box for a bearer token, which says where the token is read from and never " +
			"asks for it",
		Test: "TestTheRequestsAskedForOnTheScreenAreTheOnesTheRunWrites",
	},
	"corrupt --send-original": {
		Screen: "a tick box that sends each damaged record again without the damage",
		Test:   "TestTheRequestsAskedForOnTheScreenAreTheOnesTheRunWrites",
	},
	"corrupt --types": {
		Screen: "the column types, a field among the further settings that takes names and types the way " +
			"the flag does",
		Test: "TestTheRequestsAskedForOnTheScreenAreTheOnesTheRunWrites",
	},
	"verify --accept": {
		Screen: "the statuses that mean the application took a record, a field in the card under the table " +
			"once a file of statuses is compared, which compares it again when it changes",
		Test: "TestAnotherMeaningOfAStatusComparesTheFileAgain",
	},
	"verify --reject": {
		Screen: refusingStatuses,
		Test:   "TestAnotherMeaningOfAStatusComparesTheFileAgain",
	},
	"inspect": {
		Screen: "the Check values screen: values pasted into a field, one to a line, each answered " +
			"in a table as it is typed, with what its parts mean in a card under it (DEC-379)",
		Test: "TestTheScreenChecksTheValuesPastedIntoIt",
	},
	"inspect --kind": {
		Screen: "the kind every value is read as, as a list under the field whose first entry " +
			"leaves each value to its own kind",
		Test: "TestAKindChosenUnderTheFieldReadsEveryValueAsIt",
	},
}

// NotYetInWindow is what the command line can be asked for and the window
// cannot, with what each one waits for.
//
// 🔴 This map may only get smaller. It is the distance between the two
// surfaces, and the ceiling below is that distance written as a number so that
// it cannot grow by accident.
//
// It is empty, as it is between two pieces of work, and that is the state it
// is for rather than a register nobody fills: every capability of the command
// line has an answer in
// the window or a reason in MediumOnly. A new flag goes red in both directions
// until somebody says which of the three it belongs in.
var NotYetInWindow = map[string]string{}

// MediumOnly is what belongs to a terminal rather than to the product, with the
// reason each one has no counterpart in a window.
//
// 🔴 This is the escape hatch, so it is named, reasoned and capped. The sixth
// rule is recorded as one that erodes by one exception per session, and an
// uncapped list of exceptions is how that happens: a function nobody wants to
// build lands here instead of in the list above, and the distance stops
// telling the truth. Every entry answers HOW output appears rather than WHAT
// the tool does.
var MediumOnly = map[string]string{
	"--no-color": "color in a window comes from the theme rather than from a flag, and there is no escape sequence to turn off",
	"--quiet":    "a window has no log channel to quieten. What the command line writes to the log, a window either shows or does not",
	"--verbose":  "the same reason as the one above it",
}

// NotYetCeiling is how far apart the two surfaces are allowed to be.
//
// It is the length of NotYetInWindow written down, so that the distance is a
// number in the code rather than an impression. Lower it when a screen closes
// the gap. Raising it is a decision about the product, not housekeeping.
//
// It stood at 24 from 2026-08-17, when this register was written, until later
// that day, when the manifest browser took verify out of the list above. It
// stood at 23 until 2026-08-19, when the Take and corrupt screen learned to
// write and took the verb and its eleven flags with it in one step. That is the
// largest single fall available today. It stood at 11 until 2026-09-02, when the
// first step of the recipe editor took validate: the screen judges what is
// written on it through the same use case, decoder, generator registry and
// catalog the verb uses.
//
// It stood at 10 until later on 2026-09-02, when the same screen learned to
// write. Four went at once: the verb, the directory it writes to, the tick box
// that replaces files already there, and the dry run, which in a window is the
// state before the button rather than a switch.
//
// 🔴 What did NOT go with them is worth more than what did. The seed, the form
// of the output and the extra manifest are flags that OVERRIDE what the recipe
// says, and this screen edits the recipe. A control for them would be a second
// place to say one thing, two lines apart, and the window would have to decide
// which of the two it meant.
// It stood at 6 until 2026-09-03, when the recipe editor gained the first
// control in this window carrying a hint: the vocabulary this build can
// generate, and an example that runs. Two went, the verb and its two flags,
// because the entry for them said in its own words what it was waiting for.
//
// It stood at 3 until 2026-09-24, when the recipe screen started carrying out
// the policy of a recipe and gained the extra form of the manifest (DEC-252).
// The last three went together: the seed and the form of the output as the
// lines of the recipe the run reads, the manifest as a control.
//
// It stood at 2 from 2026-12-15, when inspect arrived on the command line one
// step ahead of its screen, until 2026-12-16, when the Check values screen took
// the verb and its one flag back (DEC-379).
//
// It stood at 17 for part of 2026-12-24, while the requests for an API were on
// the command line and not yet on the three screens that carry them now.
const NotYetCeiling = 0

// MediumOnlyCeiling caps the exceptions for the same reason, one number lower
// than nothing: three flags say how the output looks, and a fourth would be a
// new kind of thing rather than one more of the same.
const MediumOnlyCeiling = 3

// Parity holds every capability of the command line against the register above
// and reports what does not line up.
//
// 🔴 It closes in both directions. A capability nobody classified is the
// failure this guard exists for, and an entry naming a capability that no
// longer exists is the other half: a register that only answers one of those
// two questions answers half of the question asked, which this project has
// already paid for once.
func Parity(capabilities []string) []string {
	var findings []string
	known := map[string]bool{}
	for _, capability := range capabilities {
		known[capability] = true
		switch where := registersHolding(capability); where {
		case 0:
			findings = append(findings, fmt.Sprintf(
				"%q can be asked for on the command line and no register says whether the window "+
					"can do it. Put it in WindowReach, in NotYetInWindow or in MediumOnly", capability))
		case 1:
		default:
			findings = append(findings, fmt.Sprintf(
				"%q is in %d registers at once, so nothing says which answer holds", capability, where))
		}
	}
	findings = append(findings, noLongerOffered("NotYetInWindow", NotYetInWindow, known)...)
	findings = append(findings, noLongerOffered("MediumOnly", MediumOnly, known)...)
	findings = append(findings, noLongerOffered("WindowReach", WindowReach, known)...)
	for capability, reach := range WindowReach {
		if reach.Test == "" {
			findings = append(findings, fmt.Sprintf(
				"WindowReach says the window does %q and names no test, so the claim rests on "+
					"nothing", capability))
		}
	}

	sort.Strings(findings)
	return findings
}

// registersHolding is how many of the three registers answer about a capability.
func registersHolding(capability string) int {
	where := 0
	if _, listed := WindowReach[capability]; listed {
		where++
	}
	for _, register := range []map[string]string{NotYetInWindow, MediumOnly} {
		if _, listed := register[capability]; listed {
			where++
		}
	}
	return where
}

// noLongerOffered reports the entries of one register about a capability the
// command line does not have.
func noLongerOffered[Answer any](name string, register map[string]Answer, known map[string]bool) []string {
	var findings []string
	for capability := range register {
		if !known[capability] {
			findings = append(findings, fmt.Sprintf(
				"%s names %q, which the command line no longer offers. Remove it rather than "+
					"leaving a register that answers about something nobody can ask for",
				name, capability))
		}
	}
	return findings
}

// ParityDistance is how many capabilities the window cannot reach, and how many
// there are in total. It exists so that the number can be printed rather than
// counted by whoever reads the register.
func ParityDistance(capabilities []string) (int, int) {
	return len(NotYetInWindow), len(capabilities)
}

// ParityProofs reports every claim about the window that names a test which is
// not in the tree.
//
// 🔴 This is the half that makes the first register more than a wish. A screen
// can be deleted, renamed or quietly stop being reached, and the claim above
// would go on being true looking. Reading the tree for the test by name is the
// cheapest thing that fails when that happens.
//
// # What it does not cover
//
// Whether the named test still checks what its name says. A test can be
// hollowed out and keep its name, and no reading of the tree would tell. That
// is what the mutation register is for, and it is said here rather than left
// for somebody to assume.
func ParityProofs(root string) ([]string, error) {
	tests, err := testNames(root)
	if err != nil {
		return nil, err
	}
	if len(tests) == 0 {
		return nil, fmt.Errorf("no test at all was found under %s, so this guard would check nothing", root)
	}

	var findings []string
	for capability, reach := range WindowReach {
		if reach.Test != "" && !tests[reach.Test] {
			findings = append(findings, fmt.Sprintf(
				"the window is said to do %q, proved by %s, and no such test is in the tree",
				capability, reach.Test))
		}
	}
	sort.Strings(findings)
	return findings, nil
}

// testNames collects every test function in the repository, by name.
func testNames(root string) (map[string]bool, error) {
	found := map[string]bool{}
	walkErr := eachProductEntry(root, ".", func(path, name string) error {
		if !strings.HasSuffix(name, "_test.go") {
			return nil
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, declaration := range parsed.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if ok && strings.HasPrefix(function.Name.Name, "Test") {
				found[function.Name.Name] = true
			}
		}
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}
	return found, nil
}
