package manifestview

import (
	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/app/verify"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// judgment is a comparison made ready to be asked about one entry at a time.
//
// # Why the findings are looked up rather than searched for
//
// Until 2026-10-27 every entry walked every finding to find its own, so a
// comparison in which every entry disagreed cost the square of its size.
// Measured that day on a manifest of one table and one damage per row, every
// one of them answered wrongly: building the screen took 1.01 s for twenty
// thousand entries and 6.28 s for fifty thousand, the median of three runs
// after a first one thrown away. The key is the one the walk matched on, and
// of two findings with one key the first is kept, which is the one the walk
// would have found.
type judgment struct {
	report    verify.Report
	findings  map[entryKey]verify.Finding
	unsettled map[entryKey]verify.Unsettled
}

// entryKey is what tells one entry's finding from another's: the table, the
// row, the column and the damage together. Any three of those can repeat inside
// one manifest, since one row carries several damages, one damage is used in
// many rows and two tables both have a row 1, so a key of fewer would attach
// somebody else's finding to an entry that agreed.
type entryKey struct {
	entity  string
	row     int
	field   string
	mutator catalog.ID
}

func keyOf(defect manifest.Defect) entryKey {
	return entryKey{entity: defect.Location.Entity, row: defect.Location.Row,
		field: defect.Location.Field, mutator: defect.Mutator}
}

func judgmentOf(report verify.Report) *judgment {
	judged := &judgment{
		report:    report,
		findings:  make(map[entryKey]verify.Finding, len(report.Findings)),
		unsettled: make(map[entryKey]verify.Unsettled, len(report.Unsettled)),
	}
	for _, finding := range report.Findings {
		key := entryKey{entity: finding.Entity, row: finding.Row, field: finding.Field,
			mutator: finding.Mutator}
		if _, taken := judged.findings[key]; !taken {
			judged.findings[key] = finding
		}
	}
	for _, open := range report.Unsettled {
		key := entryKey{entity: open.Entity, row: open.Row, field: open.Field, mutator: open.Mutator}
		if _, taken := judged.unsettled[key]; !taken {
			judged.unsettled[key] = open
		}
	}
	return judged
}

// answerOf is what the application did about this row: a word or two for the
// table, and the sentence for the card.
//
// The verdict is shown even where the two agreed. A screen that spoke only
// about disagreements would leave a reader unable to tell a row that agreed
// from one nothing was said about, and those are the two answers this project
// most insists on separating. A disagreement is painted in the danger token
// and an entry the comparison could not settle in the warning one, because
// the first is a claim about the application and the second is a question
// the response record did not carry the evidence to answer. The trouble is the
// same judgement as a value, for the chooser over the table.
func answerOf(text i18n.Catalogue, judged *judgment, defect manifest.Defect) (short, long Line, trouble Trouble) {
	answer, reacted := judged.report.Answer(defect)
	if !reacted {
		return Line{Text: text.T(i18n.ManifestAnswerNone), Color: palette.StateDanger},
			Line{Text: text.T(i18n.VerifyNoAnswer), Color: palette.StateDanger}, Disagrees
	}
	verdict, word := verdictOf(text, answer.Verdict)
	if finding, found := judged.findings[keyOf(defect)]; found {
		return Line{Text: word, Color: palette.StateDanger},
			Line{Text: verdict + separator + kindOf(text, finding.Kind) + separator + finding.Detail,
				Color: palette.StateDanger}, Disagrees
	}
	if open, found := judged.unsettled[keyOf(defect)]; found {
		return Line{Text: text.T(i18n.ManifestAnswerNotSettled), Color: palette.StateWarning},
			Line{Text: verdict + separator + open.Reason, Color: palette.StateWarning}, NotSettled
	}
	return Line{Text: word, Color: palette.TextSecondary}, Line{Text: verdict, Color: palette.TextSecondary},
		NoTrouble
}

// verdictOf is the verdict of the application as a sentence and as a word.
func verdictOf(text i18n.Catalogue, verdict response.Verdict) (sentence, word string) {
	switch verdict {
	case response.Accepted:
		return text.T(i18n.VerifyVerdictAccepted), text.T(i18n.ManifestAnswerAccepted)
	case response.Rejected:
		return text.T(i18n.VerifyVerdictRejected), text.T(i18n.ManifestAnswerRejected)
	}
	return string(verdict), string(verdict)
}

var kindKeys = map[verify.Kind]i18n.Key{
	verify.Hole:        i18n.VerifyKindHole,
	verify.Overzealous: i18n.VerifyKindOverzealous,
	verify.Silent:      i18n.VerifyKindSilent,
	verify.Missing:     i18n.VerifyKindMissing,
}

func kindOf(text i18n.Catalogue, kind verify.Kind) string {
	if key, known := kindKeys[kind]; known {
		return text.T(key)
	}
	return string(kind)
}
