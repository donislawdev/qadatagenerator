package manifestview

import (
	"strconv"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/app/verify"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// Row is one ordered damage as a person reads it.
//
// # Why an unapplied entry carries its reason here rather than in a tooltip
//
// docs/17 puts it plainly and the reason is the ban on silence: an entry that
// did not happen is the one a reader most needs to see, so its kind is in the
// table in a colour meant to stand out, and its reason is one arrow key away
// in the card under it rather than hidden behind a pointer. Fyne 2.8 has no
// tooltips in any case, which is a fact about the toolkit rather than a design.
type Row struct {
	// Mutator is the identifier and its layer, which are data.
	Mutator string
	// Place is where the damage sits, in words.
	Place string
	// Applied says whether the damage happened at all, and Status says so in
	// words: "applied", or the closed kind of failure when it did not.
	Applied bool
	Status  Line
	// Expect is what the application should do about it, with the mark of a
	// soft expectation in front when the answer belongs to the application,
	// and Certainty is the same thing as a sentence for the card.
	//
	// The mark rather than a second column, because a soft expectation is not
	// a weaker version of a hard one and the column that said so cost 120
	// units of a table that had 828. Rule five of the handbook refuses to let
	// the window suggest otherwise, and the mark in front of the phrase is a
	// shape, which is what docs/17 asks of anything carrying meaning.
	Expect    Line
	Certainty Line
	// Reason is why the damage could not be applied, empty when it was.
	Reason Line
	// Values is the original and what replaced it, empty when the mutator
	// keeps neither.
	Values Line
	// Only says the damage is in the requests alone, and is empty for damage the
	// data file shows as well.
	Only Line
	// Answer is what the application did about this row in a word or two,
	// for the outcome column, and Finding is the same thing as a sentence for
	// the card: the verdict, and where the two disagree, how. Both are filled
	// only in the second state, and only for an applied entry, since a damage
	// that never happened is nothing an application could answer for.
	Answer  Line
	Finding Line
	// Trouble is what needs attention about this entry, which is what the
	// chooser over the table lists entries by.
	Trouble Trouble
}

// Cells is one entry as the columns of a table, in column order.
//
// # Why the row hands out cells rather than the view reaching into it
//
// A table asks for one cell at a time, by row and column, and it asks only for
// the cells somebody can see. Reaching into the row from the view would put the
// order of the columns in two places, so a column inserted later would show the
// heading of one thing above the values of another and go on compiling.
func (r Row) Cells() []Line {
	return []Line{
		{Text: r.Mutator},
		{Text: r.Place, Color: palette.TextSecondary},
		r.Expect,
		r.Outcome(),
	}
}

// Cell is one column of this entry, and an empty line for a column that does
// not exist. A table that asked for a column nobody defined would otherwise
// take the view down with it.
func (r Row) Cell(column int) Line {
	cells := r.Cells()
	if column < 0 || column >= len(cells) {
		return Line{}
	}
	return cells[column]
}

// Outcome is what became of the ordered damage, in the one column that says so.
//
// # Why one column carries both halves
//
// A damage that was not applied has no answer from any application, and one
// that was applied said only "applied" in the first drawing, in a column
// beside a second one carrying the answer. Two columns held one fact each and
// never both, so the column that said the least in every row was the one the
// table could not afford. Here the kind of failure stands for an entry that
// did not happen, the application's verdict for one that did once a response
// is open, and "applied" until then.
func (r Row) Outcome() Line {
	if !r.Applied {
		return r.Status
	}
	if r.Answer.Text != "" {
		return r.Answer
	}
	return r.Status
}

// Detail is everything the card under the table reads out about this entry
// beyond its four cells, in reading order, with nothing empty in it.
func (r Row) Detail() []Line {
	var lines []Line
	for _, line := range []Line{r.Certainty, r.Values, r.Only, r.Reason, r.Finding} {
		if line.Text != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func rowsOf(text i18n.Catalogue, promised manifest.Manifest, comparison *Comparison) []Row {
	var judged *verify.Entries
	if comparison != nil {
		judged = comparison.Report.ByEntry()
	}
	defects := promised.Defects()
	rows := make([]Row, 0, len(defects))
	for _, defect := range defects {
		rows = append(rows, rowOf(text, defect, judged))
	}
	return rows
}

func rowOf(text i18n.Catalogue, defect manifest.Defect, judged *verify.Entries) Row {
	// The layer is not written beside the identifier, because the identifier
	// begins with it: every one is LAYER.area.variant, so a row saying
	// "L0.bom.unexpected L0" is repeating itself in the one place a person
	// scans first.
	row := Row{
		Mutator:   string(defect.Mutator),
		Place:     placeOf(text, defect.Location),
		Applied:   defect.Applied,
		Status:    statusOf(text, defect),
		Expect:    expectationOf(text, defect.Expectation, defect.Confidence),
		Certainty: certaintyOf(text, defect.Expectation, defect.Confidence),
		Values:    valuesOf(text, defect),
	}
	if defect.OnlyIn == manifest.InRequests {
		row.Only = Line{Text: text.T(i18n.ManifestEntryOnlyRequests), Color: palette.TextSecondary}
	}
	if !defect.Applied {
		row.Reason = failureOf(text, defect)
		row.Trouble = NotApplied
	}
	if judged != nil && defect.Applied {
		row.Answer, row.Finding, row.Trouble = answerOf(text, judged, defect)
	}
	return row
}

// separator is what stands between two facts on one line.
//
// It is here rather than typed at each place that needs it, so that changing
// how a line reads is one edit rather than a search, and so that no screen
// grows its own spacing habit.
const separator = "   "

// statusOf says what became of ordered damage, before any application has.
//
// # Why the kind of failure stands here rather than beside the reason
//
// Looking at a real manifest showed it: fifty three of sixty entries were not
// applied, so a column reading NOT APPLIED fifty three times and a column
// repeating the same sentence beside it gave a reader nothing to compare. The
// kind is a closed vocabulary and short, so it belongs in the table, where it
// differs between entries. The sentence the run recorded names the column or
// the capability, so it belongs in the card under the table, one entry at a
// time.
//
// The colour still marks the row out at a glance, which is what rule 4.4 asks:
// an entry that did not happen has to stand out rather than fade. It is the
// warning token rather than the danger one, because a damage this build could
// not do is a limit of the run and not a fault of the application under test.
func statusOf(text i18n.Catalogue, defect manifest.Defect) Line {
	if defect.Applied {
		return Line{Text: text.T(i18n.ManifestEntryApplied), Color: palette.TextSecondary}
	}
	phrase := text.T(i18n.ManifestEntryNotApplied)
	if key, known := failureKeys[defect.FailureKind]; known {
		phrase = text.T(key)
	}
	return Line{Text: phrase, Color: palette.StateWarning}
}

// placeOf says where the damage sits, in the terms the layer uses.
//
// A location that names nothing is legal and means the whole file, which is
// what damage to the bytes of a document is. Saying so is the point: an empty
// cell there would read as a place somebody forgot to record.
func placeOf(text i18n.Catalogue, location manifest.Location) string {
	if location.Empty() {
		return text.T(i18n.ManifestPlaceWholeFile)
	}
	place := ""
	for _, part := range []string{location.Entity, rowPart(text, location), location.Field, location.Path} {
		if part == "" {
			continue
		}
		if place != "" {
			place += separator
		}
		place += part
	}
	if location.HasByteOffset {
		place += separator + text.T(i18n.ManifestPlaceByte) + " " + strconv.Itoa(location.ByteOffset)
	}
	return place
}

func rowPart(text i18n.Catalogue, location manifest.Location) string {
	if location.Row == 0 {
		return ""
	}
	return text.T(i18n.ManifestPlaceRow) + " " + strconv.Itoa(location.Row)
}

// expectationKeys and the registers below turn a closed vocabulary of the
// domain into phrases a person reads.
//
// 🔴 Each one is closed against the domain in both directions by a test, so a
// value the domain gains and this file has not heard of fails the run instead
// of arriving on screen as an empty space. That is the same bargain every other
// register in this project makes, and it is the one that matters most here:
// this is the last step before a person, so a gap here is a gap they see.
var expectationKeys = map[catalog.Expectation]i18n.Key{
	catalog.Rejection:  i18n.ManifestExpectationRejection,
	catalog.Acceptance: i18n.ManifestExpectationAcceptance,
	catalog.Warning:    i18n.ManifestExpectationWarning,
}

var confidenceKeys = map[catalog.Confidence]i18n.Key{
	catalog.Hard: i18n.ManifestDetailHard,
	catalog.Soft: i18n.ManifestDetailSoft,
}

var failureKeys = map[manifest.FailureKind]i18n.Key{
	manifest.Undescribed:         i18n.ManifestFailureUndescribed,
	manifest.Unimplemented:       i18n.ManifestFailureUnimplemented,
	manifest.RunLacksCapability:  i18n.ManifestFailureRunLacksCapability,
	manifest.FieldTypeNotCovered: i18n.ManifestFailureFieldTypeNotCovered,
	manifest.SchemeNotCovered:    i18n.ManifestFailureSchemeNotCovered,
	manifest.ExcludedByPolicy:    i18n.ManifestFailureExcludedByPolicy,
	manifest.DeclinedByMutator:   i18n.ManifestFailureDeclinedByMutator,
}

// expectationOf is what the application should do, with the mark of a soft
// expectation in front of it.
//
// In the ordinary text colour since DEC-247. Three colours over sixty rows were
// noise, and WCAG 1.4.1 asks that the word carry the meaning in any case: the
// three colours differed from each other by a contrast of 1.18 to 1.41, so
// somebody who does not separate hues saw one shade of grey. Colour on this
// screen is kept for what needs attention, which is what did not happen and
// where an application disagreed.
func expectationOf(text i18n.Catalogue, expectation catalog.Expectation, confidence catalog.Confidence) Line {
	phrase := string(expectation)
	if key, known := expectationKeys[expectation]; known {
		phrase = text.T(key)
	}
	if confidence == catalog.Soft {
		phrase = text.T(i18n.ManifestConfidenceMark) + " " + phrase
	}
	return Line{Text: phrase}
}

// certaintyOf says how much the expectation is worth, as a sentence for the
// card: the expectation again, and then what the certainty means.
//
// A sentence rather than one of two words, because the card is the one place
// with room for one, and because "soft" on its own has told nobody what soft
// means. It means the answer belongs to the application being tested and this
// tool is not entitled to assert it.
func certaintyOf(text i18n.Catalogue, expectation catalog.Expectation, confidence catalog.Confidence) Line {
	key, known := confidenceKeys[confidence]
	if !known {
		return Line{Text: expectationOf(text, expectation, confidence).Text + ", " + string(confidence),
			Color: palette.TextSecondary}
	}
	return Line{Text: expectationOf(text, expectation, confidence).Text + ", " + text.T(key),
		Color: palette.TextSecondary}
}

// failureOf is what the run recorded about damage it could not do, as the card
// reads it out: that it was not applied, the closed kind, and the sentence the
// run wrote for the case at hand.
//
// The kind IS repeated here, though it already stands in the table, because the
// card is read on its own: an arrow key later it is about another entry, and a
// line reading only "the column follows no scheme" has lost what it is a
// reason for. The sentence is not a key and cannot become one, since it is
// composed per entry, and that limit is recorded rather than hidden.
//
// An unrecognised kind falls back to standing here by its own name, which keeps
// it visible rather than silent.
//
// 🔴 # Why the sentence is joined by a word rather than begun after a full stop
//
// Every reason this build records is written to follow other words - the
// command line puts it after a colon - so it begins in lower case, and the card
// read "Not applied: not built yet. this build carries..." on the real window
// (B-289). Raising its first letter would fix that reason and break others:
// several begin with a value or the name of a knob ("drift_years is nought"
// from national_id_vs_birthdate), and a capital there changes what somebody
// would type into a recipe. A joining word lets every reason be read as it was
// written.
func failureOf(text i18n.Catalogue, defect manifest.Defect) Line {
	kind := string(defect.FailureKind)
	if key, known := failureKeys[defect.FailureKind]; known {
		kind = text.T(key)
	}
	phrase := text.T(i18n.ManifestDetailNotApplied) + ": " + kind
	if defect.FailureReason != "" {
		phrase += ", " + text.T(i18n.ManifestDetailBecause) + " " + defect.FailureReason
	}
	return Line{Text: phrase, Color: palette.StateWarning}
}
