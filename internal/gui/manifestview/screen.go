// Package manifestview builds the screen that shows what a run promised about
// a dataset, and what an application did about it.
//
// # Why the screen is a value before it is a widget
//
// The list of entries has to be a pooled list rather than a column of widgets:
// a neighbouring project measured one hundred thousand rows in a plain column
// at 1.353 s and 448.9 MB, and a manifest of that size is ordinary here. A
// pooled list builds its rows only when they are scrolled into view, so a test
// walking the widget tree sees an empty frame and would pass while saying
// nothing at all.
//
// So this file and row.go, judgment.go, values.go and show.go beside it answer
// what the screen says, as plain values, and the rest answer how that is drawn. The first is checked entry by entry
// against a manifest, and the second is checked by driving one row of the list
// directly. Neither half alone would be worth much: a model nothing renders is
// prose, and a renderer with no model is a screen nobody can hold to anything.
//
// # What these files deliberately do not do
//
// They read no file. A manifest and a response record arrive already parsed,
// which is what lets the whole screen be built against a manifest a test wrote
// by hand rather than against one that had to exist on a disk somewhere.
//
// # The shape, since 2026-09-15 (DEC-247)
//
// An entry is four cells: the damage, where it landed, what was expected of
// the record with a mark in front of a soft expectation, and what became of it.
// The sentences an entry carries beyond those four - why it could not be
// applied, the value before and after, what the application did and how that
// compares - are read out one entry at a time in a card under the table. Six
// columns added up to 1740 units and the window hands the table 828, so the
// two columns saying what became of an entry were never on the screen without
// scrolling sideways.
package manifestview

