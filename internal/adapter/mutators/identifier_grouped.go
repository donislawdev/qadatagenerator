package mutators

import (
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
)

// identifierGroupedID is the catalog entry this implements.
const identifierGroupedID catalog.ID = "REV.identifier.grouped"

// separatorParameter is the knob the entry declares: what stands between the
// groups. Its default lives in the catalog.
const separatorParameter = "separator"

// identifierGrouped writes a correct identifier in the groups it is printed in,
// which is how a person copies it off the card in front of them.
//
// The digits do not change, so an application that drops the spaces has the
// number it wanted. One that counts characters first, or takes digits alone,
// refuses a person who typed what they saw.
//
// The provider does the writing, because where the groups fall belongs to the
// scheme (provider.PrintedInGroups).
type identifierGrouped struct{}

// ID is the catalog identifier.
func (identifierGrouped) ID() catalog.ID { return identifierGroupedID }

// Damage writes the value in groups.
//
// A value that was not correct is left alone. The entry expects it accepted, and
// an application is right to refuse a wrong number however it is written.
func (identifierGrouped) Damage(target mutator.Target) mutator.Outcome {
	printed, groups := target.Provider.(provider.PrintedInGroups)
	if !groups {
		return mutator.Skipped("this column follows no numbering scheme whose values are printed in groups")
	}
	separator, given := target.Params.Text(separatorParameter)
	if !given || separator == "" {
		return mutator.Skipped("no separator was given, so nothing says what stands between the groups")
	}
	verdict := target.Provider.Validate(target.Value)
	if !verdict.Valid {
		return mutator.Skipped("the value was not a correct one before this ran, so an application may " +
			"refuse it for that rather than for the groups. " + verdict.Reason)
	}
	grouped := printed.Grouped(target.Value, separator)
	if grouped == target.Value {
		return mutator.Unfit("the value is a single group, so writing it in groups changes nothing")
	}
	return mutator.Done(grouped)
}
