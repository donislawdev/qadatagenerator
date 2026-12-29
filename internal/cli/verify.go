package cli

import (
	"flag"
	"strconv"

	"github.com/donislawdev/qadatagenerator/internal/adapter/manifestjson"
	"github.com/donislawdev/qadatagenerator/internal/adapter/responsefile"
	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/adapter/verifyreport"
	"github.com/donislawdev/qadatagenerator/internal/app/verify"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
)

// verifyWith compares a manifest against what an application did with the data,
// once its arguments have been read.
//
// # The one verb that fails on somebody else's behaviour
//
// Every other verb reports on its own work. This one reports on an application
// it never ran, using two files it did not both write, and it is the only verb
// that returns the expectation code. That code has been in the table since the
// first day with nothing to return it, which is what made this verb a
// requirement rather than an idea.
func verifyWith(out *streams, given parsed[verifyFlags]) int {
	for at, path := range given.rest {
		given.rest[at] = out.under(path)
	}
	if *given.own.junit != "" {
		*given.own.junit = out.under(*given.own.junit)
	}
	if refusal, refused := unusableVerify(given); refused {
		return usage(out, refusal)
	}
	statuses, refusal, refused := given.own.statuses.reading()
	if refused {
		return usage(out, refusal)
	}
	return compareAt(out, comparison{manifest: given.rest[0], response: given.rest[1], statuses: statuses,
		junit: *given.own.junit, overwrite: *given.own.overwrite, json: *given.flags.json})
}

// verifyFlags is what verify takes beside the flags of the tool.
type verifyFlags struct {
	statuses  statusFlags
	junit     *string
	overwrite *bool
}

func declareVerify(set *flag.FlagSet) verifyFlags {
	return verifyFlags{statuses: declareStatuses(set), junit: set.String("junit", "", ""),
		overwrite: set.Bool("overwrite", false, "")}
}

// unusableVerify is what is wrong with this invocation, and whether anything
// is. The report is refused the names of the two files being read even with
// --overwrite, which is permission to replace an earlier report and not the
// evidence it was made from.
func unusableVerify(given parsed[verifyFlags]) (problem, bool) {
	junit := *given.own.junit
	switch {
	case len(given.rest) != 2:
		return problem{
			what:    problemVerifyArguments,
			why:     problemVerifyArgumentsWhy,
			allowed: problemVerifyArgumentsAllowed,
			instead: problemVerifyArgumentsDo,
		}, true
	case junit == "" && isSet(given.set, "junit"):
		return problem{
			what:    problemVerifyJUnitName,
			why:     problemVerifyJUnitNameWhy,
			allowed: problemVerifyJUnitNameAllowed,
			instead: problemVerifyJUnitDo,
		}, true
	case junit == "" && *given.own.overwrite:
		return problem{
			what:    problemVerifyOverwrite,
			why:     problemVerifyOverwriteWhy,
			allowed: problemVerifyOverwriteAllowed,
			instead: problemVerifyJUnitDo,
		}, true
	case junit != "" && (store.SameFile(junit, given.rest[0]) || store.SameFile(junit, given.rest[1])):
		return problem{
			what:    problemVerifyJUnitOver,
			why:     problemVerifyJUnitOverWhy,
			allowed: problemVerifyJUnitOverAllowed,
			instead: problemVerifyJUnitDo,
		}, true
	}
	return problem{}, false
}

// comparison is what one run of verify was asked for.
type comparison struct {
	manifest, response string
	// statuses is what the HTTP statuses in a table of results mean.
	statuses response.Reading
	// junit is where the report for a CI server goes, or empty for none.
	junit           string
	overwrite, json bool
}

