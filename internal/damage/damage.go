// Package damage assembles the pieces that break records on their way to a
// file, so that both modes which do it and both surfaces which offer them are
// looking at one assembly.
//
// # Why this is not in either surface
//
// Until this package existed, the whole assembly lived in the command line
// adapter. That was correct while the command line was the only thing calling
// it, and it stopped being correct the moment a screen had to do the same work.
// The layer test forbids the window to import the command line, for the good
// reason that two surfaces running each other is how one of them becomes the
// product and the other a copy of it.
//
// The choice was therefore between a second assembly in the window and one
// assembly neither surface owns. A second one would drift, and the drift would
// be silent: both would keep passing their own tests while ordering damage
// differently, which is the trap docs/12 names as the most expensive product
// mistake available here.
//
// # What is here and what is deliberately not
//
// Here: which files a run writes, how the manifest and its export are opened
// as peers, how the engine and the selector are wired to the writer, and what
// a finished run counted.
//
// Not here: a single sentence meant for a person. What a run did comes out of
// this package as numbers, and each surface says it in its own words, because
// the command line speaks English always while the window speaks whatever it
// was translated into. A shared sentence would force one of those two to be
// wrong.
package damage

import (
	"os"
	"path/filepath"

	"github.com/donislawdev/qadatagenerator/internal/adapter/corrupted"
	"github.com/donislawdev/qadatagenerator/internal/adapter/manifestexport"
	"github.com/donislawdev/qadatagenerator/internal/adapter/manifestjson"
	"github.com/donislawdev/qadatagenerator/internal/adapter/mutators"
	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/app/corrupt"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/version"
)

// Providers is where a numbering scheme is looked up, declared here so that
// neither surface has to know which registry answers.
type Providers interface {
	ProviderNamed(name string) (provider.Provider, bool)
}

// Job is what decides the damage of a run: the data, the policy and what the run
// is able to do. A plan and the run itself are worked out from the same one.
type Job struct {
	// Described is the catalog of damage this build carries.
	Described catalog.Catalog
	// Schema is what the run knows about the shape of the data, whether that
	// came from a recipe or from looking at somebody else's file.
	Schema recipe.SchemaView
	// Tables are the tables of the data with the rows each one has, in the order
	// the run makes them.
	Tables []dataset.Table
	// Policy is what damage was ordered.
	Policy recipe.Policy
	// Seed is what makes the choice of damage repeatable.
	Seed string
	// Can is what this run is able to do, gathered from every supplier.
	Can capability.Set
	// Reach is what the writers can do table by table, by the name of the table,
	// or nil when every table is written the same way (corrupt.Reach).
	Reach map[string]corrupt.Reach
	// Schemes is the registry the damage of a numbered column goes through.
	Schemes Providers
}

// Ask is everything a damaging run needs before it starts.
//
// It is one value rather than ten parameters because both modes hand over the
// same set and a function taking them one by one would be over the limit this
// project puts on how many things one function may be given.
type Ask struct {
	Job
	// Files is the set the run writes into, so that a run which stops leaves
	// nothing behind rather than a manifest describing records nobody has.
	Files *store.Set
	// Next is the writer the records reach once the damage is done to them.
	Next generate.Writer
	// Form is the extra shape the manifest is exported in, empty for none.
	Form string
	// Requests is told of every entry as well, in a run that writes requests, and
	// is nil in every other.
	Requests corrupted.Entries
	// Originals asks for every damaged record to carry what it was before.
	Originals bool
}

// choices builds the engine of a job and the selector over it.
func (j Job) choices() (corrupt.Engine, *corrupt.Selector, error) {
	// What the damage carries with it is added here, once, rather than by each
	// mode that builds a job (mutators.Brings).
	can := j.Can.With(mutators.Brings()...)
	engine := corrupt.New(j.Described, mutatorRegistry{}, schemeRegistry{j.Schemes}, can, seed.New(j.Seed)).
		Within(j.Reach)
	selector, err := corrupt.NewSelector(j.Policy, j.Schema, engine, j.Tables)
	return engine, selector, err
}

