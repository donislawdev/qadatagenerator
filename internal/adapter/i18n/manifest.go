package i18n

// The keys of the manifest browser.
//
// # Why the vocabularies are keys and the values beside them are not
//
// A mutator identifier, a column name and a seed are data. They read the same
// in every language and they are what somebody pastes into a report, so
// translating them would change what the screen is showing. An expectation, a
// confidence and a reason damage could not be applied are the opposite: closed
// sets, each member a phrase this project writes for a person to read.
// Registers below turn each of those sets into keys, and a test closes them
// against the domain in both directions, so a new reason cannot reach a screen
// as an empty space.
const (
	ManifestOpen         Key = "manifest.open"
	ManifestOpenResponse Key = "manifest.open-response"
	ManifestEmpty        Key = "manifest.empty"
	ManifestUnreadable   Key = "manifest.unreadable"
	ManifestReading      Key = "manifest.reading"

	ManifestHeadingRun     Key = "manifest.heading.run"
	ManifestHeadingEntries Key = "manifest.heading.entries"
	ManifestHeadingLimits  Key = "manifest.heading.limits"
	// The card under the table says one thing at a time, an entry or the run,
	// and its heading says which. The first is the heading of an entry, the
	// second the button that brings the entry back in place of the run.
	ManifestHeadingEntry Key = "manifest.heading.entry"
	ManifestShowEntry    Key = "manifest.show-entry"

	// The sentences of the state before a manifest is open. They name what each
	// part of the screen will hold, which is the question somebody meeting this
	// screen has and the one an empty screen answers with silence.
	ManifestRunWait     Key = "manifest.run.wait"
	ManifestEntriesWait Key = "manifest.entries.wait"
	// Why the second button cannot be pressed yet. A control that is dead
	// without saying why reads as a fault in the program.
	ManifestResponseWait Key = "manifest.response.wait"

	// What each column of the entries table holds, said once in the state that
	// has no entries to say it with. A heading on its own is a word, and
	// "Outcome" is not a word somebody meeting this tool can work out.
	ManifestWaitMutator Key = "manifest.wait.mutator"
	ManifestWaitPlace   Key = "manifest.wait.place"
	ManifestWaitExpect  Key = "manifest.wait.expect"
	ManifestWaitStatus  Key = "manifest.wait.status"

	// The few words beside the two buttons of the band: what is open, how
	// much of it there is, and what is being done to it. Data stands between
	// them (a file name, a seed, a count), so each is a word rather than a
	// sentence.
	ManifestFactsEntry      Key = "manifest.facts.entry"
	ManifestFactsEntries    Key = "manifest.facts.entries"
	ManifestFactsSeed       Key = "manifest.facts.seed"
	ManifestFactsOf         Key = "manifest.facts.of"
	ManifestFactsAnswered   Key = "manifest.facts.answered"
	ManifestFactsReading    Key = "manifest.facts.reading"
	ManifestFactsUnreadable Key = "manifest.facts.unreadable"
	// What a comparison says about the response file as a whole, beside the
	// file rather than in a strip over the table (DEC-251): after a count, how
	// many records it never answered, or alone, that it disagreed with nothing.
	ManifestFactsNeverAnswered Key = "manifest.facts.never-answered"
	ManifestFactsAgreed        Key = "manifest.facts.agreed"

	// The tally at the heading of the table: how much of what was ordered
	// happened, or once a response is open, how much of it could be judged
	// and with what result. Words after a number, so they are separate from
	// the labels of the envelope, which stand before one.
	ManifestTallyOrdered    Key = "manifest.tally.ordered"
	ManifestTallyApplied    Key = "manifest.tally.applied"
	ManifestTallyNotApplied Key = "manifest.tally.not-applied"
	ManifestTallyCompared   Key = "manifest.tally.compared"
	ManifestTallyDisagree   Key = "manifest.tally.disagree"
	ManifestTallyNotSettled Key = "manifest.tally.not-settled"

	// The card under the table, which reads out one entry in full: what to do
	// before there is a file, what to do before an entry is chosen, and the
	// sentences an entry is read out with. The certainty is a sentence here
	// and a mark in the table, because the card has the room the cell has not.
	ManifestDetailWait       Key = "manifest.detail.wait"
	ManifestDetailSelect     Key = "manifest.detail.select"
	ManifestDetailEntry      Key = "manifest.detail.entry"
	ManifestDetailHard       Key = "manifest.detail.hard"
	ManifestDetailSoft       Key = "manifest.detail.soft"
	ManifestDetailNotApplied Key = "manifest.detail.not-applied"
	ManifestDetailBecause    Key = "manifest.detail.because"

	// The line that does the same in a terminal, with the response record as
	// an example until one is open.
	ManifestCommandResponse Key = "manifest.command.response"
	ManifestCommandExample  Key = "manifest.command.example"

	// What the card under the table holds when it is about neither an entry,
	// the run nor the limits (DEC-350), each under a heading of its own: why a
	// file could not be read, what is wrong with the response as a whole
	// (DEC-397), and what a response file holds. A failure used to be read out
	// under the heading of a chosen entry (UX-GUI-022).
	ManifestHeadingUnread      Key = "manifest.heading.unread"
	ManifestUnreadableResponse Key = "manifest.unreadable-response"
	ManifestHeadingWhole       Key = "manifest.heading.whole"
	// The words after a number of records in the band beside the file, for the
	// findings about the whole response.
	ManifestFactsUndamaged Key = "manifest.facts.undamaged-rejected"
	ManifestFactsNoVerdict Key = "manifest.facts.no-verdict"
	// Which records the response never answered for, which were on no screen
	// at all until DEC-350 (UX-GUI-008).
	ManifestUnansweredTitle     Key = "manifest.unanswered.title"
	ManifestUnansweredSaid      Key = "manifest.unanswered.said"
	ManifestUnansweredUncounted Key = "manifest.unanswered.uncounted"
	ManifestPlaceRows           Key = "manifest.place.rows"
	ManifestListAnd             Key = "manifest.list.and"
	ManifestListMore            Key = "manifest.list.more"
	// What a response file holds, said beside the button that opens one and
	// in full in the card (UX-GUI-009): the file is written by somebody's own
	// code, and the screen used to name it without saying what goes in it.
	ManifestHeadingFormat Key = "manifest.heading.format"
	// What the HTTP statuses of a compared table of results mean.
	ManifestHeadingStatuses Key = "manifest.heading.statuses"
	ManifestStatusesKept    Key = "manifest.statuses.kept"
	ManifestFormatAbout     Key = "manifest.format.about"
	ManifestFormatIntro     Key = "manifest.format.intro"
	ManifestFormatAfter     Key = "manifest.format.after"
	ManifestFormatTable     Key = "manifest.format.table"
	ManifestFormatTables    Key = "manifest.format.tables"
	ManifestFormatSpec      Key = "manifest.format.spec"
	// Saving the result of the comparison to a file: the button, what it says
	// once the file is there, and why there is none (DEC-397).
	ManifestSave     Key = "manifest.save"
	ManifestSaved    Key = "manifest.saved"
	ManifestNotSaved Key = "manifest.not-saved"
	ManifestSaveOver Key = "manifest.save.over"
	// Which entries the table lists, chosen over it (DEC-350, UX-GUI-008), and
	// what the table says in place of rows when a choice lists none. Finding
	// the entries that disagree among thousands was scrolling by hand.
	ManifestFilterLabel          Key = "manifest.filter.label"
	ManifestFilterAll            Key = "manifest.filter.all"
	ManifestFilterProblemsFirst  Key = "manifest.filter.problems-first"
	ManifestFilterDisagree       Key = "manifest.filter.disagree"
	ManifestFilterNotSettled     Key = "manifest.filter.not-settled"
	ManifestFilterNotApplied     Key = "manifest.filter.not-applied"
	ManifestFilterNoneDisagree   Key = "manifest.filter.none.disagree"
	ManifestFilterNoneNotSettled Key = "manifest.filter.none.not-settled"
	ManifestFilterNoneNotApplied Key = "manifest.filter.none.not-applied"
	ManifestFilterNoneAfter      Key = "manifest.filter.none.after"

	ManifestRunGenerated   Key = "manifest.run.generated"
	ManifestRunSeed        Key = "manifest.run.seed"
	ManifestRunLocale      Key = "manifest.run.locale"
	ManifestRunCatalog     Key = "manifest.run.catalog"
	ManifestRunSpec        Key = "manifest.run.spec"
	ManifestRunRecipe      Key = "manifest.run.recipe"
	ManifestRunPolicy      Key = "manifest.run.policy"
	ManifestRunTag         Key = "manifest.run.tag"
	ManifestRunSource      Key = "manifest.run.source"
	ManifestRunRowsTotal   Key = "manifest.run.rows-total"
	ManifestRunRowsMutated Key = "manifest.run.rows-mutated"

	ManifestCountRequested  Key = "manifest.count.requested"
	ManifestCountApplied    Key = "manifest.count.applied"
	ManifestCountNotApplied Key = "manifest.count.not-applied"

	// The kinds of damage the run was asked for and put in no record (DEC-397):
	// how many, after a number in the band beside the file, and in the card
	// about the run the heading over the list of them and what it is.
	ManifestFactsSkippedKind  Key = "manifest.facts.skipped-kind"
	ManifestFactsSkippedKinds Key = "manifest.facts.skipped-kinds"
	ManifestSkippedTitle      Key = "manifest.skipped.title"
	ManifestSkippedSaid       Key = "manifest.skipped.said"

	ManifestEntryApplied    Key = "manifest.entry.applied"
	ManifestEntryNotApplied Key = "manifest.entry.not-applied"
	ManifestEntryBefore     Key = "manifest.entry.before"
	ManifestEntryAfter      Key = "manifest.entry.after"
	// In front of the exact JSON the damage wrote, and the sentence about
	// damage that only the requests carry.
	ManifestEntryJSON         Key = "manifest.entry.json"
	ManifestEntryOnlyRequests Key = "manifest.entry.only-requests"

	// What the outcome column says once a response record is open: the short
	// verdict of the application on the row, or that it gave none, or that
	// the comparison could not settle it. Short, because the column is 148
	// wide and the sentence stands in the card under the table.
	ManifestAnswerAccepted   Key = "manifest.answer.accepted"
	ManifestAnswerRejected   Key = "manifest.answer.rejected"
	ManifestAnswerErrored    Key = "manifest.answer.errored"
	ManifestAnswerNone       Key = "manifest.answer.none"
	ManifestAnswerNotSettled Key = "manifest.answer.not-settled"

	ManifestColumnMutator Key = "manifest.column.mutator"
	ManifestColumnPlace   Key = "manifest.column.place"
	ManifestColumnExpect  Key = "manifest.column.expect"
	ManifestColumnStatus  Key = "manifest.column.status"

	ManifestPlaceWholeFile Key = "manifest.place.whole-file"
	ManifestPlaceRow       Key = "manifest.place.row"
	ManifestPlaceByte      Key = "manifest.place.byte"

	ManifestExpectationRejection  Key = "manifest.expectation.rejection"
	ManifestExpectationAcceptance Key = "manifest.expectation.acceptance"
	ManifestExpectationWarning    Key = "manifest.expectation.warning"

	ManifestConfidenceHard Key = "manifest.confidence.hard"
	ManifestConfidenceSoft Key = "manifest.confidence.soft"
	// The mark a soft expectation carries in front of it in the table, and the
	// one line explaining it at the heading of the table before any file is
	// open. Once entries are on the screen the card under them explains the
	// certainty of each in a sentence.
	ManifestConfidenceMark Key = "manifest.confidence.mark"
	ManifestLegendMark     Key = "manifest.legend.mark"

	ManifestFailureUndescribed         Key = "manifest.failure.undescribed"
	ManifestFailureUnimplemented       Key = "manifest.failure.unimplemented"
	ManifestFailureRunLacksCapability  Key = "manifest.failure.run-lacks-capability"
	ManifestFailureFieldTypeNotCovered Key = "manifest.failure.field-type-not-covered"
	ManifestFailureSchemeNotCovered    Key = "manifest.failure.scheme-not-covered"
	ManifestFailureExcludedByPolicy    Key = "manifest.failure.excluded-by-policy"
	ManifestFailureDeclinedByMutator   Key = "manifest.failure.declined-by-mutator"

	VerifyNoAnswer        Key = "verify.no-answer"
	VerifyVerdictAccepted Key = "verify.verdict.accepted"
	VerifyVerdictRejected Key = "verify.verdict.rejected"
	VerifyVerdictErrored  Key = "verify.verdict.errored"

	VerifyKindHole        Key = "verify.kind.hole"
	VerifyKindOverzealous Key = "verify.kind.overzealous"
	VerifyKindSilent      Key = "verify.kind.silent"
	VerifyKindMissing     Key = "verify.kind.missing"
	VerifyKindBlind       Key = "verify.kind.blind"
	VerifyKindRefused     Key = "verify.kind.refused"
	VerifyKindErrored     Key = "verify.kind.errored"
)

