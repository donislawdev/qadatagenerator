package cli

import (
	"cmp"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/donislawdev/qadatagenerator/internal/adapter/catalogyaml"
	"github.com/donislawdev/qadatagenerator/internal/adapter/format"
	"github.com/donislawdev/qadatagenerator/internal/adapter/manifestexport"
	"github.com/donislawdev/qadatagenerator/internal/adapter/recipeyaml"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/produce"
)

// generateFlags are the settings this verb takes beyond the cross cutting ones.
//
// # Why each one is a pointer and a name, rather than a value
//
// A flag that was not given must not overwrite what the recipe says, and a flag
// given the same value as the default must. Those two are the same value and
// different intentions, so the parser is asked afterwards which names it
// actually saw. Getting this wrong is the quietest kind of surprise in a tool
// configured from two sides, and it is cheaper to build now than to retrofit
// through a whole parser later.
type generateFlags struct {
	out       *string
	seed      *string
	format    *string
	dialect   *string
	overwrite *bool
	dryRun    *bool
	// manifest is the extra form the manifest is exported in, empty for none.
	// It is the same flag the damaging verb carries, because an export is a
	// property of a run rather than of one way of starting one.
	manifest *string
	requests *requestFlags
	given    map[string]bool
}

func declareGenerate(set *flag.FlagSet) *generateFlags {
	return &generateFlags{
		out:       set.String("out", "", ""),
		seed:      set.String("seed", "", ""),
		format:    set.String("format", "", ""),
		dialect:   set.String("dialect", "", ""),
		overwrite: set.Bool("overwrite", false, ""),
		dryRun:    set.Bool("dry-run", false, ""),
		manifest:  set.String("manifest", "", ""),
		requests:  declareRequests(set),
		given:     map[string]bool{},
	}
}

// note records which flags the parser actually saw.
func (f *generateFlags) note(set *flag.FlagSet) {
	set.Visit(func(seen *flag.Flag) { f.given[seen.Name] = true })
}

// generateWith turns a recipe into files, once its arguments have been read.
//
// This is the only place the pieces are wired together. The use case is handed
// a source of values and a writer as ports, the exit code comes from the kind
// the failure carried rather than from a decision made here, and nothing is
// visible under its real name until the whole run has succeeded.
func generateWith(out *streams, given parsed[*generateFlags]) int {
	own, rest, flags := given.own, given.rest, given.flags
	own.note(given.set)
	if len(rest) != 1 {
		return usage(out, problem{
			what:    problemGenerateArguments,
			why:     problemGenerateArgumentsWhy,
			allowed: problemGenerateArgumentsAllowed,
			instead: problemGenerateArgumentsDo,
		})
	}
	// Asked before the recipe is read, because a form nobody writes is a typo
	// and a typo must not cost a pass over somebody's file.
	if !manifestexport.Usable(*own.manifest) {
		return usage(out, problem{
			what:    problemCorruptManifest + *own.manifest,
			why:     problemCorruptManifestWhy,
			allowed: strings.Join(manifestexport.Forms(), ", "),
			instead: problemGenerateManifestDo,
		})
	}
	if refusal, refused := own.requests.read(own.given); refused {
		return usage(out, refusal)
	}
	return generateFrom(out, rest[0], own, flags)
}

// generateFrom reads the recipe and produces the dataset it describes.
func generateFrom(out *streams, path string, own *generateFlags, flags crossCutting) int {
	// Before the recipe is read, because a refusal about the command somebody
	// typed should not wait behind the parsing of a file. The seed inside the
	// recipe is refused by the reader instead, so that validate reports it
	// among all the other problems at once rather than one at a time.
	if own.given["seed"] {
		if refusal, tooLong := seedRefused(*own.seed); tooLong {
			return usage(out, refusal)
		}
	}
	built, code, ok := recipeAt(out, path)
	if !ok {
		return code
	}
	applied := overrides(&built, own)
	if err := usableFormat(built, applied); err != nil {
		return fail(out, err)
	}

	// The plan is given nothing that stops it, because nothing is watching the
	// signals yet: an interrupt here ends the process the way the system ends
	// any other, and nothing has been written to take back.
	prepared, err := produce.Prepare(built, values.New(built.Locale, built.Seed),
		generate.NeverStops{})
	if err != nil {
		return fail(out, err)
	}
	asked, err := own.requests.wanted().For(built)
	if err != nil {
		return fail(out, err)
	}
	if prepared, err = prepared.Sending(asked); err != nil {
		return fail(out, err)
	}
	settings := produce.Settings{
		Into: outputDir(built), Replace: *own.overwrite, Manifest: *own.manifest,
		Overrides: applied,
	}

	if *own.dryRun {
		return sayWhatWouldBeWritten(out, built, prepared, settings, flags)
	}
	return writeDataset(out, built, prepared, settings, flags)
}