// widestRows is the most rows any one table has. It sizes the row column of an
// export and nothing else: the manifest numbers rows within each table, so the
// widest of them is the widest number that can appear.
func (j Job) widestRows() int {
	widest := 1
	for _, table := range j.Tables {
		widest = max(widest, table.Rows)
	}
	return widest
}

// Counts is what a finished run did, as numbers rather than as prose.
//
// # Why every category and not only the applied ones
//
// A count of what was applied is true and leaves a false impression of the
// scope. A run that carried out four of sixteen kinds of damage looks, from the
// applied count alone, like a run that did all of it. Whoever displays this is
// expected to say all of it.
type Counts struct {
	// Requested is how many defects the run ordered in the rows.
	Requested int
	// Applied is how many of them reached the data.
	Applied int
	// ByKind says why the rest did not, one line per reason.
	ByKind []string
	// Kinds is how many kinds of damage the policy asked for, and Skipped the
	// ones nothing in this data could carry, each with its reason.
	Kinds   int
	Skipped []manifest.Skipped
}

// Missing is how many ordered defects never reached the data.
func (c Counts) Missing() int { return c.Requested - c.Applied }

// NoneCanHappen reports whether the policy asked for damage and none of it could
// be carried out on this data, which is a run that damages nothing whatever the
// share and the seed.
func (c Counts) NoneCanHappen() bool { return c.Kinds > 0 && len(c.Skipped) == c.Kinds }

// Planned is what a policy would do to one dataset, without doing any of it.
//
// It states what is certain rather than estimating. Which kinds of damage the
// data can carry follows from the data and the build, and which rows a share
// chooses is a draw from the seed that comes out the same for the run
// (DEC-345).
//
// # Why this is worked out here rather than in each mode
//
// It was worked out twice: once by the mode that damages somebody else's file
// and once by the command line for a recipe, by two different walks over the
// catalog. The day a third caller arrived, the recipe screen, the choice was a
// third walk or one answer, and three walks over one question is how a surface
// comes to say "3 of 9" beside another saying "4 of 9" about the same policy.
type Planned struct {
	// Ordered is how many kinds of damage the named layers describe.
	Ordered int
	// Possible is how many of those this data can carry in this build.
	Possible int
	// ByLayer is the same two numbers for each named layer, in the order the
	// layers were named. The sums above are the sums of these.
	//
	// Two sums say that something is missing and not what. A person who ordered
	// L2 and L3 and reads "6 of 16" cannot tell which of the two their data has
	// little for, and that is the question rule 9 of the project exists to
	// answer (DEC-245).
	ByLayer []LayerPlan
	// Skipped is the kinds the data cannot carry, each with its reason, as the
	// manifest of a real run names them.
	Skipped []manifest.Skipped
	// Expected is how many rows the run chooses and how many defects it orders.
	Expected corrupt.Expected
}

// NoneCanHappen is the question Counts answers after a run, asked before one.
func (p Planned) NoneCanHappen() bool { return p.Ordered > 0 && p.Possible == 0 }

// LayerPlan is what a run would do in one named layer.
type LayerPlan struct {
	// Layer is the code the policy named, as --layers takes it.
	Layer string
	// Ordered is how many kinds of damage the catalog describes in it, and
	// Possible how many of those this data can carry.
	Ordered  int
	Possible int
}

// PlanOf says what a job would do and writes nothing.
func PlanOf(job Job) (Planned, error) {
	_, selector, err := job.choices()
	if err != nil {
		return Planned{}, err
	}
	planned := Planned{Skipped: selector.Skipped(), Expected: selector.Expected()}
	skipped := map[catalog.Layer]int{}
	for _, each := range planned.Skipped {
		skipped[each.Layer]++
	}
	for _, name := range corrupt.LayersOf(job.Policy) {
		layer := catalog.Layer(name)
		described := len(job.Described.InLayer(layer))
		possible := described - skipped[layer]
		planned.Ordered += described
		planned.Possible += possible
		planned.ByLayer = append(planned.ByLayer,
			LayerPlan{Layer: name, Ordered: described, Possible: possible})
	}
	return planned, nil
}

