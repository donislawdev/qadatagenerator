package values

import (
	"fmt"
	"slices"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// The guard over what a scheme says its values are made of.
//
// A part is shown to a person as a stretch of the value they brought, with a
// word under it. Parts that overlap, leave the value or name a digit as the
// check digit that the arithmetic does not use would all read as an answer, so
// each of those is a fault this guard refuses rather than a detail a surface
// has to cope with.

// TestEveryPartOfAValueIsWhereItsSchemeSays walks the register rather than a
// list of the schemes that implement Parted, so a scheme gaining parts tomorrow
// is checked on the day it gains them.
func TestEveryPartOfAValueIsWhereItsSchemeSays(t *testing.T) {
	checked := 0
	for _, locale := range theLocalesValuesComeIn {
		source := New(locale, "")
		for _, generator := range source.Names() {
			id, behind := source.ProviderOf(generator)
			if !behind {
				continue
			}
			scheme, _ := source.ProviderNamed(id)
			parted, saysSo := scheme.(provider.Parted)
			if !saysSo {
				continue
			}
			for row := int64(0); row < rowsAMaskIsCheckedOn; row++ {
				at := seed.Coordinate{Entity: "quick", Row: row, Field: generator, Purpose: "value"}
				value, err := source.Produce(generate.Request{Generator: generator, At: at})
				if err != nil {
					continue
				}
				checked++
				for _, problem := range partProblems(scheme, parted, value) {
					t.Errorf("%s in %s, value %q: %s", generator, locale, value, problem)
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no scheme with parts produced a value, so this guard checked nothing")
	}
}

// partProblems is everything wrong with the parts a scheme names for one value.
func partProblems(scheme provider.Provider, parted provider.Parted, value string) []string {
	parts, ok := parted.Parts(value)
	if !ok {
		return []string{"the scheme produced this value and then would not name its parts"}
	}
	if len(parts) == 0 {
		return []string{"the scheme named no parts, which reads as a value made of nothing"}
	}
	var problems []string
	known := provider.PartRoles()
	end := 0
	var checkPlaces []int
	for _, part := range parts {
		if !slices.Contains(known, part.Role) {
			problems = append(problems, fmt.Sprintf("the role %q is not one a surface has a word for", part.Role))
		}
		if part.Start < end || part.End <= part.Start || part.End > len(value) {
			problems = append(problems, fmt.Sprintf("the part %s at %d to %d is out of order, empty, "+
				"overlapping or outside the value", part.Role, part.Start, part.End))
			continue
		}
		end = part.End
		if part.Role == provider.PartCheckDigit {
			for at := part.Start; at < part.End; at++ {
				if value[at] != ' ' {
					checkPlaces = append(checkPlaces, at)
				}
			}
		}
	}
	if digited, carries := scheme.(provider.CheckDigited); carries {
		want, ok := digited.CheckDigits(value)
		if ok && !slices.Equal(want, checkPlaces) {
			problems = append(problems, fmt.Sprintf("the check digit parts cover %v and the check "+
				"digits are at %v", checkPlaces, want))
		}
	}
	return problems
}

// partsAsGiven is a scheme whose parts are whatever the test hands it, for the
// canary below.
type partsAsGiven struct {
	provider.Provider
	parts []provider.Part
}

func (p partsAsGiven) Parts(string) ([]provider.Part, bool) { return p.parts, true }

// TestThePartGuardRefusesWhatItIsMeantTo is the canary. A guard reading parts
// that answered nothing for every value would leave the test above green over
// any scheme, so each fault it exists for is planted here and has to be found.
func TestThePartGuardRefusesWhatItIsMeantTo(t *testing.T) {
	scheme, _ := New("pl-PL", "").ProviderNamed("PL.pesel")
	// The number the Ministry of Finance works out digit by digit, the same
	// one the test beside the PESEL provider reproduces.
	value := "02070803628"
	good := []provider.Part{
		{Role: provider.PartBirthDate, Start: 0, End: 6},
		{Role: provider.PartCheckDigit, Start: 10, End: 11},
	}
	if problems := partProblems(scheme, partsAsGiven{scheme, good}, value); len(problems) != 0 {
		t.Fatalf("parts that are in order and agree with the check digit were refused: %v", problems)
	}
	for _, planted := range []struct {
		why   string
		parts []provider.Part
	}{
		{"no parts at all", nil},
		{"a role nobody has a word for", []provider.Part{{Role: "mood", Start: 0, End: 1}}},
		{"two parts overlapping", []provider.Part{
			{Role: provider.PartBirthDate, Start: 0, End: 6}, {Role: provider.PartSerial, Start: 5, End: 9}}},
		{"a part past the end", []provider.Part{{Role: provider.PartSerial, Start: 6, End: 12}}},
		{"an empty part", []provider.Part{{Role: provider.PartSerial, Start: 6, End: 6}}},
		{"a check digit part on the wrong digit", []provider.Part{{Role: provider.PartCheckDigit, Start: 9, End: 10}}},
	} {
		if problems := partProblems(scheme, partsAsGiven{scheme, planted.parts}, value); len(problems) == 0 {
			t.Errorf("%s was planted and the guard found nothing", planted.why)
		}
	}
}