// writeDataset runs what was planned and says what came of it.
func writeDataset(out *streams, built recipe.Recipe, prepared produce.Prepared, settings produce.Settings,
	flags crossCutting) int {

	// The watch starts here rather than at the top of the run, because up to
	// this line nothing has been written and there is nothing to take back.
	watcher := watchSignals()
	defer watcher.release()
	written, err := prepared.Write(settings, watcher, time.Now())
	if err != nil {
		return fail(out, err)
	}
	writePlan(out, prepared.Plan(), built.Unchecked, settings.Overrides, flags, false)
	// What the damage did goes after the counts of what was produced, because
	// it is a statement about the same files and reads as one continuous answer.
	for _, line := range damageTold(built, written, settings) {
		out.note(line)
	}
	if written.Damaged {
		sayNothingDamaged(out, written.Counts, raiseRecipeRows)
	}
	sayWhatIsSent(out, prepared.Sent(), prepared.Sent().NotSent(built), written.Damaged)
	sayHowToSend(out, prepared.Sent(), wrote{dir: settings.Into, all: written.Requests, originals: written.Originals,
		damaged: written.Damaged})
	return finish(out, codeOK)
}

// sayWhatWouldBeWritten is the dry run: the plan, the damage it orders and the
// files a run would write, with nothing written.
func sayWhatWouldBeWritten(out *streams, built recipe.Recipe, prepared produce.Prepared,
	settings produce.Settings, flags crossCutting) int {
	// Named before anything is said, so that a writer refusing the plan
	// ends the dry run the way it would end the run, with nothing above.
	names, err := prepared.Files(settings)
	if err != nil {
		return fail(out, err)
	}
	described, err := catalogyaml.Load()
	if err != nil {
		return fail(out, err)
	}
	planned, err := prepared.Damage(described)
	if err != nil {
		return fail(out, err)
	}
	writePlan(out, prepared.Plan(), built.Unchecked, settings.Overrides, flags, true)
	if built.Policy.Asks() {
		sayPlannedDamage(out, planned, built.Policy, built.Seed, raiseRecipeRows)
	}
	for _, line := range unusedForm(built, settings) {
		out.note(line)
	}
	sayWhatIsSent(out, prepared.Sent(), prepared.Sent().NotSent(built), built.Policy.Asks())
	// The files last, as the dry run of corrupt says them, with what is
	// already there under them (B-444).
	out.note(noteDryRunWrites + fault.Listed(names) + " in " + settings.Into)
	sayWhatIsInTheWay(out, settings.Into, names, settings.Replace)
	return finish(out, codeOK)
}

// outputDir is where a run of this recipe writes, which is the working
// directory when nothing says otherwise.
func outputDir(built recipe.Recipe) string {
	if built.Output.Dir == "" {
		return "."
	}
	return built.Output.Dir
}

// damageTold is what the log says about the damage a finished run did, in the
// order a person reads it: what was ordered and done, which manifest will not
// be read back, and an extra form that had nothing to export.
//
// The facts come from the run and only the words are made here, because the
// window says the same facts in its own language (DEC-252).
func damageTold(built recipe.Recipe, written produce.Written, settings produce.Settings) []string {
	var told []string
	if written.Damaged {
		told = summaryOf(written.Counts, settings.Manifest)
	}
	for _, big := range written.Oversized {
		told = append(told, tooLargeSentence(big.Name, big.Bytes))
	}
	return append(told, unusedForm(built, settings)...)
}

// unusedForm says that an extra form of the manifest was asked for by a run
// that writes no manifest.
//
// 🔴 The flag used to be ignored in silence: the run ended with nought, wrote no
// manifest and said nothing about the flag (B-301). It is a correct setting
// with nothing to act on, so it is said rather than refused, and the sentence
// names what would give it something to act on.
func unusedForm(built recipe.Recipe, settings produce.Settings) []string {
	if !settings.FormUnused(built) {
		return nil
	}
	return []string{fmt.Sprintf(noteFormUnused, settings.Manifest)}
}