// WhySkipped says why kinds of damage were skipped, one line per reason with how
// many it holds for.
func WhySkipped(skipped []manifest.Skipped) []string {
	counts := map[manifest.FailureKind]int{}
	for _, each := range skipped {
		counts[each.FailureKind]++
	}
	return corrupted.Because(counts)
}

// ReadBackLimit is how large a manifest this build reads back, which is the
// number every surface has to state when it says a run wrote one too large.
//
// It is repeated here rather than reached for through the reader, so that a
// surface saying it does not have to know which adapter holds it.
const ReadBackLimit = manifestjson.MaxSize

// Oversize is one file a run wrote that is past what this build reads back.
type Oversize struct {
	// Name is the file, as the run reported it.
	Name string
	// Bytes is how large it turned out to be. It is the measured size rather
	// than an estimate, because the file exists by the time this is worked out.
	Bytes int64
}

// Oversized names the files a run wrote that this build will not read back.
//
// # Why this is worked out here and not on either surface
//
// It was worked out on the command line, which meant the window did not say it
// at all: a person damaging a wide file in the window got a manifest, no
// warning, and a refusal from the Manifest browser later with nothing
// connecting the two. The size is the same fact on both surfaces and in both
// modes, so it belongs where all of them already look.
//
// 🔴 Only the documents a run writes AS its manifest are measured, and the
// list of them is worked out here from the form rather than handed in. A
// damaged file or a dataset is the thing somebody asked for and nothing reads
// it back, so its size is not this warning's business however large it gets,
// and the object form of a dataset ends in .json exactly like a manifest does.
// A caller passing every file it wrote would have been warned about its data.
//
// A file that cannot be measured is left out rather than guessed at. A run that
// has just succeeded must not fail on the way out over a warning about itself.
func Oversized(dir, form string) []Oversize {
	var found []Oversize
	for _, name := range Files(form) {
		if filepath.Ext(name) != ".json" {
			continue
		}
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil || info.Size() <= ReadBackLimit {
			continue
		}
		found = append(found, Oversize{Name: name, Bytes: info.Size()})
	}
	return found
}

// Run is one damaging run in progress: what it writes through, what it records
// and what it has counted so far.
type Run struct {
	writer  *corrupted.Writer
	entries *manifestjson.Writer
	// kinds is how many kinds of damage the policy asked for, and skipped the
	// ones nothing in the data can carry.
	kinds   int
	skipped []manifest.Skipped
	// exported is the extra form the manifest was asked for, or nothing.
	//
	// It is held so that it can be closed. The canonical manifest and an export
	// are peers while entries arrive, and they stay peers at the end: each one
	// has a last line of its own, and an export left unclosed would be a file
	// that stops mid table without saying so.
	exported manifestexport.Export
}

// Files names the manifest files one run writes.
//
// 🔴 One function rather than a phrase repeated at each surface, because a run
// says what it wrote in several places and a second form added to only some of
// them would leave the rest quietly announcing the wrong set of files.
func Files(form string) []string {
	if name := manifestexport.FileFor(form); name != "" {
		return []string{manifestjson.Name, name}
	}
	return []string{manifestjson.Name}
}

// Start wires the engine, the selector and the manifest to the writer.
//
// # Why the manifest joins the same set of files
//
// It goes through the same store as the data, so the rename that gives every
// file its real name covers it too. A run stopped part way therefore leaves
// neither a dataset nor a manifest, rather than a manifest describing records
// nobody will find.
func Start(ask Ask) (*Run, error) {
	engine, selector, err := ask.choices()
	if err != nil {
		return nil, err
	}
	sinks, err := openManifest(ask)
	if err != nil {
		return nil, err
	}
	if ask.Requests != nil {
		sinks.all = append(sinks.all, ask.Requests)
	}
	writer := corrupted.New(ask.Next, engine, selector, sinks.all, ask.Schema)
	if ask.Originals {
		writer.KeepingOriginals()
	}
	run := &Run{
		writer:  writer,
		entries: sinks.canonical, exported: sinks.exported, skipped: selector.Skipped(),
	}
	for _, layer := range corrupt.LayersOf(ask.Policy) {
		run.kinds += len(ask.Described.InLayer(catalog.Layer(layer)))
	}
	return run, nil
}

