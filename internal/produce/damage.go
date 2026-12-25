package produce

import (
	"time"

	"github.com/donislawdev/qadatagenerator/internal/adapter/catalogyaml"
	"github.com/donislawdev/qadatagenerator/internal/adapter/format"
	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/app/corrupt"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/damage"
	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/version"
)

// The policy of a recipe, carried out on the way to the disk.
//
// # Why this is here and not in the command line any more
//
// It lived in the command line for as long as the command line was the only
// thing that wrote a recipe's dataset (B-181), and that was recorded as a
// choice with a condition for coming back to it: the first screen that writes
// one. The recipe screen was that screen, and for three weeks it wrote the
// same recipe clean while the command line wrote it damaged beside a manifest,
// with not a word on either side (B-300, DEC-252). The window cannot import the
// command line, so the assembly moved to where both already look.

// withRequests has every record written as a request beside the data, when that
// was asked for, and answers with the writer that does it.
//
// It stands under the damage, so a request carries the record the way the file
// does.
func (p Prepared) withRequests(data generate.Writer, files *store.Set,
	stop generate.Halt) (generate.Writer, *requests.Writer, error) {
	if !p.sends.Asked() {
		return data, nil, nil
	}
	sender, err := requests.New(requests.Job{Recipe: p.rec, Values: p.source, Settings: p.sends,
		Title: p.rec.Name, Files: files, Stop: stop})
	if err != nil {
		return nil, nil, err
	}
	return sender.Beside(data), sender, nil
}

// withDamage wraps a writer so that the policy of a recipe is carried out on
// the way to disk, and starts the manifest beside the data.
//
// # Why the manifest joins the same set of files
//
// It goes through the same store as the data, so the rename that gives every
// file its real name covers it too. A run stopped part way therefore leaves
// neither a dataset nor a manifest, rather than a manifest describing records
// nobody will find.
func (p Prepared) withDamage(ask damage.Ask, sender *requests.Writer) (generate.Writer, *damage.Run, error) {
	if !p.rec.Policy.Asks() {
		return ask.Next, nil, nil
	}
	described, err := catalogyaml.Load()
	if err != nil {
		return nil, nil, err
	}
	ask.Job = p.job(described)
	if sender != nil {
		ask.Requests, ask.Originals = sender, p.sends.Originals
	}
	run, err := damage.Start(ask)
	if err != nil {
		return nil, nil, err
	}
	return run.Writer(), run, nil
}

// Damage says what the policy of the recipe would do to the data this plan
// makes, and does none of it. A recipe that orders no damage plans none.
func (p Prepared) Damage(described catalog.Catalog) (damage.Planned, error) {
	if !p.rec.Policy.Asks() {
		return damage.Planned{}, nil
	}
	return damage.PlanOf(p.job(described))
}

// job is the damage the policy of the recipe orders in the tables of the plan.
func (p Prepared) job(described catalog.Catalog) damage.Job {
	schema := values.SchemaOf(p.rec, p.source)
	return damage.Job{
		Described: described, Schema: schema, Tables: p.plan.Entities,
		Policy: p.rec.Policy, Seed: p.rec.Seed, Can: p.canDo(schema),
		Reach: p.reach(), Schemes: p.source,
	}
}

// reach is what the writers can do with each table of the plan.
func (p Prepared) reach() map[string]corrupt.Reach {
	reach := make(map[string]corrupt.Reach, len(p.plan.Entities))
	for _, table := range p.plan.Entities {
		reach[table.Entity] = corrupt.Reach{
			File:     capability.NewSet(format.CapabilitiesIn(p.rec.Output, table)...),
			Requests: capability.NewSet(p.sends.Capabilities(p.rec, table.Entity)...),
		}
	}
	return reach
}

// canDo gathers what this run is able to do, from every supplier taking part.
//
// # Why five suppliers rather than one
//
// DEC-89 corrected the belief that a provider declares what a mutator needs.
// Most of the capabilities come from somewhere else: the writer owns the bytes
// and the file shape, the schema owns what the data declares about itself, the
// word lists own the kind of text they hold, and the engine owns what it can do
// with no help. Reading them off a provider would leave ten mutators of L0 and
// L1 permanently unapplied for a reason nobody chose.
func (p Prepared) canDo(schema recipe.SchemaView) capability.Set {
	names := format.CapabilitiesOf(p.rec.Output.Format)
	for _, entity := range p.rec.Entities {
		names = append(names, p.sends.Capabilities(p.rec, entity.Name)...)
	}
	names = append(names, recipe.CapabilitiesOf(schema)...)
	names = append(names, values.CapabilitiesOf(p.rec, p.source)...)
	// What the damage carries with it, the engine's and the corpus's share, is
	// added by the damage package for every mode at once.
	return capability.NewSet(names...)
}

// closeManifest writes the envelope of a manifest produced beside generated
// data.
//
// The counts come from what the run actually did rather than from what it meant
// to do. Holding the envelope against the model happens where it is written,
// which is the one place both modes pass through.
func closeManifest(run *damage.Run, rec recipe.Recipe, plan generate.Plan,
	at time.Time) error {
	envelope := manifest.Run{
		GeneratedAt:    at.UTC().Format(time.RFC3339),
		Seed:           rec.Seed,
		Locale:         rec.Locale,
		CatalogVersion: version.Catalog,
		Recipe:         rec.Name,
		Tag:            rec.Tag,
		RowsTotal:      plan.TotalRows(),
		RowsMutated:    run.RowsMutated(),
		Entities:       entitiesOf(plan),
	}
	return run.Finish(envelope)
}

// entitiesOf lists the tables of a plan for the manifest, in the order the run
// made them, which is parents before children and the same for one recipe.
func entitiesOf(plan generate.Plan) []manifest.Entity {
	entities := make([]manifest.Entity, 0, len(plan.Entities))
	for _, planned := range plan.Entities {
		entities = append(entities, manifest.Entity{Name: planned.Entity, Rows: planned.Rows})
	}
	return entities
}