// recipeAt reads a recipe and refuses one that cannot be used.
//
// A recipe with problems is a configuration failure here rather than a report,
// because this verb was asked to produce data and cannot. The problems are
// still listed, so that the answer is the same one validate would have given.
func recipeAt(out *streams, path string) (recipe.Recipe, int, bool) {
	data, err := readRecipe(path)
	if err != nil {
		if errors.Is(err, errIsDirectory) {
			out.report(problem{
				what:    problemRecipeIsDirectory + path,
				why:     problemRecipeIsDirectoryWhy,
				allowed: problemRecipeIsDirectoryAllowed,
				instead: problemRecipeIsDirectoryDo,
			})
			return recipe.Recipe{}, int(codeIO), false
		}
		return recipe.Recipe{}, fail(out, fault.Wrap(fault.IO, err, "cannot read "+path)), false
	}

	// Read by the generators of this build as well, so a setting they refuse
	// stops the run before the first row, as validate would refuse it.
	decoded := recipeyaml.Decode(data).ReadBy(values.New("", ""))
	if !decoded.Valid() {
		for _, found := range decoded.Problems {
			what := found.What
			if found.Where != "" {
				what = found.Where + ": " + what
			}
			out.report(problem{what: what, allowed: found.Allowed, instead: found.Hint})
		}
		return recipe.Recipe{}, fail(out, fault.New(fault.Config,
			counted(len(decoded.Problems), "problem")+" in "+path)), false
	}
	return decoded.Recipe, 0, true
}

// settingFormat and settingDialect are the names the record of the run gives
// the output format and the database it is written for, in one place because
// the refusal for an unwritable form reads them to say whether the recipe or
// the command line asked.
const (
	settingFormat  = "output.format"
	settingDialect = "output.dialect"
)

// overrides applies the flags that carry a value and records what they moved.
//
// The record goes to the run, which writes it into the note beside the data,
// because two runs of one recipe giving different data with nothing saying why
// is the surprise that note exists to remove.
func overrides(built *recipe.Recipe, own *generateFlags) []produce.Override {
	var applied []produce.Override
	if own.given["seed"] {
		// The side of the recipe is what it wrote, not the default it carries
		// when it wrote nothing, or the record would say a flag replaced a
		// seed nobody gave.
		fromRecipe := built.Seed
		if !built.SeedGiven {
			fromRecipe = ""
		}
		applied = append(applied, moved("seed", fromRecipe, *own.seed))
		// An empty one is read as it is in a recipe. A run with damage could not
		// write its manifest without a seed, and found that out after the data.
		built.Seed = cmp.Or(*own.seed, recipe.DefaultSeed)
	}
	if own.given["out"] {
		// Through the run rather than here, because the window moves the same
		// setting with its own field and the note has to say it the same way.
		applied = append(applied, produce.MoveDir(built, *own.out))
	}
	if own.given["format"] {
		applied = append(applied, moved(settingFormat, built.Output.Format, *own.format))
		built.Output.Format = *own.format
	}
	if own.given["dialect"] {
		applied = append(applied, moved(settingDialect, built.Output.Dialect, *own.dialect))
		built.Output.Dialect = *own.dialect
	}
	return applied
}

// moved is one override, named field by field so that the calls above read as
// the setting and its two sides.
func moved(setting, fromRecipe, fromFlag string) produce.Override {
	return produce.Override{Setting: setting, FromRecipe: fromRecipe, FromFlag: fromFlag}
}

// usableFormat refuses a form this build cannot write, before anything is
// planned, and names whoever asked for it.
//
// # Why this is here and not only where the writer is made
//
// 🔴 The reader of recipes refuses an unknown format, so the refusal beside the
// writer was reached only through the flag, which arrives after the reader has
// finished. Two things followed from that and both were measured on 2026-08-26.
// A dry run returns before the writer is ever made, so generate --dry-run
// --format parquet printed how many rows it would write and ended with nought,
// while the same command without --dry-run ended with three. And the refusal
// said the recipe had asked for a word that came from the command line, which
// sends somebody to edit a file that is correct.
//
// The questions the writer of the form asks of a recipe are asked here as well,
// for the same reason: a dry run never makes the writer (format.Fits).
func usableFormat(built recipe.Recipe, applied []produce.Override) error {
	asked := map[string]string{settingFormat: "the recipe asks for ", settingDialect: "the recipe asks for "}
	for _, moved := range applied {
		asked[moved.Setting] = "the command line asks for "
	}
	switch built.Output.Format {
	case "", formatCSV, formatJSON, formatJSONL:
	case formatSQL:
		if built.Output.Dialect == "" {
			return fault.New(fault.Config, "the "+formatSQL+" form writes statements for one "+
				"database, and neither the recipe nor the command line says which").
				DoInstead("add --dialect with one of " + strings.Join(dataset.Dialects(), ", ") +
					", or a dialect: line under output in the recipe")
		}
		if !dataset.UsableDialect(built.Output.Dialect) {
			return fault.New(fault.Config, "this build writes "+formatSQL+" for "+
				strings.Join(dataset.Dialects(), ", ")+", and "+asked[settingDialect]+
				built.Output.Dialect)
		}
	default:
		return fault.New(fault.Config, "this build writes "+strings.Join(dataset.Forms(), ", ")+
			", and "+asked[settingFormat]+built.Output.Format)
	}
	return format.Fits(built, values.New(built.Locale, built.Seed))
}