// manifestKeys is every key of this file. Keys, beside the keys of the other
// screens, is what the test closes.
var manifestKeys = []Key{
	ManifestOpen, ManifestOpenResponse, ManifestEmpty, ManifestUnreadable,
	ManifestReading,
	ManifestHeadingRun, ManifestHeadingEntries, ManifestHeadingLimits,
	ManifestHeadingEntry, ManifestShowEntry,
	ManifestRunWait, ManifestEntriesWait, ManifestResponseWait,
	ManifestWaitMutator, ManifestWaitPlace, ManifestWaitExpect, ManifestWaitStatus,
	ManifestFactsEntry, ManifestFactsEntries, ManifestFactsSeed, ManifestFactsOf,
	ManifestFactsAnswered, ManifestFactsReading, ManifestFactsUnreadable,
	ManifestFactsNeverAnswered, ManifestFactsAgreed,
	ManifestTallyOrdered, ManifestTallyApplied, ManifestTallyNotApplied,
	ManifestTallyCompared, ManifestTallyDisagree, ManifestTallyNotSettled,
	ManifestDetailWait, ManifestDetailSelect, ManifestDetailEntry,
	ManifestDetailHard, ManifestDetailSoft, ManifestDetailNotApplied, ManifestDetailBecause,
	ManifestCommandResponse, ManifestCommandExample,
	ManifestHeadingUnread, ManifestUnreadableResponse,
	ManifestHeadingWhole, ManifestFactsUndamaged, ManifestFactsNoVerdict,
	ManifestUnansweredTitle, ManifestUnansweredSaid, ManifestUnansweredUncounted,
	ManifestPlaceRows, ManifestListAnd, ManifestListMore,
	ManifestHeadingFormat, ManifestHeadingStatuses, ManifestStatusesKept, ManifestFormatAbout, ManifestFormatIntro, ManifestFormatAfter,
	ManifestFormatTable, ManifestFormatTables, ManifestFormatSpec,
	ManifestSave, ManifestSaved, ManifestNotSaved, ManifestSaveOver,
	ManifestFilterLabel, ManifestFilterAll, ManifestFilterProblemsFirst, ManifestFilterDisagree,
	ManifestFilterNotSettled, ManifestFilterNotApplied, ManifestFilterNoneDisagree,
	ManifestFilterNoneNotSettled, ManifestFilterNoneNotApplied, ManifestFilterNoneAfter,
	ManifestRunGenerated, ManifestRunSeed, ManifestRunLocale, ManifestRunCatalog,
	ManifestRunSpec, ManifestRunRecipe, ManifestRunPolicy, ManifestRunTag,
	ManifestRunSource, ManifestRunRowsTotal, ManifestRunRowsMutated,
	ManifestCountRequested, ManifestCountApplied, ManifestCountNotApplied,
	ManifestFactsSkippedKind, ManifestFactsSkippedKinds, ManifestSkippedTitle, ManifestSkippedSaid,
	ManifestEntryApplied, ManifestEntryNotApplied,
	ManifestEntryBefore, ManifestEntryAfter, ManifestEntryJSON, ManifestEntryOnlyRequests,
	ManifestAnswerAccepted, ManifestAnswerRejected, ManifestAnswerErrored,
	ManifestAnswerNone, ManifestAnswerNotSettled,
	ManifestColumnMutator, ManifestColumnPlace, ManifestColumnExpect,
	ManifestColumnStatus,
	ManifestPlaceWholeFile, ManifestPlaceRow, ManifestPlaceByte,
	ManifestExpectationRejection, ManifestExpectationAcceptance,
	ManifestExpectationWarning,
	ManifestConfidenceHard, ManifestConfidenceSoft, ManifestConfidenceMark,
	ManifestLegendMark,
	ManifestFailureUndescribed, ManifestFailureUnimplemented,
	ManifestFailureRunLacksCapability, ManifestFailureFieldTypeNotCovered,
	ManifestFailureSchemeNotCovered, ManifestFailureExcludedByPolicy,
	ManifestFailureDeclinedByMutator,

	VerifyNoAnswer,
	VerifyVerdictAccepted, VerifyVerdictRejected, VerifyVerdictErrored,
	VerifyKindHole, VerifyKindOverzealous, VerifyKindSilent, VerifyKindMissing,
	VerifyKindBlind, VerifyKindRefused, VerifyKindErrored,
}