// compareAt reads both files and reports where they disagree.
func compareAt(out *streams, asked comparison) int {
	if asked.junit != "" {
		if err := store.Vacant(asked.junit, asked.overwrite); err != nil {
			return fail(out, err)
		}
	}
	promised, err := manifestjson.Load(asked.manifest)
	if err != nil {
		return fail(out, err)
	}
	actual, err := responsefile.Load(asked.response, asked.statuses)
	if err != nil {
		return fail(out, err)
	}

	// The refusal for a version this build cannot read happened in the
	// readers. A document written to a newer minor version is read, and the
	// comparison says so among its limits, where the window says it too.
	report, err := verify.Compare(promised, actual)
	if err != nil {
		return fail(out, err)
	}
	// The file before the words, so that a run whose report could not be saved
	// ends saying that and nothing else.
	if err := writeJUnit(asked.junit, promised, report); err != nil {
		return fail(out, err)
	}
	if asked.json {
		written, err := verifyreport.JSON(promised, report)
		if err != nil {
			return fail(out, err)
		}
		out.emit(string(written))
	} else {
		say(out, report)
		if asked.junit != "" {
			out.note(noteVerifyJUnit + asked.junit)
		}
	}
	if report.Failed() {
		return finish(out, codeExpectation)
	}
	return finish(out, codeOK)
}

// writeJUnit puts the report for a CI server on the disk, or does nothing when
// none was asked for. It is written whatever the comparison found, because a
// run that ends badly is the one somebody opens the report of.
func writeJUnit(path string, promised manifest.Manifest, report verify.Report) error {
	if path == "" {
		return nil
	}
	written, err := verifyreport.JUnit(promised, report)
	if err != nil {
		return err
	}
	return store.PutWhole(path, written)
}

// say writes the report on the log channel.
//
// 🔴 The order is what a reader needs rather than what is easiest to write.
// The disagreements come first because they are why somebody ran this. What
// could not be settled comes next, because an unanswered question read as a
// pass is the failure this whole project argues against. The limits come last
// and always, because a report saying only what it checked reads as a complete
// account of the run.
func say(out *streams, report verify.Report) {
	// Written out rather than handed to the general pluraliser, which appends
	// to what it is given and says "entrys".
	word := noteVerifyEntries
	if report.Compared == 1 {
		word = noteVerifyOneEntry
	}
	out.note(noteVerifyCompared + strconv.Itoa(report.Compared) + word)
	several := len(report.Entities) > 1
	for _, finding := range report.Findings {
		// Only a finding that fails the run is called an error. All of them read
		// as warnings until 2026-12-22, and a pipeline then ended with a failure
		// whose log named none.
		write := out.warn
		if finding.Hard() {
			write = out.fault
		}
		write(placeOf(several, finding.Entity, finding.Row, finding.Field) + finding.Said())
	}
	for _, question := range report.Questions() {
		out.warn(placeOfAll(several, question) + question.Reason)
	}
	switch {
	case len(report.Findings) > 0:
	case len(report.Unsettled) > 0:
		// Every entry compared is more than this run can say for itself when
		// some of them could not be settled.
		out.note(noteVerifyAgreedWhereSettled)
	default:
		out.note(noteVerifyAgreed)
	}
	switch soft := softCount(report); soft {
	case 0:
	case 1:
		out.note(noteVerifyOneSoft)
	default:
		out.note(counted(soft, "disagreement") + noteVerifySoft)
	}
	for _, limit := range report.Limits {
		out.detail(noteVerifyLimit + limit)
	}
}

// placeOf names where a finding is, and says nothing when it is about the
// dataset rather than about one row.
//
// The entity is named only in a dataset of several, where row 3 alone could be
// in any of them. A run over one table reads as it did before the dataset could
// have more than one. Damage to a whole record names no field.
func placeOf(several bool, entity string, row int, field string) string {
	if row == 0 {
		return ""
	}
	place := "row " + strconv.Itoa(row)
	if several {
		place += " of " + entity
	}
	if field != "" {
		place += ", " + field
	}
	return place + ": "
}

// placeOfAll names where a question stands: the row and the field of a single
// entry, and the rows of several.
func placeOfAll(several bool, question verify.Question) string {
	if len(question.Entries) == 1 {
		only := question.Entries[0]
		return placeOf(several, only.Entity, only.Row, only.Field)
	}
	of := ""
	if several {
		of = " of " + question.Entity
	}
	return question.Rows() + of + ": "
}

func softCount(report verify.Report) int {
	soft := 0
	for _, finding := range report.Findings {
		if !finding.Hard() {
			soft++
		}
	}
	return soft
}