// sinks are the documents an arriving entry is written to.
//
// The canonical manifest is held by name as well as in the list, so that
// finishing it does not depend on remembering which position it took.
type sinks struct {
	all       corrupted.Tee
	canonical *manifestjson.Writer
	exported  manifestexport.Export
}

// openManifest opens the canonical manifest and, when one was asked for, the
// export beside it.
//
// The export is a peer of the canonical manifest rather than a rendering of it
// afterwards, so it is opened here and fed the same entries at the same moment.
// Nothing reads what the run just wrote.
func openManifest(ask Ask) (sinks, error) {
	file, err := ask.Files.Create(manifestjson.Name)
	if err != nil {
		return sinks{}, err
	}
	canonical := manifestjson.New(file, version.Manifest)
	opened := sinks{all: corrupted.Tee{canonical}, canonical: canonical}
	name := manifestexport.FileFor(ask.Form)
	if name == "" {
		return opened, nil
	}
	second, err := ask.Files.Create(name)
	if err != nil {
		return sinks{}, err
	}
	opened.exported = manifestexport.New(ask.Form, second, ask.Described, ask.widestRows())
	opened.all = append(opened.all, opened.exported)
	return opened, nil
}

// Writer is what the records are handed to.
func (r *Run) Writer() *corrupted.Writer { return r.writer }

// Counts is what this run has done so far.
func (r *Run) Counts() Counts {
	return Counts{
		Requested: r.writer.Requested(), Applied: r.writer.Applied(),
		ByKind: r.writer.ByKind(), Kinds: r.kinds, Skipped: r.skipped,
	}
}

// RowsMutated is how many records carry damage, asked separately because the
// envelope of the manifest needs it before the counts are shown to anybody.
func (r *Run) RowsMutated() int { return r.writer.RowsMutated() }

// Finish closes the document with its envelope, and the export after it.
//
// The counts come from what the run actually did rather than from what it meant
// to do, and the envelope is held against the model before anything is written:
// a manifest the domain would refuse must not reach a disk, because whoever
// reads it will read it as a promise.
func (r *Run) Finish(envelope manifest.Run) error {
	// Filled in here rather than by each mode, because what was skipped is the
	// run's own knowledge and a mode that forgot it would leave it unsaid.
	envelope.Skipped = r.skipped
	if problems := envelope.Problems(); len(problems) > 0 {
		return fault.New(fault.Runtime, "the manifest envelope is not usable: "+problems[0])
	}
	if err := r.entries.Finish(envelope, r.writer.Requested(), r.writer.Applied()); err != nil {
		return err
	}
	// The canonical manifest first, so that a failure to close the export is
	// reported after the document everything else is compared against. Either
	// failure ends the run, and a run that ends leaves nothing behind, so
	// neither file is ever shipped half written.
	return r.closeExport()
}

// closeExport tells the export what the run skipped and writes its last line, if
// there is an export.
func (r *Run) closeExport() error {
	if r.exported == nil {
		return nil
	}
	for _, skipped := range r.skipped {
		if err := r.exported.Skip(skipped); err != nil {
			return err
		}
	}
	return r.exported.Finish()
}

// mutatorRegistry adapts the package of implementations to the port the engine
// takes. The two differ by nothing but a package boundary, and converting here
// keeps the use case from importing an adapter.
type mutatorRegistry struct{}

func (mutatorRegistry) Lookup(id catalog.ID) (mutator.Mutator, bool) {
	return mutators.Lookup(id)
}

// schemeRegistry adapts the registry of generators to the port the engine takes
// for numbering schemes.
//
// It is the same registry the values come from, which is the point: a column
// filled by the national identifier generator is damaged by the national
// identifier provider, and there is no second list where the two could
// disagree.
type schemeRegistry struct{ source Providers }

func (r schemeRegistry) Of(scheme string) (provider.Provider, bool) {
	return r.source.ProviderNamed(scheme)
}
