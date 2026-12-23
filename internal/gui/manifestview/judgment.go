package manifestview

import (
	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/app/verify"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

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
func answerOf(text i18n.Catalogue, judged *verify.Entries, defect manifest.Defect) (short, long Line, trouble Trouble) {
	outcome := judged.Of(defect)
	if !outcome.Answered {
		return Line{Text: text.T(i18n.ManifestAnswerNone), Color: palette.StateDanger},
			Line{Text: text.T(i18n.VerifyNoAnswer), Color: palette.StateDanger}, Disagrees
	}
	verdict, word := verdictOf(text, outcome.Answer.Verdict)
	switch {
	case outcome.Answer.Verdict == response.Errored:
		// The dataset did not get its answer, as with a record nobody
		// answered for, so it is counted with those and not with an entry
		// that agreed.
		return Line{Text: word, Color: palette.StateDanger},
			Line{Text: verdict + separator + verify.Unjudged(outcome.Answer.Code), Color: palette.StateDanger}, Disagrees
	case outcome.Finding != nil:
		return Line{Text: word, Color: palette.StateDanger},
			Line{Text: verdict + separator + kindOf(text, outcome.Finding.Kind) + separator + outcome.Finding.Detail,
				Color: palette.StateDanger}, Disagrees
	case outcome.Open != nil:
		return Line{Text: text.T(i18n.ManifestAnswerNotSettled), Color: palette.StateWarning},
			Line{Text: verdict + separator + outcome.Open.Reason, Color: palette.StateWarning}, NotSettled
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
	case response.Errored:
		return text.T(i18n.VerifyVerdictErrored), text.T(i18n.ManifestAnswerErrored)
	}
	return string(verdict), string(verdict)
}

var kindKeys = map[verify.Kind]i18n.Key{
	verify.Hole:        i18n.VerifyKindHole,
	verify.Overzealous: i18n.VerifyKindOverzealous,
	verify.Silent:      i18n.VerifyKindSilent,
	verify.Missing:     i18n.VerifyKindMissing,
	verify.Blind:       i18n.VerifyKindBlind,
	verify.Refused:     i18n.VerifyKindRefused,
	verify.Errored:     i18n.VerifyKindErrored,
}

func kindOf(text i18n.Catalogue, kind verify.Kind) string {
	if key, known := kindKeys[kind]; known {
		return text.T(key)
	}
	return string(kind)
}
