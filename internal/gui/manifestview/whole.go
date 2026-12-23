package manifestview

import (
	"cmp"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/app/verify"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// What the comparison found about the response as a whole.
//
// # Why these are not rows of the table
//
// The table lists damage, and these are about records nothing was damaged in,
// about answers that judged no record and about records nobody answered for. An
// application behind an expired token refuses every damaged record, so every
// line of the table agrees with the manifest, and only the undamaged records
// say that the agreement is worth nothing (B-496). A screen without a place for
// that showed a clean run.
//
// # Why they share one card and one button
//
// The records nobody answered for had a card of their own until 2026-12-23. A
// second one beside it put four buttons in the heading, which on the first
// render stood over its title. All of them answer one question, what is wrong
// with this response before any row of it is looked at (DEC-397).

// Whole is one finding about the response as a whole.
type Whole struct {
	Kind verify.Kind
	// Records is how many records it is about.
	Records int
	// Said is what was found, in the ink of how much it matters, and Details
	// which records, what they got and what to do about it.
	Said    Line
	Details []Line
}

// wholeKind is one kind of finding about the whole response and how the band
// beside the file says it: the words after the number of records, and the shape
// and ink in front of them.
type wholeKind struct {
	kind  verify.Kind
	words i18n.Key
	icon  string
	ink   string
}

// wholeKinds is every kind of finding about the whole response, the one that
// matters most first.
//
// Nothing else on the screen means anything while an application takes no
// record at all, so that one leads. Records answered without a verdict come
// next, then records nobody answered for. Undamaged records refused by an
// application that took others are last and a warning, because the manifest
// promised nothing about them and they do not fail a run.
var wholeKinds = []wholeKind{
	{verify.Blind, i18n.ManifestFactsUndamaged, paint.IconAlert, palette.StateDanger},
	{verify.Errored, i18n.ManifestFactsNoVerdict, paint.IconAlert, palette.StateDanger},
	{verify.Missing, i18n.ManifestFactsNeverAnswered, paint.IconAlert, palette.StateDanger},
	{verify.Refused, i18n.ManifestFactsUndamaged, paint.IconWarn, palette.StateWarning},
}

// rankOf is where a kind stands among wholeKinds, and -1 for a kind that is
// only ever about one entry.
func rankOf(kind verify.Kind) int {
	return slices.IndexFunc(wholeKinds, func(known wholeKind) bool { return known.kind == kind })
}

// wholeOf is what a report says about the response as a whole, the kind that
// matters most first and in the order of the report inside one kind.
//
// The records nobody answered for are one finding here whatever number of
// tables they are in, and their rows are named by the screen rather than by the
// sentence of the report, because the card scrolls and has room for far more of
// them (DEC-350).
func wholeOf(text i18n.Catalogue, report verify.Report) []Whole {
	var found []Whole
	add := func(kind verify.Kind, records int, said string, details []Line) {
		found = append(found, Whole{Kind: kind, Records: records, Details: details,
			Said: Line{Text: sentence(said), Color: wholeKinds[rankOf(kind)].ink}})
	}
	for _, finding := range report.Findings {
		if rankOf(finding.Kind) < 0 || finding.Kind == verify.Missing {
			continue
		}
		add(finding.Kind, finding.Records, kindOf(text, finding.Kind), []Line{{Text: sentence(finding.Detail)}})
	}
	if report.NeverReacted > 0 {
		add(verify.Missing, report.NeverReacted, text.T(i18n.ManifestUnansweredTitle), unansweredLines(text, report))
	}
	slices.SortStableFunc(found, func(left, right Whole) int {
		return cmp.Compare(rankOf(left.Kind), rankOf(right.Kind))
	})
	return found
}

// unansweredLines is what it means that nobody answered for a record, and then
// which records those are, one line per table with the table first when the
// dataset has several.
//
// The table name is data and stands as written, so its line begins with it
// rather than with a capital the rule for a sentence would put on it. A
// manifest of 0.1 over several tables can count these records and not name
// them, and that is said rather than left as an empty promise.
func unansweredLines(text i18n.Catalogue, report verify.Report) []Line {
	lines := []Line{{Text: text.T(i18n.ManifestUnansweredSaid)}}
	if len(report.Unanswered) == 0 {
		return append(lines, Line{Text: text.T(i18n.ManifestUnansweredUncounted)})
	}
	words := verify.Words{
		Row: text.T(i18n.ManifestPlaceRow), Rows: text.T(i18n.ManifestPlaceRows),
		And: text.T(i18n.ManifestListAnd), More: text.T(i18n.ManifestListMore),
	}
	several := len(report.Entities) > 1
	for _, table := range report.Unanswered {
		said := verify.Said(table.Spans, palette.UnansweredRunsShown, words)
		if several {
			said = table.Entity + separator + said
		} else {
			said = sentence(said)
		}
		lines = append(lines, Line{Text: said})
	}
	return lines
}

// wholeFact is what the band says about the response as a whole: how many
// records the leading kind of finding is about, over all the tables it was
// found in. It is asked only when there is a finding.
func wholeFact(text i18n.Catalogue, whole []Whole) fyne.CanvasObject {
	records := 0
	for _, one := range whole {
		if one.Kind == whole[0].Kind {
			records += one.Records
		}
	}
	leads := wholeKinds[rankOf(whole[0].Kind)]
	return verdictFact(leads.icon, leads.ink, strconv.Itoa(records)+" "+text.T(leads.words))
}

// wholeBlocks is the findings about the whole response, each one said and then
// explained.
func (v *View) wholeBlocks() []fyne.CanvasObject {
	var blocks []fyne.CanvasObject
	for _, one := range v.screen.Whole {
		blocks = append(blocks, told(one.Said))
		for _, line := range one.Details {
			blocks = append(blocks, told(line))
		}
	}
	return blocks
}

// ShowWhole puts what was found about the whole response in the card, which is
// what its button in the card's heading does, and it is exported for a picture
// of that state. It does nothing when nothing was found, because the button does
// not exist then either.
func (v *View) ShowWhole() {
	if len(v.screen.Whole) == 0 {
		return
	}
	v.show(cardWhole)
}