import (
	"strconv"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/app/verify"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/gui/prose"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// Line is one phrase together with the token it is painted in.
//
// The colour is a name rather than a value, because the guard beside this
// package refuses a colour written anywhere in the window outside the theme,
// and because a name is what the bridge to docs/17 compares. An empty name
// means the ordinary text colour, which is what most of the screen is.
type Line struct {
	Text  string
	Color string
	// Marked is the stretches of the text drawn with weight and an underline,
	// which is what the card does to the part of a value damage changed.
	Marked []Mark
}

// Field is a label and the value beside it.
//
// The label is interface text and comes from the catalogue. The value is data:
// a seed, a locale, a count. Translating a seed would change what the screen is
// showing rather than what it says.
type Field struct {
	Label string
	Value string
}

// Comparison is the second state: a response record and the report of putting
// it beside the manifest.
type Comparison struct {
	Record response.Record
	Report verify.Report
}

// Screen is everything the manifest browser shows.
type Screen struct {
	// Run is the envelope, and Counts is how much of what was ordered happened.
	Run    []Field
	Counts []Field
	// NeverAnswered is how many records of the dataset the response answers
	// for none of, and Agreed that the comparison found nothing at all. Both
	// are about the file as a whole rather than about one row, and both are
	// said in the band beside the file, in a few words (DEC-251).
	//
	// 🔴 Facts rather than the sentences they were until 2026-09-24. The
	// sentences stood in a strip over the table, and the strip made the window
	// taller by what it held the moment a response was opened (B-299). The
	// band has a slot of fixed height beside the file, and a count fits in it
	// where a sentence did not.
	//
	// 🔴 What this assumes, and what breaks it: verify reports exactly one
	// kind of finding that names no row, the shortfall of addShortfall, and
	// its number arrives as Report.NeverReacted. A second kind of finding about
	// the whole file would reach nothing here - the strip used to show any
	// finding without a row, and a count shows only the one it counts. The day
	// verify gains one, it needs a place on this screen in the same change.
	NeverAnswered int
	Agreed        bool
	// Unanswered is which records those are, one line per table, for the
	// card a button in its heading opens (DEC-350, UX-GUI-008). An undamaged
	// record nobody answered for was on no screen before. Empty while
	// NeverAnswered is not for a manifest of 0.1 over several tables, which
	// can count those records and cannot name them.
	Unanswered []Line
	// Rows is one entry of the manifest each, in the order damage was
	// attempted, which is deterministic for one seed.
	Rows []Row
	// Compared is how many applied entries the second state could judge,
	// Disagreed how many of those the application answered against the
	// manifest or did not answer for, and Unsettled every entry the comparison
	// could not judge.
	//
	// 🔴 Disagreed counts entries since 2026-12-01 (DEC-350). It counted the
	// findings of verify with a row, and verify reports a record nobody
	// answered for once however many damages the record carries, so a record
	// with two was one in the tally and two in the table. The chooser over the
	// table carries the same count, and the two have to agree.
	// Limits is what it could not see at all. All are empty in the first
	// state.
	//
	// 🔴 None is optional in the second. A comparison reporting only its
	// findings reads as a complete account of the run, and the whole argument
	// of this project is that a quiet gap is worse than a loud one.
	Compared  int
	Disagreed int
	Unsettled []Line
	Limits    []Line
}

// Build turns a manifest, and optionally a comparison, into what the screen
// shows.
//
// A nil comparison is the first state: the manifest on its own. That is not a
// lesser version of the second one. It is what somebody reads straight after a
// run, before any application has seen the data.
func Build(text i18n.Catalogue, promised manifest.Manifest, comparison *Comparison) Screen {
	screen := Screen{
		Run:    runFields(text, promised),
		Counts: countFields(text, promised),
		Rows:   rowsOf(text, promised, comparison),
	}
	if comparison != nil {
		screen.NeverAnswered = comparison.Report.NeverReacted
		screen.Unanswered = unansweredLines(text, comparison.Report)
		screen.Agreed = len(comparison.Report.Findings) == 0
		screen.Compared = comparison.Report.Compared
		screen.Disagreed = screen.Counted(Disagrees)
		screen.Unsettled = unsettledOf(comparison.Report)
		screen.Limits = limitLines(comparison.Report)
	}
	return screen
}

// runFields is the envelope, with the optional references left out when the run
// carried none.
//
// Left out rather than shown empty: a row reading "Tag" against nothing is a
// reader wondering whether the tag was lost or never set, and the manifest does
// not distinguish those either.
//
// The order is the order of the columns the envelope is laid out in, and the
// format version stands before the catalog version for a reason the render
// showed: the columns share the width equally and a value has what its column's
// widest label leaves, so the timestamp, the longest value every manifest
// carries, is kept in a column whose labels are short. "Corruption catalog" is
// the widest label of the envelope and stood in that column until 2026-09-15,
// where it cut the timestamp to an ellipsis.
func runFields(text i18n.Catalogue, promised manifest.Manifest) []Field {
	run := promised.Run()
	fields := []Field{
		{text.T(i18n.ManifestRunGenerated), run.GeneratedAt},
		{text.T(i18n.ManifestRunSeed), run.Seed},
		{text.T(i18n.ManifestRunLocale), run.Locale},
		{text.T(i18n.ManifestRunSpec), promised.SpecVersion()},
		{text.T(i18n.ManifestRunCatalog), run.CatalogVersion},
	}
	for _, optional := range []Field{
		{text.T(i18n.ManifestRunSource), run.Source},
		{text.T(i18n.ManifestRunRecipe), run.Recipe},
		{text.T(i18n.ManifestRunPolicy), run.Policy},
		{text.T(i18n.ManifestRunTag), run.Tag},
	} {
		if optional.Value != "" {
			fields = append(fields, optional)
		}
	}
	return append(fields,
		Field{text.T(i18n.ManifestRunRowsTotal), strconv.Itoa(run.RowsTotal)},
		Field{text.T(i18n.ManifestRunRowsMutated), strconv.Itoa(run.RowsMutated)})
}

// countFields is how much of what was ordered happened.
//
// The three are derived from the entries rather than carried beside them, which
// is the same reason the model derives them: a summary that can disagree with
// the list under it is the one disagreement nobody would check.
func countFields(text i18n.Catalogue, promised manifest.Manifest) []Field {
	return []Field{
		{text.T(i18n.ManifestCountRequested), strconv.Itoa(promised.Requested())},
		{text.T(i18n.ManifestCountApplied), strconv.Itoa(promised.Applied())},
		{text.T(i18n.ManifestCountNotApplied), strconv.Itoa(len(promised.Unapplied()))},
	}
}

// Waiting is the envelope before any manifest is open: the field names, with no
// value beside any of them.
//
// 🔴 # Why the values are absent rather than a placeholder
//
// The first attempt put a hyphen where each value goes, so that the waiting
// screen kept the two column shape of the state that has a manifest. Rendered
// on 2026-09-08 it read wrong: a form column is only as wide as what is in it,
// so a column of single characters closed up and the eye paired the name on the
// right with the hyphen on its left. "Generated - Rows" is a sentence about
// nothing. A name on its own cannot be misread that way, and the sentence above
// the list already says the values arrive with a file.
//
// # Why this is not Build of an empty manifest
//
// An empty manifest is a manifest, so Build would answer with a run whose seed
// is the empty string and whose counts are all zero. Those are values, and they
// would be values about a file nobody has chosen. This says the same thing the
// settings on the screen next door say while they are dead: here is what will
// stand here.
//
// # Why only the fields every manifest carries
//
// runFields drops an optional field when the run carried none, so a source
// file, a recipe, a policy and a tag are on the screen for some manifests and
// absent for others. Naming them here would promise rows that the file somebody
// is about to open may not have. What is listed is what the format requires,
// which makes this the shape of every manifest rather than the shape of one.
func Waiting(text i18n.Catalogue) Screen {
	waiting := func(names ...i18n.Key) []Field {
		fields := make([]Field, 0, len(names))
		for _, name := range names {
			fields = append(fields, Field{Label: text.T(name)})
		}
		return fields
	}
	return Screen{
		Run: waiting(i18n.ManifestRunGenerated, i18n.ManifestRunSeed, i18n.ManifestRunLocale,
			i18n.ManifestRunSpec, i18n.ManifestRunCatalog,
			i18n.ManifestRunRowsTotal, i18n.ManifestRunRowsMutated),
		Counts: waiting(i18n.ManifestCountRequested, i18n.ManifestCountApplied,
			i18n.ManifestCountNotApplied),
	}
}

func unsettledOf(report verify.Report) []Line {
	several := len(report.Entities) > 1
	lines := make([]Line, 0, len(report.Unsettled))
	for _, open := range report.Unsettled {
		lines = append(lines, Line{
			Text:  placeOfUnsettled(several, open) + open.Reason,
			Color: palette.StateWarning,
		})
	}
	return lines
}

// placeOfUnsettled names the entry a question is about. The entity leads only
// in a dataset of several, the way the command line names it.
func placeOfUnsettled(several bool, open verify.Unsettled) string {
	if open.Row == 0 {
		return ""
	}
	place := strconv.Itoa(open.Row) + separator + open.Field + separator
	if several {
		return open.Entity + separator + place
	}
	return place
}

// unansweredLines names the records nobody answered for, one line per table,
// with the table first when the dataset has several.
//
// The table name is data and stands as written, so the line begins with it
// rather than with a capital the rule for a sentence would put on it.
func unansweredLines(text i18n.Catalogue, report verify.Report) []Line {
	words := verify.Words{
		Row: text.T(i18n.ManifestPlaceRow), Rows: text.T(i18n.ManifestPlaceRows),
		And: text.T(i18n.ManifestListAnd), More: text.T(i18n.ManifestListMore),
	}
	several := len(report.Entities) > 1
	lines := make([]Line, 0, len(report.Unanswered))
	for _, table := range report.Unanswered {
		said := verify.Said(table.Spans, palette.UnansweredRunsShown, words)
		if several {
			said = table.Entity + separator + said
		} else {
			said = sentence(said)
		}
		lines = append(lines, Line{Text: said, Color: palette.StateDanger})
	}
	return lines
}

func limitLines(report verify.Report) []Line {
	lines := make([]Line, 0, len(report.Limits))
	for _, limit := range report.Limits {
		lines = append(lines, Line{Text: sentence(limit), Color: palette.TextSecondary})
	}
	return lines
}

// sentence is a phrase of the comparison made to stand on its own line
// (prose.Standalone).
//
// # Why here and not where the phrase is written
//
// The comparison writes its phrases to follow other words, because the command
// line prints them after its own: a limit after "not settled here:", where a
// capital would be the fault. The screen is where a phrase stops following
// anything and becomes a line of its own, which read "the dataset had 24
// records..." on the real window (B-289).
//
// # Why this cannot raise a value
//
// It is used only on the notes and the limits, and every one of those begins
// with words of the comparison itself ("the dataset", "no row", "the response
// record") or with a phrase of the catalogue, never with a value or a name from
// somebody's data. The reason an entry was not applied is the counter-example,
// and that one is joined by a word instead (failureOf).
func sentence(words string) string { return prose.Standalone(words) }
