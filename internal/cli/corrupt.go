package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/app/corrupt"
	"github.com/donislawdev/qadatagenerator/internal/damage"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// summaryOf is what a person is told about the damage, on the log channel.
//
// # Why every category is named rather than only the worst
//
// A sentence listing what was applied and nothing else is true and leaves a
// false impression of the scope. A run where fifty nine of sixty ordered
// defects were not applied looks, from a count of applied ones alone, like a
// run that did almost nothing wrong.
//
// The counts arrive as numbers and the sentences are made here, because this
// channel is English always while the other surface is translated. One shared
// sentence would have to be wrong on one of them.
func summaryOf(counts damage.Counts, form string) []string {
	lines := []string{fmt.Sprintf("%s ordered, %d applied, manifest in %s",
		counted(counts.Requested, "defect"), counts.Applied,
		fault.Listed(damage.Files(form)))}
	if missing := counts.Missing(); missing > 0 {
		lines = append(lines, fmt.Sprintf(
			"%s could not be applied, and the manifest carries the reason for each one",
			counted(missing, "defect")))
		lines = append(lines, counts.ByKind...)
	}
	if skipped := len(counts.Skipped); skipped > 0 {
		lines = append(lines, fmt.Sprintf(noteSkipped, skipped, kindsOfDamage(counts.Kinds)))
		// 🔴 The breakdown, because the bare count reads like a shortfall and
		// most of it usually is not one. Damage this build describes and does
		// not do yet is nothing to act on, while damage the data has no column
		// for is a file or a recipe somebody can change. Those two look
		// identical in a single number.
		lines = append(lines, damage.WhySkipped(counts.Skipped)...)
	}
	return lines
}

// sayPlannedDamage says what a policy will do, without doing any of it.
//
// # Why a dry run has to answer this at all
//
// A dry run is the first phase without the second, so it has to say everything
// the run would do rather than everything it would write. A policy that went
// unmentioned would let somebody check their recipe, see a clean answer and
// learn only afterwards that most of the damage they asked for cannot happen.
//
// It reports what is certain rather than estimating. How many rows a share
// comes to is a draw from the seed, and the draws made here are the ones the
// run makes, so the rows and the defects it states are the run's own (DEC-345).
// How many of those defects reach the data is not stated, because only running
// the damage can say. Both verbs that damage come here, so one policy is told
// the same way by either (DEC-252). raise names where the share is set.
func sayPlannedDamage(out *streams, planned damage.Planned, policy recipe.Policy, seed, raise string) {
	share := policy.Rows
	if share == "" {
		share = corrupt.DefaultShare()
	}
	expected := planned.Expected
	out.note(fmt.Sprintf(noteDryRunChosen, seed, share, strconv.Itoa(expected.Chosen),
		counted(expected.Rows, "row"), counted(expected.Defects, "defect")))
	layers := strings.Join(corrupt.LayersOf(policy), ", ")
	switch {
	case expected.Rows == 0:
		out.warn(warnNoRows)
	case planned.NoneCanHappen():
		out.warn(fmt.Sprintf(warnNoneCanHappenHere, kindsOfDamage(planned.Ordered), layers))
	case expected.Chosen == 0:
		out.warn(fmt.Sprintf(warnNoneChosen, raise))
	}
	out.note(fmt.Sprintf(noteDryRunPolicy, kindsOfDamage(planned.Ordered), layers, planned.Possible))
	// One line per layer, because the sums above say that something is missing
	// and not where (DEC-245).
	for _, layer := range planned.ByLayer {
		out.note(fmt.Sprintf(noteDryRunLayer, layer.Layer, counted(layer.Ordered, "kind"), layer.Possible))
	}
	if skipped := len(planned.Skipped); skipped > 0 {
		out.note(fmt.Sprintf(noteDryRunSkipped, kindsOfDamage(skipped)))
		for _, line := range damage.WhySkipped(planned.Skipped) {
			out.note(line)
		}
	}
}

// sayNothingDamaged warns when a finished run ordered nothing at all, which is
// a run that ended with success and left the data as it was. raise names where
// the share is set for this verb.
func sayNothingDamaged(out *streams, counts damage.Counts, raise string) {
	switch {
	case counts.Requested > 0:
	case counts.NoneCanHappen():
		out.warn(warnNoneCouldHappen)
	default:
		out.warn(fmt.Sprintf(warnNothingDamaged, raise))
	}
}

// kindsOfDamage counts damage in words.
//
// Written out rather than handed to the general pluraliser, which appends to
// the end of what it is given and would say "kind of damages". The same four
// lines exist in the use case behind validate, and they are four lines rather
// than a shared helper because this text is read by a person deciding whether
// their policy does what they asked, and prose that stumbles there costs more
// than the duplication.
func kindsOfDamage(count int) string {
	if count == 1 {
		return "one kind of damage"
	}
	return strconv.Itoa(count) + " kinds of damage"
}

// tooLargeSentence is how this surface says that one file will not be read
// back.
//
// # Why the size is measured after the file is in place rather than estimated
//
// 🔴 The writer streams and has no ceiling, and the reader holds the whole
// document while a comparison runs, so it stops at a size written beside it.
// Nothing connected the two, and a run producing hundreds of thousands of
// entries could leave a manifest that verify and the viewer both refuse. The
// person who finds that out is the one running verify, days later, with the
// run that made it long finished. Both modes measure the file once it is on the
// disk and hand the size here (damage.Oversized).
//
// It is one function rather than one per caller because both verbs that damage
// reach this through the run's own result, and two wordings for one fact is how
// the two surfaces started drifting the last time.
//
// 🔴 Both of the things that make a manifest grow are named, because only one
// of them was and it is not the one that gets here first. A manifest carries an
// entry for every record damaged and a description of every column of the file.
// Measured on 2026-09-03: a file of 200 000 columns and three rows produced a
// manifest of 38.6 MB with not one entry in it, so a reader told only to damage
// fewer rows was being pointed away from the whole of the cause.
func tooLargeSentence(name string, size int64) string {
	return fmt.Sprintf(
		"%s is %d bytes, and this build reads a manifest of at most %d, so verify and the "+
			"window will refuse it. A manifest carries an entry for every record damaged "+
			"and a description of every column, so damage fewer records or work on a "+
			"narrower file",
		name, size, damage.ReadBackLimit)
}