// impliedLine says which columns a field follows without a rule saying so.
//
// A detail rather than a warning, because nothing is wrong: the run keeps the
// agreement a person expects. It is said at all because a reader comparing the
// data with the recipe would otherwise find an agreement the recipe does not
// mention, and the same line in validate and in generate keeps the two from
// describing one run in two ways.
func impliedLine(kept generate.Implied) string {
	return kept.Entity + ": " + kept.Rule.Field + " follows " + fault.Listed(kept.Rule.With) +
		", though no rule says so"
}

// counted writes a number with its word, and the word agrees with the number.
//
// A line reading one columns is a small thing that tells a reader nobody looked
// at the output, and this text is the first thing anybody sees of the tool.
func counted(number int, word string) string {
	if number == 1 {
		return "1 " + word
	}
	return strconv.Itoa(number) + " " + word + "s"
}

// writePlan says what was produced, or what would be.
//
// The counts go on the log channel and not on the data channel, because they
// describe the dataset rather than being part of it. A pipeline that wants them
// as a document asks with the machine readable flag.
//
// trial says the run wrote nothing, and it changes the last word of the summary
// rather than the counts. A trial run saying rows written is a sentence that
// sends somebody looking for files nobody wrote.
func writePlan(out *streams, plan generate.Plan, unchecked []recipe.Unchecked,
	applied []produce.Override, flags crossCutting, trial bool) {
	if *flags.json {
		writeJSONPlan(out, plan, unchecked, applied)
		return
	}
	for _, skipped := range plan.Notes {
		out.warn(skipped.Where + ": " + skipped.What)
	}
	// What the reader carried without reading, in the words validate uses,
	// since 2026-10-26. A run used to say nothing about a setting validate
	// warned it would ignore, and then ignore it.
	writeUnchecked(out, unchecked)
	for _, moved := range applied {
		out.detail(overrideLine(moved))
	}
	for _, planned := range plan.Entities {
		out.detail(planned.Entity + ": " + counted(planned.Rows, "row") + ", " +
			counted(len(planned.Columns), "column"))
	}
	for _, kept := range plan.Implied {
		out.detail(impliedLine(kept))
	}
	ending := summaryWritten
	if trial {
		ending = summaryPlanned
	}
	out.note(counted(len(plan.Entities), "table") + ", " +
		counted(plan.TotalRows(), "row") + ending)
}

// overrideLine says what one flag moved, as a whole sentence on either side.
//
// A recipe may leave a setting out, and a flag may be given with nothing after
// the equals sign. Until 2026-10-14 both ended the line on a dangling "as ",
// which reads as a log that was cut off (B-317). The record in the note keeps
// the empty value as it is, because a program reading it wants the value and
// not a sentence.
func overrideLine(moved produce.Override) string {
	given := moved.FromFlag
	if given == "" {
		given = "an empty value"
	}
	line := moved.Setting + " came from the command line as " + given
	if moved.FromRecipe == "" {
		return line + ", and the recipe does not set it"
	}
	return line + " rather than from the recipe as " + moved.FromRecipe
}

// jsonPlan is the plan as a document, which is the part of the note beside the
// data that a pipeline wants before a run rather than after it. It is built
// from the same pieces as the note, so the two cannot describe one plan in two
// shapes.
type jsonPlan struct {
	Seed      string              `json:"seed"`
	Locale    string              `json:"locale"`
	Tables    []produce.NoteTable `json:"tables"`
	NotDone   []produce.NoteEntry `json:"not_done"`
	Overrides []produce.Override  `json:"overrides"`
}

func writeJSONPlan(out *streams, plan generate.Plan, unchecked []recipe.Unchecked,
	applied []produce.Override) {
	document := jsonPlan{
		Seed: plan.Seed, Locale: plan.Locale,
		Tables:    produce.Tables(plan),
		NotDone:   produce.NotDone(plan, unchecked),
		Overrides: produce.Overridden(applied),
	}

	encoded, err := json.Marshal(document)
	if err != nil {
		out.dataErr = err
		return
	}
	out.emit(string(encoded))
}
